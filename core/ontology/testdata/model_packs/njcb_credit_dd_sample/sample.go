// Run from this directory. With no arguments the committed fixture is checked
// offline. -source regenerates the schema from the reviewed runtime pack.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

const digest = "9840e5439853952dedfbc0b1dc2725b33ab2d9b07f61437688f236b36b617f60"
const file = "ontology.yaml"

// Only structural declarations are eligible. Never copy operational state,
// actions, rules, credentials or instances from a source pack.
type field struct {
	Code, Name, ValueType                string
	Required                             bool
	FaceLabels, DirectMaterials, Options []string
}

type pack struct {
	Domain, Version string
	DomainObjects   []struct {
		Code, Name                 string
		IdentityFields, Interfaces []string
		Properties                 []field
	}
	StructTypes []struct {
		Code, Name string
		Fields     []field
	}
	DomainLinks []struct {
		Code, Name, ReviewNote, DiscoveryMode                            string
		FromTypes, ToTypes, Properties, EvidenceMaterials, LegacyAliases []string
	}
}

type record map[string]any

// These choices belong to the sample, not the source pack. Count distinct
// counterparties across all periods, including changes in consolidation scope.
var reviewedRelations = map[string]struct{ cardinality, forward, reverse string }{
	"equity_ownership":    {"M:N", "被投资企业", "出资股东"},
	"governance_role":     {"M:N", "任职企业", "任职人员"},
	"kinship":             {"M:N", "亲属或配偶", "亲属或配偶"},
	"actual_control":      {"M:N", "实际控制的企业", "实际控制人"},
	"consolidation":       {"M:N", "纳入合并范围的企业", "并表方"},
	"credit_obligation":   {"M:N", "参与融资", "融资参与方"},
	"facility_mitigation": {"M:N", "获增信的融资项", "增信主体或押品"},
	"external_guarantee":  {"M:N", "被担保企业", "对外担保方"},
	"asset_ownership":     {"M:N", "持有的押品", "押品权利人"},
	"asset_lease":         {"M:N", "租用或占用的押品", "承租人或占用人"},
	"supply_trade":        {"M:N", "下游客户", "上游供应商"},
	"contract_party":      {"M:N", "签署的合同", "合同签约方"},
}

func structName(name string) string {
	if name == "SourceAnchor" {
		return "NjcbSourceAnchor"
	}
	return name
}

func property(f field) record {
	v := record{"type": f.ValueType}
	if f.Required {
		v["required"] = true
	}
	if len(f.Options) > 0 {
		v["validation"] = record{"enum": f.Options}
	}
	switch f.ValueType {
	case "enum":
		if len(f.Options) == 0 {
			v["type"] = "string"
			v["description"] = "原始类型为枚举，源包未提供枚举选项"
		}
	case "code":
		v["type"] = "string"
	case "int_array_4":
		v["type"] = "int64[]"
		v["description"] = "原始格式为四个整数组成的坐标框"
	default:
		if ref, ok := strings.CutPrefix(f.ValueType, "struct:"); ok {
			v["type"] = "struct"
			v["struct_ref"] = structName(ref)
		}
	}
	if f.Name != "" {
		s := record{"alias": f.Name}
		if len(f.DirectMaterials) > 0 {
			s["description"] = "来源材料 " + strings.Join(f.DirectMaterials, "、")
		}
		if len(f.FaceLabels) > 0 {
			s["aliases"] = f.FaceLabels
		}
		v["semantic"] = s
	}
	return v
}

// The source lists the names of edge attributes but does not give their types.
func edgeType(name string) string {
	switch {
	case strings.HasSuffix(name, "_fen"):
		return schema.ValueTypeMoneyFen
	case strings.HasSuffix(name, "_bps"):
		return schema.ValueTypeRateBps
	case name == "resolution_verified" || name == "has_waiver_letter":
		return "bool"
	case name == "valid_from" || name == "valid_to" || name == "lease_end_date":
		return "date"
	default:
		return "string"
	}
}

func endpoint(r record, side string, types []string) {
	if len(types) == 1 {
		r[side+"_entity"] = types[0]
	} else {
		r[side+"_types"] = types
	}
}

