package logicruntime

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/schema"
)

func TestMigratedValueConstraintsAndPinnedDefinitions(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	values, err := valuetypes.NewService(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []valuetypes.ValueType{{ID: "Positive", Name: "正数", Version: "1.0.0", BaseType: "double", Constraints: map[string]any{"min": float64(0)}}, {ID: "Limited", Name: "限额", Version: "1.0.0", BaseType: "double", Constraints: map[string]any{"max": float64(10)}}} {
		if _, err = values.Create(ctx, "project-source", v); err != nil {
			t.Fatal(err)
		}
	}
	source := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "double", Name: "Double", Version: "1.0.0"}, Inputs: []schema.FunctionPort{{Name: "amount", Type: "double", Required: true, ValueTypeRef: "Positive", ValueTypeVersion: "1.0.0"}}, Outputs: []schema.FunctionPort{{Name: "result", Type: "double", ValueTypeRef: "Limited", ValueTypeVersion: "1.0.0"}}}, Implementation: functions.Implementation{Kind: "expression", Source: "amount * 2"}, Revision: 1}
	d, err := logicassets.ConvertFunctionWithValues(ctx, "project-source", "project", source, values)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := store.ImportLegacy(ctx, "org", "builder", d)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{Store: store, Values: values}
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
		if len(run.Dependencies) != 2 {
			t.Fatal("value dependencies missing", run.Dependencies)
		}
	}
	var contract contract
	if err = json.Unmarshal(d.Contract, &contract); err != nil {
		t.Fatal(err)
	}
	binding := contract.ValueBindings.Inputs["amount"]
	binding.Definition.Constraints["min"] = float64(-100)
	binding.Digest = logicassets.ValueDigest(binding.Definition)
	contract.ValueBindings.Inputs["amount"] = binding
	current, err := store.GetDraft(ctx, "org", d.ID)
	if err != nil {
		t.Fatal(err)
	}
	current.Contract, _ = json.Marshal(contract)
	current, err = store.SaveDraft(ctx, "org", "builder", *current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "2.0.0", current.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "2.0.0", 1); err == nil {
		t.Fatal("forged canonical constraints activated")
	}
	active, err := store.GetActive(ctx, "org", d.ID)
	if err != nil || active.Version != "1.0.0" {
		t.Fatal("failed activation changed active", active, err)
	}
	binding = contract.ValueBindings.Inputs["amount"]
	binding.Namespace = "other-org"
	contract.ValueBindings.Inputs["amount"] = binding
	current.Contract, _ = json.Marshal(contract)
	current, err = store.SaveDraft(ctx, "org", "builder", *current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", d.ID, "builder", "3.0.0", current.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", d.ID, "3.0.0", 1); err == nil {
		t.Fatal("unauthorized type namespace activated")
	}
}
