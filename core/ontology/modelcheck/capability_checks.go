package modelcheck

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// checkCapabilities 校验业务能力声明的结构完善性。
func checkCapabilities(m *schema.OntologyModel, r *ModelValidationReport) {
	ids := make(map[string]struct{})

	for i, cap := range m.LegacyScenarioPolicies {
		loc := fmt.Sprintf("capabilities[%d]", i)
		if cap.ID == "" {
			r.add(SeverityError, "cap.id_missing", loc, "capability id is required")
		} else {
			if _, dup := ids[cap.ID]; dup {
				r.add(SeverityError, "cap.id_duplicate", "capability."+cap.ID, "duplicate capability id %q", cap.ID)
			}
			ids[cap.ID] = struct{}{}
			loc = "capability." + cap.ID
		}

		if cap.Name == "" {
			r.add(SeverityError, "cap.name_missing", loc, "name is required")
		}

		// §1 activation
		checkCapActivation(m, &cap, loc, r)

		// §2 participants
		checkCapParticipants(m, &cap, loc, r)

		// §3 context_view
		checkCapContextView(m, &cap, loc, r)

		// §4 action_contracts
		checkCapActions(&cap, loc, r)

		// §4b rule_set.stages — 分段编排的引用完整性
		checkCapRuleStages(&cap, loc, r)

		// §5 evidence_spec (optional but warn if empty)
		if len(cap.Evidence.OnActivation) == 0 && len(cap.Evidence.OnCompletion) == 0 {
			r.add(SeverityWarning, "cap.evidence_empty", loc, "evidence_spec has no entries; consider declaring expected evidence")
		}

		// §6 learning (optional but warn if empty)
		if cap.Learning.OnHumanOverride == nil && cap.Learning.OnFailure == nil && cap.Learning.OnRepeatedPattern == nil {
			r.add(SeverityWarning, "cap.learning_empty", loc, "learning config is empty; capability won't contribute to knowledge flywheel")
		}
	}
}

// checkCapRuleStages 校验分段编排：段内规则必须属于 rule_set.rules，段序号不得重复，
// 且声明了 stages 就必须覆盖全部规则（漏段的规则永不被裁决，是静默失效）。
func checkCapRuleStages(cap *schema.LegacyScenarioPolicyDef, loc string, r *ModelValidationReport) {
	if cap.RuleSet == nil || len(cap.RuleSet.Stages) == 0 {
		return
	}
	rsLoc := loc + ".rule_set"
	inRules := make(map[string]struct{}, len(cap.RuleSet.Rules))
	for _, id := range cap.RuleSet.Rules {
		inRules[id] = struct{}{}
	}
	seenStage := map[int]struct{}{}
	staged := map[string]struct{}{}
	for si, st := range cap.RuleSet.Stages {
		stLoc := fmt.Sprintf("%s.stages[%d]", rsLoc, si)
		if st.Stage <= 0 {
			r.add(SeverityError, "cap.rule_stage_number_invalid", stLoc, "stage number must be >= 1, got %d", st.Stage)
		} else if _, dup := seenStage[st.Stage]; dup {
			r.add(SeverityError, "cap.rule_stage_duplicate", stLoc, "duplicate stage number %d", st.Stage)
		}
		seenStage[st.Stage] = struct{}{}
		if len(st.Rules) == 0 {
			r.add(SeverityWarning, "cap.rule_stage_empty", stLoc, "stage %d has no rules", st.Stage)
		}
		for _, id := range st.Rules {
			if _, ok := inRules[id]; !ok {
				r.add(SeverityError, "cap.rule_stage_dangling", stLoc, "stage rule %q is not in rule_set.rules", id)
			}
			staged[id] = struct{}{}
		}
	}
	for _, id := range cap.RuleSet.Rules {
		if _, ok := staged[id]; !ok {
			r.add(SeverityWarning, "cap.rule_unstaged", rsLoc, "rule %q is not assigned to any stage; it will never be evaluated", id)
		}
	}
}

