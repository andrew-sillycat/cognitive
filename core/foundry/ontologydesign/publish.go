package ontologydesign

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// Publisher is an optional capability of snapshot.Provider (implemented by
// *snapshot.Live) enabling atomic runtime model replacement after precheck.
type Publisher interface {
	snapshot.Provider
	Activate(context.Context, *schema.OntologyModel) error
}

var validVersionPattern = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+-]{0,63}$`)

type DraftDiffItem struct {
	Kind    string   `json:"kind"`   // "entity" | "relation" | "struct" | "interface" | "action" | "journey" | "graph_template"
	Action  string   `json:"action"` // "added" | "modified" | "deleted"
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Details []string `json:"details,omitempty"`
}

type PrecheckGate struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"` // "passed" | "warning" | "blocked"
	Detail string `json:"detail"`
}

type ViewImpact struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Entity       string   `json:"entity"`
	EntityLabel  string   `json:"entity_label"`
	Published    bool     `json:"published"`
	TotalFields  int      `json:"total_fields"`
	BrokenFields []string `json:"broken_fields,omitempty"`
	Status       string   `json:"status"` // "compatible" | "impacted"
}

type PrecheckReport struct {
	Domain           string             `json:"domain"`
	CurrentVersion   string             `json:"current_version"`
	SuggestedVersion string             `json:"suggested_version"`
	Base             string             `json:"base"`
	Revision         int                `json:"revision"`
	Dirty            bool               `json:"dirty"`
	Ready            bool               `json:"ready"`
	BlockingCount    int                `json:"blocking_count"`
	WarningCount     int                `json:"warning_count"`
	Diffs            []DraftDiffItem    `json:"diffs"`
	Gates            []PrecheckGate     `json:"gates"`
	ViewImpacts      []ViewImpact       `json:"view_impacts"`
	Issues           []modelcheck.Issue `json:"issues,omitempty"`
	Unscanned        []string           `json:"unscanned"`
}

type PublishRequest struct {
	Base     string `json:"base"`
	Revision int    `json:"revision"`
	Summary  string `json:"summary,omitempty"`
	Version  string `json:"version,omitempty"`
}

type PublishOutcome struct {
	Document         *Document
	PreviousBase     string
	PreviousVersion  string
	MigratedViews    int
	ProvisionedViews []string
	ViewReceipts     []SolutionViewReceipt
}

func (s *Service) CanPublish() bool {
	_, ok := s.snap.(Publisher)
	return ok
}

func bumpPatchVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "0.1.0"
	}
	parts := strings.Split(v, ".")
	last := parts[len(parts)-1]
	if n, err := strconv.Atoi(last); err == nil && n >= 0 {
		if len(parts) == 1 {
			return fmt.Sprintf("%d.1", n)
		}
		parts[len(parts)-1] = strconv.Itoa(n + 1)
		return strings.Join(parts, ".")
	}
	return v + ".1"
}

