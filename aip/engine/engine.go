package engine

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/aip/intent"
	"dintal.io/harvest/aip/intent/planner"
	"dintal.io/harvest/aip/kmclient"
	"dintal.io/harvest/aip/trace"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

// ensure interface compliance
var _ planner.OntologyAccessor = (*ontologyAccessor)(nil)

// Engine 端到端编排引擎：本体演化 → 采集 → 查询 → 溯源
type Engine struct {
	mu          sync.Mutex
	kernel      *runtime.Kernel
	evolver     *runtime.Evolver
	router      *intent.Router
	synonym     *intent.SynonymIndex
	planner     *planner.Planner
	store       Registry
	km          km.KMClient
	ragKBID     string
	ontTrace    *trace.OntologyTracer
	qTrace      *trace.QueryTracer
	seq         int
	trigger     ReviewTrigger
	reviewQueue ReviewAssigneeReader
	tracker     provenance.Tracker
}

// Registry 实体存储接口（engine 不直接操作数据库）
type Registry interface {
	Put(ctx context.Context, e *registry.Entity) error
	Query(ctx context.Context, f registry.EntityFilter) ([]*registry.Entity, error)
}

// ReviewTrigger 审核任务提交窄接口（*review.Trigger 自动满足；engine 不依赖 fde 具体类型）
type ReviewTrigger interface {
	Submit(entityID, entityType, taskID string) error
}

// ReviewAssigneeReader 审核任务受理人读取窄接口（装配层用适配器满足；engine 不依赖 fde 具体类型）
// AssigneeOf 的 ok 表示“任务存在”，与原 Get 非 nil 语义一致；受理人为空字符串也算存在。
type ReviewAssigneeReader interface {
	AssigneeOf(taskID string) (string, bool)
}

type Config struct {
	Model   *schema.OntologyModel
	Store   Registry
	KM      km.KMClient
	RagKBID string
}

func New(cfg Config) *Engine {
	kernel := runtime.NewKernel(cfg.Model)
	synonym := intent.BuildSynonymIndex(cfg.Model)
	router := intent.NewRouter(synonym, nil, nil)
	accessor := &ontologyAccessor{kernel: kernel}
	p := planner.NewPlanner(accessor)

	return &Engine{
		kernel:   kernel,
		evolver:  runtime.NewEvolver(kernel),
		router:   router,
		synonym:  synonym,
		planner:  p,
		store:    cfg.Store,
		km:       cfg.KM,
		ragKBID:  cfg.RagKBID,
		ontTrace: trace.NewOntologyTracer(),
		qTrace:   trace.NewQueryTracer(),
	}
}

func (e *Engine) OntologyTracer() *trace.OntologyTracer { return e.ontTrace }
func (e *Engine) QueryTracer() *trace.QueryTracer       { return e.qTrace }
func (e *Engine) Kernel() *runtime.Kernel               { return e.kernel }
func (e *Engine) Router() *intent.Router                { return e.router }

// EvolveRequest 本体演化请求
type EvolveRequest struct {
	EntityType string
	Field      string
	FieldType  string
	FieldDesc  string
	Reason     string
	Actor      string
}

// TraceDiff 两次查询溯源的差异
type TraceDiff struct {
	TraceA        *trace.FullQueryTrace  `json:"traceA"`
	TraceB        *trace.FullQueryTrace  `json:"traceB"`
	OntologyDiff  []trace.OntologyChange `json:"ontologyDiff"`
	NewProperties []string               `json:"newProperties"`
	NewEntities   []string               `json:"newEntities"`
	ResultDiff    ResultDiff             `json:"resultDiff"`
}

type ResultDiff struct {
	AddedFields   []string `json:"addedFields"`
	RemovedFields []string `json:"removedFields"`
	CountBefore   int      `json:"countBefore"`
	CountAfter    int      `json:"countAfter"`
}

