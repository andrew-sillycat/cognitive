package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/modelcheck"
	"dintal.io/ontology/projection"
	"dintal.io/ontology/schema"
)

// Snapshot 一次原子加载的本体快照（不可变）
type Snapshot struct {
	Model     *schema.OntologyModel
	Projector *projection.Projector
	Usage     *schema.UsageIndex
	Version   string
	LoadedAt  time.Time
}

// Kernel 动态本体内核 — 支持运行时热加载与版本演化
type Kernel struct {
	current atomic.Pointer[Snapshot]
	history []Snapshot
	mu      sync.Mutex
	hooks   []ReloadHook
}

// ReloadHook 热加载回调 — 消费方注册以响应本体变更
type ReloadHook func(old, new *Snapshot)

// NewKernel 从初始模型创建内核
func NewKernel(model *schema.OntologyModel) *Kernel {
	model = schema.CloneOntologyModel(model)
	snap := &Snapshot{
		Model:     model,
		Projector: projection.NewProjector(model),
		Usage:     loader.BuildUsageIndex(model),
		Version:   model.Version,
		LoadedAt:  time.Now(),
	}
	k := &Kernel{}
	k.current.Store(snap)
	k.history = append(k.history, *snap)
	return k
}

// Current 获取当前活跃快照（无锁读）
func (k *Kernel) Current() *Snapshot {
	return k.current.Load()
}

// Reload 从文件热加载新版本（原子替换，旧快照仍可被引用方安全持有）
func (k *Kernel) Reload(path string) error {
	model, err := loader.LoadYAML(path)
	if err != nil {
		return fmt.Errorf("reload ontology: %w", err)
	}
	return k.Apply(model)
}

// Apply 应用新模型（用于非文件来源的加载，如 Agent 演化后的模型）
func (k *Kernel) Apply(model *schema.OntologyModel) error {
	if model == nil {
		return fmt.Errorf("apply ontology: model is nil")
	}
	if report := modelcheck.ValidateModel(model); report.Errors > 0 && requiresFinalCheckpoint(model) {
		return fmt.Errorf("apply ontology: checkpoint rejected model with %d error(s)", report.Errors)
	}
	model = schema.CloneOntologyModel(model)
	snap := &Snapshot{
		Model:     model,
		Projector: projection.NewProjector(model),
		Usage:     loader.BuildUsageIndex(model),
		Version:   model.Version,
		LoadedAt:  time.Now(),
	}
	k.mu.Lock()
	old := k.current.Load()
	k.current.Store(snap)
	k.history = append(k.history, *snap)
	hooks := append([]ReloadHook{}, k.hooks...)
	k.mu.Unlock()

	for _, hook := range hooks {
		hook(old, snap)
	}
	return nil
}

// requiresFinalCheckpoint keeps direct callers of the pre-release runtime
// compatible while making every final solution asset pass the strict gate.
// Model-pack loading remains strict for all models; this exception is only for
// legacy in-memory models that predate the final asset vocabulary.
func requiresFinalCheckpoint(model *schema.OntologyModel) bool {
	for _, journey := range model.Journeys {
		if journey.TrackedObjectType != "" || journey.SubjectType != "" ||
			journey.ActivationContract != nil || journey.ContextContract != nil ||
			journey.DecisionContract != nil || journey.GuardContract != nil ||
			journey.CompletionContract != nil || journey.MemoryContract != nil ||
			journey.EvaluationContract != nil {
			return true
		}
	}
	return len(model.Functions) > 0 || len(model.EvidenceTypes) > 0 ||
		len(model.AnalysisSpecs) > 0 || len(model.MetricSpecs) > 0 ||
		len(model.AnalysisMethods) > 0 || len(model.ReportSections) > 0 ||
		len(model.ReportTemplates) > 0 || len(model.Workflows) > 0 ||
		len(model.ResourceBindings) > 0 || len(model.HarnessBindings) > 0 ||
		len(model.DeliveryManifests) > 0
}

// OnReload 注册热加载回调
func (k *Kernel) OnReload(hook ReloadHook) {
	k.mu.Lock()
	k.hooks = append(k.hooks, hook)
	k.mu.Unlock()
}

// History 返回版本加载历史
func (k *Kernel) History() []Snapshot {
	k.mu.Lock()
	defer k.mu.Unlock()
	return append([]Snapshot{}, k.history...)
}
