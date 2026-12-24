package ontologydesign

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type stubViewStore struct {
	views   []ViewSummary
	carried int
}

func (s *stubViewStore) InspectViews(_ context.Context, _, _ string, _, candidate *schema.OntologyModel) ([]ViewSummary, error) {
	out := make([]ViewSummary, 0, len(s.views))
	for _, v := range s.views {
		item := v
		item.BrokenFields = nil
		ent, ok := candidate.EntityTypes[v.Entity]
		for _, f := range v.Fields {
			top, _, _ := strings.Cut(f, ".")
			if !ok {
				item.BrokenFields = append(item.BrokenFields, f)
				continue
			}
			if _, exists := ent.Properties[top]; !exists {
				item.BrokenFields = append(item.BrokenFields, f)
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *stubViewStore) CarryForwardViews(ctx context.Context, tenant, org string, active, candidate *schema.OntologyModel) (int, error) {
	items, _ := s.InspectViews(ctx, tenant, org, active, candidate)
	n := 0
	for _, v := range items {
		if len(v.BrokenFields) == 0 {
			n++
		}
	}
	s.carried = n
	return n, nil
}

func TestEntityUsagesPrecheckAndPublish(t *testing.T) {
	m := &schema.OntologyModel{
		Domain:  "credit",
		Version: "2.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {
				Alias:          "企业",
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code":   {Type: "string", Required: true},
					"rating": {Type: "string"},
					"legacy": {Type: "string"},
				},
			},
		},
		Interfaces: []schema.InterfaceDef{{
			Name:             "SubjectParty",
			Alias:            "授信主体",
			SharedProperties: []schema.InterfacePropDef{{Name: "code", Type: "string"}},
			Implementations:  []schema.InterfaceImplDef{{EntityType: "Company", PropertyBindings: map[string]string{"code": "code"}}},
		}},
		Logic: []schema.LogicDef{{
			ID:        "rating_gate",
			Name:      "主体评级准入",
			Intent:    "主体评级需满足准入标准",
			LogicType: "validation",
			AppliesTo: "Company",
			Reads:     []string{"Company.rating"},
		}},
		Actions: []schema.ActionDef{{
			ID:           "approve_company",
			Name:         "核准主体准入",
			Description:  "核准企业主体准入状态",
			TargetEntity: "Company",
		}},
		Functions: []schema.FunctionSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "score_company", Name: "主体评分计算", Version: "1.0.0"},
			Mode:               "deterministic",
			AllowedReads:       []schema.FunctionReadScope{{ObjectType: "Company", Properties: []string{"rating"}}},
		}},
		Journeys: []schema.JourneyDef{{
			ID:                "credit_review",
			Name:              "授信尽调旅程",
			TrackedObjectType: "Company",
		}},
	}

	live := snapshot.NewLive(m)
	views := &stubViewStore{views: []ViewSummary{
		{ID: "v-keep", Name: "主体概览视图", Entity: "Company", Published: true, Fields: []string{"code", "rating"}},
		{ID: "v-break", Name: "旧字段核查视图", Entity: "Company", Published: true, Fields: []string{"code", "legacy"}},
	}}
	svc := openStore(t, ":memory:", live).WithViewStore(views)

	doc, err := svc.ReadForScope(t.Context(), "tenantA", "org1")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Entities) != 1 {
		t.Fatalf("expected 1 entity, got %d", len(doc.Entities))
	}
	kinds := []string{}
	for _, u := range doc.Entities[0].Usages {
		kinds = append(kinds, u.Kind)
	}
	for _, expected := range []string{"view", "interface", "logic", "action", "function", "journey"} {
		if !slices.Contains(kinds, expected) {
			t.Fatalf("missing usage kind %q in %v", expected, kinds)
		}
	}

	// Clean draft cannot be published.
	if _, err := svc.Publish(t.Context(), "tenantA", "org1", "alice", PublishRequest{Base: doc.Base, Revision: doc.Revision}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid when publishing clean draft, got %v", err)
	}

	// Remove unreferenced property "legacy" (which only a runtime Scene View references) and add "industry".
	doc, err = svc.ChangeForScope(t.Context(), "tenantA", "org1", "alice", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "property", Action: "delete", Owner: "Company", Key: "legacy",
	})
	if err != nil {
		t.Fatal(err)
	}
	doc, err = svc.ChangeForScope(t.Context(), "tenantA", "org1", "alice", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "property", Action: "create", Owner: "Company", Key: "industry", Label: "所属行业", Type: "string",
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := svc.Precheck(t.Context(), "tenantA", "org1", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Ready || report.BlockingCount != 0 || report.SuggestedVersion != "2.1.1" || len(report.Diffs) != 1 {
		t.Fatalf("unexpected precheck report: %+v", report)
	}
	if len(report.ViewImpacts) != 2 || report.ViewImpacts[1].Status != "impacted" || !slices.Equal(report.ViewImpacts[1].BrokenFields, []string{"legacy"}) {
		t.Fatalf("unexpected view impacts: %+v", report.ViewImpacts)
	}

	// Stale revision must return ErrConflict.
	if _, err := svc.Publish(t.Context(), "tenantA", "org1", "alice", PublishRequest{Base: doc.Base, Revision: doc.Revision - 1}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on stale revision, got %v", err)
	}

	outcome, err := svc.Publish(t.Context(), "tenantA", "org1", "alice", PublishRequest{
		Base:     doc.Base,
		Revision: doc.Revision,
		Version:  "2.2.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if outcome.PreviousVersion != "2.1.0" || outcome.Document.Version != "2.2.0" || outcome.Document.Dirty || outcome.Document.Revision != 0 {
		t.Fatalf("unexpected publish outcome: %+v", outcome.Document)
	}
	if outcome.MigratedViews != 1 || views.carried != 1 {
		t.Fatalf("expected 1 compatible view carried forward, got %d", outcome.MigratedViews)
	}
	active := live.CurrentModel()
	if active.Version != "2.2.0" {
		t.Fatalf("live snapshot version not updated: %s", active.Version)
	}
	if _, ok := active.EntityTypes["Company"].Properties["industry"]; !ok {
		t.Fatal("published property missing from active runtime model")
	}
}