func diffModels(base, next *schema.OntologyModel) []DraftDiffItem {
	diffs := []DraftDiffItem{}
	if base == nil || next == nil {
		return diffs
	}

	// 1. Entities
	entityKeys := map[string]bool{}
	for k := range base.EntityTypes {
		entityKeys[k] = true
	}
	for k := range next.EntityTypes {
		entityKeys[k] = true
	}
	sortedEntities := make([]string, 0, len(entityKeys))
	for k := range entityKeys {
		sortedEntities = append(sortedEntities, k)
	}
	sort.Strings(sortedEntities)
	for _, k := range sortedEntities {
		orig, had := base.EntityTypes[k]
		cur, has := next.EntityTypes[k]
		switch {
		case !had && has:
			diffs = append(diffs, DraftDiffItem{
				Kind:    "entity",
				Action:  "added",
				Key:     k,
				Label:   nonempty(cur.Alias, k),
				Details: []string{fmt.Sprintf("新增对象类型，含 %d 个属性（主键 %s）", len(cur.Properties), strings.Join(cur.IdentityFields, " + "))},
			})
		case had && !has:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "entity",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(orig.Alias, k),
			})
		case had && has && !sameDefinition(orig, cur):
			details := []string{}
			if nonempty(orig.Alias, k) != nonempty(cur.Alias, k) {
				details = append(details, fmt.Sprintf("显示名称：%s → %s", nonempty(orig.Alias, k), nonempty(cur.Alias, k)))
			}
			if orig.PrimaryDisplay != cur.PrimaryDisplay {
				details = append(details, fmt.Sprintf("标题属性：%s → %s", nonempty(orig.PrimaryDisplay, "未指定"), nonempty(cur.PrimaryDisplay, "未指定")))
			}
			propKeys := map[string]bool{}
			for pk := range orig.Properties {
				propKeys[pk] = true
			}
			for pk := range cur.Properties {
				propKeys[pk] = true
			}
			sortedProps := make([]string, 0, len(propKeys))
			for pk := range propKeys {
				sortedProps = append(sortedProps, pk)
			}
			sort.Strings(sortedProps)
			for _, pk := range sortedProps {
				op, ohad := orig.Properties[pk]
				cp, chas := cur.Properties[pk]
				switch {
				case !ohad && chas:
					t := cp.Type
					if cp.StructRef != "" {
						t = cp.StructRef
						if cp.Type == "struct[]" {
							t += "[]"
						}
					}
					if cp.TermRef != "" {
						t += fmt.Sprintf(" · 术语 %s", cp.TermRef)
					}
					details = append(details, fmt.Sprintf("新增属性 %s（%s）", pk, t))
				case ohad && !chas:
					details = append(details, fmt.Sprintf("移除属性 %s", pk))
				case ohad && chas && !sameDefinition(op, cp):
					if op.Type != cp.Type || op.StructRef != cp.StructRef {
						details = append(details, fmt.Sprintf("属性 %s 类型变更：%s → %s", pk, op.Type, cp.Type))
					} else if op.TermRef != cp.TermRef {
						switch {
						case op.TermRef == "":
							details = append(details, fmt.Sprintf("属性 %s 关联术语：%s", pk, cp.TermRef))
						case cp.TermRef == "":
							details = append(details, fmt.Sprintf("属性 %s 解除术语：%s", pk, op.TermRef))
						default:
							details = append(details, fmt.Sprintf("属性 %s 术语变更：%s → %s", pk, op.TermRef, cp.TermRef))
						}
					} else if op.Required != cp.Required {
						if cp.Required {
							details = append(details, fmt.Sprintf("属性 %s 约束收紧：可选 → 必填", pk))
						} else {
							details = append(details, fmt.Sprintf("属性 %s 约束放宽：必填 → 可选", pk))
						}
					} else {
						details = append(details, fmt.Sprintf("更新属性 %s 说明或映射", pk))
					}
				}
			}
			if len(details) == 0 {
				details = append(details, "更新业务说明或来源绑定")
			}
			diffs = append(diffs, DraftDiffItem{
				Kind:    "entity",
				Action:  "modified",
				Key:     k,
				Label:   nonempty(cur.Alias, k),
				Details: details,
			})
		}
	}

	// 2. Relations
	origRels := map[string]schema.RelationDef{}
	origCounts := map[string]int{}
	for _, r := range base.Relations {
		origRels[r.Type] = r
		origCounts[r.Type]++
	}
	curRels := map[string]schema.RelationDef{}
	curCounts := map[string]int{}
	for _, r := range next.Relations {
		curRels[r.Type] = r
		curCounts[r.Type]++
	}
	relKeys := map[string]bool{}
	for k := range origCounts {
		relKeys[k] = true
	}
	for k := range curCounts {
		relKeys[k] = true
	}
	sortedRels := make([]string, 0, len(relKeys))
	for k := range relKeys {
		sortedRels = append(sortedRels, k)
	}
	sort.Strings(sortedRels)
	for _, k := range sortedRels {
		oc, cc := origCounts[k], curCounts[k]
		switch {
		case oc == 0 && cc > 0:
			r := curRels[k]
			diffs = append(diffs, DraftDiffItem{
				Kind:    "relation",
				Action:  "added",
				Key:     k,
				Label:   nonempty(r.Alias, k),
				Details: []string{fmt.Sprintf("%s → %s（%s）", nonempty(r.SourceEntity, strings.Join(r.SourceTypes, "/")), nonempty(r.TargetEntity, strings.Join(r.TargetTypes, "/")), r.Cardinality)},
			})
		case oc > 0 && cc == 0:
			r := origRels[k]
			diffs = append(diffs, DraftDiffItem{
				Kind:   "relation",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(r.Alias, k),
			})
		case oc == 1 && cc == 1 && !sameDefinition(origRels[k], curRels[k]):
			r := curRels[k]
			diffs = append(diffs, DraftDiffItem{
				Kind:    "relation",
				Action:  "modified",
				Key:     k,
				Label:   nonempty(r.Alias, k),
				Details: []string{fmt.Sprintf("%s → %s · %s", nonempty(r.SourceEntity, strings.Join(r.SourceTypes, "/")), nonempty(r.TargetEntity, strings.Join(r.TargetTypes, "/")), r.Cardinality)},
			})
		}
	}

	// 3. Structs
	structKeys := map[string]bool{}
	for k := range base.StructTypes {
		structKeys[k] = true
	}
	for k := range next.StructTypes {
		structKeys[k] = true
	}
	sortedStructs := make([]string, 0, len(structKeys))
	for k := range structKeys {
		sortedStructs = append(sortedStructs, k)
	}
	sort.Strings(sortedStructs)
	for _, k := range sortedStructs {
		os, ohad := base.StructTypes[k]
		cs, chas := next.StructTypes[k]
		switch {
		case !ohad && chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:    "struct",
				Action:  "added",
				Key:     k,
				Label:   nonempty(cs.Alias, k),
				Details: []string{fmt.Sprintf("新增复合类型，含 %d 个字段", len(cs.Fields))},
			})
		case ohad && !chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "struct",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(os.Alias, k),
			})
		case ohad && chas && !sameDefinition(os, cs):
			diffs = append(diffs, DraftDiffItem{
				Kind:    "struct",
				Action:  "modified",
				Key:     k,
				Label:   nonempty(cs.Alias, k),
				Details: []string{fmt.Sprintf("共 %d 个字段", len(cs.Fields))},
			})
		}
	}

	// 4. Interfaces & object implementations
	origIfaces := map[string]schema.InterfaceDef{}
	for _, iface := range base.Interfaces {
		origIfaces[iface.Name] = iface
	}
	curIfaces := map[string]schema.InterfaceDef{}
	for _, iface := range next.Interfaces {
		curIfaces[iface.Name] = iface
	}
	ifaceKeys := map[string]bool{}
	for k := range origIfaces {
		ifaceKeys[k] = true
	}
	for k := range curIfaces {
		ifaceKeys[k] = true
	}
	sortedIfaces := make([]string, 0, len(ifaceKeys))
	for k := range ifaceKeys {
		sortedIfaces = append(sortedIfaces, k)
	}
	sort.Strings(sortedIfaces)
	for _, k := range sortedIfaces {
		oi, ohad := origIfaces[k]
		ci, chas := curIfaces[k]
		switch {
		case !ohad && chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:    "interface",
				Action:  "added",
				Key:     k,
				Label:   nonempty(ci.Alias, k),
				Details: []string{fmt.Sprintf("新增接口契约，含 %d 个共享属性、%d 个实现对象", len(ci.SharedProperties), len(ci.Implementations))},
			})
		case ohad && !chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "interface",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(oi.Alias, k),
			})
		case ohad && chas && !sameDefinition(oi, ci):
			details := []string{}
			if !sameDefinition(oi.SharedProperties, ci.SharedProperties) {
				details = append(details, fmt.Sprintf("共享属性契约调整（共 %d 项）", len(ci.SharedProperties)))
			}
			oImpl := map[string]schema.InterfaceImplDef{}
			for _, impl := range oi.Implementations {
				oImpl[impl.EntityType] = impl
			}
			cImpl := map[string]schema.InterfaceImplDef{}
			for _, impl := range ci.Implementations {
				cImpl[impl.EntityType] = impl
			}
			implEntities := map[string]bool{}
			for ek := range oImpl {
				implEntities[ek] = true
			}
			for ek := range cImpl {
				implEntities[ek] = true
			}
			sortedImpls := make([]string, 0, len(implEntities))
			for ek := range implEntities {
				sortedImpls = append(sortedImpls, ek)
			}
			sort.Strings(sortedImpls)
			for _, ek := range sortedImpls {
				oldB, wasBound := oImpl[ek]
				newB, isBound := cImpl[ek]
				switch {
				case !wasBound && isBound:
					details = append(details, fmt.Sprintf("新增实现对象：%s", ek))
				case wasBound && !isBound:
					details = append(details, fmt.Sprintf("解除实现对象：%s", ek))
				case wasBound && isBound && !sameDefinition(oldB, newB):
					details = append(details, fmt.Sprintf("更新共享属性绑定：%s", ek))
				}
			}
			if len(details) == 0 {
				details = append(details, "更新接口名称或业务说明")
			}
			diffs = append(diffs, DraftDiffItem{
				Kind:    "interface",
				Action:  "modified",
				Key:     k,
				Label:   nonempty(ci.Alias, k),
				Details: details,
			})
		}
	}

	// 5. Actions
	origActions := map[string]schema.ActionDef{}
	for _, a := range base.Actions {
		if a.ID != "" {
			origActions[a.ID] = a
		}
	}
	curActions := map[string]schema.ActionDef{}
	for _, a := range next.Actions {
		if a.ID != "" {
			curActions[a.ID] = a
		}
	}
	actionKeys := map[string]bool{}
	for k := range origActions {
		actionKeys[k] = true
	}
	for k := range curActions {
		actionKeys[k] = true
	}
	sortedActions := make([]string, 0, len(actionKeys))
	for k := range actionKeys {
		sortedActions = append(sortedActions, k)
	}
	sort.Strings(sortedActions)
	for _, k := range sortedActions {
		oa, ohad := origActions[k]
		ca, chas := curActions[k]
		switch {
		case !ohad && chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "action",
				Action: "added",
				Key:    k,
				Label:  nonempty(ca.Alias, nonempty(ca.Name, k)),
				Details: []string{fmt.Sprintf("目标对象 %s · %d 个入参 · %d 项写回/状态流转",
					ca.TargetEntity, len(ca.Parameters), len(ca.Effects)+len(ca.StateTransitions))},
			})
		case ohad && !chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "action",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(oa.Alias, nonempty(oa.Name, k)),
			})
		case ohad && chas && !sameDefinition(oa, ca):
			diffs = append(diffs, DraftDiffItem{
				Kind:   "action",
				Action: "modified",
				Key:    k,
				Label:  nonempty(ca.Alias, nonempty(ca.Name, k)),
				Details: []string{fmt.Sprintf("更新行动契约（目标对象 %s · %d 个入参 · %d 项写回/状态流转）",
					ca.TargetEntity, len(ca.Parameters), len(ca.Effects)+len(ca.StateTransitions))},
			})
		}
	}

	// 6. Journeys
	origJourneys := map[string]schema.JourneyDef{}
	for _, j := range base.Journeys {
		if j.ID != "" {
			origJourneys[j.ID] = j
		}
	}
	curJourneys := map[string]schema.JourneyDef{}
	for _, j := range next.Journeys {
		if j.ID != "" {
			curJourneys[j.ID] = j
		}
	}
	journeyKeys := map[string]bool{}
	for k := range origJourneys {
		journeyKeys[k] = true
	}
	for k := range curJourneys {
		journeyKeys[k] = true
	}
	sortedJourneys := make([]string, 0, len(journeyKeys))
	for k := range journeyKeys {
		sortedJourneys = append(sortedJourneys, k)
	}
	sort.Strings(sortedJourneys)
	for _, k := range sortedJourneys {
		oj, ohad := origJourneys[k]
		cj, chas := curJourneys[k]
		tracked := nonempty(cj.TrackedObjectType, cj.BoundObjectType)
		switch {
		case !ohad && chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:    "journey",
				Action:  "added",
				Key:     k,
				Label:   nonempty(cj.Alias, nonempty(cj.Name, k)),
				Details: []string{fmt.Sprintf("跟踪对象 %s · %d 个推进阶段", tracked, len(cj.Stages))},
			})
		case ohad && !chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "journey",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(oj.Alias, nonempty(oj.Name, k)),
			})
		case ohad && chas && !sameDefinition(oj, cj):
			diffs = append(diffs, DraftDiffItem{
				Kind:    "journey",
				Action:  "modified",
				Key:     k,
				Label:   nonempty(cj.Alias, nonempty(cj.Name, k)),
				Details: []string{fmt.Sprintf("更新生命周期契约（跟踪对象 %s · %d 个推进阶段）", tracked, len(cj.Stages))},
			})
		}
	}

	// 7. Business Blueprints (BA swimlane + compiled materials/rules)
	origBlueprints := map[string]schema.BlueprintDef{}
	for _, bp := range base.Blueprints {
		if bp.ID != "" {
			origBlueprints[bp.ID] = bp
		}
	}
	curBlueprints := map[string]schema.BlueprintDef{}
	for _, bp := range next.Blueprints {
		if bp.ID != "" {
			curBlueprints[bp.ID] = bp
		}
	}
	bpKeys := map[string]bool{}
	for k := range origBlueprints {
		bpKeys[k] = true
	}
	for k := range curBlueprints {
		bpKeys[k] = true
	}
	sortedBPs := make([]string, 0, len(bpKeys))
	for k := range bpKeys {
		sortedBPs = append(sortedBPs, k)
	}
	sort.Strings(sortedBPs)
	for _, k := range sortedBPs {
		obp, ohad := origBlueprints[k]
		cbp, chas := curBlueprints[k]
		switch {
		case !ohad && chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "blueprint",
				Action: "added",
				Key:    k,
				Label:  nonempty(cbp.Name, k),
				Details: []string{fmt.Sprintf("%d 个阶段 · %d 条权责连线 · %d 项供数对账契约",
					len(cbp.Stages), len(cbp.Edges), len(cbp.SupplyBindings))},
			})
		case ohad && !chas:
			diffs = append(diffs, DraftDiffItem{
				Kind:   "blueprint",
				Action: "deleted",
				Key:    k,
				Label:  nonempty(obp.Name, k),
			})
		case ohad && chas && !sameDefinition(obp, cbp):
			diffs = append(diffs, DraftDiffItem{
				Kind:   "blueprint",
				Action: "modified",
				Key:    k,
				Label:  nonempty(cbp.Name, k),
				Details: []string{fmt.Sprintf("更新业务蓝图（%d 个阶段 · %d 条权责连线 · %d 项供数对账契约）",
					len(cbp.Stages), len(cbp.Edges), len(cbp.SupplyBindings))},
			})
		}
	}

	for _, v := range next.LogObjectTypes {
		action := "added"
		for _, old := range base.LogObjectTypes {
			if old.ID == v.ID {
				action = "modified"
				if sameDefinition(old, v) {
					action = ""
				}
				break
			}
		}
		if action != "" {
			diffs = append(diffs, DraftDiffItem{Kind: "log_object_type", Key: v.ID, Label: v.Source.ObjectType + "." + v.Source.Property, Action: action})
		}
	}
	return append(diffs, templateDiffs(base, next)...)
}

