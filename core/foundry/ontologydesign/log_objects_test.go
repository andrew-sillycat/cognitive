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
