package km

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	kmclient "dintal.io/harvest/aip/kmclient"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// --- #16 实例语义内容入 RAGFlow（领域无关上传服务）---

// InstanceSemanticRW 实例读写能力 — 由 mysqlstore.RegistryStore 满足（RegistryRW 子集）。
type InstanceSemanticRW interface {
	Get(ctx context.Context, id string) (*registry.Entity, error)
	Put(ctx context.Context, entity *registry.Entity) error
}

// InstanceSemanticUploader 把 semantic_role=embedding 的实例属性文本经 dintal-km 入 RAGFlow，
// registry 侧回写 rag_refs 引用。领域无关：任何带 embedding 属性的 EntityType 都适用。
//
// 红线：harvest 不持有向量、不调 embedding，只推文本给 km（CLAUDE.md）；
// registry 是事实源，RAGFlow 是可重建副本。
type InstanceSemanticUploader struct {
	km    kmclient.KMClient
	store InstanceSemanticRW
}

// NewInstanceSemanticUploader 注入 km 客户端与实例读写。km 为 nil 时 Sync 直接跳过（无 RAG 通路）。
func NewInstanceSemanticUploader(kmClient kmclient.KMClient, store InstanceSemanticRW) *InstanceSemanticUploader {
	return &InstanceSemanticUploader{km: kmClient, store: store}
}

// SyncResult 单个实体一次 sync 的结果摘要。
type SyncResult struct {
	EntityID  string   `json:"entity_id"`
	Uploaded  []string `json:"uploaded"`   // 本次实际上传的属性 key
	Skipped   []string `json:"skipped"`    // content_hash 未变跳过的属性 key
	NoContent []string `json:"no_content"` // 声明 embedding 但实例无值的属性 key
}

// SyncEntity 同步一个实体的所有 semantic_role=embedding 属性到 RAGFlow。
// 对每个 embedding 属性：取实例 props 文本 → content_hash 比对 → 变更则 UploadDocument → 回写 rag_refs。
func (u *InstanceSemanticUploader) SyncEntity(ctx context.Context, entity *registry.Entity, et schema.EntityTypeDef) (*SyncResult, error) {
	if u.km == nil {
		return nil, fmt.Errorf("instance_semantic: km client not configured")
	}
	if entity == nil {
		return nil, fmt.Errorf("instance_semantic: entity is nil")
	}

	res := &SyncResult{EntityID: entity.ID}
	existing := ragRefIndex(entity.RagRefs) // prop -> RagRef
	changed := false

	for key, prop := range et.Properties {
		if !prop.HasEmbedding() {
			continue
		}
		content := instancePropText(entity.Props, key)
		if content == "" {
			res.NoContent = append(res.NoContent, key)
			continue
		}
		hash := contentHash(content)

		// content_hash 未变 → 跳过重传（避免 RAGFlow 冗余编码）
		if ref, ok := existing[key]; ok && ref.ContentHash == hash {
			res.Skipped = append(res.Skipped, key)
			continue
		}

		kbID := ragKBID(entity.EntityType, entity.TenantID)
		title := entity.ID + "." + key
		filename := entity.ID + "_" + key + ".txt"
		docID, err := u.km.UploadDocument(kbID, title, []byte(content), filename)
		if err != nil {
			return nil, fmt.Errorf("instance_semantic: upload %s.%s: %w", entity.ID, key, err)
		}

		existing[key] = registry.RagRef{KBID: kbID, DocID: docID, Prop: key, ContentHash: hash}
		res.Uploaded = append(res.Uploaded, key)
		changed = true
	}

	if changed {
		entity.RagRefs = ragRefSlice(existing)
		if err := u.store.Put(ctx, entity); err != nil {
			return nil, fmt.Errorf("instance_semantic: write rag_refs back: %w", err)
		}
	}
	return res, nil
}

// --- helpers ---

// ragKBID 领域无关知识库标识：<entityType>_<tenant>。tenant 空时省略后缀。
func ragKBID(entityType, tenant string) string {
	if tenant == "" {
		return entityType
	}
	return entityType + "_" + tenant
}

// instancePropText 取实例某属性的文本值（仅 string 视为可上传文本）。
func instancePropText(props map[string]any, key string) string {
	if props == nil {
		return ""
	}
	if v, ok := props[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func contentHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func ragRefIndex(refs []registry.RagRef) map[string]registry.RagRef {
	m := make(map[string]registry.RagRef, len(refs))
	for _, r := range refs {
		m[r.Prop] = r
	}
	return m
}

func ragRefSlice(m map[string]registry.RagRef) []registry.RagRef {
	out := make([]registry.RagRef, 0, len(m))
	for _, r := range m {
		out = append(out, r)
	}
	return out
}
