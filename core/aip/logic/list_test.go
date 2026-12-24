package logic

import (
	"context"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type mockLogicSnapshot struct {
	model *schema.OntologyModel
}

func (m *mockLogicSnapshot) CurrentModel() *schema.OntologyModel { return m.model }

func TestLogicListServiceReturnsAllFieldsForT005C(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"IncomingDocument": {Alias: "来文"},
			"Task":             {Alias: "任务"},
		},
		Logic: []schema.LogicDef{
			{
				ID:         "rule_deadline",
				Name:       "明确反馈日期生成时限",
				Intent:     "来文明确要求按日历日期反馈时，生成办理时限",
				LogicType:  "calculation",
				Supply:     schema.SupplyDef{Kind: "expert"},
				Resolution: schema.ResolutionDef{Kind: "hybrid"},
				AppliesTo:  "IncomingDocument",
				Scope:      &schema.LogicScopeDef{Domain: "government_oa_drafting", Scenario: "incoming_document_drafting"},
				Reads:      []string{"IncomingDocument.body", "IncomingDocument.received_at"},
				Writes:     []string{"DraftingOpinion.deadline"},
				Priority:   80,
				Strength:   "hard",
				OnConflict: "higher_priority_wins",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "IncomingDocument.body", Operator: "has_explicit_calendar_date", Value: true},
					},
				},
				Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true, Fields: []string{"IncomingDocument.body"}},
				Trace:    &schema.LogicTraceDef{EmitEvent: "rule_matched", ExposeToTimeline: true},
			},
			{
				ID:         "rule_format",
				Name:       "姓名显示格式",
				Intent:     "确保呈阅领导简称格式正确",
				LogicType:  "validation",
				Supply:     schema.SupplyDef{Kind: "declared"},
				Resolution: schema.ResolutionDef{Kind: "deterministic"},
				AppliesTo:  "Task",
			},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{
			{
				ID:    "cap_drafting",
				Name:  "拟办意见生成",
				Alias: "拟办",
				RuleSet: &schema.RuleSetDef{
					Version: "2026-06-16",
					Rules:   []string{"rule_deadline"},
				},
			},
		},
	}

	svc := NewLogicListService(&mockLogicSnapshot{model: model})
	resp, err := svc.ListLogics(context.Background(), LogicListParams{})
	if err != nil {
		t.Fatalf("ListLogics: %v", err)
	}

	if resp.Summary.Total != 2 {
		t.Errorf("Total = %d, want 2", resp.Summary.Total)
	}

	// rule_deadline has capability ref
	var deadline *LogicListItem
	for i := range resp.Items {
		if resp.Items[i].ID == "rule_deadline" {
			deadline = &resp.Items[i]
			break
		}
	}
	if deadline == nil {
		t.Fatal("rule_deadline not found in items")
	}

	if deadline.AbilityRef == nil {
		t.Error("AbilityRef should not be nil for rule_deadline")
	} else if deadline.AbilityRef.Label != "拟办" {
		t.Errorf("AbilityRef.Label = %q, want 拟办", deadline.AbilityRef.Label)
	}

	if deadline.Status != "solid" {
		t.Errorf("Status = %q, want solid (has condition)", deadline.Status)
	}
	if got, want := deadline.IntentRevision, schema.LogicIntentRevision(deadline.Intent); got != want {
		t.Errorf("IntentRevision = %q, want %q", got, want)
	}
	if deadline.StatusLabel != "可固化" {
		t.Errorf("StatusLabel = %q, want 可固化", deadline.StatusLabel)
	}
	if deadline.Strength != "hard" {
		t.Errorf("Strength = %q", deadline.Strength)
	}
	if deadline.StrengthLabel != "强制" {
		t.Errorf("StrengthLabel = %q, want 强制", deadline.StrengthLabel)
	}
	if deadline.LogicType != "calculation" || deadline.LogicTypeLabel != "计算" {
		t.Errorf("LogicType/Label = %q/%q, want calculation/计算", deadline.LogicType, deadline.LogicTypeLabel)
	}
	if len(deadline.Reads) != 2 {
		t.Errorf("Reads len = %d", len(deadline.Reads))
	}
	if len(deadline.Writes) != 1 {
		t.Errorf("Writes len = %d", len(deadline.Writes))
	}
	if deadline.Priority != 80 {
		t.Errorf("Priority = %d", deadline.Priority)
	}
	if len(deadline.EvidenceRequirements) < 2 {
		t.Errorf("EvidenceRequirements len = %d, want >= 2", len(deadline.EvidenceRequirements))
	}
	if deadline.Scenario != "incoming_document_drafting" {
		t.Errorf("Scenario = %q", deadline.Scenario)
	}

	// rule_format has no capability
	var format *LogicListItem
	for i := range resp.Items {
		if resp.Items[i].ID == "rule_format" {
			format = &resp.Items[i]
			break
		}
	}
	if format == nil {
		t.Fatal("rule_format not found")
	}
	if format.AbilityRef != nil {
		t.Error("rule_format should have nil AbilityRef (unassigned)")
	}
	if format.Status != "solid" {
		t.Errorf("rule_format Status = %q, want solid (deterministic)", format.Status)
	}

	// summary counts
	if resp.Summary.UnassignedCount != 1 {
		t.Errorf("UnassignedCount = %d, want 1", resp.Summary.UnassignedCount)
	}
}

