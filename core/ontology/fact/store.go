package fact

import (
	"context"
	"time"
)

type Store interface {
	Append(ctx context.Context, assertion *Assertion) error
	At(ctx context.Context, tenantID, objectRef, propertyRef string, at time.Time) (*Assertion, error)
	History(ctx context.Context, tenantID, objectRef, propertyRef string) ([]Assertion, error)
	RecordChange(ctx context.Context, change *Change) error
	Changes(ctx context.Context, factID string) ([]Change, error)
}

// StatementQuery is the storage-neutral graph slice used by Foundry. Empty
// GraphRef, Layer, SubjectRef, or PredicateRef means "any" for that field.
type StatementQuery struct {
	TenantID     string
	GraphRef     string
	Layer        Layer
	SubjectRef   string
	PredicateRef string
}

// StatementStore is the graph-aware extension implemented by storage
// adapters. Store remains the compatibility interface for legacy fact reads.
type StatementStore interface {
	Store
	QueryStatements(ctx context.Context, q StatementQuery) ([]Assertion, error)
}

type Lineage interface {
	PutSource(ctx context.Context, source *Source) error
	PutEvidence(ctx context.Context, evidence *Evidence) error
	LinkEvidence(ctx context.Context, link *EvidenceLink) error
	EvidenceForFact(ctx context.Context, tenantID, factID string) ([]Evidence, error)
	FactsForEvidence(ctx context.Context, tenantID, evidenceID string) ([]string, error)
}

type SnapshotStore interface {
	Create(ctx context.Context, snapshot *Snapshot) error
	CreateForFacts(ctx context.Context, snapshot *Snapshot, assertions []Assertion) error
	Get(ctx context.Context, tenantID, id string) (*Snapshot, error)
}