// Query 执行查询：意图识别 → 规划 → 执行 → 回答组装 → 溯源记录
func (e *Engine) Query(ctx context.Context, question string) *trace.FullQueryTrace {
	e.mu.Lock()
	e.seq++
	traceID := fmt.Sprintf("qt-%03d", e.seq)
	e.mu.Unlock()

	start := time.Now()
	snap := e.kernel.Current()

	// ① 意图识别
	intentStart := time.Now()
	result := e.router.Route(question)
	intentDur := time.Since(intentStart)

	intentTrace := trace.IntentTrace{
		Operation:   result.Operation,
		Properties:  result.Properties,
		Constraints: result.Constraints,
		Method:      result.ResolvedBy,
		Confidence:  result.Confidence,
		Trace:       result.Trace,
		Duration:    intentDur,
	}
	for _, ent := range result.Entities {
		intentTrace.Entities = append(intentTrace.Entities, trace.EntityHit{
			Type: ent.Type, Name: ent.Name, ID: ent.ID, Confidence: ent.Confidence,
		})
	}
	if result.Relation != "" {
		intentTrace.Relations = []string{result.Relation}
	}

	// ② 查询规划
	planStart := time.Now()
	plan := e.planner.Plan(result)
	planDur := time.Since(planStart)

	planTrace := trace.PlanTrace{Batches: len(plan.Batches())}
	storageSet := map[string]bool{}
	for _, step := range plan.Steps {
		storageSet[step.Storage] = true
		planTrace.Steps = append(planTrace.Steps, trace.PlanStepTrace{
			ID: step.ID, Storage: step.Storage, Operation: step.Operation,
			EntityType: step.EntityType, Fields: step.Fields,
			Filters: step.Filters, DependsOn: step.DependsOn,
			OAGExpr: trace.FormatOAG(step),
		})
	}
	for s := range storageSet {
		planTrace.Storages = append(planTrace.Storages, s)
	}

	// ③ 执行
	execStart := time.Now()
	var execTraces []trace.StepTrace
	var results []trace.ResultTrace
	storageBreakdown := map[string]time.Duration{}

	for _, step := range plan.Steps {
		stepStart := time.Now()
		st := trace.StepTrace{StepID: step.ID, Storage: step.Storage, Operation: step.Operation}

		switch step.Storage {
		case "registry":
			entities := e.executeRegistry(ctx, step)
			st.ResultCount = len(entities)
			for _, ent := range entities {
				props := make(map[string]any, len(ent.Props))
				for k, v := range ent.Props {
					props[k] = v
				}
				results = append(results, trace.ResultTrace{
					EntityID: ent.ID, EntityType: ent.EntityType,
					Properties: props, Quality: string(ent.LifecycleState),
				})
			}
		case "ragflow":
			chunks := e.executeRAG(step)
			st.ResultCount = len(chunks)
			for _, c := range chunks {
				results = append(results, trace.ResultTrace{
					EntityID: c.DocID, EntityType: "rag_chunk",
					Properties: map[string]any{"content": c.Content, "score": c.Score},
					RagRef:     c.DocName,
				})
			}
		}

		st.Duration = time.Since(stepStart)
		storageBreakdown[step.Storage] += st.Duration
		execTraces = append(execTraces, st)
	}
	execDur := time.Since(execStart)

	// ④ 回答组装
	answer := e.assembleAnswer(question, result, results)

	// ⑤ 统计
	totalDur := time.Since(start)
	qualityDist := map[string]int{}
	for _, r := range results {
		qualityDist[r.Quality]++
	}

	ft := trace.FullQueryTrace{
		ID: traceID, Question: question,
		Timestamp: start, Duration: totalDur,
		Intent: intentTrace, Plan: planTrace,
		Execution: execTraces, Results: results,
		Answer: answer,
		Stats: trace.QueryStats{
			TotalDuration: totalDur, IntentDuration: intentDur,
			PlanDuration: planDur, ExecDuration: execDur,
			TotalEntities: len(results), ReturnedEntities: len(results),
			StorageBreakdown: storageBreakdown, QualityDist: qualityDist,
		},
	}
	ft.Stats.PropertyCoverage = e.calcCoverage(result, results)
	ft.Insights = trace.Analyze(ft)

	// 记录本体版本到 trace metadata
	_ = snap.Version

	e.qTrace.Record(ft)
	return &ft
}