func TestLogicListServiceFiltersByStrength(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{"X": {}},
		Logic: []schema.LogicDef{
			{ID: "r1", Name: "hard rule", Intent: "x", LogicType: "validation", AppliesTo: "X", Strength: "hard", Reads: []string{"X.a"}},
			{ID: "r2", Name: "soft rule", Intent: "y", LogicType: "validation", AppliesTo: "X", Strength: "soft", Reads: []string{"X.b"}},
		},
	}

	svc := NewLogicListService(&mockLogicSnapshot{model: model})

	resp, _ := svc.ListLogics(context.Background(), LogicListParams{Strength: "hard"})
	if resp.Summary.Total != 1 {
		t.Errorf("filtered Total = %d, want 1", resp.Summary.Total)
	}
	if resp.Items[0].ID != "r1" {
		t.Errorf("filtered item ID = %q", resp.Items[0].ID)
	}
}

func TestGetLogicDetailReturnsProvenance(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{"Task": {Alias: "任务"}},
		Logic: []schema.LogicDef{
			{
				ID:        "rule_keyword_to_department",
				Name:      "业务关键词匹配科室规则",
				Intent:    "通过关键词将来文任务路由到具体承办科室",
				LogicType: "inference",
				AppliesTo: "Task",
				Strength:  "firm",
				Reads:     []string{"IncomingDocument.body"},
				Writes:    []string{"RoutingPlan.departments"},
				Supply: schema.SupplyDef{
					Kind: "expert",
					Descriptor: map[string]string{
						"source_ref":     "responsibility_sheet",
						"provenance_ref": "PROV-rule_keyword_to_department",
					},
				},
			},
		},
		Provenance: []schema.ProvenanceEntry{
			{
				Ref:          "PROV-rule_keyword_to_department",
				RuleID:       "rule_keyword_to_department",
				SourceFiles:  []string{"区卫健局办公室.txt", "市规局.txt"},
				Universality: "通用",
				VariantNote:  "住建/水务科室最多",
			},
		},
	}

	svc := NewLogicListService(&mockLogicSnapshot{model: model})

	detail, err := svc.GetLogicDetail(context.Background(), "rule_keyword_to_department")
	if err != nil {
		t.Fatalf("GetLogicDetail: %v", err)
	}

	// 复用 item 字段
	if detail.ID != "rule_keyword_to_department" {
		t.Errorf("ID = %q", detail.ID)
	}
	if detail.LogicTypeLabel != "推理" {
		t.Errorf("LogicTypeLabel = %q, want 推理", detail.LogicTypeLabel)
	}

	// provenance 区块
	p := detail.Provenance
	if p.SupplyKind != "expert" {
		t.Errorf("provenance.supply_kind = %q, want expert", p.SupplyKind)
	}
	if p.SupplyLabel != "专家经验" {
		t.Errorf("provenance.supply_label = %q, want 专家经验", p.SupplyLabel)
	}
	if p.SourceRef != "responsibility_sheet" {
		t.Errorf("provenance.source_ref = %q, want responsibility_sheet", p.SourceRef)
	}
	if p.SourceLabel == "" || p.SourceLabel == "responsibility_sheet" {
		t.Errorf("provenance.source_label = %q, want a Chinese label", p.SourceLabel)
	}
	if p.ProvenanceRef != "PROV-rule_keyword_to_department" {
		t.Errorf("provenance.provenance_ref = %q", p.ProvenanceRef)
	}
	if p.LedgerDoc == "" {
		t.Error("provenance.ledger_doc empty, want pointer to PROVENANCE.md")
	}
	// 结构化台账明细
	if len(p.SourceFiles) != 2 {
		t.Errorf("provenance.source_files = %v, want 2 files", p.SourceFiles)
	}
	if p.Universality != "通用" {
		t.Errorf("provenance.universality = %q, want 通用", p.Universality)
	}
	if p.VariantNote != "住建/水务科室最多" {
		t.Errorf("provenance.variant_note = %q", p.VariantNote)
	}
}

func TestGetLogicDetailNotFound(t *testing.T) {
	model := &schema.OntologyModel{Logic: []schema.LogicDef{{ID: "r1", AppliesTo: "X"}}}
	svc := NewLogicListService(&mockLogicSnapshot{model: model})

	_, err := svc.GetLogicDetail(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown logic id")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want contains 'not found'", err.Error())
	}
}