func project(p pack) record {
	entities, structs := record{}, record{}
	descriptions := map[string]string{
		"Organization":     "登记企业主体的工商信息、所有制性质与经营情况。",
		"NaturalPerson":    "以证件脱敏摘要识别自然人，记录核实后的家庭净资产和征信信息。",
		"CreditFacility":   "区分本次申请、存量授信及其他债务，记录融资额度、敞口和期限。",
		"CollateralAsset":  "记录抵质押物的权属编号、评估净值、抵押顺位和租赁情况。",
		"BusinessContract": "记录合同性质、金额、结算方式和履约情况。",
	}
	implementations := map[string][]record{}
	for _, e := range p.DomainObjects {
		props := record{}
		for _, f := range e.Properties {
			props[f.Code] = property(f)
		}
		entities[e.Code] = record{
			"alias": e.Name, "object_kind": "entity", "description": descriptions[e.Code],
			"identity_fields": e.IdentityFields, "properties": props, "conflict_strategy": "human_review",
		}
		for _, name := range e.Interfaces {
			implementations[name] = append(implementations[name], record{"entity_type": e.Code})
		}
	}
	var interfaces []record
	for _, i := range []struct{ code, alias string }{{"CreditSubject", "授信关联主体"}, {"GuaranteeProvider", "担保提供方"}} {
		interfaces = append(interfaces, record{"name": i.code, "alias": i.alias, "implementations": implementations[i.code]})
	}
	for _, s := range p.StructTypes {
		fields := record{}
		for _, f := range s.Fields {
			fields[f.Code] = property(f)
		}
		structs[structName(s.Code)] = record{"alias": s.Name, "fields": fields}
	}
	var relations []record
	for _, l := range p.DomainLinks {
		rel, ok := reviewedRelations[l.Code]
		if !ok {
			log.Fatalf("Unreviewed relation %q", l.Code)
		}
		desc := l.ReviewNote + " 参考材料 " + strings.Join(l.EvidenceMaterials, "、") + "。"
		if len(l.LegacyAliases) > 0 {
			desc += " 旧标识 " + strings.Join(l.LegacyAliases, "、") + "。"
		}
		r := record{
			"type": l.Code, "alias": l.Name, "description": desc, "direction": "directed",
			"cardinality": rel.cardinality, "forward_label": rel.forward, "reverse_label": rel.reverse,
			"discovery": record{"mode": l.DiscoveryMode},
		}
		endpoint(r, "source", l.FromTypes)
		endpoint(r, "target", l.ToTypes)
		if l.DiscoveryMode == "explicit_human_only" {
			r["truth_policy"] = record{"adjudication_mode": "human_only"}
		}
		var props []record
		for _, name := range l.Properties {
			props = append(props, record{"name": name, "type": edgeType(name)})
		}
		r["properties"] = props
		relations = append(relations, r)
	}
	return record{
		"domain": p.Domain, "version": p.Version, "description": "对公授信尽调业务对象建模样例，仅包含领域定义。",
		"source":     record{"kind": "sample", "solution_id": "njcb-credit-dd-sample", "solution_version": p.Version, "content_hash": digest},
		"governance": record{"risk_tier": schema.RiskTierHighRiskDecision}, "entity_types": entities,
		"struct_types": structs, "interfaces": interfaces, "relations": relations,
	}
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return data
}

func generate(path string) []byte {
	data := read(path)
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		log.Fatal("Source SHA-256 changed. Review the schema before updating the pinned digest.")
	}
	var p pack
	if err := json.Unmarshal(data, &p); err != nil {
		log.Fatal(err)
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Generated from njcb-credit-dd/ontology/runtime_pack.json %s\n# SHA-256 %s\n", p.Version, digest)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(project(p)); err != nil {
		log.Fatal(err)
	}
	if err := enc.Close(); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}

func main() {
	source := flag.String("source", "", "path to runtime_pack.json")
	check := flag.Bool("check", false, "compare regeneration with committed sample")
	flag.Parse()
	var data []byte
	if *source != "" {
		data = generate(*source)
	} else {
		data = read(file)
	}
	if *check && *source != "" && !bytes.Equal(data, read(file)) {
		log.Fatal("Generated fixture differs")
	}
	report, err := modelcheck.ValidateBytes(data)
	if err != nil {
		log.Fatal(err)
	}
	if len(report.Issues) > 0 {
		log.Fatal(report.Issues)
	}
	m, err := loader.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	if report = modelcheck.ValidateModel(m); len(report.Issues) > 0 {
		log.Fatal(report.Issues)
	}
	var props, edgeProps, fields int
	for _, e := range m.EntityTypes {
		props += len(e.Properties)
	}
	for _, e := range m.Relations {
		want, ok := reviewedRelations[e.Type]
		if !ok || e.Direction != "directed" || e.Cardinality != want.cardinality ||
			e.ForwardLabel != want.forward || e.ReverseLabel != want.reverse {
			log.Fatalf("Unexpected relation %q: %q %q %q %q", e.Type, e.Direction, e.Cardinality, e.ForwardLabel, e.ReverseLabel)
		}
		edgeProps += len(e.Properties)
	}
	for _, s := range m.StructTypes {
		fields += len(s.Fields)
	}
	counts := [7]int{len(m.EntityTypes), props, len(m.Relations), edgeProps, len(m.Interfaces), len(m.StructTypes), fields}
	if counts != [7]int{5, 39, 12, 26, 2, 4, 26} || m.Operational != nil || len(m.Logic) > 0 || len(m.Actions) > 0 {
		log.Fatalf("Unexpected schema: %v", counts)
	}
	if *source != "" && !*check {
		if err := os.WriteFile(file, data, 0644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("%s v%s | objects, properties, links, link properties, interfaces, structs, fields = %v | modelcheck 0 errors, 0 warnings\n", m.Domain, m.Version, counts)
}