// Evolve 本体演化：评估 → 应用 → 重建索引 → 自动采集 → 记录溯源
func (e *Engine) Evolve(ctx context.Context, req EvolveRequest) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	snap := e.kernel.Current()
	versionFrom := snap.Version

	// 构造演化请求
	evoReq := &runtime.EvolutionRequest{
		ID:         fmt.Sprintf("evo-%d", e.seq+1),
		EntityType: req.EntityType,
		Field:      req.Field,
		Reason:     req.Reason,
		Proposed: runtime.ProposedChange{
			Type: runtime.ChangeAddProperty,
			NewValue: schema.PropertyDef{
				Type:        req.FieldType,
				Description: req.FieldDesc,
				Validation:  &schema.ValidationDef{Plasticity: schema.PlasticityElastic},
			},
		},
	}

	// 评估
	result := e.evolver.Evaluate(evoReq)
	if result.Verdict == runtime.VerdictRejected {
		return fmt.Errorf("evolution rejected: %s", result.Reason)
	}
	// firm → 自动批准（引擎内部演化视为已审批）
	if result.Verdict == runtime.VerdictPending {
		result.Verdict = runtime.VerdictApproved
		result.Reason = "auto-approved by engine (internal evolution)"
	}

	// 递增版本号
	snap.Model.Version = bumpVersion(snap.Model.Version)

	// 应用变更
	if err := e.evolver.ApplyApproved(result); err != nil {
		return fmt.Errorf("apply evolution: %w", err)
	}

	// 新版本号
	newSnap := e.kernel.Current()
	versionTo := newSnap.Version

	// 记录本体变更溯源
	e.ontTrace.RecordFromEvolution(result, versionFrom, versionTo, req.Actor)

	// 重建 SynonymIndex（新属性可被意图识别命中）
	newSynonym := intent.BuildSynonymIndex(newSnap.Model)
	newSynonym.CompileIfDirty()
	e.synonym = newSynonym
	e.router.Synonym = newSynonym

	// 重建 Planner（新本体元数据）
	accessor := &ontologyAccessor{kernel: e.kernel}
	e.planner = planner.NewPlanner(accessor)

	// 自动采集编排：将新属性数据上传到 RAG
	if e.km != nil && e.ragKBID != "" {
		e.autoCollect(ctx, req)
	}

	return nil
}

// Compare 对比两次查询溯源的差异
func (e *Engine) Compare(traceIDA, traceIDB string) *TraceDiff {
	a := e.qTrace.Get(traceIDA)
	b := e.qTrace.Get(traceIDB)
	if a == nil || b == nil {
		return nil
	}

	diff := &TraceDiff{TraceA: a, TraceB: b}

	// 本体变更：两次查询之间发生的演化
	for _, c := range e.ontTrace.List() {
		if c.AppliedAt.After(a.Timestamp) && !c.AppliedAt.After(b.Timestamp) {
			diff.OntologyDiff = append(diff.OntologyDiff, c)
		}
	}

	// 新命中的属性
	propsA := map[string]bool{}
	for _, p := range a.Intent.Properties {
		propsA[p] = true
	}
	for _, p := range b.Intent.Properties {
		if !propsA[p] {
			diff.NewProperties = append(diff.NewProperties, p)
		}
	}

	// 结果差异
	fieldsA := collectFields(a.Results)
	fieldsB := collectFields(b.Results)
	for f := range fieldsB {
		if !fieldsA[f] {
			diff.ResultDiff.AddedFields = append(diff.ResultDiff.AddedFields, f)
		}
	}
	for f := range fieldsA {
		if !fieldsB[f] {
			diff.ResultDiff.RemovedFields = append(diff.ResultDiff.RemovedFields, f)
		}
	}
	diff.ResultDiff.CountBefore = len(a.Results)
	diff.ResultDiff.CountAfter = len(b.Results)

	return diff
}

// --- 内部方法 ---

func (e *Engine) executeRegistry(ctx context.Context, step planner.QueryStep) []*registry.Entity {
	if e.store == nil {
		return nil
	}
	filter := registry.EntityFilter{EntityType: step.EntityType, Limit: step.Limit}
	entities, err := e.store.Query(ctx, filter)
	if err != nil {
		return nil
	}
	// 按约束过滤
	var matched []*registry.Entity
	for _, ent := range entities {
		if matchConstraints(ent, step.Filters) {
			matched = append(matched, ent)
		}
	}
	return matched
}

