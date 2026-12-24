package ontologydesign

import (
	"regexp"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Build one reverse index per draft. Reading a list must not run the full
// dependency scan (including expression matching) for every relation.
type relationIndex struct {
	adjudication map[string]string
	locks        map[string]string
	usages       map[string][]RelationUsage
}

func intrinsicLock(r schema.RelationDef, publishedPolicy bool) string {
	switch {
	case r.Discovery.Mode == "explicit_human_only":
		return "该关系要求人工确认"
	case r.Derivation != (schema.RelationDerivationDef{}) || r.Discovery.Rule != "" ||
		r.Discovery.Mode != "" && r.Discovery.Mode != "explicit" || r.LinkKind == schema.LinkKindDerivedClue:
		return "该关系包含发现或推理规则"
	// A policy set in this unpublished draft may be revised. Never unlock
	// an imported policy, a complex policy, or a lock imposed by another asset.
	case publishedPolicy || r.TruthPolicy != nil && !simpleAdjudication(r.TruthPolicy):
		return "该关系包含核验规则"
	case r.AnswerView != nil || len(r.Projections) > 0:
		return "该关系包含问答视图或投影定义"
	}
	return ""
}

var expressionName = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_-]*`)

func simpleAdjudication(t *schema.TruthPolicyDef) bool {
	if t.AdjudicationMode == "" {
		return false
	}
	return sameDefinition(t, &schema.TruthPolicyDef{AdjudicationMode: t.AdjudicationMode})
}

func (d *draft) indexRelations() relationIndex {
	m := d.model
	idx := relationIndex{locks: make(map[string]string, len(m.Relations)), usages: map[string][]RelationUsage{}, adjudication: map[string]string{}}
	rules := map[string][]string{}
	protected := map[string]bool{}
	for _, rel := range d.published.Relations {
		if rel.TruthPolicy != nil {
			protected[rel.Type] = true
		}
	}
	for _, r := range m.Relations {
		idx.locks[r.Type] = intrinsicLock(r, protected[r.Type])
		if r.TruthPolicy != nil {
			idx.adjudication[r.Type] = r.TruthPolicy.AdjudicationMode
		}
		if r.Discovery.Mode == "explicit_human_only" {
			idx.adjudication[r.Type] = schema.AdjudicationHumanOnly
		}
	}
	// Resolve typed references by key, not substring. Keep one stable lock
	// reason even if several contracts refer to the same definition.
	lock := func(ref, reason string) string {
		key := strings.TrimPrefix(ref, "relation://")
		if _, ok := idx.locks[key]; !ok {
			key, _, _ = strings.Cut(key, ".")
			key = strings.TrimSuffix(key, "[]")
		}
		current, ok := idx.locks[key]
		if !ok {
			return ""
		}
		if current == "" {
			idx.locks[key] = reason
		}
		return key
	}
	if m.Operational != nil {
		for _, key := range m.Operational.ProposalPolicy.HumanOnlyRelations {
			id := lock(strings.TrimSpace(key), "该关系要求人工确认")
			if id != "" {
				idx.adjudication[id] = schema.AdjudicationHumanOnly
			}
		}
	}
	if m.Source != nil {
		for _, release := range m.Source.DomainReleases {
			for _, key := range release.Exports.Relations {
				lock(key, "发布契约 "+release.Ref+" 已导出该关系")
			}
		}
	}
	for _, slot := range m.SlotProfiles {
		if slot.TargetKind == schema.SlotTargetRelationRole {
			lock(slot.TargetRef, "收件槽 "+slot.ID+" 正在使用该关系")
		}
	}
	for _, r := range m.Relations {
		if b := r.Mapping; b != nil && b.Mode == "backing_object" {
			reason := "关系 " + r.Type + " 通过该关系连接中间对象"
			lock(b.SourceLink, reason)
			lock(b.TargetLink, reason)
		}
		for _, rule := range []string{r.Discovery.Rule, r.Derivation.Rule} {
			if rule == "" {
				continue
			}
			rules[rule] = append(rules[rule], r.Type)
			for _, key := range expressionName.FindAllString(rule, -1) {
				if key != r.Type {
					lock(key, "关系 "+r.Type+" 的规则引用了该关系")
				}
			}
		}
	}
	for _, l := range m.Logic {
		reason := "逻辑 " + nonempty(l.Name, l.ID) + " 正在使用该关系"
		record := func(role string, refs []string) {
			seen := map[string]bool{}
			for _, ref := range refs {
				key := lock(ref, reason)
				if key != "" && l.ID != "" && !seen[key] {
					seen[key] = true
					idx.usages[key] = append(idx.usages[key], RelationUsage{Key: l.ID, Label: nonempty(l.Name, l.ID), Role: role})
				}
			}
		}
		record("reads", l.Reads)
		record("writes", l.Writes)
		record("rule", rules[l.ID])
		// Free-form expressions require protection but are not a declared
		// read/write contract and must not be advertised as one.
		for _, key := range expressionName.FindAllString(l.Expression, -1) {
			lock(key, reason)
		}
		if l.Evidence != nil {
			for _, ref := range l.Evidence.Fields {
				lock(ref, reason)
			}
		}
		if c := l.Condition; c != nil {
			for _, list := range [][]schema.LogicPredicateDef{c.All, c.Any, c.Not} {
				for _, predicate := range list {
					lock(predicate.Fact, reason)
				}
			}
		}
		for _, input := range l.Inputs {
			lock(input.Type, reason)
		}
		if l.Output != nil {
			lock(l.Output.Type, reason)
		}
	}
	return idx
}

// A single affected relation still needs the full check for other references
// (actions, functions, metrics and legacy qualified expressions).
func (d *draft) checkRelationStructure(c Change) error {
	if reason := d.indexRelations().locks[c.Key]; reason != "" {
		return invalid("%s，不能删除或修改结构", reason)
	}
	if dep := dependency(d.model, c); dep != "" {
		return invalid("关系 %s 仍被 %s 引用，不能删除或修改结构", c.Key, dep)
	}
	return nil
}
