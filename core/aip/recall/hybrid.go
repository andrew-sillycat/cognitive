package recall

import (
	"context"
	"sort"
	"strings"

	"dintal.io/harvest/aip/kmclient"
)

// --- #17 领域无关混合召回服务（L0 词法 + L2 RAGFlow 语义 + L3 仲裁）---

// resolved_by 常量 — 召回来源可追溯（政务可审计）。
const (
	RecallResolvedLexical  = "lexical"  // L0 关键词精确命中（带 evidence span）
	RecallResolvedSemantic = "semantic" // L2 RAGFlow 向量召回（带相似度分）
	RecallResolvedLLM      = "llm"      // L3 LLM 在候选中仲裁
)

// RecallCandidate 一条召回候选。
type RecallCandidate struct {
	EntityID     string  `json:"entity_id"`
	Score        float64 `json:"score"`
	ResolvedBy   string  `json:"resolved_by"`             // lexical/semantic/llm
	EvidenceSpan string  `json:"evidence_span,omitempty"` // 命中证据（词法 span 或 chunk 摘要）
}

// RecallArbiter L3 仲裁接口 — 在已有候选中挑选/重排，绝不新增候选（同 recommend_refiner 红线）。
// 由框架侧 LLM 适配器实现；harvest/ontology 不持有 LLM。
type RecallArbiter interface {
	Arbitrate(ctx context.Context, query string, candidates []RecallCandidate) ([]RecallCandidate, error)
}

// LexicalCandidate L0 词法候选 — 一个可匹配对象的关键词集合。
// 领域无关：调用方从任何带 semantic_role=lexical 属性的实例提取 keywords。
type LexicalCandidate struct {
	EntityID string
	Keywords []string
}

// HybridRecallService 领域无关混合召回 — 把 query 匹配到候选实体。
//
// 三层：L0 词法（关键词精确命中，AC 自动机）→ L2 语义（km.Retrieval 打 RAGFlow）→ L3 LLM 仲裁。
// 融合红线：词法命中优先级硬性高于语义分；L2 只在 L0 全空或多候选难抉择时起决定作用；
// 纯向量分不可单独终裁（政务可审计）。
type HybridRecallService struct {
	km      km.KMClient
	arbiter RecallArbiter
}

// NewHybridRecallService 注入 km（L2）与可选仲裁器（L3）。两者均可为 nil（降级跳过对应层）。
func NewHybridRecallService(kmClient km.KMClient, arbiter RecallArbiter) *HybridRecallService {
	return &HybridRecallService{km: kmClient, arbiter: arbiter}
}

// RecallRequest 一次召回请求。
type RecallRequest struct {
	Query      string
	EntityType string             // 目标实体类型（领域无关）
	TenantID   string             // 租户（拼 RAGFlow kbID）
	Lexical    []LexicalCandidate // L0 候选关键词集合（调用方从实例 keywords 提取）
	TopK       int                // L2 召回条数，默认 5
}

// Recall 执行三层混合召回，返回带 resolved_by 的候选（词法优先排序）。
func (s *HybridRecallService) Recall(ctx context.Context, req RecallRequest) ([]RecallCandidate, error) {
	topK := req.TopK
	if topK <= 0 {
		topK = 5
	}

	// L0 词法：关键词精确命中 → 最高优先级
	lexHits := s.lexicalMatch(req.Query, req.Lexical)

	// L0 命中即返回（词法优先；多候选才需 L3 仲裁）
	if len(lexHits) == 1 {
		return lexHits, nil
	}
	if len(lexHits) > 1 {
		// 多个词法候选 → L3 仲裁（在候选中挑，不新增）
		return s.arbitrate(ctx, req.Query, lexHits)
	}

	// L0 全空 → L2 语义召回（RAGFlow）
	semHits := s.semanticMatch(req.Query, req.EntityType, req.TenantID, topK)
	if len(semHits) == 0 {
		return nil, nil
	}
	// 纯向量分不可单独终裁 → 有仲裁器则过 L3，否则返回候选但标 semantic（调用方知其不可单独定案）
	if len(semHits) > 1 && s.arbiter != nil {
		return s.arbitrate(ctx, req.Query, semHits)
	}
	return semHits, nil
}

// lexicalMatch L0：对每个候选的 keywords 做包含匹配，命中即记 lexical（带 evidence span）。
func (s *HybridRecallService) lexicalMatch(query string, cands []LexicalCandidate) []RecallCandidate {
	q := strings.ToLower(query)
	var hits []RecallCandidate
	for _, c := range cands {
		for _, kw := range c.Keywords {
			k := strings.ToLower(strings.TrimSpace(kw))
			if k == "" {
				continue
			}
			if strings.Contains(q, k) {
				hits = append(hits, RecallCandidate{
					EntityID:     c.EntityID,
					Score:        1.0, // 词法精确命中给满分（优先级硬性高于语义）
					ResolvedBy:   RecallResolvedLexical,
					EvidenceSpan: kw,
				})
				break // 一个候选命中一次即可
			}
		}
	}
	return hits
}

// semanticMatch L2：km.Retrieval 打 RAGFlow，返回带相似度分的候选。
func (s *HybridRecallService) semanticMatch(query, entityType, tenant string, topK int) []RecallCandidate {
	if s.km == nil {
		return nil
	}
	kbID := ragKBID(entityType, tenant)
	chunks, err := s.km.Retrieval(query, kbID, topK)
	if err != nil {
		return nil
	}
	var hits []RecallCandidate
	for _, ch := range chunks {
		hits = append(hits, RecallCandidate{
			EntityID:     ch.DocID, // doc_id 回查实例（rag_refs 关联）
			Score:        ch.Score,
			ResolvedBy:   RecallResolvedSemantic,
			EvidenceSpan: snippet(ch.Content),
		})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	return hits
}

// arbitrate L3：有仲裁器则在候选中挑选/重排（标 llm），否则原样返回。
func (s *HybridRecallService) arbitrate(ctx context.Context, query string, cands []RecallCandidate) ([]RecallCandidate, error) {
	if s.arbiter == nil {
		return cands, nil
	}
	out, err := s.arbiter.Arbitrate(ctx, query, cands)
	if err != nil {
		// 仲裁失败降级：返回原候选（不丢数据，不伪造）
		return cands, nil
	}
	return out, nil
}

// snippet 截取 chunk 内容前 N 字作为 evidence 摘要。
func snippet(s string) string {
	runes := []rune(s)
	if len(runes) > 60 {
		return string(runes[:60]) + "…"
	}
	return s
}

func ragKBID(entityType, tenant string) string {
	if tenant == "" {
		return entityType
	}
	return entityType + "_" + tenant
}
