package sceneview

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSceneProjectionAndSourceIsolation(t *testing.T) {
	service, live := sampleService(t)
	ctx := t.Context()
	scope := Scope{Tenant: "empty", Org: "org"}
	catalog, err := service.Read(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	fields := []string{"appraised_value_fen", "discount_cap_bps", "lien_rank", "lease_info.has_waiver_letter", "lease_info.is_leased"}
	record := project(Record{Values: map[string]any{
		"appraised_value_fen": float64(6000000000), "discount_cap_bps": float64(7000), "lien_rank": float64(1), "lease_info.has_waiver_letter": false,
		"lease_info": map[string]any{"is_leased": true, "lessee_name": "hidden"}, "provenance": map[string]any{"lease_info.has_waiver_letter": "M78 · 承诺函未收齐", "lease_info.lessee_name": "hidden"},
	}}, fields, catalog.entity("CollateralAsset"))
	if len(record.Values) != 5 || record.Values[fields[0]] != int64(6000000000) || record.Values[fields[1]] != int64(7000) || record.Values[fields[2]] != int64(1) || record.Values[fields[3]] != false || record.Values[fields[4]] != true || len(record.EvidenceAnchors) != 1 {
		t.Fatalf("bad scalar projection: %+v", record)
	}
	change := Change{ID: "explicit", Entity: "CollateralAsset", Name: "租赁", Base: catalog.Base, Action: "publish", Source: "instances", Fields: fields}
	if _, err = service.Change(ctx, scope, change); err != nil {
		t.Fatal(err)
	}
	page, err := service.Records(ctx, scope, catalog.Base, change.ID, 1)
	if err != nil || page.Records == nil || len(page.Records) != 0 || page.Sample || page.SourceKind != "tenant_instances" {
		t.Fatalf("instance fallback: %+v %v", page, err)
	}
	change.Source, change.Revision, change.Action = "sample", 1, "save"
	if _, err = service.Change(ctx, scope, change); err != nil {
		t.Fatal(err)
	}
	page, err = service.Records(ctx, scope, catalog.Base, change.ID, 1)
	if err != nil || page.Sample {
		t.Fatalf("draft source leaked: %+v %v", page, err)
	}
	change.Source, change.Revision, change.Action = "", 2, "publish"
	change.Actions = []string{"confirm_collateral_ltv_margin"}
	if _, err = service.Change(ctx, scope, change); !errors.Is(err, ErrInvalid) {
		t.Fatalf("sample action accepted: %v", err)
	}
	change.Actions = nil
	change.Checks = []CheckSpec{{ID: "waiver", Label: "承诺函", Kind: "builtin", Ref: "lease_waiver"}}
	change.Fields = fields[:3]
	if _, err = service.Change(ctx, scope, change); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), fields[3]) || !strings.Contains(err.Error(), fields[4]) {
		t.Fatalf("missing closure: %v", err)
	}
	change.Perspectives = []Perspective{{ID: "overview", Name: "概览", Fields: fields, Links: []LinkSection{{ID: "loan", Relation: "facility_mitigation", Direction: "forward", TargetEntity: "CreditFacility", Fields: []string{"facility_id"}, Label: "融资"}}}}
	if _, err = service.Change(ctx, scope, change); err != nil {
		t.Fatal(err)
	}
	pub, err := service.Published(ctx, scope, catalog.Base, change.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	_, detail, err := pub.Detail(ctx, "DD-001", "overview")
	if err != nil || detail.Linked["loan"].Count != 1 || detail.Linked["loan"].Records[0].ID != "FAC-001" || detail.CheckResults[0].State != "blocked_missing_evidence" || detail.Record.EvidenceAnchors[fields[0]].Page != 3 {
		t.Fatalf("sample detail: %+v %v", detail, err)
	}
	candidate := schema.CloneOntologyModel(live.CurrentModel())
	candidate.Relations = slices.DeleteFunc(candidate.Relations, func(relation schema.RelationDef) bool { return relation.Type == "facility_mitigation" })
	inspection, err := service.InspectModel(ctx, scope, live.CurrentModel(), candidate)
	if err != nil || !slices.ContainsFunc(inspection, func(check ModelViewCheck) bool {
		return check.ID == change.ID && slices.Contains(check.BrokenFields, "relation:facility_mitigation")
	}) {
		t.Fatalf("missed broken link: %+v %v", inspection, err)
	}
	if _, err = service.CarryForward(ctx, scope, live.CurrentModel(), candidate); err != nil {
		t.Fatal(err)
	}
	live.SetModel(candidate)
	next, err := service.Read(ctx, scope, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := next.find(change.ID); ok {
		t.Fatal("carried incompatible relation")
	}
}

func TestSceneActionClosureAndMigration(t *testing.T) {
	service, live := sampleService(t)
	model := schema.CloneOntologyModel(live.CurrentModel())
	model.Actions = append(model.Actions, schema.ActionDef{ID: "adjust", TargetEntity: "CreditFacility", Preconditions: []string{"exposure_amount_fen > 0"}, Parameters: []schema.ActionParamDef{{Name: "margin", Type: "rate_bps"}}, Effects: []schema.ActionEffectDef{{EffectType: "update_property", Target: "CreditFacility.margin_ratio_bps", Expression: "params.margin"}}})
	live.SetModel(model)
	scope := Scope{Tenant: "tenant", Org: "org"}
	catalog, err := service.Read(t.Context(), scope, true)
	if err != nil {
		t.Fatal(err)
	}
	change := Change{ID: "adjust", Entity: "CreditFacility", Name: "保证金", Base: catalog.Base, Action: "publish", Source: "instances", Actions: []string{"adjust"}}
	for _, field := range []string{"exposure_amount_fen", "margin_ratio_bps"} {
		change.Fields = []string{field}
		if _, err = service.Change(t.Context(), scope, change); !errors.Is(err, ErrInvalid) {
			t.Fatalf("hidden property allowed: %v", err)
		}
	}
	change.Fields = []string{"exposure_amount_fen", "margin_ratio_bps"}
	if _, err = service.Change(t.Context(), scope, change); err != nil {
		t.Fatal(err)
	}
	candidate := schema.CloneOntologyModel(model)
	candidate.Actions = nil
	checks, err := service.InspectModel(t.Context(), scope, model, candidate)
	if err != nil || !slices.ContainsFunc(checks, func(check ModelViewCheck) bool {
		return check.ID == change.ID && slices.Contains(check.BrokenFields, "action:adjust")
	}) {
		t.Fatalf("missing action diagnosis: %+v %v", checks, err)
	}
}

func TestCaseRulesAndStateEdges(t *testing.T) {
	view := View{Entity: "CreditFacility", Fields: []string{"scope"}}
	entity := Entity{Key: view.Entity, AvailableChecks: []CheckOption{{Kind: "rule", Ref: "governed", Version: "1.0.0"}}}
	a := schema.ActionDef{ID: "confirm", TargetEntity: view.Entity, StateTransitions: []schema.ActionStateTransitionDef{
		{ObjectType: view.Entity, Property: "scope", From: "draft", To: "review"},
		{ObjectType: view.Entity, Property: "scope", From: "returned", To: "review"},
	}}
	model := &schema.OntologyModel{Actions: []schema.ActionDef{a}, Logic: []schema.LogicDef{{ID: "governed", Governs: []string{"confirm"}, Strength: schema.StrengthHard}}}
	plan, err := entity.action(model, view, a.ID)
	if err != nil || len(plan.gates) != 1 {
		t.Fatalf("reverse reference: %v %+v", err, plan)
	}
	model.Actions[0].AppliedLogics = []schema.AppliedLogicRef{{LogicID: "governed", Required: true}}
	plan, err = entity.action(model, view, a.ID)
	if err != nil || len(plan.gates) != 1 {
		t.Fatalf("duplicate gate: %v %+v", err, plan)
	}
	model.Logic[0].EffectiveUntil = "2000-01-01"
	plan, err = entity.action(model, view, a.ID)
	if err != nil || len(plan.gates) != 0 {
		t.Fatalf("expired gate: %v %+v", err, plan)
	}
	pub := Published{model: model}
	for _, from := range []string{"draft", "returned", "unrelated"} {
		result := pub.validate(t.Context(), Detail{Record: Record{Values: map[string]any{"scope": from}}}, plan, nil, false)
		if from == "unrelated" && result.Valid || from != "unrelated" && (!result.Valid || len(result.PlannedEdits) != 1 || result.PlannedEdits[0].Before != from) {
			t.Fatalf("transition %s: %+v", from, result)
		}
	}
	model.Logic[0].EffectiveUntil = ""
	model.Journeys = []schema.JourneyDef{{ID: "confirm"}}
	if _, err := entity.action(model, view, a.ID); err == nil {
		t.Fatal("ambiguous target allowed")
	}
	model.Journeys = nil
	if _, err := (Entity{}).action(model, view, a.ID); err == nil {
		t.Fatal("unresolved mandatory rule allowed")
	}
	for _, from := range []string{"*", "", "draft"} {
		a.StateTransitions[1].From = from
		if a.ValidateStateChanges() == nil {
			t.Fatalf("accepted ambiguous state %q", from)
		}
	}
}
