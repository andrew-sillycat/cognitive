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
	Index    *MatchIndex
	Semantic *SemanticIndex
	LLM      LLMResolver
	Cache    *Cache
}

// NewRouter 创建路由器
func NewRouter(index *MatchIndex, semantic *SemanticIndex, llm LLMResolver) *Router {
	return &Router{
		Index:    index,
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

	// L1: 精确匹配
	result := RuleMatch(query, r.Index)
	if result != nil && result.IsComplete() {
		r.cacheResult(query, result)
		return result
	}

	// L2: 语义匹配 — 分层检索（实体→属性→关系）
	if r.Semantic != nil {
		result = r.semanticMatch(query, result)
		if result != nil && result.IsComplete() {
			r.cacheResult(query, result)
			return result
		}
	}

	// L3: LLM 理解
	if r.LLM != nil {
		if llmResult := r.llmResolve(query, result); llmResult != nil {
			r.cacheResult(query, llmResult)
			return llmResult
		}
	}

	if result == nil {
		return &Intent{
			UnresolvedSpans: []string{query},
			Trace:           []string{"L1:miss", "L2:miss", "L3:miss"},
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
	if partial != nil {
		if len(result.Entities) == 0 && len(partial.Entities) > 0 {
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
