package fact

import (
	"errors"
	"iter"
	"maps"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Scope struct{ Tenant, Namespace, ID string }

type Field struct {
	Type, ID, Property string
	Relation           bool
}

// Value is the scalar's text (unquoted for strings). Pins are host-supplied
// immutable references, not the source document or its business contents.
type Cell struct {
	Value, Digest, Evidence, Dimension, Replaces, AuditRef string
}

// Surface is a frozen projection of all governed fields, including unlogged ones.
type Surface struct {
	scope Scope
	cells map[Field]Cell
}

func Freeze(scope Scope, cells map[Field]Cell) (Surface, error) {
	if scope.Tenant == "" || scope.Namespace == "" || scope.ID == "" || cells == nil {
		return Surface{}, errors.New("missing governed scope or projection")
	}
	for k := range cells {
		if k.Type == "" || k.ID == "" || k.Property == "" {
			return Surface{}, errors.New("missing governed field identity")
		}
	}
	return Surface{scope, maps.Clone(cells)}, nil
}

func (s Surface) Scope() Scope                  { return s.scope }
func (s Surface) Cells() iter.Seq2[Field, Cell] { return maps.All(s.cells) }
func (s Surface) Get(k Field) (Cell, bool)      { v, ok := s.cells[k]; return v, ok }

// VerifyAcceptance checks direct replacements, never inferring a link from
// two status changes that merely happened in the same transaction.
func VerifyAcceptance(before, after Surface, kind, property string, a schema.AcceptanceDef) error {
	if before.cells == nil || before.scope != after.scope || kind == "" || property == "" ||
		a.Accepted == "" || a.Superseded == "" || a.Accepted == a.Superseded {
		return errors.New("invalid acceptance contract or scope")
	}
	match := func(k Field) bool { return !k.Relation && k.Type == kind && k.Property == property }
	retired := map[string]string{}
	for k, old := range before.cells {
		if !match(k) || old.Value != a.Accepted && old.Value != a.Superseded {
			continue
		}
		next, ok := after.cells[k]
		if !ok || old.Digest != next.Digest || old.Evidence != next.Evidence ||
			old.Dimension != next.Dimension || old.Replaces != next.Replaces {
			return errors.New("accepted value and evidence must remain pinned")
		}
		if old.Value == a.Accepted && next.Value == a.Superseded {
			retired[k.ID] = old.Dimension
		} else if next.Value != old.Value {
			return errors.New("invalid retirement or revival")
		}
	}
	active := map[string]bool{}
	for k, next := range after.cells {
		if !match(k) {
			continue
		}
		old := before.cells[k]
		if next.Value != a.Accepted && next.Value != a.Superseded {
			if next.Replaces != "" {
				return errors.New("unaccepted replacement")
			}
			continue
		}
		if next.Digest == "" || next.Evidence == "" || next.Dimension == "" {
			return errors.New("missing value, evidence or dimension")
		}
		if next.Value == a.Superseded {
			if old.Value != a.Accepted && old.Value != a.Superseded {
				return errors.New("only accepted candidates can retire")
			}
			continue
		}
		if active[next.Dimension] {
			return errors.New("multiple accepted candidates for a dimension")
		}
		active[next.Dimension] = true
		if old.Value != a.Accepted && next.Replaces != "" {
			if retired[next.Replaces] != next.Dimension {
				return errors.New("replacement does not match retired candidate")
			}
			delete(retired, next.Replaces)
		}
	}
	if len(retired) != 0 {
		return errors.New("retired candidate lacks explicit replacement")
	}
	return nil
}
