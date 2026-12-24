package km

import (
	"context"
	"testing"

	kmclient "dintal.io/harvest/aip/kmclient/kmtest"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// fakeInstanceStore 内存实例读写，验证 rag_refs 回写。
type fakeInstanceStore struct {
	entities map[string]*registry.Entity
	putCount int
}

func newFakeInstanceStore() *fakeInstanceStore {
	return &fakeInstanceStore{entities: map[string]*registry.Entity{}}
}

func (f *fakeInstanceStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	return f.entities[id], nil
}
func (f *fakeInstanceStore) Put(_ context.Context, e *registry.Entity) error {
	f.entities[e.ID] = e
	f.putCount++
	return nil
}

// embeddingEntityType 含一个 embedding 属性 + 一个普通属性。
func embeddingEntityType() schema.EntityTypeDef {
	bc := schema.PropertyDef{Type: "text", SemanticRole: schema.SemanticRoleEmbedding}
	status := schema.PropertyDef{Type: "string"}
	return schema.EntityTypeDef{
		Properties: map[string]schema.PropertyDef{
			"business_content": bc,
			"status":           status,
		},
	}
}

func TestSyncEntityUploadsEmbeddingAndWritesRagRefs(t *testing.T) {
	mock := kmclient.NewMockClient()
	store := newFakeInstanceStore()
	up := NewInstanceSemanticUploader(mock, store)

	ent := &registry.Entity{
		ID:         "resp-001",
		EntityType: "ResponsibilityItem",
		TenantID:   "futian",
		Props: map[string]any{
			"business_content": "一网通办、政务大厅运营、审批流程优化",
			"status":           "active",
		},
	}
	et := embeddingEntityType()

	res, err := up.SyncEntity(context.Background(), ent, et)
	if err != nil {
		t.Fatalf("SyncEntity: %v", err)
	}
	// 只上传 embedding 属性，不碰 status
	if len(res.Uploaded) != 1 || res.Uploaded[0] != "business_content" {
		t.Fatalf("Uploaded = %v, want [business_content]", res.Uploaded)
	}
	// rag_refs 回写
	stored := store.entities["resp-001"]
	if stored == nil || len(stored.RagRefs) != 1 {
		t.Fatalf("RagRefs not written back: %+v", stored)
	}
	ref := stored.RagRefs[0]
	if ref.Prop != "business_content" || ref.DocID == "" || ref.ContentHash == "" {
		t.Errorf("RagRef incomplete: %+v", ref)
	}
	if ref.KBID != "ResponsibilityItem_futian" {
		t.Errorf("KBID = %q, want ResponsibilityItem_futian", ref.KBID)
	}
}

func TestSyncEntitySkipsUnchangedContent(t *testing.T) {
	mock := kmclient.NewMockClient()
	store := newFakeInstanceStore()
	up := NewInstanceSemanticUploader(mock, store)

	ent := &registry.Entity{
		ID:         "resp-001",
		EntityType: "ResponsibilityItem",
		Props:      map[string]any{"business_content": "一网通办"},
	}
	et := embeddingEntityType()

	// 第一次上传
	if _, err := up.SyncEntity(context.Background(), ent, et); err != nil {
		t.Fatalf("first sync: %v", err)
	}
	firstPut := store.putCount

	// 第二次同内容 → content_hash 命中跳过，不重传、不重复 Put
	res, err := up.SyncEntity(context.Background(), ent, et)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "business_content" {
		t.Errorf("Skipped = %v, want [business_content]", res.Skipped)
	}
	if len(res.Uploaded) != 0 {
		t.Errorf("Uploaded = %v, want empty on unchanged", res.Uploaded)
	}
	if store.putCount != firstPut {
		t.Errorf("putCount = %d, want %d (无变更不应重复 Put)", store.putCount, firstPut)
	}
}

func TestSyncEntityReuploadsOnContentChange(t *testing.T) {
	mock := kmclient.NewMockClient()
	store := newFakeInstanceStore()
	up := NewInstanceSemanticUploader(mock, store)

	ent := &registry.Entity{
		ID:         "resp-001",
		EntityType: "ResponsibilityItem",
		Props:      map[string]any{"business_content": "旧内容"},
	}
	et := embeddingEntityType()
	if _, err := up.SyncEntity(context.Background(), ent, et); err != nil {
		t.Fatalf("first sync: %v", err)
	}
	oldDoc := store.entities["resp-001"].RagRefs[0].DocID

	// 内容变更 → 重传，docID/hash 更新
	ent.Props["business_content"] = "新内容"
	res, err := up.SyncEntity(context.Background(), ent, et)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(res.Uploaded) != 1 {
		t.Errorf("Uploaded = %v, want re-upload on change", res.Uploaded)
	}
	newDoc := store.entities["resp-001"].RagRefs[0].DocID
	if newDoc == oldDoc {
		t.Errorf("docID unchanged %q, want new upload", newDoc)
	}
}

func TestSyncEntityNoEmbeddingProps(t *testing.T) {
	mock := kmclient.NewMockClient()
	store := newFakeInstanceStore()
	up := NewInstanceSemanticUploader(mock, store)

	ent := &registry.Entity{ID: "x", EntityType: "Plain", Props: map[string]any{"status": "ok"}}
	et := schema.EntityTypeDef{Properties: map[string]schema.PropertyDef{"status": {Type: "string"}}}

	res, err := up.SyncEntity(context.Background(), ent, et)
	if err != nil {
		t.Fatalf("SyncEntity: %v", err)
	}
	if len(res.Uploaded) != 0 || store.putCount != 0 {
		t.Errorf("无 embedding 属性不应上传/写库: uploaded=%v puts=%d", res.Uploaded, store.putCount)
	}
}

func TestSyncEntityNilKM(t *testing.T) {
	up := NewInstanceSemanticUploader(nil, newFakeInstanceStore())
	_, err := up.SyncEntity(context.Background(), &registry.Entity{ID: "x"}, embeddingEntityType())
	if err == nil {
		t.Fatal("expected error when km client nil")
	}
}
