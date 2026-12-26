package ontologydesign

import (
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func boolPtr(v bool) *bool { return &v }

func TestJourneyFullContractSurvivesSimpleEdit(t *testing.T) {
	m := exampleModel()
	d := schema.JourneyDef{ID: "credit_review", Name: "核验", Version: "1.0.0", TrackedObjectType: "Company", Objective: "核验授信",
		InitialStage: "collect", GoalStages: []schema.JourneyGoalStage{{ID: "collect"}},
		Outcome:       &schema.JourneyOutcomeSpec{Success: &schema.ConditionExpr{StageIn: []string{"collect"}}},
		GuardContract: &schema.JourneyGuardContract{}}
	if err := changeJourney(m, Change{Action: "create", Kind: "journey", Key: d.ID, JourneyContract: &d}); err != nil {
		t.Fatal(err)
	}
	if err := changeJourney(m, Change{Action: "update", Kind: "journey", Key: d.ID, TrackedObjectType: "Company", Objective: "覆盖", Stages: []JourneyStage{{ID: "other", Name: "other"}}}); err == nil || !strings.Contains(err.Error(), "journey_contract") {
		t.Fatal("lossy update allowed", err)
	}
	if got := m.Journeys[findJourney(m, d.ID)]; got.Outcome == nil || !got.GuardContract.FailClosed || got.GoalStages[0].ID != "collect" {
		t.Fatal(got)
	}
}

func TestActionAndJourneyContractLifecycle(t *testing.T) {
	m := exampleModel()
	m.Governance = &schema.GovernanceDef{RiskTier: schema.RiskTierHighRiskDecision}
	comp := m.EntityTypes["Company"]
	comp.ConflictStrategy = schema.ConflictStrategyHumanReview
	comp.Properties["review_status"] = schema.PropertyDef{Type: "string"}
	comp.Properties["credit_limit"] = schema.PropertyDef{Type: "money_fen"}
	m.EntityTypes["Company"] = comp
	usr := m.EntityTypes["User"]
	usr.ConflictStrategy = schema.ConflictStrategyHumanReview
	m.EntityTypes["User"] = usr

	live := snapshot.NewLive(m)
	s := openStore(t, ":memory:", live)
	doc := read(t, s, "a")

	// 1. L3 high-risk safety: AI agent actor without RequiresApproval is rejected.
	reject(t, s, doc, Change{
		Action: "create", Kind: "action", Key: "approve_credit", Label: "审批授信额度",
		TargetEntity:      "Company",
		RequiresApproval:  boolPtr(false),
		AllowedActorKinds: []string{"agent"},
	}, ErrInvalid)

	// Cannot write back to primary key Company.code.
	reject(t, s, doc, Change{
		Action: "create", Kind: "action", Key: "approve_credit", Label: "审批授信额度",
		TargetEntity:     "Company",
		RequiresApproval: boolPtr(true),
		Effects:          []ActionEffect{{EffectType: "update_property", Target: "Company.code", Expression: "NEW"}},
	}, ErrInvalid)

	// Valid Action contract with parameters, preconditions, property writeback & state transition.
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "action", Key: "approve_credit", Label: "审批授信额度",
		Description:       "审查通过后批复企业授信额度并推进状态",
		TargetEntity:      "Company",
		SkillID:           "credit.approve_limit",
		RequiresApproval:  boolPtr(true),
		AllowedActorKinds: []string{"human", "agent"},
		Parameters: []ActionParameter{
			{Name: "approved_limit", Type: "money_fen", Required: true},
			{Name: "reviewer_note", Type: "text", Required: false, Source: "Company.contact"},
		},
		Preconditions: []string{`review_status == "pending"`},
		Effects: []ActionEffect{
			{EffectType: "update_property", Target: "Company.credit_limit", Expression: "params.approved_limit"},
		},
		StateTransitions: []ActionStateTransition{
			{ObjectType: "Company", Property: "review_status", From: "pending", To: "approved"},
		},
	})
	if len(doc.Actions) != 1 || doc.Actions[0].Key != "approve_credit" || !doc.Actions[0].Changed {
		t.Fatalf("action not projected in draft: %+v", doc.Actions)
	}

	// Verify reverse usages on Company include action + bound property fields!
	var company Entity
	for _, e := range doc.Entities {
		if e.Key == "Company" {
			company = e
		}
	}
	sawActionUsage := false
	for _, u := range company.Usages {
		if u.Kind == "action" && u.Key == "approve_credit" {
			sawActionUsage = slices.Contains(u.Fields, "credit_limit") && slices.Contains(u.Fields, "review_status")
		}
	}
	if !sawActionUsage {
		t.Fatalf("expected reverse action usage with fields on Company, got %+v", company.Usages)
	}

	// 2. Journey referencing undeclared action or undeclared stage transition is rejected.
	reject(t, s, doc, Change{
		Action: "create", Kind: "journey", Key: "credit_approval_flow", Label: "企业授信审批旅程",
		TrackedObjectType: "Company",
		Objective:         "完成企业授信调查与批复",
		Stages:            []JourneyStage{{ID: "review", Name: "授信审批", ActionRefs: []string{"missing_action"}}},
	}, ErrInvalid)
	reject(t, s, doc, Change{
		Action: "create", Kind: "journey", Key: "credit_approval_flow", Label: "企业授信审批旅程",
		TrackedObjectType: "Company",
		Objective:         "完成企业授信调查与批复",
		Stages:            []JourneyStage{{ID: "review", Name: "授信审批", NextStages: []string{"ghost_stage"}}},
	}, ErrInvalid)

	// Valid multi-stage Journey contract bound to Company & approve_credit.
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "journey", Key: "credit_approval_flow", Label: "企业授信审批旅程",
		Description:       "从尽调受理到额度生效的闭环生命周期",
		TrackedObjectType: "Company",
		SubjectType:       "User",
		Objective:         "在合规风控前提下完成授信额度核定并更新主体状态",
		Reads:             []string{"Company.contact", "Company.credit_limit"},
		RequiresApproval:  boolPtr(true),
		SuccessField:      "review_status",
		SuccessValue:      "approved",
		Stages: []JourneyStage{
			{ID: "intake", Name: "尽调受理", Description: "核验基础资料", NextStages: []string{"decision"}},
			{ID: "decision", Name: "授信批复", Description: "执行额度批复动作", ActionRefs: []string{"approve_credit"}},
		},
	})
	if len(doc.Journeys) != 1 || len(doc.Journeys[0].Stages) != 2 || !slices.Contains(doc.Actions[0].References, "业务旅程 企业授信审批旅程") {
		t.Fatalf("journey or action back-reference missing: journeys=%+v actionRefs=%+v", doc.Journeys, doc.Actions[0].References)
	}

	// Referenced action and bound Company properties are protected from deletion.
	reject(t, s, doc, Change{Action: "delete", Kind: "action", Key: "approve_credit"}, ErrInvalid)
	reject(t, s, doc, Change{Action: "delete", Kind: "property", Owner: "Company", Key: "credit_limit"}, ErrInvalid)
	reject(t, s, doc, Change{Action: "delete", Kind: "property", Owner: "Company", Key: "review_status"}, ErrInvalid)

	// 3. Export YAML, Precheck diff inspection & Atomic Publish.
	rawYAML, err := s.Export(t.Context(), "a", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Parse(rawYAML); err != nil {
		t.Fatalf("exported YAML failed loader.Parse: %v\n%s", err, string(rawYAML))
	}

	report, err := s.Precheck(t.Context(), "a", "org-1", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if report.BlockingCount != 0 {
		t.Fatalf("expected 0 precheck blockers, got %+v", report.Issues)
	}
	sawActionDiff, sawJourneyDiff := false, false
	for _, diff := range report.Diffs {
		if diff.Kind == "action" && diff.Key == "approve_credit" && diff.Action == "added" {
			sawActionDiff = strings.Contains(strings.Join(diff.Details, ";"), "Company")
		}
		if diff.Kind == "journey" && diff.Key == "credit_approval_flow" && diff.Action == "added" {
			sawJourneyDiff = strings.Contains(strings.Join(diff.Details, ";"), "2 个推进阶段")
		}
	}
	if !sawActionDiff || !sawJourneyDiff {
		t.Fatalf("expected action and journey diffs in precheck, got %+v", report.Diffs)
	}

	outcome, err := s.Publish(t.Context(), "a", "org-1", "alice", PublishRequest{
		Base:     doc.Base,
		Revision: doc.Revision,
		Version:  "1.3.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Document.Dirty || len(live.CurrentModel().Actions) != 1 || len(live.CurrentModel().Journeys) != 1 {
		t.Fatalf("publish did not replace live actions & journeys: %+v", live.CurrentModel())
	}
}
