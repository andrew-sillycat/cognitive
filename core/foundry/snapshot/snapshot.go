// Package snapshot owns published ontology models: activation, atomic
// replacement, model-pack compatibility, import/export, verification and
// snapshot diffing. Other domains consume Provider rather than owning a
// second active-model store.
package snapshot

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"

	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	EngineOntologyVersion = "0.2.0"
	EngineMetamodelEpoch  = "cognitive-center-v0.2"
)

type Provider interface {
	CurrentModel() *schema.OntologyModel
}

type Live struct {
	active atomic.Pointer[release]
	mu     sync.Mutex
	db     *sql.DB
}

type release struct {
	model *schema.OntologyModel
	plan  *logobject.Plan
}

func NewLive(model *schema.OntologyModel) *Live {
	s := &Live{}
	s.active.Store(&release{model: model})
	return s
}

// NewProtected is the PostgreSQL writer's startup path. Design-only users of
// NewLive can publish host definitions without activating external writers.
func NewProtected(ctx context.Context, db *sql.DB, model *schema.OntologyModel) (*Live, error) {
	s := &Live{db: db}
	if err := s.Activate(ctx, model); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Live) Activate(ctx context.Context, model *schema.OntologyModel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	candidate := model
	if candidate == nil {
		candidate = &schema.OntologyModel{}
	}
	plan, err := logobject.Compile(candidate)
	if err != nil {
		return err
	}
	if s.db != nil {
		if err = plan.ProtectDomain(ctx, s.db, true); err != nil {
			return err
		}
	}
	s.active.Store(&release{model: model, plan: plan})
	return nil
}

func (s *Live) LogPlan(model *schema.OntologyModel) *logobject.Plan {
	r := s.active.Load()
	if r == nil || r.model != model || s.db == nil {
		return nil
	}
	return r.plan
}

func (s *Live) CurrentModel() *schema.OntologyModel {
	if r := s.active.Load(); r != nil {
		return r.model
	}
	return nil
}

func (s *Live) SetModel(model *schema.OntologyModel) error {
	return s.Activate(context.Background(), model)
}

type Static struct{ Model *schema.OntologyModel }

func (s Static) CurrentModel() *schema.OntologyModel { return s.Model }
