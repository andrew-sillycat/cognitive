// Package changeset describes read-only hypotheses. There is deliberately no
// operation for approving a relation, adding a new endpoint or writing a fact.
package changeset

import (
	"cmp"
	"math"
)

type Kind string

const (
	Entity   Kind = "entity"
	Relation Kind = "relation"
)

// A relation with an empty property denotes the edge itself. Its only edit
// is exclusion (nil). A property edit must preserve the existing scalar type.
type Target struct {
	Kind     Kind
	ID       string
	Property string
}

type Edit struct {
	Target
	Value any
}

type Delta struct {
	Target
	Before, After any
}

func Compare(a, b Delta) int {
	return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID), cmp.Compare(a.Property, b.Property))
}

// Scalar rejects mutable values. Graph facts use int64 for integral amounts.
func Scalar(value any) bool {
	switch v := value.(type) {
	case bool, string, int64:
		return true
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Trunc(v) != v
	}
	return false
}
