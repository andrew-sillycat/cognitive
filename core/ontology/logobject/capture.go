package logobject

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// ValueDigest and EvidenceRef are ephemeral host assertions. Neither is logged.
type State struct {
	Type, ID, Property, Value string
	ValueDigest, EvidenceRef  string
	AuditRef                  string
}
type Commit struct {
	Tenant, Actor, Ref string
	At                 time.Time
}

// Keep the original transaction-only input type so a connection pool cannot
// accidentally be passed to Begin. Capture retains SQL operations only.
type Tx interface {
	sqlutil.Executor
	Rollback() error
}
type Capture struct {
	plan   *Plan
	tx     sqlutil.Executor
	commit Commit
	scopes map[[2]string]*Scope
	closed bool
	err    error
}
type key struct{ kind, id, log string }
type Scope struct {
	owner         *Capture
	ns, id        string
	revision      int64
	before, after map[key]State
}

func (p *Plan) Begin(tx Tx, commit Commit) *Capture {
	return &Capture{plan: p, tx: tx, commit: commit, scopes: make(map[[2]string]*Scope)}
}

// Stage projects the same final pair that action.Verify checked. Call once
// per scope after the host has finished assembling its governed changes.
func (c *Capture) Stage(revision int64, before, after fact.Surface) error {
	s := before.Scope()
	if s != after.Scope() || s.Tenant != c.commit.Tenant || c.scopes[[2]string{s.Namespace, s.ID}] != nil {
		c.err = errors.New("mismatched or duplicate governed scope")
		return c.err
	}
	project := func(surface fact.Surface) []State {
		var states []State
		for k, v := range surface.Cells() {
			src := schema.LogSource{Namespace: s.Namespace, ObjectType: k.Type, Property: k.Property}
			if _, ok := c.plan.bySource[src]; k.Relation || !ok {
				continue
			}
			states = append(states, State{Type: k.Type, ID: k.ID, Property: k.Property, Value: v.Value, ValueDigest: v.Digest, EvidenceRef: v.Evidence, AuditRef: v.AuditRef})
		}
		return states
	}
	scope, err := c.Scope(s.Namespace, s.ID, func() (int64, []State, error) { return revision, project(before), nil })
	if err != nil {
		return err
	}
	return scope.Save(project(after))
}

// lock is invoked once per outer transaction and scope. The host locks/CASes
// its own row and supplies the new revision and the original projection.
func (c *Capture) Scope(ns, id string, lock func() (int64, []State, error)) (*Scope, error) {
	if c.closed || c.err != nil || !c.plan.permits(ns) || id == "" || lock == nil {
		return nil, errors.New("invalid capture scope")
	}
	k := [2]string{ns, id}
	if s := c.scopes[k]; s != nil {
		return s, nil
	}
	rev, states, err := lock()
	if err == nil && rev <= 0 {
		err = errors.New("invalid source revision")
	}
	if err != nil {
		c.err = err
		return nil, err
	}
	s := &Scope{owner: c, ns: ns, id: id, revision: rev}
	s.before, c.err = s.project(states)
	if c.err != nil {
		return nil, c.err
	}
	c.scopes[k] = s
	return s, nil
}
func (s *Scope) Revision() int64 { return s.revision }

func (s *Scope) project(states []State) (map[key]State, error) {
	out := make(map[key]State, len(states))
	p := s.owner.plan
	for _, v := range states {
		src := schema.LogSource{Namespace: s.ns, ObjectType: v.Type, Property: v.Property}
		d, ok := p.bySource[src]
		if !ok {
			continue
		}
		k := key{v.Type, v.ID, d.ID}
		cap := p.states[src]
		if _, exists := out[k]; exists || v.ID == "" || !slices.Contains(cap.Enum, v.Value) {
			return nil, fmt.Errorf("invalid or duplicate state: %s", d.ID)
		}
		if a := cap.Acceptance; a != nil && (v.Value == a.Accepted || v.Value == a.Superseded) && (v.ValueDigest == "" || v.EvidenceRef == "") {
			return nil, errors.New("accepted state requires pinned value and evidence")
		}
		out[k] = v
	}
	return out, nil
}

func (s *Scope) Save(states []State) error {
	c := s.owner
	if c.closed || c.err != nil {
		return errors.New("capture closed or failed")
	}
	s.after, c.err = s.project(states)
	return c.err
}

type change struct {
	key
	def                               schema.LogObjectTypeDef
	idLog, prev, before, after, audit string
	effective                         int64
	quality                           string
}

func (s *Scope) diffByStableIdentity() ([]change, error) {
	if s.after == nil {
		return nil, errors.New("missing final projection")
	}
	p := s.owner.plan
	for k, old := range s.before {
		next, ok := s.after[k]
		if !ok {
			return nil, errors.New("tracked instance disappeared")
		}
		a := p.states[p.byID[k.log].Source].Acceptance
		if a == nil {
			continue
		}
		if old.Value == a.Accepted || old.Value == a.Superseded {
			if old.ValueDigest != next.ValueDigest || old.EvidenceRef != next.EvidenceRef || next.Value != old.Value && !(old.Value == a.Accepted && next.Value == a.Superseded) {
				return nil, errors.New("accepted evidence and value are immutable")
			}
		}
	}
	var out []change
	retired := map[string]bool{}
	accepted := map[string]bool{}
	for k, next := range s.after {
		old, exists := s.before[k]
		d := p.byID[k.log]
		if a := p.states[d.Source].Acceptance; a != nil && old.Value != next.Value {
			if next.Value == a.Accepted {
				accepted[k.log] = true
			}
			if next.Value == a.Superseded {
				if old.Value != a.Accepted {
					return nil, errors.New("only accepted candidates may be superseded")
				}
				retired[k.log] = true
			}
		}
		if old.Value == next.Value || !exists && !d.Capture.Initial {
			continue
		}
		out = append(out, change{key: k, def: d, idLog: rand.Text(), before: old.Value, after: next.Value, audit: next.AuditRef, quality: "exact_tx", effective: s.owner.commit.At.UnixMilli()})
	}
	// Never infer which item replaces which. The host's immutable audit
	// record is the only source for such an association.
	for id := range retired {
		if !accepted[id] {
			return nil, errors.New("superseding requires a newly accepted candidate")
		}
	}
	slices.SortFunc(out, func(a, b change) int { return cmp.Or(cmp.Compare(a.log, b.log), cmp.Compare(a.id, b.id)) })
	return out, nil
}

// Flush never ends the transaction. On error the host must roll back the
// whole command, including earlier INSERT batches on SQLite.
func (c *Capture) Flush(ctx context.Context) error {
	if c.closed {
		return errors.New("capture already flushed")
	}
	c.closed = true
	if c.err != nil {
		return c.err
	}
	if c.commit.At.IsZero() || c.commit.Ref == "" || c.commit.Actor == "" || c.commit.Tenant == "" {
		return errors.New("incomplete commit context")
	}
	recorded := time.Now().UTC().UnixMilli()
	for _, k := range slices.SortedFunc(maps.Keys(c.scopes), func(a, b [2]string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) }) {
		s := c.scopes[k]
		changes, err := s.diffByStableIdentity()
		if err != nil {
			return err
		}
		for batch := range slices.Chunk(changes, 32) {
			if err = s.appendBatch(ctx, batch, recorded); err != nil {
				return err
			}
		}
	}
	return nil
}
