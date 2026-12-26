package dshcompiler

import (
	"slices"
	"testing"

	j "dintal.io/harvest/foundry/journeyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestActivationProgressiveDisclosure(t *testing.T) {
	scope := schema.JourneyOAGScope{EntityTypes: []schema.JourneyOAGEntityScope{{EntityType: "CollateralAsset", Properties: []string{"book_value_fen", "lien_rank"}}, {EntityType: "BusinessContract"}}, ExcludedProperties: []string{"CollateralAsset.book_value_fen"}, ExcludedEntityTypes: []string{"BusinessContract"}, MaterialCodes: []string{"M56"}}
	d := schema.JourneyDef{ID: "review", Status: "published", ContextBindings: []schema.JourneyContextBinding{
		{Ref: "oag_scope://case", BlockType: "oag_scope", When: schema.ConditionExpr{StageIn: []string{"collect", "review"}}, OAGScope: &scope},
		{Ref: "function://calc@1.1.0", BlockType: "tool", When: schema.ConditionExpr{All: []schema.ConditionExpr{{StageIn: []string{"review"}}, {Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M56"}}}}},
	}}
	i := j.Instance{Definition: d.ID, Stage: "collect", Release: j.Digest(d)}
	f := schema.ConditionEvaluationContext{Evidence: map[string]schema.EvidenceAvailability{}}
	build := func() j.Package {
		p, err := CompileActivationPackage(d, i, f, scope, func(ref string) (string, error) { return j.Digest(ref), nil })
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := build()
	if !slices.Equal(p.Tools, []string{"oag_evidence_explain", "oag_object_query"}) || len(p.Scope.EntityTypes) != 1 || !slices.Equal(p.Scope.EntityTypes[0].Properties, []string{"lien_rank"}) || p.PackageDigest != build().PackageDigest {
		t.Fatal(p)
	}
	i.Stage = "review"
	if len(build().Tools) != 2 {
		t.Fatal("unknown granted compute")
	}
	f.Evidence["M56"] = schema.EvidenceValid
	q := build()
	if !slices.Contains(q.Tools, "query_calc") || q.ReleaseDigest == p.ReleaseDigest || q.StateDigest == p.StateDigest || q.PackageDigest == p.PackageDigest {
		t.Fatal(q)
	}
}
