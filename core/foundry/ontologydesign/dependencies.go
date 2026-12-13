package ontologydesign

import (
	"regexp"
	"slices"
	"strings"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

// dependency supplements structural modelcheck (which checks for dangling
// declarations) with references that also forbid an incompatible type change.
func dependency(m *schema.OntologyModel, c Change) string {
	key := c.Key
	if c.Kind == "entity" {
		usage := loader.BuildUsageIndex(m).EnsureEntityUsage(key)
		switch {
		case len(usage.UsedByRelations) > 0:
			return "关系 " + usage.UsedByRelations[0]
		case len(usage.UsedByActions) > 0:
			return "动作 " + usage.UsedByActions[0]
		case len(usage.UsedByLogics) > 0:
			return "逻辑 " + usage.UsedByLogics[0]
		case len(usage.UsedByJourneys) > 0:
			return "业务流程 " + usage.UsedByJourneys[0]
		case len(usage.UsedByScenarioPolicies) > 0:
			return "策略 " + usage.UsedByScenarioPolicies[0]
		}
		for _, e := range m.EventTypes {
			for _, ref := range e.RelatedEntities {
				if ref.EntityType == key {
					return "事件 " + e.Name
				}
			}
		}
		if m.IntentHints != nil {
			for _, intent := range m.IntentHints.Intents {
				if slices.Contains(intent.EntityTypes, key) {
					return "意图 " + intent.Name
				}
			}
		}
	}
	if c.Kind == "property" {
		if d := localPropertyReference(m.EntityTypes[c.Owner], key); d != "" {
			return d
		}
		key = c.Owner + "." + key
	}
	// Typed read/write contracts use qualified names. An expression on the
	// owning entity can also use a local field name (e.g. revenue > 0).
	ref := func(s string) bool { return s == key || strings.HasPrefix(s, key+".") || s == key+"[]" }
	refs := func(v []string) bool { return slices.ContainsFunc(v, ref) }
	mentions := regexp.MustCompile(`\b` + regexp.QuoteMeta(key) + `\b`).MatchString
	local := regexp.MustCompile(`\b` + regexp.QuoteMeta(c.Key) + `\b`).MatchString
	if m.Source != nil {
		for _, release := range m.Source.DomainReleases {
			if c.Kind == "entity" && slices.Contains(release.Exports.Objects, key) ||
				c.Kind == "relation" && slices.Contains(release.Exports.Relations, key) {
				return "发布契约 " + release.Ref
			}
		}
	}
	for _, v := range m.ModelVersions {
		for _, profile := range v.CapabilityProfiles {
			if refs(profile.EntityTypes) || refs(profile.Properties) ||
				c.Kind == "property" && slices.Contains(profile.EntityTypes, c.Owner) && slices.Contains(profile.Properties, c.Key) {
				return "模型任务 " + profile.ID
			}
		}
	}
	for _, i := range m.Interfaces {
		for _, impl := range i.Implementations {
			if c.Kind == "entity" && impl.EntityType == key {
				return "接口 " + i.Name
			}
			if c.Kind == "property" && impl.EntityType == c.Owner {
				for _, p := range impl.PropertyBindings {
					if p == c.Key {
						return "接口 " + i.Name
					}
				}
				for _, p := range i.SharedProperties {
					if p.Name == c.Key && impl.PropertyBindings[p.Name] == "" {
						return "接口 " + i.Name
					}
				}
			}
		}
	}
	for _, b := range m.StorageBindings {
		if ref(b.EntityType) || ref(b.EntityType+"."+b.Feature) {
			return "存储绑定 " + b.Ref
		}
	}
	for _, slot := range m.SlotProfiles {
		if c.Kind == "relation" && slot.TargetKind == schema.SlotTargetRelationRole && key == slot.TargetRef ||
			c.Kind == "entity" && slot.TargetKind != schema.SlotTargetRelationRole && ref(slot.TargetRef) {
			return "收件槽 " + slot.ID
		}
	}
	for name, e := range m.EntityTypes {
		for prop, p := range e.Properties {
			if ref(p.Supply.Descriptor["relates_to"]) {
				return "关联属性 " + name + "." + prop
			}
		}
	}
	for _, r := range m.Relations {
		if b := r.Mapping; b != nil {
			if b.Mode == "backing_object" && (c.Kind == "relation" && (key == b.SourceLink || key == b.TargetLink) ||
				c.Kind == "entity" && key == b.BridgeEntity) ||
				b.Mode == "foreign_key" && c.Kind == "property" && (key == r.SourceEntity+"."+b.SourceField || key == r.TargetEntity+"."+b.TargetField) {
				return "关系映射 " + r.Type
			}
		}
		if c.Kind == "relation" && r.Type != key && (mentions(r.Derivation.Rule) || mentions(r.Discovery.Rule)) {
			return "关系规则 " + r.Type
		}
		if c.Kind == "property" {
			src := r.SourceEntity == c.Owner || slices.Contains(r.SourceTypes, c.Owner)
			dst := r.TargetEntity == c.Owner || slices.Contains(r.TargetTypes, c.Owner)
			if src && r.Derivation.SourceProperty == c.Key || dst && r.Derivation.TargetProperty == c.Key || ref(r.Derivation.SourceProperty) || ref(r.Derivation.TargetProperty) ||
				mentions(r.Derivation.Rule) || mentions(r.Discovery.Rule) || (src || dst) && (local(r.Derivation.Rule) || local(r.Discovery.Rule)) {
				return "派生关系 " + r.Type
			}
		}
	}
	for _, l := range m.Logic {
		uses := ref
		expr := mentions
		if c.Kind == "property" && (l.AppliesTo == c.Owner || slices.Contains(m.ExpandSubjectTypes(l.AppliesTo), c.Owner)) {
			uses = func(k string) bool { return k == c.Key || ref(k) }
			expr = local
		}
		if slices.ContainsFunc(l.Reads, uses) || slices.ContainsFunc(l.Writes, uses) || expr(l.Expression) || l.Evidence != nil && slices.ContainsFunc(l.Evidence.Fields, uses) {
			return "逻辑 " + l.ID
		}
		if cond := l.Condition; cond != nil {
			for _, list := range [][]schema.LogicPredicateDef{cond.All, cond.Any, cond.Not} {
				for _, p := range list {
					if uses(p.Fact) {
						return "逻辑 " + l.ID
					}
				}
			}
		}
		for _, p := range l.Inputs {
			if ref(p.Type) {
				return "逻辑 " + l.ID
			}
		}
		if l.Output != nil && ref(l.Output.Type) {
			return "逻辑 " + l.ID
		}
	}
	for _, a := range m.Actions {
		expr := mentions
		if c.Kind == "property" && a.TargetEntity == c.Owner {
			expr = local
		}
		if refs(a.SkillRef.Reads) || refs(a.SkillRef.Writes) || slices.ContainsFunc(a.Preconditions, expr) {
			return "动作 " + a.ID
		}
		for _, e := range a.Effects {
			if ref(e.Target) || expr(e.Expression) {
				return "动作 " + a.ID
			}
		}
		for _, e := range a.StateTransitions {
			if ref(e.ObjectType + "." + e.Property) {
				return "动作 " + a.ID
			}
		}
		for _, p := range a.Parameters {
			if ref(p.Type) || ref(p.Source) {
				return "动作 " + a.ID
			}
		}
	}
	for _, f := range m.Functions {
		if refs(f.Reads) {
			return "函数 " + f.ID
		}
		for _, a := range f.AllowedReads {
			if ref(a.ObjectType) || refs(a.Links) || c.Kind == "property" && c.Owner == a.ObjectType && slices.Contains(a.Properties, c.Key) {
				return "函数 " + f.ID
			}
		}
		for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
			for _, port := range ports {
				if ref(port.ObjectTypeRef) {
					return "函数 " + f.ID
				}
			}
		}
	}
	for _, j := range m.Journeys {
		tracked := nonempty(j.TrackedObjectType, j.BoundObjectType)
		if ref(j.SubjectType) || ref(tracked) || j.ContextContract != nil && (refs(j.ContextContract.Reads) || refs(j.ContextContract.RelatedObjectPaths)) {
			return "业务流程 " + j.ID
		}
		if c.Kind == "property" && c.Owner == tracked {
			for _, sc := range j.SuccessCriteria {
				if sc.Field == c.Key {
					return "业务流程 " + j.ID
				}
			}
		}
		for _, p := range j.Participants {
			if ref(p.EntityType) {
				return "业务流程 " + j.ID
			}
		}
	}
	for _, a := range m.AnalysisSpecs {
		if refs(a.SubjectScope) || refs(a.Scope) {
			return "分析定义 " + a.ID
		}
	}
	for _, k := range m.MetricSpecs {
		if mentions(k.Formula) || refs(k.SourceBindings) || refs(k.Dimensions) {
			return "指标 " + k.ID
		}
	}
	return ""
}

