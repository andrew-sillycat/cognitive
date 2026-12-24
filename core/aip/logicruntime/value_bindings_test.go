package logicruntime

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestMigratedPortValidationsAndRetiredValueBindingsRejection(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	minZero := float64(0)
	maxTen := float64(10)
	source := functions.Definition{
		Spec: schema.FunctionSpec{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "double", Name: "Double", Version: "1.0.0"},
			Inputs:             []schema.FunctionPort{{Name: "amount", Type: "double", Required: true, Validation: &schema.ValidationDef{Min: &minZero}}},
			Outputs:            []schema.FunctionPort{{Name: "result", Type: "double", Validation: &schema.ValidationDef{Max: &maxTen}}},
		},
		Implementation: functions.Implementation{Kind: "expression", Source: "amount * 2"},
		Revision:       1,
	}
	d, err := logicassets.ConvertFunctionWithValidations("project-source", "project", source)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := store.ImportLegacy(ctx, "org", "builder", d)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{Store: store}
	if _, err = rt.Activate(ctx, "org", d.ID, imported.Version.Version, 0); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		input  float64
		status string
	}{{3, "completed"}, {-1, "failed"}, {6, "failed"}} {
		run, err := rt.Run(ctx, "org", d.ID, "user", map[string]any{"amount": test.input})
		if err != nil || run.Status != test.status {
			t.Fatal(test, run, err)
		}
	}

	//Retired value_bindings payload must be explicitly rejected on activation (CE-1).
	current, err := store.GetDraft(ctx, "org", d.ID)
	if err != nil {
		t.Fatal(err)
	}
	current.Contract, _ = json.Marshal(map[string]any{
		"inputs":         source.Spec.Inputs,
		"output":         source.Spec.Outputs[0],
		"value_bindings": map[string]any{"inputs": map[string]any{}},
	})
	current, err = store.SaveDraft(ctx, "org", "builder", *current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "2.0.0", current.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "2.0.0", 1); err == nil {
		t.Fatal("expected retired value_bindings contract to be rejected")
	}
}
