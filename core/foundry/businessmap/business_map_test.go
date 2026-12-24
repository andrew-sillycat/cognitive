package businessmap

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBusinessMapRelationsProjectChineseLabelsWithoutFakeCoverage(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"analysis-claim":       {Alias: "分析主张"},
			"any-business-subject": {Alias: "经济观察主体"},
		},
		Relations: []schema.RelationDef{{
			Type:         "claim-explains-subject",
			Alias:        "分析主张解释观察主体",
			SourceEntity: "analysis-claim",
			TargetEntity: "any-business-subject",
			Cardinality:  "many_to_many",
			Discovery:    schema.RelationDiscovery{Mode: "explicit"},
		}},
	}

	svc := NewBusinessMapService(staticSnapshot{model: model}, nil, nil)
	list, err := svc.ListRelations(context.Background(), ListRelationsParams{})
	if err != nil {
		t.Fatalf("list relations: %v", err)
	}
	if list.Total != 1 {
		t.Fatalf("total = %d, items = %#v", list.Total, list.Items)
	}
	item := list.Items[0]
	if item.Name != "分析主张解释观察主体" || item.Source != "分析主张" || item.Target != "经济观察主体" {
		t.Fatalf("Chinese relation projection mismatch: %#v", item)
	}
	if item.DiscoveryMode != "declared" || item.DiscoveryModeLabel != "显式声明" {
		t.Fatalf("discovery projection mismatch: %#v", item)
	}
	payload, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal relation: %v", err)
	}
	if strings.Contains(string(payload), "coverage") {
		t.Fatalf("relation response must not expose unvalidated coverage: %s", payload)
	}

	summary, err := svc.GetSummary(context.Background())
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}
	for _, card := range summary.Cards {
		if card.Key != "relations" {
			continue
		}
		payload, err = json.Marshal(card)
		if err != nil {
			t.Fatalf("marshal relation summary: %v", err)
		}
		if strings.Contains(string(payload), "coverage") || strings.Contains(string(payload), "gap_label") {
			t.Fatalf("relation summary must not expose an unvalidated metric: %s", payload)
		}
		return
	}
	t.Fatalf("relation summary card is missing")
}

func TestBusinessMapEntitiesProjectLifecycleCapabilitiesAndSourceLabels(t *testing.T) {
	model := &schema.OntologyModel{
		CognitiveDomains: []schema.CognitiveDomainDef{{Key: "supervision_execution", Label: "督办管理"}},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Feedback": {
				Alias:           "反馈",
				CognitiveDomain: "supervision_execution",
				LifecycleState:  schema.EntityLifecycleActive,
				States:          schema.EntityStatesDef{Values: []string{"待提交", "已提交"}, Default: "待提交"},
				BoundMappings: []schema.SourceMappingDef{
					{Key: "ds-ducha-01", BindsEntity: "Feedback", Descriptor: map[string]string{"source": "督查编码系统", "object_name": "反馈表"}},
					{Key: "ds-ducha-04", BindsEntity: "Feedback", Descriptor: map[string]string{"source": "AI 审核服务", "object_name": "AI反馈审核结果"}},
				},
				Properties: map[string]schema.PropertyDef{
					"UNIT_NAME":    {Supply: schema.SupplyDef{Kind: schema.SupplySourced}},
					"CHECK_STATUS": {Supply: schema.SupplyDef{Kind: schema.SupplySourced}},
				},
			},
			"Task": {Alias: "任务", CognitiveDomain: "supervision_execution", Properties: map[string]schema.PropertyDef{}},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{
			{ID: "feedback-review", Name: "反馈复核", Participants: schema.CapParticipantsDef{Primary: "Feedback"}},
			{ID: "task-track", Name: "任务跟进", Participants: schema.CapParticipantsDef{Primary: "Task"}},
		},
	}

	svc := NewBusinessMapService(staticSnapshot{model: model}, nil, nil)
	list, err := svc.ListEntities(context.Background(), ListEntitiesParams{Lifecycle: "active", Capability: "feedback-review"})
	if err != nil {
		t.Fatalf("list entities: %v", err)
	}
	if list.Total != 1 {
		t.Fatalf("total = %d, items = %#v", list.Total, list.Items)
	}
	item := list.Items[0]
	if item.Name != "Feedback" {
		t.Fatalf("name = %q", item.Name)
	}
	if item.Domain != "supervision_execution" || item.DomainLabel != "督办管理" {
		t.Fatalf("domain = %q, domain_label = %q", item.Domain, item.DomainLabel)
	}
	if item.LifecycleState != "active" || item.LifecycleLabel != "正式可用" {
		t.Fatalf("lifecycle_state = %q, lifecycle_label = %q", item.LifecycleState, item.LifecycleLabel)
	}
	wantCapabilityRefs := []BusinessMapCapabilityRef{{ID: "feedback-review", Label: "反馈复核", Status: "bound"}}
	if !reflect.DeepEqual(item.CapabilityRefs, wantCapabilityRefs) {
		t.Fatalf("capability_refs = %#v", item.CapabilityRefs)
	}
	if !reflect.DeepEqual(item.SourceLabels, []string{"督查编码系统", "AI 审核服务"}) {
		t.Fatalf("source_labels = %#v", item.SourceLabels)
	}
	if !reflect.DeepEqual(item.SourceSummaries, []string{"督查编码系统 / 反馈表", "AI 审核服务 / AI反馈审核结果"}) {
		t.Fatalf("source_summaries = %#v", item.SourceSummaries)
	}
	if item.SourceSummary != "督查编码系统" {
		t.Fatalf("source_summary = %q", item.SourceSummary)
	}
}

// TestCapabilityRefsDedup 同一能力经 Primary + Related 多个参与槽指向同一实体时只记一次。
func TestCapabilityRefsDedup(t *testing.T) {
	caps := []schema.LegacyScenarioPolicyDef{
		{
			ID:   "vehicle_asset_supplement",
			Name: "车型资产补充",
			Participants: schema.CapParticipantsDef{
				Primary: "VehicleTrim",
				Related: []schema.CapParticipant{
					{Entity: "VehicleTrim"}, // 与 Primary 重复
					{Entity: "VehicleTrim"}, // 再次重复
					{Entity: "VehicleRecall"},
				},
			},
		},
	}
	refs := capabilityRefsByEntity(caps)
	if got := len(refs["VehicleTrim"]); got != 1 {
		t.Errorf("VehicleTrim capability_refs = %d, want 1 (deduped)", got)
	}
	if got := len(refs["VehicleRecall"]); got != 1 {
		t.Errorf("VehicleRecall capability_refs = %d, want 1", got)
	}
}
