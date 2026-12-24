package trace

import (
	"sync"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
)

// FullQueryTrace 一次查询的完整溯源链
type FullQueryTrace struct {
	ID        string        `json:"id"`
	Question  string        `json:"question"`
	Timestamp time.Time     `json:"timestamp"`
	Duration  time.Duration `json:"duration"`
	Intent    IntentTrace   `json:"intent"`
	Plan      PlanTrace     `json:"plan"`
	Execution []StepTrace   `json:"execution"`
	Results   []ResultTrace `json:"results"`
	Answer    AnswerTrace   `json:"answer"`
	Stats     QueryStats    `json:"stats"`
	Insights  []Insight     `json:"insights"`
	LLM       *LLMAnalysis  `json:"llm,omitempty"`
}

// IntentTrace 意图识别详情
type IntentTrace struct {
	Entities    []EntityHit    `json:"entities"`
	Properties  []string       `json:"properties"`
	Relations   []string       `json:"relations"`
	Operation   string         `json:"operation"`
	Constraints map[string]any `json:"constraints"`
	Method      string         `json:"method"`
	Confidence  float64        `json:"confidence"`
	Trace       []string       `json:"trace"`
	Duration    time.Duration  `json:"duration"`
}

// EntityHit 命中的实体
type EntityHit struct {
	Type       string  `json:"type"`
	Name       string  `json:"name"`
	ID         string  `json:"id"`
	Confidence float64 `json:"confidence"`
}

// PlanTrace 查询规划详情
type PlanTrace struct {
	Steps    []PlanStepTrace `json:"steps"`
	Batches  int             `json:"batches"`
	Storages []string        `json:"storages"`
}

// PlanStepTrace 规划步骤详情
type PlanStepTrace struct {
	ID         string         `json:"id"`
	Storage    string         `json:"storage"`
	Operation  string         `json:"operation"`
	EntityType string         `json:"entityType"`
	Fields     []string       `json:"fields"`
	Filters    map[string]any `json:"filters"`
	DependsOn  []string       `json:"dependsOn"`
	OAGExpr    string         `json:"oagExpr"`
}

// StepTrace 单步执行详情
type StepTrace struct {
	StepID        string        `json:"stepId"`
	Storage       string        `json:"storage"`
	Operation     string        `json:"operation"`
	Duration      time.Duration `json:"duration"`
	ResultCount   int           `json:"resultCount"`
	FilteredCount int           `json:"filteredCount"`
	Error         string        `json:"error,omitempty"`
	CacheHit      bool          `json:"cacheHit"`
}

// ResultTrace 单条结果的溯源
type ResultTrace struct {
	EntityID   string                 `json:"entityId"`
	EntityType string                 `json:"entityType"`
	Properties map[string]any         `json:"properties"`
	Quality    string                 `json:"quality"`
	RagRef     string                 `json:"ragRef,omitempty"`
	Provenance *provenance.Provenance `json:"provenance,omitempty"`
	Mutations  []*provenance.Mutation `json:"mutations,omitempty"`
}

// QueryStats 统计摘要
type QueryStats struct {
	TotalDuration    time.Duration            `json:"totalDuration"`
	IntentDuration   time.Duration            `json:"intentDuration"`
	PlanDuration     time.Duration            `json:"planDuration"`
	ExecDuration     time.Duration            `json:"execDuration"`
	TotalEntities    int                      `json:"totalEntities"`
	FilteredEntities int                      `json:"filteredEntities"`
	ReturnedEntities int                      `json:"returnedEntities"`
	PropertyCoverage float64                  `json:"propertyCoverage"`
	StorageBreakdown map[string]time.Duration `json:"storageBreakdown"`
	QualityDist      map[string]int           `json:"qualityDist"`
}

// AnswerTrace 回答组装详情
type AnswerTrace struct {
	Text       string   `json:"text"`
	Template   string   `json:"template"`
	SourceRefs []string `json:"sourceRefs"`
	Confidence float64  `json:"confidence"`
}

// LLMAnalysis 外部 LLM 回填的深度分析
type LLMAnalysis struct {
	Summary     string    `json:"summary"`
	Issues      []string  `json:"issues"`
	Suggestions []string  `json:"suggestions"`
	Score       int       `json:"score"`
	AnalyzedAt  time.Time `json:"analyzedAt"`
	Model       string    `json:"model"`
}

// QueryTracer 查询链路追溯器
type QueryTracer struct {
	mu     sync.RWMutex
	traces []FullQueryTrace
}

func NewQueryTracer() *QueryTracer {
	return &QueryTracer{}
}

func (t *QueryTracer) Record(trace FullQueryTrace) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.traces = append(t.traces, trace)
}

func (t *QueryTracer) List() []FullQueryTrace {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]FullQueryTrace{}, t.traces...)
}

func (t *QueryTracer) Get(id string) *FullQueryTrace {
	t.mu.RLock()
	defer t.mu.RUnlock()
	for i := range t.traces {
		if t.traces[i].ID == id {
			return &t.traces[i]
		}
	}
	return nil
}

func (t *QueryTracer) Last() *FullQueryTrace {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if len(t.traces) == 0 {
		return nil
	}
	return &t.traces[len(t.traces)-1]
}

// SetLLMAnalysis 回填外部 LLM 分析结果
func (t *QueryTracer) SetLLMAnalysis(id string, analysis *LLMAnalysis) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := range t.traces {
		if t.traces[i].ID == id {
			t.traces[i].LLM = analysis
			return true
		}
	}
	return false
}