func localPropertyReference(e schema.EntityTypeDef, key string) string {
	has := func(v []string) bool { return slices.Contains(v, key) }
	mentions := regexp.MustCompile(`\b` + regexp.QuoteMeta(key) + `\b`).MatchString
	if key == e.PrimaryDisplay {
		return "主显示字段"
	}
	for name, p := range e.Properties {
		if name != key && (p.Temporality.ValidTimeField == key || p.Temporality.RecordedAtField == key) {
			return "时态属性 " + name
		}
	}
	for _, b := range e.BoundMappings {
		for _, mapping := range []map[string]string{b.FieldMap, b.IdentityMap} {
			for _, field := range mapping {
				if field == key {
					return "来源映射 " + b.Key
				}
			}
		}
		for _, proof := range b.FieldProofs {
			if proof.TargetField == key {
				return "来源证明 " + b.Key
			}
		}
	}
	for _, g := range e.PropertyGroups {
		if has(g.Properties) || has(g.RequiredOnActive) || mentions(g.ActivateWhen) {
			return "属性组 " + g.Key
		}
	}
	for _, v := range e.ObjectViews {
		if has(v.Features) {
			return "对象视图 " + v.Name
		}
	}
	for _, p := range e.Projections {
		if has(p.Fields) {
			return "投影 " + p.Target
		}
	}
	if v := e.AnswerView; v != nil {
		if v.TitleField == key || v.TimeField == key || mentions(v.SortDefault) || has(v.SubtitleFields) || has(v.MustInclude) || has(v.IncludeIfPresent) || has(v.EvidenceFields) || slices.ContainsFunc(v.HighlightOn, mentions) {
			return "问答视图"
		}
	}
	for _, rule := range e.CognitiveRules {
		if mentions(rule.Condition) || mentions(rule.Trigger) {
			return "认知规则 " + rule.Name
		}
	}
	for _, a := range e.Affordances {
		for _, v := range a.AvailableWhen {
			if mentions(v.Condition) {
				return "动作条件 " + a.Action
			}
		}
		for _, v := range a.UnavailableWhen {
			if mentions(v.Condition) {
				return "动作条件 " + a.Action
			}
		}
	}
	return ""
}
