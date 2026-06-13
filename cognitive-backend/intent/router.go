package intent

import "time"

// EmbeddingMatcher L2 语义匹配（旧接口，保留兼容）
type EmbeddingMatcher interface {
	Match(query string, candidates []string) (matches []string, scores []float64, err error)
}

// LLMResolver L3 意图理解：复杂意图、多实体、隐含操作
type LLMResolver interface {
	Resolve(query string, context string) (*Intent, error)
}

// Router 三层意图路由器
type Router struct {
	Synonym  *SynonymIndex
	Semantic *SemanticIndex
	LLM      LLMResolver
	Cache    *Cache
}

// NewRouter 创建路由器
func NewRouter(synonym *SynonymIndex, semantic *SemanticIndex, llm LLMResolver) *Router {
	return &Router{
		Synonym:  synonym,
		Semantic: semantic,
		LLM:      llm,
		Cache:    NewCache(1*time.Hour, 24*time.Hour, 10000),
	}
}

// Route 执行三层路由
func (r *Router) Route(query string) *Intent {
	// 缓存命中
	if r.Cache != nil {
		if cached, ok := r.Cache.GetResult(query); ok {
			cached.Trace = append(cached.Trace, "cache:hit")
			return cached
		}
	}

	// L0: AC 同义词精确匹配（最长优先，微秒级）
	var result *Intent
	if r.Synonym != nil {
		result = r.synonymMatch(query)
		if result != nil && (result.IsComplete() || result.CapabilityID != "" || result.MetaConcept != "") {
			r.cacheResult(query, result)
			return result
		}
	}

	// L2: 语义匹配 — 分层检索（实体→属性→关系）
	if r.Semantic != nil {
		result = r.semanticMatch(query, result)
		if result != nil && result.IsComplete() {
			r.cacheResult(query, result)
			return result
		}
	}

	// L0/L2 已识别实体但缺操作词 → 补 lookup 直接返回（避免昂贵的 L3 远程调用）
	if result != nil && len(result.Entities) > 0 {
		if result.Operation == "" {
			result.Operation = "lookup"
		}
		if result.Confidence < 0.7 {
			result.Confidence = 0.7
		}
		result.Trace = append(result.Trace, "L0/L2:entity_found:skip_L3")
		r.cacheResult(query, result)
		return result
	}

	// L3: LLM 理解 — 只用于完全无法识别的复杂意图
	if r.LLM != nil {
		if llmResult := r.llmResolve(query, result); llmResult != nil {
			r.cacheResult(query, llmResult)
			return llmResult
		}
	}

	if result == nil {
		return &Intent{
			UnresolvedSpans: []string{query},
			Trace:           []string{"L0:miss", "L2:miss", "L3:miss"},
		}
	}
	result.UnresolvedSpans = []string{query}
	return result
}

func (r *Router) cacheResult(query string, intent *Intent) {
	if r.Cache != nil {
		r.Cache.SetResult(query, intent)
	}
}

