package sceneview

import (
	"cmp"
	"encoding/json"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Field struct {
	Path     string `json:"path"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Group    string `json:"group,omitempty"`
}

type Entity struct {
	Key              string                 `json:"key"`
	Label            string                 `json:"label"`
	Fields           []Field                `json:"fields"`
	Relations        []EntityRelationOption `json:"relations"`
	AvailableChecks  []CheckOption          `json:"available_checks"`
	AvailableActions []ActionOption         `json:"available_actions"`
}

type Record struct {
	Cases           *[]CaseChoice             `json:"cases,omitempty"`
	ID              string                    `json:"id"`
	Label           string                    `json:"label"`
	Values          map[string]any            `json:"values"`
	Evidence        map[string]string         `json:"evidence"`
	EvidenceAnchors map[string]EvidenceAnchor `json:"evidence_anchors,omitempty"`
}

type EvidenceAnchor struct {
	Code       string `json:"code,omitempty"`
	Title      string `json:"title,omitempty"`
	Page       int    `json:"page,omitempty"`
	Locator    string `json:"locator,omitempty"`
	Quote      string `json:"quote,omitempty"`
	Accessible bool   `json:"accessible"`
}

type Projection struct {
	Records       []Record `json:"records"`
	Sample        bool     `json:"sample"`
	SourceKind    string   `json:"source_kind"`
	NextPageToken string   `json:"next_page_token"`
	HasMore       bool     `json:"has_more"`
	TotalLoaded   int      `json:"total_loaded"`
}

func initialViews() []View {
	views := []View{
		{ID: "collateral-lease", Name: "押品租赁核查", Entity: "CollateralAsset", Fields: []string{
			"asset_cert_no", "appraised_value_fen", "lien_rank", "lease_info.is_leased", "lease_info.lessee_name", "lease_info.lease_end_date", "lease_info.has_waiver_letter",
		}},
		{ID: "collateral-value", Name: "押品估值复核", Entity: "CollateralAsset", Fields: []string{
			"asset_cert_no", "book_value_fen", "appraised_value_fen", "discount_cap_bps", "prior_lien_fen",
		}},
	}
	for i := range views {
		v := &views[i]
		v.Revision = 1
		v.defaults(true)
		v.publish()
	}
	return views
}

// The reference pack supplies field identifiers without display labels for
// these structs. Their labels are only used with that specific sample domain.
var sampleLabels = map[string]string{
	"is_leased": "是否出租", "lessee_name": "承租人", "lessee_org_id": "承租主体标识",
	"lease_start_date": "租赁起始日", "lease_end_date": "租赁到期日", "annual_rent_fen": "年租金（分）",
	"has_waiver_letter": "是否有破租承诺函", "delivered_fen": "交货金额（分）", "invoiced_fen": "开票金额（分）",
	"settled_fen": "结算金额（分）", "document_id": "文档编号", "file_hash": "文件摘要", "file_name": "文件名",
	"issue_date": "签发日期", "issuing_authority": "签发机构", "material_code": "材料编码", "page": "原件页码",
	"raw_text": "原文摘录", "readback_matched": "回读一致", "copy_version": "副本版本",
}

func entities(m *schema.OntologyModel) []Entity {
	out := []Entity{}
	for _, key := range slices.Sorted(maps.Keys(m.EntityTypes)) {
		def := m.EntityTypes[key]
		e := Entity{Key: key, Label: cmp.Or(def.Alias, key), Fields: []Field{}}
		for _, name := range slices.Sorted(maps.Keys(def.Properties)) {
			p := def.Properties[name]
			if strings.Contains(name, ".") || name == "" {
				continue
			}
			label := p.DisplayLabel
			if p.Semantic != nil {
				label = cmp.Or(p.Semantic.Alias, label)
			}
			e.expand(m, Field{Path: name, Label: cmp.Or(label, name), Type: p.Type, Required: p.Required}, p.StructRef, nil)
		}
		e.options(m)
		out = append(out, e)
	}
	return out
}

// Only scalar leaves may be projected. A path must never address a containing
// struct, an untyped object, an array or a recursively reachable field.
func (e *Entity) expand(m *schema.OntologyModel, field Field, ref string, ancestors []string) {
	if len(ancestors) > 8 || len(e.Fields) >= 4096 {
		return
	}
	switch field.Type {
	case schema.ValueTypeStruct:
		if ref == "" || slices.Contains(ancestors, ref) {
			return
		}
		st, ok := schema.ResolveStructType(m.StructTypes, ref)
		if !ok {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(st.Fields)) {
			f := st.Fields[name]
			if name == "" || strings.Contains(name, ".") {
				continue
			}
			label := f.Description
			if isSampleModel(m) {
				label = cmp.Or(sampleLabels[name], label)
			}
			e.expand(m, Field{Path: field.Path + "." + name, Label: cmp.Or(label, name), Type: f.Type, Required: f.Required, Group: ref}, f.StructRef, append(ancestors, ref))
		}
	case "string", "text", "integer", "int", "int64", "long", "float", "double", "number", "decimal", "money_fen", "rate_bps", "boolean", "bool", "date", "datetime", "timestamp", "enum":
		e.Fields = append(e.Fields, field)
	}
}

func leaf(values map[string]any, path string) (any, bool) {
	if value, ok := values[path]; ok {
		return value, true
	}
	key, rest, nested := strings.Cut(path, ".")
	if child, ok := values[key].(map[string]any); ok && nested {
		return leaf(child, rest)
	}
	return nil, false
}

var evidenceText = regexp.MustCompile(`^(?:(M\d+)\s*·\s*)?(.*?)(?:\s+第?(\d+)\s*页)?$`)

func anchorFor(record Record, path string) (string, EvidenceAnchor) {
	text, anchor := record.Evidence[path], record.EvidenceAnchors[path]
	for _, key := range []string{"evidence", "provenance", "evidence_anchors"} {
		sources, _ := record.Values[key].(map[string]any)
		source, _ := leaf(sources, path)
		switch value := source.(type) {
		case string:
			text = value
		case map[string]any:
			raw, _ := json.Marshal(value)
			if json.Unmarshal(raw, &anchor) != nil {
				continue
			}
			if code, ok := value["material_code"].(string); ok {
				anchor.Code = code
			}
			if quote, ok := value["raw_text"].(string); ok {
				anchor.Quote = quote
			}
		}
	}
	if parts := evidenceText.FindStringSubmatch(text); parts != nil && text != "" {
		anchor.Code, anchor.Title = cmp.Or(anchor.Code, parts[1]), cmp.Or(anchor.Title, parts[2])
		if anchor.Page == 0 {
			anchor.Page, _ = strconv.Atoi(parts[3])
		}
	}
	anchor.Accessible = false
	if text == "" {
		text = strings.Trim(anchor.Code+" · "+anchor.Title, " ·")
		if anchor.Page > 0 {
			text += " 第" + strconv.Itoa(anchor.Page) + "页"
		}
		if anchor.Locator != "" {
			text += " · " + anchor.Locator
		}
	}
	return text, anchor
}

func project(r Record, fields []string, metadata ...Entity) Record {
	out := Record{ID: r.ID, Label: r.Label, Values: map[string]any{}, Evidence: map[string]string{}, EvidenceAnchors: map[string]EvidenceAnchor{}}
	for _, path := range fields {
		if val, ok := leaf(r.Values, path); ok {
			if len(metadata) > 0 {
				switch metadata[0].field(path).Type {
				case "money_fen", "rate_bps", "integer", "int", "int64", "long":
					if number, ok := val.(float64); ok {
						if math.Trunc(number) != number || math.Abs(number) > 1<<53-1 {
							val = nil
						} else {
							val = int64(number)
						}
					}
				}
			}
			switch val.(type) {
			case bool, string, int, int32, int64, float32, float64, nil:
				out.Values[path] = val
			}
		}
		if source, anchor := anchorFor(r, path); source != "" || anchor != (EvidenceAnchor{}) {
			out.Evidence[path] = source
			out.EvidenceAnchors[path] = anchor
		}
	}
	return out
}
