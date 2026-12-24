package trace

import (
	"sync"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
)

// OntologyChange 本体变更记录
type OntologyChange struct {
	ID          string
	VersionFrom string
	VersionTo   string
	ChangeType  runtime.ChangeType
	EntityType  string
	Field       string
	OldValue    any
	NewValue    any
	Actor       string // "system" | "agent:导师" | "user:xxx"
	Reason      string
	AppliedAt   time.Time
}

// OntologyTracer 本体演化追溯器
type OntologyTracer struct {
	mu      sync.RWMutex
	changes []OntologyChange
}

func NewOntologyTracer() *OntologyTracer {
	return &OntologyTracer{}
}

// Record 记录一次本体变更
func (t *OntologyTracer) Record(change OntologyChange) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.changes = append(t.changes, change)
}

// RecordFromEvolution 从 EvolutionResult 自动记录
func (t *OntologyTracer) RecordFromEvolution(result *runtime.EvolutionResult, versionFrom, versionTo, actor string) {
	t.Record(OntologyChange{
		ID:          result.Request.ID,
		VersionFrom: versionFrom,
		VersionTo:   versionTo,
		ChangeType:  result.Request.Proposed.Type,
		EntityType:  result.Request.EntityType,
		Field:       result.Request.Field,
		OldValue:    result.Request.Proposed.OldValue,
		NewValue:    result.Request.Proposed.NewValue,
		Actor:       actor,
		Reason:      result.Request.Reason,
		AppliedAt:   time.Now(),
	})
}

// List 返回所有变更记录
func (t *OntologyTracer) List() []OntologyChange {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]OntologyChange{}, t.changes...)
}

// ByVersion 按目标版本过滤
func (t *OntologyTracer) ByVersion(version string) []OntologyChange {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var r []OntologyChange
	for _, c := range t.changes {
		if c.VersionTo == version {
			r = append(r, c)
		}
	}
	return r
}

// ByEntityType 按实体类型过滤
func (t *OntologyTracer) ByEntityType(entityType string) []OntologyChange {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var r []OntologyChange
	for _, c := range t.changes {
		if c.EntityType == entityType {
			r = append(r, c)
		}
	}
	return r
}