func (e *Engine) executeRAG(step planner.QueryStep) []km.RetrievalChunk {
	if e.km == nil {
		return nil
	}
	topK := step.TopK
	if topK == 0 {
		topK = 5
	}
	chunks, err := e.km.Retrieval(step.QueryText, e.ragKBID, topK)
	if err != nil {
		return nil
	}
	return chunks
}

func (e *Engine) assembleAnswer(question string, intent *intent.Intent, results []trace.ResultTrace) trace.AnswerTrace {
	if len(results) == 0 {
		return trace.AnswerTrace{
			Text:       fmt.Sprintf("未找到与「%s」相关的数据", question),
			Confidence: 0.3,
		}
	}

	var refs []string
	var parts []string
	for _, r := range results {
		if r.EntityType == "rag_chunk" {
			continue
		}
		refs = append(refs, r.EntityID)
		desc := fmt.Sprintf("%s", r.EntityID)
		for k, v := range r.Properties {
			if contains(intent.Properties, k) {
				desc += fmt.Sprintf(" %s=%v", k, v)
			}
		}
		parts = append(parts, desc)
	}

	text := strings.Join(parts, "; ")
	if text == "" {
		text = fmt.Sprintf("找到 %d 条相关记录", len(results))
	}

	return trace.AnswerTrace{
		Text:       text,
		SourceRefs: refs,
		Confidence: intent.Confidence,
	}
}

func (e *Engine) autoCollect(ctx context.Context, req EvolveRequest) {
	content := fmt.Sprintf("%s.%s: %s (%s)", req.EntityType, req.Field, req.FieldDesc, req.FieldType)
	filename := fmt.Sprintf("auto_collect_%s_%s.txt", req.EntityType, req.Field)
	_, _ = e.km.UploadDocument(e.ragKBID, req.Field, []byte(content), filename)
}

func (e *Engine) calcCoverage(intent *intent.Intent, results []trace.ResultTrace) float64 {
	if len(intent.Properties) == 0 || len(results) == 0 {
		return 0
	}
	hit := 0
	for _, p := range intent.Properties {
		for _, r := range results {
			if _, ok := r.Properties[p]; ok {
				hit++
				break
			}
		}
	}
	return float64(hit) / float64(len(intent.Properties))
}

// --- 辅助 ---

func matchConstraints(ent *registry.Entity, filters map[string]any) bool {
	if len(filters) == 0 {
		return true
	}
	for k, v := range filters {
		if ev, ok := ent.Props[k]; ok {
			if fmt.Sprintf("%v", ev) != fmt.Sprintf("%v", v) {
				return false
			}
		}
	}
	return true
}

func collectFields(results []trace.ResultTrace) map[string]bool {
	m := map[string]bool{}
	for _, r := range results {
		for k := range r.Properties {
			m[k] = true
		}
	}
	return m
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func bumpVersion(v string) string {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return v + ".1"
	}
	minor := 0
	fmt.Sscanf(parts[len(parts)-1], "%d", &minor)
	parts[len(parts)-1] = fmt.Sprintf("%d", minor+1)
	return strings.Join(parts, ".")
}

// ontologyAccessor 实现 planner.OntologyAccessor
type ontologyAccessor struct {
	kernel *runtime.Kernel
}

func (a *ontologyAccessor) GetEntityType(name string) *schema.EntityTypeDef {
	snap := a.kernel.Current()
	if et, ok := snap.Model.EntityTypes[name]; ok {
		return &et
	}
	return nil
}

func (a *ontologyAccessor) GetProperty(entityType, propName string) *schema.PropertyDef {
	snap := a.kernel.Current()
	et, ok := snap.Model.EntityTypes[entityType]
	if !ok {
		return nil
	}
	if pd, ok := et.Properties[propName]; ok {
		return &pd
	}
	return nil
}

func (a *ontologyAccessor) GetRelation(relType string) *schema.RelationDef {
	snap := a.kernel.Current()
	for i := range snap.Model.Relations {
		if snap.Model.Relations[i].Type == relType {
			return &snap.Model.Relations[i]
		}
	}
	return nil
}
