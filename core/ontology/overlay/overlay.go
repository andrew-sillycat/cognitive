// Package overlay holds bounded, already authorized fact projections.
// Callers must obtain the current authorization and pass it on every read.
package overlay

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
)

var (
	ErrScope    = errors.New("overlay: scope or dependency mismatch")
	ErrSnapshot = errors.New("overlay: incomplete or corrupt snapshot")
	ErrEdit     = errors.New("overlay: invalid or conflicting edit")
)

// Binding contains only identifiers and trusted digests, never a grant.
// ScopeDigest covers the selected canvas revision and its authorized members.
type Binding struct {
	Tenant, DataTenant, Org, User    string
	CaseID, ScopeDigest, ModelDigest string
}

// Source is the original store's version information, not a claim that an
// underlying document was independently verified.
type Source struct {
	SchemaVersion              string
	Sequence                   int64
	ContentHash                string
	RunID                      string
	ProvenanceRefs             []int64
	EffectiveFrom, EffectiveTo string
}

type Record struct {
	Source     Source
	Type       string
	From, To   string
	Confidence float64
	Properties map[string]any
}

// BackingLink is a captured pair of eligible pointer legs. Its bridge can
// be off-canvas. It never grants access to another endpoint.
type BackingLink struct {
	Type, Bridge, From, To, SourceID, TargetID string
}
type State struct {
	// Boundary maps checked relation types to only the in-scope endpoints
	// of crossing links. Missing key means that completeness was not checked.
	Boundary map[string][]string `json:",omitempty"`
	// Only identifiers belonging to an eligible pointer link. Never store source text.
	LinkEvidence        map[string][]int64 `json:",omitempty"`
	Entities, Relations map[string]Record
	Backings            map[string]Record `json:",omitempty"`
	Links               []BackingLink     `json:",omitempty"`
}

type snapshot struct {
	Version int
	Binding Binding
	AsOf    time.Time
	Data    State
}

// Branch is persistent: forking copies only edits, never mutates the parent,
// and never needs a pointer to a database or a live model.
type Branch struct {
	base  *snapshot
	id    string
	edits map[changeset.Target]any
}

func (b *Branch) ID() string      { return b.id }
func (b *Branch) AsOf() time.Time { return b.base.AsOf }

// BackingIDs returns the original dependencies even after a branch edit
// hides a contributor. Revocation must apply to the baseline and its deltas.
func (b *Branch) BackingIDs(current Binding) ([]string, error) {
	if current != b.base.Binding {
		return nil, ErrScope
	}
	return slices.Sorted(maps.Keys(b.base.Data.Backings)), nil
}

func digest(raw []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(raw)) }

func Freeze(binding Binding, at time.Time, data State) (*Branch, error) {
	if at.IsZero() || len(data.Entities) == 0 || data.Relations == nil {
		return nil, ErrSnapshot
	}
	for _, s := range []string{binding.Tenant, binding.DataTenant, binding.Org, binding.User, binding.ScopeDigest, binding.ModelDigest} {
		if strings.TrimSpace(s) == "" {
			return nil, ErrScope
		}
	}
	for _, group := range []struct {
		records  map[string]Record
		relation bool
	}{{data.Entities, false}, {data.Backings, false}, {data.Relations, true}} {
		for id, r := range group.records {
			if id == "" || r.Type == "" || r.Properties == nil {
				return nil, ErrSnapshot
			}
			if group.relation {
				if _, ok := data.Entities[r.From]; !ok {
					return nil, ErrSnapshot
				}
				if _, ok := data.Entities[r.To]; !ok {
					return nil, ErrSnapshot
				}
			} else if r.From != "" || r.To != "" {
				return nil, ErrSnapshot
			}
			for key, val := range r.Properties {
				if key == "" || !changeset.Scalar(val) {
					return nil, ErrSnapshot
				}
			}
		}
	}
	for _, link := range data.Links {
		if link.Type == "" || link.SourceID == "" || link.TargetID == "" || data.Backings[link.Bridge].Type == "" || data.Entities[link.From].Type == "" || data.Entities[link.To].Type == "" {
			return nil, ErrSnapshot
		}
	}
	for kind, ids := range data.Boundary {
		if kind == "" || !slices.IsSorted(ids) {
			return nil, ErrSnapshot
		}
		for _, id := range ids {
			if data.Entities[id].Type == "" {
				return nil, ErrSnapshot
			}
		}
	}
	if len(data.LinkEvidence) > 0 {
		allowed := map[string]bool{}
		for _, leg := range data.Links {
			allowed[leg.SourceID] = true
			allowed[leg.TargetID] = true
		}
		for id, ids := range data.LinkEvidence {
			if !allowed[id] || len(ids) == 0 || ids[0] <= 0 || !slices.IsSorted(ids) {
				return nil, ErrSnapshot
			}
		}
	}
	base := &snapshot{Version: 1, Binding: binding, AsOf: at.UTC(), Data: data.clone()}
	raw, err := json.Marshal(base)
	if err != nil {
		return nil, err
	}
	return &Branch{base: base, id: digest(raw), edits: map[changeset.Target]any{}}, nil
}

