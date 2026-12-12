package schema

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLogicDefParseReasoningForm(t *testing.T) {
	raw := `
id: rule_deadline_from_explicit_date
name: 明确反馈日期生成办理时限
intent: 来文明确要求按日历日期反馈时，生成办理时限
logic_type: calculation
supply:
  kind: expert
  descriptor:
    source_ref: prompt_health_bureau_office
resolution:
  kind: reasoning
applies_to: IncomingDocument
trigger_on: work_event_received
scope:
  domain: government_oa_drafting
  unit_ref: unit_futian_health_bureau
  scenario: incoming_document_drafting
reads:
  - IncomingDocument.content
  - IncomingDocument.received_at
writes:
  - RoutingDecision.due_at
  - DraftingOpinion.deadline_text
priority: 80
strength: hard
on_conflict: higher_priority_wins
action_ref: action_calculate_deadline
evidence:
  required: true
  source_span_required: true
  fields:
    - IncomingDocument.content
trace:
  emit_event: rule_matched
  expose_to_timeline: true
`
	var def LogicDef
	if err := yaml.Unmarshal([]byte(raw), &def); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if def.ID != "rule_deadline_from_explicit_date" {
		t.Errorf("ID = %q", def.ID)
	}
	if def.Intent == "" {
		t.Error("Intent should not be empty")
	}
	if def.Resolution.Kind != ResolutionReasoning {
		t.Errorf("Resolution.Kind = %q, want reasoning", def.Resolution.Kind)
	}

	// scope
	if def.Scope == nil {
		t.Fatal("Scope is nil")
	}
	if def.Scope.UnitRef != "unit_futian_health_bureau" {
		t.Errorf("Scope.UnitRef = %q", def.Scope.UnitRef)
	}
	if def.Scope.Domain != "government_oa_drafting" {
		t.Errorf("Scope.Domain = %q", def.Scope.Domain)
	}

	// reads/writes
	if len(def.Reads) != 2 {
		t.Errorf("Reads len = %d, want 2", len(def.Reads))
	}
	if len(def.Writes) != 2 {
		t.Errorf("Writes len = %d, want 2", len(def.Writes))
	}

	// priority/strength
	if def.Priority != 80 {
		t.Errorf("Priority = %d, want 80", def.Priority)
	}
	if def.Strength != StrengthHard {
		t.Errorf("Strength = %q, want hard", def.Strength)
	}
	if def.OnConflict != ConflictHigherPriorityWins {
		t.Errorf("OnConflict = %q", def.OnConflict)
	}

	// evidence
	if def.Evidence == nil {
		t.Fatal("Evidence is nil")
	}
	if !def.Evidence.Required {
		t.Error("Evidence.Required should be true")
	}
	if !def.Evidence.SourceSpanRequired {
		t.Error("Evidence.SourceSpanRequired should be true")
	}
	if len(def.Evidence.Fields) != 1 {
		t.Errorf("Evidence.Fields len = %d, want 1", len(def.Evidence.Fields))
	}

	// trace
	if def.Trace == nil {
		t.Fatal("Trace is nil")
	}
	if def.Trace.EmitEvent != "rule_matched" {
		t.Errorf("Trace.EmitEvent = %q", def.Trace.EmitEvent)
	}
	if !def.Trace.ExposeToTimeline {
		t.Error("Trace.ExposeToTimeline should be true")
	}

	// condition should be nil in reasoning form
	if def.Condition != nil {
		t.Error("Condition should be nil in pure reasoning form")
	}
}

func TestLogicDefParseHybridWithCondition(t *testing.T) {
	raw := `
id: rule_deadline_hybrid
name: hybrid with condition
intent: test hybrid
logic_type: calculation
supply:
  kind: expert
resolution:
  kind: hybrid
applies_to: IncomingDocument
condition:
  all:
    - fact: IncomingDocument.content
      operator: contains_any
      value: [反馈, 报送, 提交]
    - fact: IncomingDocument.content
      operator: has_explicit_calendar_date
      value: true
reads:
  - IncomingDocument.content
writes:
  - RoutingDecision.due_at
priority: 60
strength: firm
`
	var def LogicDef
	if err := yaml.Unmarshal([]byte(raw), &def); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if def.Resolution.Kind != ResolutionHybrid {
		t.Errorf("Resolution.Kind = %q, want hybrid", def.Resolution.Kind)
	}
	if def.Condition == nil {
		t.Fatal("Condition is nil")
	}
	if len(def.Condition.All) != 2 {
		t.Errorf("Condition.All len = %d, want 2", len(def.Condition.All))
	}

	p := def.Condition.All[0]
	if p.Fact != "IncomingDocument.content" {
		t.Errorf("predicate[0].Fact = %q", p.Fact)
	}
	if p.Operator != "contains_any" {
		t.Errorf("predicate[0].Operator = %q", p.Operator)
	}

	if def.Strength != StrengthFirm {
		t.Errorf("Strength = %q, want firm", def.Strength)
	}
}

func TestRuleSetDefInCapability(t *testing.T) {
	raw := `
id: capability_oa_drafting
name: 拟办意见生成
activation:
  trigger: event
participants:
  entities: []
context_view:
  fields: []
action_contracts: []
evidence_spec:
  required: true
learning:
  enabled: false
rule_set:
  version: "2026-06-16"
  rules:
    - rule_deadline_from_explicit_date
    - rule_global_work_route_all_departments
`
	var cap LegacyScenarioPolicyDef
	if err := yaml.Unmarshal([]byte(raw), &cap); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if cap.RuleSet == nil {
		t.Fatal("RuleSet is nil")
	}
	if cap.RuleSet.Version != "2026-06-16" {
		t.Errorf("RuleSet.Version = %q", cap.RuleSet.Version)
	}
	if len(cap.RuleSet.Rules) != 2 {
		t.Errorf("RuleSet.Rules len = %d, want 2", len(cap.RuleSet.Rules))
	}
	if cap.RuleSet.Rules[0] != "rule_deadline_from_explicit_date" {
		t.Errorf("RuleSet.Rules[0] = %q", cap.RuleSet.Rules[0])
	}
}
