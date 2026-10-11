package recommend

import (
	"context"
	"sort"
)

// Recommender 是一类推荐能力 = 一组探针 + 候选 kind + 落库目标（规格 §1）。
// 指标探查 = 度量/维度探针集 → term_registry。
type Recommender struct {
	CapabilityID string
	Probes       []Probe
	WriteTarget  string // term_registry | ontology ...
}

// Engine 编排推荐：按 capabilityID 选探针集、并发跑实时探针、读 batch 缓存、合并去重排序。
//
// 不持有写接口（候选经 ChangeProposal 确认落库）。Refiner 可选（nil 退化到确定性结果）。
type Engine struct {
	recommenders map[string]*Recommender
	refiner      Refiner
}

// NewEngine 构造引擎。refiner 可为 nil（L3 退化）。
func NewEngine(refiner Refiner) *Engine {
	return &Engine{
		recommenders: map[string]*Recommender{},
		refiner:      refiner,
	}
}

// NewDefaultEngine 构造并注册平台内置推荐能力（当前：指标探查 L0）。
// refiner 可为 nil（L3 LLM 归框架，未接时退化到确定性结果）。
// 供 cmd/服务装配处共享：熔炉坊与平台能力清单看同一引擎。
func NewDefaultEngine(refiner Refiner) *Engine {
	e := NewEngine(refiner)
	e.Register(NewMetricRecommender())
	return e
}

// Register 注册一个推荐能力。重复 CapabilityID 覆盖。
func (e *Engine) Register(r *Recommender) {
	e.recommenders[r.CapabilityID] = r
}

// Recommender 返回已注册能力（nil 表示未注册）。
func (e *Engine) Recommender(capabilityID string) *Recommender {
	return e.recommenders[capabilityID]
}

// CapabilityDescriptor 是一个已注册推荐能力的自省视图（供平台能力清单/T-012 观测）。
type CapabilityDescriptor struct {
	CapabilityID string
	WriteTarget  string
	ProbeCount   int
	ProbeIDs     []string
	Kinds        []string // realtime | batch（去重）
	ResolvedBy   []string // structural | analogy | data | llm（去重，可追溯哪层产出）
}

// Capabilities 返回所有已注册推荐能力的自省视图，按 CapabilityID 升序。
func (e *Engine) Capabilities() []CapabilityDescriptor {
	out := make([]CapabilityDescriptor, 0, len(e.recommenders))
	for id, r := range e.recommenders {
		d := CapabilityDescriptor{
			CapabilityID: id,
			WriteTarget:  r.WriteTarget,
			ProbeCount:   len(r.Probes),
			ProbeIDs:     make([]string, 0, len(r.Probes)),
		}
		kindSeen := map[string]bool{}
		bySeen := map[string]bool{}
		for _, p := range r.Probes {
			d.ProbeIDs = append(d.ProbeIDs, p.ID())
			k := kindLabel(p.Kind())
			if !kindSeen[k] {
				kindSeen[k] = true
				d.Kinds = append(d.Kinds, k)
			}
			if by := p.ResolvedBy(); by != "" && !bySeen[by] {
				bySeen[by] = true
				d.ResolvedBy = append(d.ResolvedBy, by)
			}
		}
		sort.Strings(d.ProbeIDs)
		sort.Strings(d.Kinds)
		sort.Strings(d.ResolvedBy)
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CapabilityID < out[j].CapabilityID })
	return out
}

func kindLabel(k ProbeKind) string {
	if k == ProbeBatch {
		return "batch"
	}
	return "realtime"
}

// Result 是一次推荐的产出。
type Result struct {
	CapabilityID string
	Candidates   []Candidate
	WriteTarget  string
}

// Recommend 跑指定能力的全部探针，合并去重排序后返回。
//
// 流程（规格 §6）：实时探针同步跑 + batch 探针读缓存 → 合并 → 去重 → 排序 → (可选)Refiner 精修。
// 单个探针出错不中断整体：跳过并继续（推荐是尽力而为，不是事务）。
func (e *Engine) Recommend(ctx context.Context, capabilityID string, rc *RecommendContext) (*Result, error) {
	r, ok := e.recommenders[capabilityID]
	if !ok {
		return nil, &UnknownCapabilityError{CapabilityID: capabilityID}
	}

	all := []Candidate{}
	for _, p := range r.Probes {
		cands := e.runProbe(ctx, p, rc)
		all = append(all, cands...)
	}

	all = dedupCandidates(all)
	sortCandidates(all)

	// L3 语义精修（可选）。失败不致命：保留确定性结果。
	if e.refiner != nil {
		if refined, err := e.refiner.Refine(ctx, all, rc); err == nil && refined != nil {
			all = refined
		}
	}

	return &Result{CapabilityID: capabilityID, Candidates: all, WriteTarget: r.WriteTarget}, nil
}

// runProbe 跑单个探针。
//   - batch 探针：实时路径**只读缓存，绝不内联 Run**（重活归调度器，规格 §5）。
//     缓存命中→返回；未命中或无缓存→空（标 pending，下次周期产出，不阻塞实时候选）。
//   - realtime 探针：同步执行。
func (e *Engine) runProbe(ctx context.Context, p Probe, rc *RecommendContext) []Candidate {
	if p.Kind() == ProbeBatch {
		if rc.Cache == nil {
			return nil // 无缓存：不内联跑重活
		}
		if cached, ok := rc.Cache.Get(batchCacheKey(p, rc)); ok {
			return cached
		}
		return nil // 缓存未命中
	}
	cands, err := p.Run(ctx, rc)
	if err != nil {
		return nil // 跳过出错探针
	}
	return cands
}

// batchCacheKey 约定 batch 探针缓存 key：probeID + 实体集。
// 调度器写缓存与引擎读缓存共用此函数，保 key 不漂移。
func batchCacheKey(p Probe, rc *RecommendContext) string {
	key := p.ID()
	for _, e := range rc.EntityIDs {
		key += ":" + e
	}
	return key
}

// dedupCandidates 按 (kind, payload.name) 去重，保留 confidence 更高者。
func dedupCandidates(cands []Candidate) []Candidate {
	best := map[string]int{} // dedupKey → 在 out 中的下标
	out := []Candidate{}
	for _, c := range cands {
		k := c.Kind + "|" + candidateName(c)
		if idx, ok := best[k]; ok {
			if c.Confidence > out[idx].Confidence {
				out[idx] = c
			}
			continue
		}
		best[k] = len(out)
		out = append(out, c)
	}
	return out
}

// sortCandidates 按 confidence 降序；同分按名稳定排序。
func sortCandidates(cands []Candidate) {
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Confidence != cands[j].Confidence {
			return cands[i].Confidence > cands[j].Confidence
		}
		return candidateName(cands[i]) < candidateName(cands[j])
	})
}

// candidateName 从 payload 取 name（去重/排序用）；缺失回退 ProbeID。
func candidateName(c Candidate) string {
	if c.Payload != nil {
		if n, ok := c.Payload["name"].(string); ok {
			return n
		}
	}
	return c.ProbeID
}