func checkCapActivation(m *schema.OntologyModel, cap *schema.LegacyScenarioPolicyDef, loc string, r *ModelValidationReport) {
	actLoc := loc + ".activation"

	if cap.Activation.TriggerEvent == "" {
		r.add(SeverityWarning, "cap.activation.trigger_missing", actLoc, "trigger_event is empty")
	}

	if len(cap.Activation.Conditions) == 0 {
		r.add(SeverityError, "cap.activation.no_conditions", actLoc, "at least one condition is required")
		return
	}

	for i, cond := range cap.Activation.Conditions {
		condLoc := fmt.Sprintf("%s.conditions[%d]", actLoc, i)
		if cond.Entity == "" {
			r.add(SeverityError, "cap.activation.entity_missing", condLoc, "entity is required in condition")
		} else if _, ok := m.EntityTypes[cond.Entity]; !ok {
			r.add(SeverityWarning, "cap.activation.entity_dangling", condLoc, "entity %q is not a declared entity_type", cond.Entity)
		}
		if cond.State == "" && len(cond.PropertyMatch) == 0 {
			r.add(SeverityWarning, "cap.activation.condition_empty", condLoc, "condition has neither state nor property_match")
		}
	}
}

func checkCapParticipants(m *schema.OntologyModel, cap *schema.LegacyScenarioPolicyDef, loc string, r *ModelValidationReport) {
	pLoc := loc + ".participants"

	if cap.Participants.Primary == "" {
		r.add(SeverityError, "cap.participants.primary_missing", pLoc, "primary entity is required")
	} else if _, ok := m.EntityTypes[cap.Participants.Primary]; !ok {
		r.add(SeverityWarning, "cap.participants.primary_dangling", pLoc, "primary %q is not a declared entity_type", cap.Participants.Primary)
	}

	for i, p := range cap.Participants.Related {
		relLoc := fmt.Sprintf("%s.related[%d]", pLoc, i)
		if p.Entity == "" {
			r.add(SeverityError, "cap.participants.entity_missing", relLoc, "entity is required")
		} else if _, ok := m.EntityTypes[p.Entity]; !ok {
			r.add(SeverityWarning, "cap.participants.entity_dangling", relLoc, "entity %q is not a declared entity_type", p.Entity)
		}
		if p.Role == "" {
			r.add(SeverityWarning, "cap.participants.role_missing", relLoc, "role is empty")
		}
	}
}

func checkCapContextView(m *schema.OntologyModel, cap *schema.LegacyScenarioPolicyDef, loc string, r *ModelValidationReport) {
	cvLoc := loc + ".context_view"

	if len(cap.ContextView.Include) == 0 {
		r.add(SeverityError, "cap.context_view.include_empty", cvLoc, "include must have at least one entity with visible properties")
		return
	}

	// 校验 include 中的实体和属性引用
	for et, props := range cap.ContextView.Include {
		if _, ok := m.EntityTypes[et]; !ok {
			r.add(SeverityWarning, "cap.context_view.entity_dangling", cvLoc, "include references unknown entity_type %q", et)
			continue
		}
		etDef := m.EntityTypes[et]
		for _, p := range props {
			if _, ok := etDef.Properties[p]; !ok {
				r.add(SeverityWarning, "cap.context_view.prop_dangling", cvLoc, "include references unknown property %s.%s", et, p)
			}
		}
	}

	// primary 应出现在 include 中
	if cap.Participants.Primary != "" {
		if _, ok := cap.ContextView.Include[cap.Participants.Primary]; !ok {
			r.add(SeverityWarning, "cap.context_view.primary_missing", cvLoc, "primary entity %q not in include list", cap.Participants.Primary)
		}
	}
}

func checkCapActions(cap *schema.LegacyScenarioPolicyDef, loc string, r *ModelValidationReport) {
	if len(cap.Actions) == 0 {
		r.add(SeverityWarning, "cap.actions_empty", loc, "action_contracts is empty; capability has no behavior boundary")
		return
	}

	for i, ac := range cap.Actions {
		acLoc := fmt.Sprintf("%s.action_contracts[%d]", loc, i)
		if ac.Action == "" {
			r.add(SeverityError, "cap.action.name_missing", acLoc, "action is required")
		}
		switch ac.Verdict {
		case schema.VerdictHardBlock, schema.VerdictApprovalRequired, schema.VerdictAllowed:
			// valid
		case "":
			r.add(SeverityError, "cap.action.verdict_missing", acLoc, "verdict is required")
		default:
			r.add(SeverityError, "cap.action.verdict_invalid", acLoc, "verdict %q invalid, must be hard_block/approval_required/allowed", ac.Verdict)
		}

		if ac.Verdict == schema.VerdictHardBlock && ac.Reason == "" {
			r.add(SeverityWarning, "cap.action.block_no_reason", acLoc, "hard_block without reason")
		}
		if ac.Verdict == schema.VerdictApprovalRequired && ac.Approver == "" {
			r.add(SeverityWarning, "cap.action.approval_no_approver", acLoc, "approval_required without approver")
		}
	}
}
