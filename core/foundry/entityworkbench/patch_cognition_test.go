package entityworkbench

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// governanceTestModel 含一个绑定了来源的 entity-type + 一个无来源的，用于覆盖映射/未映射两态。
// 与 foundry/governance/governance_projection_test.go 中的副本同源，改动需同步。
func governanceTestModel() *schema.OntologyModel {
	alias := "退回原因"
	return &schema.OntologyModel{
		Version: "1.0", Domain: "ducha",
		EntityTypes: map[string]schema.EntityTypeDef{
			"CheckRecord": {
				Alias:          "复核记录",
				IdentityFields: []string{"GUID0"},
				Properties: map[string]schema.PropertyDef{
					"GUID0":        {Type: "string", Supply: schema.SupplyDef{Kind: schema.SupplySourced}},
					"CHECK_REASON": {Type: "text", Supply: schema.SupplyDef{Kind: schema.SupplySourced}, Semantic: &schema.SemanticDef{Alias: alias, Aliases: []string{"审核原因", "无效原因"}}},
				},
			},
		},
	}
}

// TestPatchCognitionAliasSynonyms 验证 PATCH 写 alias/synonyms 到 overlay（本体补充层），不触本体模型。
func TestPatchCognitionAliasSynonyms(t *testing.T) {
	snap := snapshot.Static{Model: governanceTestModel()}
	store := newMemStore()
	overlays := NewMemOverlayStore()
	svc := NewEntityWorkbenchService(snap, nil, store, overlays, nil)

	alias := "复核退回原因"
	req := PatchCognitionRequest{
		Alias:    &alias,
		Synonyms: []string{"退件原因", "驳回原因"},
	}
	resp, err := svc.PatchCognition(context.Background(), "CheckRecord", "CHECK_REASON", req)
	if err != nil {
		t.Fatalf("PatchCognition: %v", err)
	}
	if resp.Alias == nil || *resp.Alias != alias {
		t.Errorf("resp.Alias = %v, want %q", resp.Alias, alias)
	}
	if len(resp.Synonyms) != 2 {
		t.Errorf("resp.Synonyms = %v, want 2 items", resp.Synonyms)
	}

	// overlay 已持久化
	ovs, _ := overlays.GetOverlays(context.Background(), "CheckRecord")
	ov := ovs["CHECK_REASON"]
	if ov == nil {
		t.Fatal("overlay not persisted")
	}
	if ov.Alias == nil || *ov.Alias != alias {
		t.Errorf("overlay.Alias = %v, want %q", ov.Alias, alias)
	}
	if len(ov.Synonyms) != 2 {
		t.Errorf("overlay.Synonyms = %v, want 2 items", ov.Synonyms)
	}

	// 本体模型未被修改（红线: 写经 overlay 不触本体）
	model := snap.CurrentModel()
	prop := model.EntityTypes["CheckRecord"].Properties["CHECK_REASON"]
	if prop.Semantic == nil {
		t.Fatal("schema semantic lost")
	}
	// schema 原始 alias 仍是 "退回原因"，没被 overlay 覆盖污染
	if prop.Semantic.Alias != "退回原因" {
		t.Errorf("schema alias mutated to %q, want 退回原因 (overlay 不应触本体)", prop.Semantic.Alias)
	}

	cognitions, err := svc.ListCognitions(context.Background(), "CheckRecord")
	if err != nil {
		t.Fatalf("ListCognitions: %v", err)
	}
	var card *CognitionCard
	for i := range cognitions.Cognitions {
		if cognitions.Cognitions[i].Key == "CHECK_REASON" {
			card = &cognitions.Cognitions[i]
		}
	}
	if card == nil {
		t.Fatal("CHECK_REASON card not found")
	}
	if card.Label != alias {
		t.Errorf("card.Label = %q, want overlay alias %q", card.Label, alias)
	}
	if len(card.Synonyms) != 2 || card.Synonyms[0] != "退件原因" {
		t.Errorf("card.Synonyms = %v, want overlay synonyms", card.Synonyms)
	}

	props, err := svc.ListProperties(context.Background(), "CheckRecord")
	if err != nil {
		t.Fatalf("ListProperties: %v", err)
	}
	var propView *PropertyAnnotationResponse
	for i := range props {
		if props[i].Name == "CHECK_REASON" {
			propView = &props[i]
		}
	}
	if propView == nil {
		t.Fatal("CHECK_REASON property not found")
	}
	if propView.Alias != alias {
		t.Errorf("propView.Alias = %q, want %q", propView.Alias, alias)
	}
	if len(propView.Synonyms) != 2 {
		t.Errorf("propView.Synonyms = %v, want 2 items", propView.Synonyms)
	}
}

// TestPatchCognitionUnknownProperty 校验未知属性返回错误。
func TestPatchCognitionUnknownProperty(t *testing.T) {
	snap := snapshot.Static{Model: governanceTestModel()}
	svc := NewEntityWorkbenchService(snap, nil, newMemStore(), NewMemOverlayStore(), nil)

	_, err := svc.PatchCognition(context.Background(), "CheckRecord", "NO_SUCH_FIELD", PatchCognitionRequest{})
	if err == nil {
		t.Fatal("expected error for unknown property")
	}
}

func TestPatchEntityTypeSynonymsAffectHeader(t *testing.T) {
	snap := snapshot.Static{Model: governanceTestModel()}
	svc := NewEntityWorkbenchService(snap, nil, newMemStore(), NewMemOverlayStore(), nil)

	resp, err := svc.PatchEntityType(context.Background(), "CheckRecord", PatchEntityTypeRequest{
		Synonyms: []string{"复核记录", "退回记录", "复核记录", ""},
	})
	if err != nil {
		t.Fatalf("PatchEntityType: %v", err)
	}
	if resp.IndexRebuild != "queued" {
		t.Fatalf("IndexRebuild = %q, want queued", resp.IndexRebuild)
	}
	if len(resp.Synonyms) != 2 {
		t.Fatalf("resp.Synonyms = %v, want deduped 2 items", resp.Synonyms)
	}

	header, err := svc.GetHeader(context.Background(), "CheckRecord")
	if err != nil {
		t.Fatalf("GetHeader: %v", err)
	}
	if len(header.Synonyms) != 2 || header.Synonyms[0] != "复核记录" {
		t.Errorf("header.Synonyms = %v, want patched synonyms", header.Synonyms)
	}
}

func TestSuggestMetadata(t *testing.T) {
	svc := NewEntityWorkbenchService(snapshot.Static{Model: governanceTestModel()}, nil, newMemStore(), NewMemOverlayStore(), nil)

	resp, err := svc.SuggestMetadata(context.Background(), SuggestMetadataRequest{
		SourceID:  "crm",
		FieldName: "customer_name",
		FieldType: "varchar",
	})
	if err != nil {
		t.Fatalf("SuggestMetadata: %v", err)
	}
	if resp.AttributeName != "customer_name" {
		t.Errorf("AttributeName = %q, want customer_name", resp.AttributeName)
	}
	if resp.ChineseName != "客户名称" {
		t.Errorf("ChineseName = %q, want 客户名称", resp.ChineseName)
	}
	if resp.Description == "" || resp.AIUsage == "" || len(resp.Synonyms) == 0 {
		t.Fatalf("incomplete suggestion: %+v", resp)
	}
}
