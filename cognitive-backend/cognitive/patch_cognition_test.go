package cognitive

import (
	"context"
	"testing"
)

// TestPatchCognitionAliasSynonyms 验证 PATCH 写 alias/synonyms 到 overlay（本体补充层），不触本体模型。
func TestPatchCognitionAliasSynonyms(t *testing.T) {
	snap := &mockLogicSnapshot{model: governanceTestModel()}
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
}

// TestPatchCognitionUnknownProperty 校验未知属性返回错误。
func TestPatchCognitionUnknownProperty(t *testing.T) {
	snap := &mockLogicSnapshot{model: governanceTestModel()}
	svc := NewEntityWorkbenchService(snap, nil, newMemStore(), NewMemOverlayStore(), nil)

	_, err := svc.PatchCognition(context.Background(), "CheckRecord", "NO_SUCH_FIELD", PatchCognitionRequest{})
	if err == nil {
		t.Fatal("expected error for unknown property")
	}
}