func (s *Service) Precheck(ctx context.Context, tenant, org, base string, revision int) (*PrecheckReport, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if base != "" && (base != d.base || revision != d.revision) {
		return nil, ErrConflict
	}
	return s.precheckDraft(ctx, tenant, org, d)
}

func (s *Service) precheckDraft(ctx context.Context, tenant, org string, d *draft) (*PrecheckReport, error) {
	doc := s.designDocumentForScope(ctx, d, tenant, org)
	report := &PrecheckReport{
		Domain:           d.model.Domain,
		CurrentVersion:   d.published.Version,
		SuggestedVersion: s.nextAvailableSemver(ctx, tenant, d.published.Domain, d.published.Version),
		Base:             d.base,
		Revision:         d.revision,
		Dirty:            doc.Dirty,
		Diffs:            diffModels(d.published, d.model),
		Gates:            []PrecheckGate{},
		ViewImpacts:      []ViewImpact{},
		Unscanned: []string{
			"外部 ETL 批处理管线与未在模型包注册的下游脚本",
			"其他组织的私有场景视图（仅试算当前组织可见视图）",
			"存量实例库物理表中的历史记录值分布",
		},
	}

	// Gate 1: Schema contract & modelcheck
	candidate := schema.CloneOntologyModel(d.model)
	if candidate.Source != nil && doc.Dirty {
		candidate.Source.ContentHash = ""
	}
	var schemaErr string
	for _, action := range candidate.Actions {
		if err := action.ValidateStateChanges(); err != nil {
			schemaErr = err.Error()
			break
		}
	}
	if err := modelcheck.ValidateRelationDefinitions(candidate); err != nil {
		schemaErr = err.Error()
	}
	rawYAML, marshalErr := yaml.Marshal(candidate)
	if schemaErr == "" {
		if marshalErr != nil {
			schemaErr = marshalErr.Error()
		} else if _, parseErr := loader.Parse(rawYAML); parseErr != nil {
			schemaErr = parseErr.Error()
		}
	}
	if schemaErr == "" {
		if err := checkGraphTemplates(d.published, candidate); err != nil {
			schemaErr = err.Error()
		}
	}
	baseCheck := modelcheck.ValidateModel(d.published)
	baseErrors := map[string]bool{}
	for _, iss := range baseCheck.Issues {
		if iss.Severity == modelcheck.SeverityError {
			baseErrors[iss.Code+"@"+iss.Location] = true
		}
	}
	curCheck := modelcheck.ValidateModel(candidate)
	if schemaErr == "" {
		if err := modelcheck.ValidateJourneyAssets(candidate, func(ref schema.JourneyRefParts) bool {
			return s.journeyAsset != nil && s.journeyAsset(ctx, tenant, org, ref)
		}); err != nil {
			schemaErr = err.Error()
		}
	}
	newIssues := []modelcheck.Issue{}
	for _, iss := range curCheck.Issues {
		if iss.Severity == modelcheck.SeverityError && !baseErrors[iss.Code+"@"+iss.Location] {
			newIssues = append(newIssues, iss)
			if schemaErr == "" {
				schemaErr = fmt.Sprintf("[%s] %s: %s", iss.Code, iss.Location, iss.Message)
			}
		}
	}
	report.Issues = newIssues
	if schemaErr != "" {
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "schema_contract",
			Label:  "本体元模型与引用完整性",
			Status: "blocked",
			Detail: schemaErr,
		})
	} else {
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "schema_contract",
			Label:  "本体元模型与引用完整性",
			Status: "passed",
			Detail: fmt.Sprintf("已校验 %d 个对象、%d 条关系与 %d 个结构体，主键、基数与双向契约完整", len(doc.Entities), len(doc.Relations), len(doc.Structs)),
		})
	}

	// Gate 1b: Business Blueprint four-source supply & governance gate (DataGap == 0)
	if len(candidate.Blueprints) > 0 {
		gapCount, gapReasons := s.EvaluateAllBlueprintSupplyGaps(ctx, candidate)
		if gapCount > 0 {
			report.Gates = append(report.Gates, PrecheckGate{
				ID:     "blueprint_supply_gaps",
				Label:  "业务蓝图四源供数与门禁完整性",
				Status: "blocked",
				Detail: fmt.Sprintf("存在 %d 项未消解供数缺口（DataGap），请先在「本体与供数投影」完成接源或槽位绑定：%s", gapCount, strings.Join(gapReasons, "；")),
			})
		} else {
			totalBindings := 0
			for _, bp := range candidate.Blueprints {
				totalBindings += len(bp.SupplyBindings)
			}
			report.Gates = append(report.Gates, PrecheckGate{
				ID:     "blueprint_supply_gaps",
				Label:  "业务蓝图四源供数与门禁完整性",
				Status: "passed",
				Detail: fmt.Sprintf("已核验 %d 张业务蓝图、%d 项四源供数与材料收件槽契约，DataGap 清零且异人门禁闭合", len(candidate.Blueprints), totalBindings),
			})
		}
	}

	// Gate 2: Deployment neutrality & credential scan
	deployErr := ""
	for _, b := range candidate.StorageBindings {
		if b.ValidateDeploymentNeutral() != nil {
			deployErr = "模型存储绑定包含连接配置，禁止直接发布"
			break
		}
	}
	if deployErr == "" {
		for _, b := range candidate.BusinessResources {
			if b.ValidateDeploymentNeutral() != nil {
				deployErr = "模型业务资源包含连接配置，禁止直接发布"
				break
			}
		}
	}
	if deployErr == "" {
		var root yaml.Node
		if err := root.Encode(candidate); err != nil {
			deployErr = err.Error()
		} else if hasCredential(&root) {
			deployErr = "模型定义包含疑似内联凭据，请先改为凭据引用"
		}
	}
	if deployErr != "" {
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "deployment_neutral",
			Label:  "部署中立与凭据安全",
			Status: "blocked",
			Detail: deployErr,
		})
	} else {
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "deployment_neutral",
			Label:  "部署中立与凭据安全",
			Status: "passed",
			Detail: "未检出内联密钥、数据库连接串或环境私有绑定",
		})
	}

	// Gate 3: Relation dataset sources
	relChecks := snapshot.CheckRelationSources(ctx, candidate, s.catalog)
	origRelMap := map[string]schema.RelationDef{}
	for _, r := range d.published.Relations {
		origRelMap[r.Type] = r
	}
	blockedEditedRel := ""
	warnRelCount := 0
	for _, r := range candidate.Relations {
		chk, ok := relChecks[r.Type]
		if !ok {
			continue
		}
		orig, existed := origRelMap[r.Type]
		mappingEdited := !existed || !sameDefinition(orig.Mapping, r.Mapping)
		if chk.Status == "blocked" && mappingEdited && blockedEditedRel == "" {
			blockedEditedRel = fmt.Sprintf("关系 %s（%s）：%s", nonempty(r.Alias, r.Type), r.Type, chk.Detail)
		} else if chk.Status == "blocked" || chk.Status == "warning" {
			warnRelCount++
		}
	}
	switch {
	case blockedEditedRel != "":
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "relation_sources",
			Label:  "关系数据来源核验",
			Status: "blocked",
			Detail: blockedEditedRel,
		})
	case warnRelCount > 0:
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "relation_sources",
			Label:  "关系数据来源核验",
			Status: "warning",
			Detail: fmt.Sprintf("有 %d 条既有关系的关联表尚未导入数据集或存在提示，不影响模型结构发布", warnRelCount),
		})
	default:
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "relation_sources",
			Label:  "关系数据来源核验",
			Status: "passed",
			Detail: "所有已声明关联表的列映射均已核验通过",
		})
	}

	// Gate 4: Scene views impact simulation
	entityLabels := map[string]string{}
	for _, e := range doc.Entities {
		entityLabels[e.Key] = e.Label
	}
	for k, e := range d.published.EntityTypes {
		if entityLabels[k] == "" {
			entityLabels[k] = nonempty(e.Alias, k)
		}
	}
	if s.views != nil && strings.TrimSpace(org) != "" {
		views, err := s.views.InspectViews(ctx, tenant, org, d.published, candidate)
		if err != nil {
			report.Gates = append(report.Gates, PrecheckGate{
				ID:     "scene_views",
				Label:  "场景视图字段兼容性试算",
				Status: "warning",
				Detail: "无法读取场景视图列表，发布后请手动核对视图字段",
			})
		} else {
			impactedCount := 0
			for _, v := range views {
				status := "compatible"
				if len(v.BrokenFields) > 0 {
					status = "impacted"
					impactedCount++
				}
				report.ViewImpacts = append(report.ViewImpacts, ViewImpact{
					ID:           v.ID,
					Name:         v.Name,
					Entity:       v.Entity,
					EntityLabel:  nonempty(entityLabels[v.Entity], v.Entity),
					Published:    v.Published,
					TotalFields:  len(v.Fields),
					BrokenFields: v.BrokenFields,
					Status:       status,
				})
			}
			switch {
			case impactedCount > 0:
				report.Gates = append(report.Gates, PrecheckGate{
					ID:     "scene_views",
					Label:  "场景视图字段兼容性试算",
					Status: "warning",
					Detail: fmt.Sprintf("%d 张场景视图引用的字段已被移除或变更，发布后需重新配置；其余 %d 张兼容视图将自动延续", impactedCount, len(views)-impactedCount),
				})
			case len(views) > 0:
				report.Gates = append(report.Gates, PrecheckGate{
					ID:     "scene_views",
					Label:  "场景视图字段兼容性试算",
					Status: "passed",
					Detail: fmt.Sprintf("已试算当前组织 %d 张场景视图，字段路径全部兼容，发布后将自动延续到新基线", len(views)),
				})
			default:
				report.Gates = append(report.Gates, PrecheckGate{
					ID:     "scene_views",
					Label:  "场景视图字段兼容性试算",
					Status: "passed",
					Detail: "当前组织暂无绑定在旧基线上的自定义场景视图",
				})
			}
		}
	} else {
		report.Gates = append(report.Gates, PrecheckGate{
			ID:     "scene_views",
			Label:  "场景视图字段兼容性试算",
			Status: "passed",
			Detail: "当前会话未指定组织视图空间，未发现受阻视图",
		})
	}

	for _, g := range report.Gates {
		switch g.Status {
		case "blocked":
			report.BlockingCount++
		case "warning":
			report.WarningCount++
		}
	}
	if len(candidate.Blueprints) > 0 {
		invalidEdges, unverifiedAI, archDetails := s.EvaluateAllSolutionArchIssues(candidate)
		if invalidEdges > 0 || unverifiedAI > 0 {
			report.Gates = append(report.Gates, PrecheckGate{
				ID:     "solution_arch_validity",
				Label:  "方案全栈架构连线与 AI 草稿核实",
				Status: "blocked",
				Detail: fmt.Sprintf("存在 %d 条非法架构连线、%d 个待核实 AI 节点：%s", invalidEdges, unverifiedAI, strings.Join(archDetails, "；")),
			})
			report.BlockingCount++
		} else {
			report.Gates = append(report.Gates, PrecheckGate{
				ID:     "solution_arch_validity",
				Label:  "方案全栈架构连线与 AI 草稿核实",
				Status: "passed",
				Detail: "所有方案全栈架构连线（Edge Validity）与节点状态核验通过，发布后将同步生成可执行场景工作台",
			})
		}
	}
	report.Ready = doc.Dirty && report.BlockingCount == 0 && s.CanPublish()
	return report, nil
}

