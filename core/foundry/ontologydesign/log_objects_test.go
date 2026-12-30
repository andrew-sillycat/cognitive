package ontologydesign

import (
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLogDraftRoundTrip(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	state := schema.HostStateDef{Enum: []string{"open", "closed"}, Initial: true, OnChange: true}
	m.HostObjectTypes = []schema.HostObjectTypeDef{{Namespace: "test", ObjectType: "Issue", Properties: map[string]schema.HostStateDef{"state": state, "other": state}}}
	live := snapshot.NewLive(m)
	s := openStore(t, ":memory:", live)
	log := schema.LogObjectTypeDef{ID: "issue_state", Version: "1", Kind: "state_transition", Source: schema.LogSource{Namespace: "test", ObjectType: "Issue", Property: "state"}, Capture: schema.LogCapture{Initial: true, OnChange: true}, ReadPolicy: "issue_read", RetentionClass: "case", Semantics: schema.LogSemantics{TerminalValues: []string{"closed"}}}
	c := Change{Kind: "log_object_type", Key: log.ID, Action: "create", LogObjectType: &log}
	change(t, s, read(t, s, "a"), c)
	d := read(t, s, "a")
	if !d.Dirty || len(d.LogObjectTypes) != 1 || len(live.CurrentModel().LogObjectTypes) != 0 {
		t.Fatal("draft lost or leaked")
	}
	body, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loader.Parse(body)
	if err != nil || !sameDefinition(got.HostObjectTypes, m.HostObjectTypes) || !sameDefinition(got.LogObjectTypes, d.LogObjectTypes) {
		t.Fatalf("export: %v", err)
	}
	out, err := s.Publish(t.Context(), "a", "", "alice", PublishRequest{Base: d.Base, Revision: d.Revision})
	if err != nil || !sameDefinition(live.CurrentModel().LogObjectTypes, d.LogObjectTypes) {
		t.Fatalf("publish: %v", err)
	}
	c.Action = "update"
	log.RetentionClass = "archive"
	reject(t, s, out.Document, c, ErrInvalid)
	log.Version = "2"
	log.Source.Property = "other"
	reject(t, s, out.Document, c, ErrInvalid)
}

func TestDomainEnumLogObjectDraftAndProjection(t *testing.T) {
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	live := snapshot.NewLive(m)
	s := openStore(t, ":memory:", live)
	doc := read(t, s, "a")

	var scopeEnums []string
	for _, e := range doc.Entities {
		if e.Key == "CreditFacility" {
			for _, p := range e.Properties {
				if p.Key == "scope" {
					scopeEnums = p.EnumValues
				}
			}
		}
	}
	if len(scopeEnums) == 0 {
		t.Fatal("expected CreditFacility.scope enum_values in design Document")
	}

	logDef := schema.LogObjectTypeDef{
		ID:         "credit_facility_scope_history",
		Version:    "1.0.0",
		Kind:       "state_transition",
		Source:     schema.LogSource{Namespace: "domain", ObjectType: "CreditFacility", Property: "scope"},
		Capture:    schema.LogCapture{Initial: false, OnChange: true},
		ReadPolicy: "credit_facility_history_read",
		Semantics:  schema.LogSemantics{TerminalValues: []string{scopeEnums[len(scopeEnums)-1]}},
	}
	doc = change(t, s, doc, Change{
		Kind:          "log_object_type",
		Key:           logDef.ID,
		Action:        "create",
		LogObjectType: &logDef,
	})
	if !doc.Dirty || len(doc.LogObjectTypes) != 1 || len(doc.PublishedLogIDs) != 0 {
		t.Fatalf("unexpected draft log projection: dirty=%v logs=%d pub=%d", doc.Dirty, len(doc.LogObjectTypes), len(doc.PublishedLogIDs))
	}

	report, err := s.Precheck(t.Context(), "a", "", doc.Base, doc.Revision)
	if err != nil {
		t.Fatalf("precheck err: %v", err)
	}
	if report.BlockingCount != 0 {
		t.Fatalf("precheck blocking=%d gates=%+v", report.BlockingCount, report.Gates)
	}

	pubOut, err := s.Publish(t.Context(), "a", "", "alice", PublishRequest{
		Base:     doc.Base,
		Revision: doc.Revision,
		Version:  "2.1.1",
	})
	if err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	if len(pubOut.Document.PublishedLogIDs) != 1 || pubOut.Document.PublishedLogIDs[0] != logDef.ID {
		t.Fatalf("expected published_log_ids=[%s], got %v", logDef.ID, pubOut.Document.PublishedLogIDs)
	}
}
