package fact_test

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestPinnedReplacement(t *testing.T) {
	k := fact.Field{Type: "Candidate", ID: "A", Property: "status"}
	n := fact.Field{Type: "Candidate", ID: "C", Property: "status"}
	a := fact.Cell{Value: "accepted", Digest: "old", Evidence: "original", Dimension: "2025:income"}
	c := fact.Cell{Value: "pending", Digest: "new", Evidence: "revision", Dimension: "2025:income"}
	scope := fact.Scope{Tenant: "t", Namespace: "host", ID: "case"}
	accept := schema.AcceptanceDef{Accepted: "accepted", Superseded: "superseded"}
	old := map[fact.Field]fact.Cell{k: a, n: c}
	before, err := fact.Freeze(scope, old)
	if err != nil {
		t.Fatal(err)
	}
	a.Value, c.Value, c.Replaces = "superseded", "accepted", "A"
	check := func(s fact.Scope, prior, next fact.Cell) error {
		// Reusing the host's projection must not rewrite the frozen before image.
		old[k], old[n] = prior, next
		after, err := fact.Freeze(s, old)
		if err != nil {
			return err
		}
		return fact.VerifyAcceptance(before, after, "Candidate", "status", accept)
	}
	if err := check(scope, a, c); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"scope", "evidence", "digest", "dimension", "missing", "wrong"} {
		s, prior, next := scope, a, c
		switch bad {
		case "scope":
			s.ID = "other"
		case "evidence":
			prior.Evidence = "other"
		case "digest":
			prior.Digest = "other"
		case "dimension":
			next.Dimension = "2024:income"
		case "missing":
			next.Replaces = ""
		case "wrong":
			next.Replaces = "B"
		}
		if check(s, prior, next) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