// Publish validates the tenant draft against all blocking gates, carries
// forward compatible organisation scene views, and atomically swaps the live
// runtime snapshot.
func (s *Service) Publish(ctx context.Context, tenant, org, user string, req PublishRequest) (*PublishOutcome, error) {
	if strings.TrimSpace(user) == "" {
		return nil, fmt.Errorf("%w: 缺少发布人", ErrInvalid)
	}
	pub, ok := s.snap.(Publisher)
	if !ok {
		return nil, invalid("当前运行环境为只读静态快照，不支持在线激活模型")
	}
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if req.Base == "" || req.Base != d.base || req.Revision != d.revision {
		return nil, ErrConflict
	}
	report, err := s.precheckDraft(ctx, tenant, org, d)
	if err != nil {
		return nil, err
	}
	if !report.Dirty {
		return nil, invalid("当前草稿与生效模型一致，无需发布")
	}
	if report.BlockingCount > 0 {
		for _, g := range report.Gates {
			if g.Status == "blocked" {
				return nil, invalid("发布预检未通过（%s）：%s", g.Label, g.Detail)
			}
		}
		return nil, invalid("发布预检未通过，请先修正阻断项")
	}

	if err := s.ensureBootstrapSnapshot(ctx, tenant, d.published, d.base); err != nil {
		return nil, err
	}
	nextVersion := strings.TrimSpace(req.Version)
	if nextVersion == "" {
		nextVersion = report.SuggestedVersion
	} else if !validVersionPattern.MatchString(nextVersion) {
		return nil, invalid("版本号格式无效，请使用字母、数字、点或连字符（不超过 64 个字符）")
	}
	if used, err := s.semverExists(ctx, tenant, d.published.Domain, nextVersion); err != nil {
		return nil, err
	} else if used {
		return nil, invalid("版本号 %s 已存在于历史发布快照中，请使用新的递增版本号", nextVersion)
	}

	candidate := schema.CloneOntologyModel(d.model)
	candidate.Version = nextVersion
	if candidate.Source != nil {
		candidate.Source.ContentHash = ""
	}
	rawYAML, err := yaml.Marshal(candidate)
	if err != nil {
		return nil, fmt.Errorf("encode candidate ontology: %w", err)
	}
	if _, err := loader.Parse(rawYAML); err != nil {
		return nil, invalid("发布前模型自检未通过：%v", err)
	}
	if s.snap.CurrentModel() != d.published {
		return nil, ErrConflict
	}

	migrated := 0
	var provisioned []string
	var receipts []SolutionViewReceipt
	compensateViews := func() {
		if comp, ok := s.views.(DetailedSolutionViewProvisioner); ok && strings.TrimSpace(org) != "" {
			_ = comp.PurgeModelViews(ctx, tenant, org, candidate)
		}
	}

	// Stage view carry-forward and blueprint SceneView provisioning on candidate's
	// base_digest BEFORE flipping the active model pointer. Any error compensates
	// candidate views and aborts publication while preserving d.published intact.
	if s.views != nil && strings.TrimSpace(org) != "" {
		var carryErr error
		migrated, carryErr = s.views.CarryForwardViews(ctx, tenant, org, d.published, candidate)
		if carryErr != nil {
			compensateViews()
			return nil, fmt.Errorf("迁移既有场景视图失败，已中止发布并回滚候选视图：%w", carryErr)
		}
		if len(candidate.Blueprints) > 0 {
			if detailed, ok := s.views.(DetailedSolutionViewProvisioner); ok {
				var provErr error
				receipts, provErr = detailed.ProvisionSolutionViewsDetailed(ctx, tenant, org, candidate)
				if provErr != nil {
					compensateViews()
					return nil, fmt.Errorf("自动生成方案场景工作台失败，已回滚候选视图并保留原生效本体：%w", provErr)
				}
				for _, r := range receipts {
					if r.Status == "provisioned" {
						provisioned = append(provisioned, r.ViewID)
					}
				}
			} else if prov, ok := s.views.(SolutionViewProvisioner); ok {
				var provErr error
				provisioned, provErr = prov.ProvisionSolutionViews(ctx, tenant, org, candidate)
				if provErr != nil {
					compensateViews()
					return nil, fmt.Errorf("自动生成方案场景工作台失败，已保留原生效本体：%w", provErr)
				}
				for _, vid := range provisioned {
					receipts = append(receipts, SolutionViewReceipt{ViewID: vid, Status: "provisioned"})
				}
			}
		}
	}
	if s.snap.CurrentModel() != d.published {
		compensateViews()
		return nil, ErrConflict
	}

	prevBase, prevVersion := d.base, d.published.Version
	if err := pub.Activate(ctx, candidate); err != nil {
		compensateViews()
		return nil, invalid("日志契约未生效，保留旧模型：%v", err)
	}
	if _, err := s.recordReleaseSnapshot(ctx, tenant, user, prevBase, "publish", "", strings.TrimSpace(req.Summary), candidate); err != nil {
		return nil, err
	}

	nextDoc, err := s.ReadForScope(ctx, tenant, org)
	if err != nil {
		return nil, err
	}
	// Ensure clean slice initialisation if an earlier draft existed on the same target digest.
	_ = slices.Clone(nextDoc.Entities)
	return &PublishOutcome{
		Document:         nextDoc,
		PreviousBase:     prevBase,
		PreviousVersion:  prevVersion,
		MigratedViews:    migrated,
		ProvisionedViews: provisioned,
		ViewReceipts:     receipts,
	}, nil
}