// synonymMatch L0：AC 自动机同义词精确匹配
func (r *Router) synonymMatch(query string) *Intent {
	hits := r.Synonym.Match(query)
	if len(hits) == 0 {
		return nil
	}

	intent := &Intent{
		Constraints: make(map[string]any),
		Trace:       []string{"L0:synonym_match"},
	}

	for _, h := range hits {
		switch h.Entry.Kind {
		case TermEntity:
			intent.Entities = append(intent.Entities, EntityRef{
				Type:       h.Entry.CanonicalID,
				Name:       h.Surface,
				Confidence: 0.95,
			})
			intent.Trace = append(intent.Trace, "L0:entity:"+h.Surface+"→"+h.Entry.CanonicalID)
		case TermInstance:
			intent.Entities = append(intent.Entities, EntityRef{
				Type:       h.Entry.EntityType,
				ID:         h.Entry.CanonicalID,
				Name:       h.Surface,
				Confidence: 1.0,
			})
			intent.Trace = append(intent.Trace, "L0:instance:"+h.Surface)
		case TermProperty:
			intent.Properties = append(intent.Properties, h.Entry.CanonicalID)
			if len(intent.Entities) == 0 && h.Entry.EntityType != "" {
				intent.Entities = append(intent.Entities, EntityRef{
					Type:       h.Entry.EntityType,
					Name:       h.Entry.EntityType,
					Confidence: 0.85,
				})
			}
			intent.Trace = append(intent.Trace, "L0:prop:"+h.Surface+"→"+h.Entry.CanonicalID)
		case TermRelation:
			intent.Relation = h.Entry.CanonicalID
			intent.Trace = append(intent.Trace, "L0:rel:"+h.Surface+"→"+h.Entry.CanonicalID)
		case TermOperation:
			intent.Operation = h.Entry.CanonicalID
			intent.Trace = append(intent.Trace, "L0:op:"+h.Surface+"→"+h.Entry.CanonicalID)
		case TermCapability:
			intent.CapabilityID = h.Entry.CanonicalID
			intent.Trace = append(intent.Trace, "L0:cap:"+h.Surface+"→"+h.Entry.CanonicalID)
		case TermMeta:
			intent.MetaConcept = h.Entry.CanonicalID // e.g. "EntityTypes"
			intent.MetaRoute = h.Entry.EntityType    // e.g. "meta.schema.entity.list"
			intent.Trace = append(intent.Trace, "L0:meta:"+h.Surface+"→"+h.Entry.CanonicalID)
		}
	}

	// 计算置信度
	if intent.CapabilityID != "" {
		intent.Confidence = 0.9
		intent.ResolvedBy = "synonym"
	} else if intent.MetaConcept != "" {
		intent.Confidence = 0.9
		intent.ResolvedBy = "synonym"
	} else if len(intent.Entities) > 0 && intent.Operation != "" {
		intent.Confidence = 0.9
		intent.ResolvedBy = "synonym"
	} else if len(intent.Entities) > 0 || len(intent.Properties) > 0 {
		intent.Confidence = 0.6
		intent.ResolvedBy = "synonym"
	} else if intent.Operation != "" || intent.Relation != "" {
		intent.Confidence = 0.3
		intent.ResolvedBy = "synonym"
	}

	if intent.Confidence == 0 {
		return nil
	}
	return intent
}

// semanticMatch L2：预计算向量索引做分层匹配
func (r *Router) semanticMatch(query string, partial *Intent) *Intent {
	if partial == nil {
		partial = &Intent{Constraints: make(map[string]any), Trace: []string{"L1:miss"}}
	}

	result, traces := r.Semantic.Match(query, partial)
	result.Trace = append(result.Trace, traces...)
	return result
}

// llmResolve L3：LLM 理解复杂意图
func (r *Router) llmResolve(query string, partial *Intent) *Intent {
	ctx := ""
	if partial != nil {
		if len(partial.Entities) > 0 {
			ctx += "已识别实体: " + partial.Entities[0].Name + "(" + partial.Entities[0].Type + ") "
		}
		if partial.Operation != "" {
			ctx += "已识别操作: " + partial.Operation + " "
		}
		if len(partial.Properties) > 0 {
			ctx += "已识别属性: "
			for i, p := range partial.Properties {
				if i > 0 {
					ctx += ","
				}
				ctx += p
			}
		}
		if partial.Relation != "" {
			ctx += " 已识别关系: " + partial.Relation
		}
	}

	result, err := r.LLM.Resolve(query, ctx)
	if err != nil {
		return nil
	}

	// 合并：LLM 结果 + L1/L2 已有的高置信信息
	// L1/L2 的实体识别已映射到本体 schema，优先保留
	if partial != nil {
		if len(partial.Entities) > 0 {
			// L1/L2 已精确匹配到本体实体类型，优先保留（LLM 可能用中文 alias）
			result.Entities = partial.Entities
		}
		if result.Operation == "" && partial.Operation != "" {
			result.Operation = partial.Operation
		}
		if len(result.Constraints) == 0 && len(partial.Constraints) > 0 {
			result.Constraints = partial.Constraints
		}
		if result.Relation == "" && partial.Relation != "" {
			result.Relation = partial.Relation
		}
	}

	result.ResolvedBy = "llm"
	result.Trace = append(result.Trace, "L3:llm_resolve")
	return result
}
