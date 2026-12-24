package ontologydesign

import (
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func strPtr(v string) *string { return &v }

func TestTermWeakBindingAndInterfaceLifecycle(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	m := exampleModel()
	m.Interfaces = []schema.InterfaceDef{{
		Name:             "Auditable",
		Alias:            "可审计对象",
		SharedProperties: []schema.InterfacePropDef{{Name: "audit_code", Type: "string", Required: true}},
	}}
	live := snapshot.NewLive(m)
	s, err := New(t.Context(), db, live)
	if err != nil {
		t.Fatal(err)
	}

	doc := read(t, s, "a")
	if len(doc.Interfaces) != 1 || doc.Interfaces[0].Key != "Auditable" {
		t.Fatalf("expected seeded interface, got %+v", doc.Interfaces)
	}

	// 1. Retired ValueType fields must be explicitly rejected (CE-1).
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", ValueTypeRef: strPtr("UnifiedCreditCode"),
	}, ErrInvalid)
	reject(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "string", ValueTypeRef: strPtr(""), ValueTypeVersion: strPtr(""),
	}, ErrInvalid)

	// Built-in domain scalar + TermRef weak association succeeds cleanly.
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "credit_code", Label: "统一社会信用代码",
		Type: "credit_code", Required: true, TermRef: strPtr("统一社会信用代码"),
	})
	doc = change(t, s, doc, Change{
		Action: "create", Kind: "property", Owner: "Company", Key: "risk_score", Label: "风险评分",
		Type: "int", TermRef: strPtr("主体风险评分"),
	})

	var creditProp Property
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "credit_code" {
			creditProp = p
		}
	}
	if creditProp.Type != "credit_code" || creditProp.TermRef != "统一社会信用代码" {
		t.Fatalf("term_ref or built-in scalar missing from document: %+v", creditProp)
	}

	// PATCH omitting TermRef preserves existing weak binding.
	doc = change(t, s, doc, Change{
		Action: "update", Kind: "property", Owner: "Company", Key: "credit_code", Label: "信用代码",
		Type: "credit_code", Required: true, Description: "工商登记18位代码",
	})
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "credit_code" && p.TermRef != "统一社会信用代码" {
			t.Fatalf("property update wiped term_ref binding: %+v", p)
		}
	}

	// Explicit empty TermRef unbinds cleanly on risk_score.
	doc = change(t, s, doc, Change{
		Action: "update", Kind: "property", Owner: "Company", Key: "risk_score", Label: "风险评分",
		Type: "int", TermRef: strPtr(""),
	})
	for _, p := range doc.Entities[0].Properties {
		if p.Key == "risk_score" && p.TermRef != "" {
			t.Fatalf("expected risk_score term_ref unbound, got %+v", p)
		}
	}

	// 2. Interface creation (carrying SharedProperty Validation + TermRef) & Entity -> Interface binding.
	reject(t, s, doc, Change{
		Action: "create", Kind: "interface", Key: "Company", Label: "同名冲突",
		SharedProperties: []SharedProperty{{Key: "name", Type: "string", Required: true}},
	}, ErrInvalid)

	doc = change(t, s, doc, Change{
		Action: "create", Kind: "interface", Key: "SubjectEntity", Label: "受信主体", Description: "企业或自然人主体契约",
		SharedProperties: []SharedProperty{
			{Key: "display_name", Type: "string", Required: true},
			{Key: "unified_code", Type: "credit_code", TermRef: "统一社会信用代码", Required: false},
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
	if parsed.EntityTypes["Company"].Properties["credit_code"].TermRef != "统一社会信用代码" || len(parsed.Interfaces) != 1 {
		t.Fatalf("exported YAML missing term_ref or interface: %+v", parsed)
	}

	report, err := s.Precheck(t.Context(), "a", "org-1", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if report.BlockingCount != 0 {
		t.Fatalf("expected 0 precheck blockers, got %+v", report.Issues)
	}
	sawTermDiff, sawInterfaceDiff := false, false
	for _, diff := range report.Diffs {
		joined := strings.Join(diff.Details, "; ")
		if diff.Kind == "entity" && strings.Contains(joined, "统一社会信用代码") {
			sawTermDiff = true
		}
		if diff.Kind == "interface" && diff.Key == "SubjectEntity" && diff.Action == "added" {
			sawInterfaceDiff = true
		}
	}
	if !sawTermDiff || !sawInterfaceDiff {
		t.Fatalf("expected term_ref and interface diffs in precheck, got %+v", report.Diffs)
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
		live.CurrentModel().EntityTypes["Company"].Properties["credit_code"].TermRef != "统一社会信用代码" ||
		len(live.CurrentModel().Interfaces) != 1 || live.CurrentModel().Interfaces[0].Name != "SubjectEntity" {
		t.Fatalf("published live model missing cross-resource bindings: %+v", live.CurrentModel())
	}
}