func (s State) clone() State {
	clone := func(rows map[string]Record) map[string]Record {
		out := make(map[string]Record, len(rows))
		for id, r := range rows {
			r.Properties = maps.Clone(r.Properties)
			r.Source.ProvenanceRefs = slices.Clone(r.Source.ProvenanceRefs)
			out[id] = r
		}
		return out
	}
	refs := maps.Clone(s.LinkEvidence)
	for id, ids := range refs {
		refs[id] = slices.Clone(ids)
	}
	boundary := maps.Clone(s.Boundary)
	for kind, ids := range boundary {
		boundary[kind] = slices.Clone(ids)
	}
	return State{Boundary: boundary, LinkEvidence: refs, Entities: clone(s.Entities), Relations: clone(s.Relations), Backings: clone(s.Backings), Links: slices.Clone(s.Links)}
}

// ExportBase excludes all branch edits. The expected ID for Restore must
// come from a separate trusted reference, not from the supplied bytes.
func (b *Branch) ExportBase(current Binding) ([]byte, error) {
	if current != b.base.Binding {
		return nil, ErrScope
	}
	return json.Marshal(b.base)
}

func Restore(current Binding, id string, raw []byte) (*Branch, error) {
	if id == "" || digest(raw) != id {
		return nil, ErrSnapshot
	}
	var saved snapshot
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	if err := dec.Decode(&saved); err != nil || saved.Version != 1 {
		return nil, ErrSnapshot
	}
	if saved.Binding != current {
		return nil, ErrScope
	}
	for _, rows := range []map[string]Record{saved.Data.Entities, saved.Data.Relations, saved.Data.Backings} {
		for _, r := range rows {
			for k, v := range r.Properties {
				if n, ok := v.(json.Number); ok {
					if i, err := n.Int64(); err == nil {
						r.Properties[k] = i
					} else if f, err := n.Float64(); err == nil {
						r.Properties[k] = f
					} else {
						return nil, ErrSnapshot
					}
				}
			}
		}
	}
	b, err := Freeze(current, saved.AsOf, saved.Data)
	if err != nil || b.id != id {
		return nil, ErrSnapshot
	}
	return b, nil
}

func (b *Branch) Read(current Binding) (State, error) {
	if current != b.base.Binding {
		return State{}, ErrScope
	}
	return b.read(b.base.Data.clone()), nil
}

