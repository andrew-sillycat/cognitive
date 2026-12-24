package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/projection"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Snapshot 一次原子加载的本体快照（不可变）
type Snapshot struct {
	Model      *schema.OntologyModel
	Projector  *projection.Projector
	Usage      *schema.UsageIndex
	Validation *modelcheck.ModelValidationReport
	Version    string
	LoadedAt   time.Time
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
	report := modelcheck.ValidateModel(model)
	if report.Errors > 0 {
		for _, issue := range report.Issues {
			if issue.Severity == modelcheck.SeverityError {
				return fmt.Errorf("apply ontology: modelcheck rejected model with %d error(s): [%s] %s: %s",
					report.Errors, issue.Code, issue.Location, issue.Message)
			}
		}
		return fmt.Errorf("apply ontology: modelcheck rejected model with %d error(s)", report.Errors)
	}
	model = schema.CloneOntologyModel(model)
	snap := &Snapshot{
		Model:      model,
		Projector:  projection.NewProjector(model),
		Usage:      loader.BuildUsageIndex(model),
		Validation: report,
		Version:    model.Version,
		LoadedAt:   time.Now(),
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
