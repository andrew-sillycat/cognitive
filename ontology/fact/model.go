package fact

import "time"

// Layer identifies which part of the enterprise ontology a statement belongs
// to. TBox contains semantic definitions; ABox contains observed facts.
type Layer string

const (
	LayerTBox Layer = "tbox"
	LayerABox Layer = "abox"
)

// ValueKind describes the object term in a semantic statement.
// A ref points at another semantic node; literal is a scalar value; json is a
// structured value kept as JSON for a projection or external payload.
type ValueKind string

const (
	ValueRef     ValueKind = "ref"
	ValueLiteral ValueKind = "literal"
	ValueJSON    ValueKind = "json"
)

// Assertion is the canonical append-only semantic statement. Its legacy
// ObjectRef/PropertyRef names are retained for wire and store compatibility:
// they are the statement subject and predicate. Value is the object term.
//
// The same shape represents both TBox and ABox:
//
//	(Customer, hasProperty, CreditLevel)      layer=tbox, value_kind=ref
//	(customer-001, creditLevel, "A")          layer=abox, value_kind=literal
//
// A replacement points at the previous assertion instead of overwriting it.
type Assertion struct {
	ID            string
	TenantID      string
	GraphRef      string
	Layer         Layer
	ObjectRef     string
	PropertyRef   string
	Value         any
	ValueKind     ValueKind
	ValidFrom     time.Time
	ValidTo       *time.Time
	RecordedAt    time.Time
	SourceRefs    []string
	EvidenceRefs  []string
	Status        string
	SupersedesID  string
	ContentDigest string
}

// SubjectRef and PredicateRef make the triple meaning explicit without
// breaking existing callers that still use ObjectRef and PropertyRef.
func (a Assertion) SubjectRef() string   { return a.ObjectRef }
func (a Assertion) PredicateRef() string { return a.PropertyRef }

// Normalize fills compatibility defaults for statements created before the
// graph/layer fields were introduced. New producers should set these fields.
func (a *Assertion) Normalize() {
	if a == nil {
		return
	}
	if a.GraphRef == "" {
		a.GraphRef = "default"
	}
	if a.Layer == "" {
		a.Layer = LayerABox
	}
	if a.ValueKind == "" {
		a.ValueKind = ValueLiteral
	}
}

// Statement is the preferred semantic name. Assertion remains the exported
// compatibility name used by existing stores and callers.
type Statement = Assertion

type Change struct {
	ID           string
	FactID       string
	PreviousID   string
	Reason       string
	Actor        string
	RecordedAt   time.Time
	EvidenceRefs []string
}