// ReadSelected returns only induced rows. Authorization always binds the
// complete original canvas, including when a child requests a narrower view.
func (b *Branch) ReadSelected(current Binding, canvas, ids []string) (State, error) {
	if current != b.base.Binding || !slices.Equal(slices.Sorted(maps.Keys(b.base.Data.Entities)), canvas) {
		return State{}, ErrScope
	}
	if ids == nil {
		return b.Read(current)
	}
	data := b.base.Data
	subset := State{Entities: map[string]Record{}, Relations: map[string]Record{}, Backings: map[string]Record{}, LinkEvidence: map[string][]int64{}}
	for _, id := range ids {
		row, ok := data.Entities[id]
		if !ok {
			return State{}, ErrScope
		}
		subset.Entities[id] = row
	}
	subset.Boundary = map[string][]string{}
	for kind, anchors := range data.Boundary {
		subset.Boundary[kind] = nil
		for _, id := range anchors {
			if subset.Entities[id].Type != "" {
				subset.Boundary[kind] = append(subset.Boundary[kind], id)
			}
		}
	}
	markBoundary := func(kind, a, c string) {
		if _, checked := subset.Boundary[kind]; !checked {
			return
		}
		if subset.Entities[a].Type != "" {
			subset.Boundary[kind] = append(subset.Boundary[kind], a)
		}
		if subset.Entities[c].Type != "" {
			subset.Boundary[kind] = append(subset.Boundary[kind], c)
		}
	}
	includes := func(a, c string) bool { return subset.Entities[a].Type != "" && subset.Entities[c].Type != "" }
	for id, r := range data.Relations {
		if includes(r.From, r.To) {
			subset.Relations[id] = r
		} else if _, removed := b.edits[changeset.Target{Kind: changeset.Relation, ID: id}]; !removed {
			markBoundary(r.Type, r.From, r.To)
		}
	}
	for _, l := range data.Links {
		if !includes(l.From, l.To) {
			markBoundary(l.Type, l.From, l.To)
			continue
		}
		subset.Links = append(subset.Links, l)
		subset.Backings[l.Bridge] = data.Backings[l.Bridge]
		for _, id := range []string{l.SourceID, l.TargetID} {
			if refs := data.LinkEvidence[id]; len(refs) > 0 {
				subset.LinkEvidence[id] = refs
			}
		}
	}
	for kind, ids := range subset.Boundary {
		slices.Sort(ids)
		subset.Boundary[kind] = slices.Compact(ids)
	}
	return b.read(subset.clone()), nil
}
func (b *Branch) read(out State) State {
	for key, val := range b.edits {
		if key.Kind == changeset.Entity {
			if key.Property == "" {
				delete(out.Backings, key.ID)
				continue
			}
			if row, ok := out.Backings[key.ID]; ok {
				row.Properties[key.Property] = val
			}
			if row, ok := out.Entities[key.ID]; ok {
				row.Properties[key.Property] = val
			}
		} else if key.Property == "" {
			delete(out.Relations, key.ID)
		} else if row, ok := out.Relations[key.ID]; ok {
			row.Properties[key.Property] = val
		}
	}
	return out
}

// Fork validates the entire set before publishing a child. A repeated edit
// to the original value cancels its delta. Conflicting relation edits fail
// regardless of input order.
func (b *Branch) Fork(current Binding, edits ...changeset.Edit) (*Branch, error) {
	if current != b.base.Binding {
		return nil, ErrScope
	}
	next := maps.Clone(b.edits)
	seen := map[changeset.Target]bool{}
	for _, edit := range edits {
		k := edit.Target
		if seen[k] {
			return nil, ErrEdit
		}
		seen[k] = true
		rows := b.base.Data.Entities
		switch k.Kind {
		case changeset.Relation:
			rows = b.base.Data.Relations
		case changeset.Entity:
			if _, ok := b.base.Data.Backings[k.ID]; ok {
				rows = b.base.Data.Backings
			}
		default:
			return nil, ErrEdit
		}
		row, ok := rows[k.ID]
		if !ok {
			return nil, ErrEdit
		}
		if k.Property == "" {
			if k.Kind != changeset.Relation && b.base.Data.Backings[k.ID].Type == "" || edit.Value != nil {
				return nil, ErrEdit
			}
			next[k] = nil
			continue
		}
		before, ok := row.Properties[k.Property]
		if !ok || !changeset.Scalar(edit.Value) || reflect.TypeOf(edit.Value) != reflect.TypeOf(before) {
			return nil, ErrEdit
		}
		if edit.Value == before {
			delete(next, k)
		} else {
			next[k] = edit.Value
		}
	}
	for key := range next {
		if key.Property != "" {
			if _, removed := next[changeset.Target{Kind: key.Kind, ID: key.ID}]; removed {
				return nil, ErrEdit
			}
		}
	}
	return &Branch{base: b.base, id: b.id, edits: next}, nil
}

// Diff returns the net change from the frozen baseline. An edge exclusion
// uses a presence flag; the edge ID identifies the original evidence.
func (b *Branch) Diff(current Binding) ([]changeset.Delta, error) {
	if current != b.base.Binding {
		return nil, ErrScope
	}
	out := make([]changeset.Delta, 0, len(b.edits))
	for k, v := range b.edits {
		d := changeset.Delta{Target: k, After: v}
		switch {
		case k.Property == "":
			d.Before, d.After = true, false
		case k.Kind == changeset.Entity:
			row, ok := b.base.Data.Backings[k.ID]
			if !ok {
				row = b.base.Data.Entities[k.ID]
			}
			d.Before = row.Properties[k.Property]
		default:
			d.Before = b.base.Data.Relations[k.ID].Properties[k.Property]
		}
		out = append(out, d)
	}
	slices.SortFunc(out, changeset.Compare)
	return out, nil
}
