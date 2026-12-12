package planner

import "context"

// StorageAdapter 存储适配器接口 — 各存储系统实现此接口
type StorageAdapter interface {
	Execute(ctx context.Context, step QueryStep) (*StepResult, error)
}

// StepResult 单步执行结果
type StepResult struct {
	Properties map[string]any  `json:"properties,omitempty"`
	Entities   []RelatedEntity `json:"entities,omitempty"`
	Chunks     []TextChunk     `json:"chunks,omitempty"`
	Provenance map[string]any  `json:"provenance,omitempty"`
	RawURL     string          `json:"raw_url,omitempty"`
	Stale      bool            `json:"stale,omitempty"`
}

// StorageRegistry 存储适配器注册表
type StorageRegistry struct {
	adapters map[string]StorageAdapter
}

func NewStorageRegistry() *StorageRegistry {
	return &StorageRegistry{adapters: make(map[string]StorageAdapter)}
}

func (r *StorageRegistry) Register(name string, adapter StorageAdapter) {
	r.adapters[name] = adapter
}

func (r *StorageRegistry) Get(name string) StorageAdapter {
	return r.adapters[name]
}
