package ontologydesign

import (
	"database/sql"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
	_ "modernc.org/sqlite"
)

func strPtr(v string) *string { return &v }

func TestValueTypeAndInterfaceBindingLifecycle(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	vs, err := valuetypes.NewService(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	const nsA = "ns-project-a"
	const nsB = "ns-project-b"
	if _, err := vs.Create(t.Context(), nsA, valuetypes.ValueType{
		ID:          "UnifiedCreditCode",
		Version:     "1.0.0",
		Name:        "统一社会信用代码",
		BaseType:    "string",
		Constraints: map[string]any{"regex": "^[0-9A-HJ-NPQRTUWXY]{18}$"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := vs.Create(t.Context(), nsA, valuetypes.ValueType{
		ID:       "RiskScore",
		Version:  "1.0.0",
		Name:     "风险评分",
		BaseType: "integer",
	}); err != nil {
		t.Fatal(err)
	}

	m := exampleModel()
	m.Interfaces = []schema.InterfaceDef{{
		Name:             "Auditable",
		Alias:            "可审计对象",
		SharedProperties: []schema.InterfacePropDef{{Name: "audit_code", Type: "string", Required: true}},
	}}
	live := snapshot.NewLive(m)
	s, err := New(t.Context(), db, "sqlite", live)
	if err != nil {
		t.Fatal(err)
	}
	s.WithValueTypes(vs)

	doc := read(t, s, "a")
	if len(doc.Interfaces) != 1 || doc.Interfaces[0].Key != "Auditable" {
		t.Fatalf("expected seeded interface, got %+v", doc.Interfaces)
	}

	// 1. Property -> Value Type validation (missing in scope, base_type mismatch, struct incompatibility, incomplete pair).
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", ValueTypeRef: strPtr("UnifiedCreditCode"),
	}, ErrInvalid)
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", ValueTypeRef: strPtr("UnifiedCreditCode"), ValueTypeVersion: strPtr("1.0.0"),
		ValueNamespaces: []string{nsB},
	}, ErrInvalid)
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", ValueTypeRef: strPtr("RiskScore"), ValueTypeVersion: strPtr("1.0.0"),
		ValueNamespaces: []string{nsA},
	}, ErrInvalid)
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "capital", Label: "资本",
		Type: "struct", StructRef: "Money", ValueTypeRef: strPtr("RiskScore"), ValueTypeVersion: strPtr("1.0.0"),
		ValueNamespaces: []string{nsA},
	}, ErrInvalid)

	doc = change(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", Required: true, ValueTypeRef: strPtr("UnifiedCreditCode"), ValueTypeVersion: strPtr("1.0.0"),
		ValueNamespaces: []string{nsA},
	})
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "risk_score", Label: "风险评分",
		Type: "int", ValueTypeRef: strPtr("RiskScore"), ValueTypeVersion: strPtr("1.0.0"),
		ValueNamespaces: []string{nsA},
	})

	var creditProp Property
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "credit_code" {
			creditProp = p
		}
	}
	if creditProp.ValueTypeRef != "UnifiedCreditCode" || creditProp.ValueTypeVersion != "1.0.0" {
		t.Fatalf("value type binding missing from document: %+v", creditProp)
	}

	// Legacy PATCH omitting ValueTypeRef preserves existing binding.
	doc = change(t, s, doc, Change{
		Action: "update", Kind: "property", Owner: "Company", Key: "credit_code", Label: "信用代码",
		Type: "string", Required: true, Description: "工商登记18位代码",
	})
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "credit_code" && p.ValueTypeRef != "UnifiedCreditCode" {
			t.Fatalf("legacy property update wiped value type binding: %+v", p)
		}
	}

	// Explicit empty ValueTypeRef unbinds cleanly on risk_score, then re-bind.
	doc = change(t, s, doc, Change{
		Action: "update", Kind: "property", Owner: "Company", Key: "risk_score", Label: "风险评分",
		Type: "int", ValueTypeRef: strPtr(""), ValueTypeVersion: strPtr(""),
	})
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "risk_score" && p.ValueTypeRef != "" {
			t.Fatalf("expected risk_score unbound, got %+v", p)
		}
	}

	// 2. Interface creation & Entity -> Interface implementation binding.
	reject(t, s, doc, Change{
		Action: "create", Kind: "interface", Key: "Company", Label: "同名冲突",
		SharedProperties: []SharedProperty{{Key: "name", Type: "string", Required: true}},
	}, ErrInvalid)

	doc = change(t, s, doc, Change{
		Action: "create", Kind: "interface", Key: "SubjectEntity", Label: "受信主体", Description: "企业或自然人主体契约",
		SharedProperties: []SharedProperty{
			{Key: "display_name", Type: "string", Required: true},
			{Key: "unified_code", Type: "string", Required: false},
		},
	})

	// Missing required shared property binding -> rejected.
	reject(t, s, doc, Change{
		Action: "create", Kind: "entity_interface", Owner: "Company", Key: "SubjectEntity",
		PropertyBindings: map[string]string{"unified_code": "credit_code"},
	}, ErrInvalid)
	// Type mismatch (int -> string) -> rejected.
	reject(t, s, doc, Change{
		Action: "create", Kind: "entity_interface", Owner: "Company", Key: "SubjectEntity",
		PropertyBindings: map[string]string{"display_name": "risk_score"},
	}, ErrInvalid)

	// Valid entity_interface binding.
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "entity_interface", Owner: "Company", Key: "SubjectEntity",
		PropertyBindings: map[string]string{"display_name": "contact", "unified_code": "credit_code"},
	})
	if len(doc.Entities[0].Implements) != 1 || doc.Entities[0].Implements[0].Key != "SubjectEntity" ||
		doc.Entities[0].Implements[0].PropertyBindings["unified_code"] != "credit_code" {
		t.Fatalf("entity interface binding not projected: %+v", doc.Entities[0].Implements)
	}

	// Bound property and implemented interface are protected from deletion.
	reject(t, s, doc, Change{Action: "delete", Kind: "property", Owner: "Company", Key: "credit_code"}, ErrInvalid)
	reject(t, s, doc, Change{Action: "delete", Kind: "interface", Key: "SubjectEntity"}, ErrInvalid)

	// Delete the unused seeded Auditable interface and ensure reload preserves draft interfaces slice.
	doc = change(t, s, doc, Change{Action: "delete", Kind: "interface", Key: "Auditable"})
	reloaded := read(t, s, "a")
	if len(reloaded.Interfaces) != 1 || reloaded.Interfaces[0].Key != "SubjectEntity" || len(reloaded.RemovedInterfaces) != 1 || reloaded.RemovedInterfaces[0] != "Auditable" {
		t.Fatalf("unexpected reloaded interfaces: %+v removed=%+v", reloaded.Interfaces, reloaded.RemovedInterfaces)
	}

	// 3. Export YAML, Precheck diff inspection & atomic Publish.
	rawYAML, err := s.Export(t.Context(), "a", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := loader.Parse(rawYAML)
	if err != nil {
		t.Fatalf("exported YAML failed loader.Parse: %v\n%s", err, string(rawYAML))
	}
	if parsed.EntityTypes["Company"].Properties["credit_code"].ValueTypeRef != "UnifiedCreditCode" || len(parsed.Interfaces) != 1 {
		t.Fatalf("exported YAML missing value_type_ref or interface: %+v", parsed)
	}

	report, err := s.Precheck(t.Context(), "a", "org-1", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if report.BlockingCount != 0 {
		t.Fatalf("expected 0 precheck blockers, got %+v", report.Issues)
	}
	sawValueTypeDiff, sawInterfaceDiff := false, false
	for _, diff := range report.Diffs {
		joined := strings.Join(diff.Details, "; ")
		if diff.Kind == "entity" && strings.Contains(joined, "UnifiedCreditCode@1.0.0") {
			sawValueTypeDiff = true
		}
		if diff.Kind == "interface" && diff.Key == "SubjectEntity" && diff.Action == "added" {
			sawInterfaceDiff = true
		}
	}
	if !sawValueTypeDiff || !sawInterfaceDiff {
		t.Fatalf("expected value type and interface diffs in precheck, got %+v", report.Diffs)
	}

	outcome, err := s.Publish(t.Context(), "a", "org-1", "alice", PublishRequest{
		Base:     doc.Base,
		Revision: doc.Revision,
		Version:  "1.2.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Document.Dirty || live.CurrentModel().Version != "1.2.0" ||
		live.CurrentModel().EntityTypes["Company"].Properties["credit_code"].ValueTypeRef != "UnifiedCreditCode" ||
		len(live.CurrentModel().Interfaces) != 1 || live.CurrentModel().Interfaces[0].Name != "SubjectEntity" {
		t.Fatalf("published live model missing cross-resource bindings: %+v", live.CurrentModel())
	}
}
