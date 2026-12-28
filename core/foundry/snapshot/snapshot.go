// Package snapshot owns published ontology models: activation, atomic
// replacement, model-pack compatibility, import/export, verification and
// snapshot diffing. Other domains consume Provider rather than owning a
// second active-model store.
package snapshot

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/andrew-sillycat/cognitive/core/ontology/action"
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
	model   *schema.OntologyModel
	plan    *logobject.Plan
	actions writerPlans
}

type writerPlans map[string]writerPlan

type writerPlan struct {
	guards *action.Plan
	rule   string
}

// The scene publisher stores its cross-object ratio rule outside model.Logic.
// Keep that one prerequisite on the locked host decision. Never substitute
// a host result for a rule actually defined in the ontology.
func compileWriter(m *schema.OntologyModel) (writerPlans, error) {
	p := writerPlans{}
	// Only actions requiring the same locked proof may share a plan.
	groups := map[string][]schema.ActionDef{}
	for _, a := range m.Actions {
		if len(a.StateTransitions) == 0 {
			continue
		}
		var rule string
		if m.GraphReasoning != nil && a.Governance.RequiresApproval {
			for _, preset := range m.GraphReasoning.Presets {
				f := preset.Finance
				if preset.Disabled || f == nil || f.ExposureEntity != a.TargetEntity || f.RatioRule == "" {
					continue
				}
				condition := f.RatioRule + " == true"
				if !slices.Contains(a.Preconditions, condition) {
					continue
				}
				if rule != "" || slices.ContainsFunc(m.Logic, func(r schema.LogicDef) bool { return r.ID == f.RatioRule }) {
					return nil, errors.New("ambiguous scene rule")
				}
				rule = f.RatioRule
				a.Preconditions = slices.DeleteFunc(slices.Clone(a.Preconditions), func(s string) bool { return s == condition })
			}
		}
		groups[rule] = append(groups[rule], a)
	}
	for rule, actions := range groups {
		writer := *m
		writer.Actions = actions
		plan, err := action.Compile(&writer, nil)
		if err != nil {
			return nil, err
		}
		for _, a := range actions {
			if _, ok := p[a.ID]; ok {
				return nil, errors.New("duplicate writer action")
			}
			p[a.ID] = writerPlan{plan, rule}
		}
	}
	return p, nil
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
	var actions writerPlans
	if s.db != nil {
		actions, err = compileWriter(candidate)
		if err != nil {
			return err
		}
		if err = plan.ProtectDomain(ctx, s.db, true); err != nil {
			return err
		}
	}
	s.active.Store(&release{model: model, plan: plan, actions: actions})
	return nil
}

func (s *Live) ActionPlan(model *schema.OntologyModel, id, matchedRule string) *action.Plan {
	r := s.active.Load()
	if r == nil || model == nil || r.model != model {
		return nil
	}
	p := r.actions
	if s.db == nil {
		// NewLive may hold design drafts. Validate on demand before a write.
		var err error
		p, err = compileWriter(model)
		if err != nil {
			return nil
		}
	}
	entry, ok := p[id]
	if !ok || entry.rule != "" && entry.rule != matchedRule {
		return nil
	}
	return entry.guards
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
