package logicruntime

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/logicassets"
)

func TestGraphLoopsCallsAndPinnedDependencies(t *testing.T) {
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
	rt := &Runtime{Store: store}
	save := func(id, kind, contract, config string) {
		t.Helper()
		d, err := store.SaveDraft(ctx, "org", "builder", logicassets.Draft{Definition: logicassets.Definition{ID: id, Name: id, Contract: json.RawMessage(contract), Implementation: logicassets.Implementation{Kind: kind, Config: json.RawMessage(config)}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = store.SaveVersion(ctx, "org", id, "builder", "1.0.0", d.Revision); err != nil {
			t.Fatal(err)
		}
	}
	save("double", "rule", `{"inputs":[{"name":"value","type":"Number","required":true}],"output":{"name":"result","type":"Number"}}`, `{"editor":{"ruleMode":"expression","expression":"value * 2"}}`)
	graph := `{"editor":{"blockGraph":{"blocks":[{"id":"loop","kind":"loop","over":"values","itemVar":"item","bodyBlocks":[{"id":"call","kind":"logic","logicRef":"double","version":"1.0.0","arguments":{"value":"item"},"outputName":"doubled","outputType":"Number"}],"collectFrom":"doubled","outputName":"results","outputType":"Number[]"},{"id":"branch","kind":"conditional","when":{"variable":"enabled","operator":"==","value":"true"},"thenMode":"variable","elseMode":"variable","thenExit":"results","elseExit":"values","outputName":"selected","outputType":"Number[]"}],"output":{"source":"selected"}}}}`
	contract := `{"inputs":[{"name":"values","type":"Number[]","required":true},{"name":"enabled","type":"Boolean","required":true}],"output":{"name":"results","type":"Number[]"}}`
	save("batch", "orchestration", contract, graph)
	if _, err = rt.Activate(ctx, "org", "batch", "1.0.0", 0); err != nil {
		t.Fatal(err)
	}
	run, err := rt.Run(ctx, "org", "batch", "user", map[string]any{"values": []any{1, 2, 3}, "enabled": true})
	if err != nil || run.Status != "completed" {
		t.Fatal(run, err)
	}
	raw, _ := json.Marshal(run.Output)
	if string(raw) != "[2,4,6]" || len(run.Dependencies) != 1 || run.Dependencies[0].ID != "double" || run.Dependencies[0].Version != "1.0.0" {
		t.Fatalf("output/dependencies: %+v", run)
	}
	if len(run.Trace) < 7 {
		t.Fatal("missing actual node trace", run.Trace)
	}
	run, err = rt.Run(ctx, "org", "batch", "user", map[string]any{"values": []any{1, 2}, "enabled": false})
	raw, _ = json.Marshal(run.Output)
	if err != nil || string(raw) != "[1,2]" {
		t.Fatal(run, err)
	}
	// Updating the called asset's draft and active pointer does not change the pinned call.
	d, err := store.GetDraft(ctx, "org", "double")
	if err != nil {
		t.Fatal(err)
	}
	d.Implementation.Config = json.RawMessage(`{"editor":{"ruleMode":"expression","expression":"value * 100"}}`)
	d, err = store.SaveDraft(ctx, "org", "builder", *d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", "double", "builder", "2.0.0", d.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", "double", "2.0.0", 0); err != nil {
		t.Fatal(err)
	}
	run, err = rt.Run(ctx, "org", "batch", "user", map[string]any{"values": []any{3}, "enabled": true})
	raw, _ = json.Marshal(run.Output)
	if err != nil || string(raw) != "[6]" {
		t.Fatal("dependency drift", run, err)
	}
	persisted, err := store.GetRun(ctx, "org", run.ID)
	if err != nil || len(persisted.Dependencies) != 1 {
		t.Fatal("dependencies not persisted", err)
	}
	// A cycle can be stored as snapshots, but cannot be activated.
	for _, pair := range [][2]string{{"a", "b"}, {"b", "a"}} {
		config := `{"editor":{"blockGraph":{"blocks":[{"id":"call","kind":"logic","logicRef":"` + pair[1] + `","version":"1.0.0","arguments":{},"outputName":"out","outputType":"Number"}],"output":{"source":"out"}}}}`
		save(pair[0], "orchestration", `{"inputs":[],"output":{"name":"result","type":"Number"}}`, config)
	}
	if _, err = rt.Activate(ctx, "org", "a", "1.0.0", 0); err == nil {
		t.Fatal("cyclic dependency activated")
	}
	missing := `{"editor":{"blockGraph":{"blocks":[{"id":"bad","kind":"expression","expression":"future + 1","outputName":"first","outputType":"Number"}],"output":{"source":"first"}}}}`
	save("bad", "orchestration", `{"inputs":[],"output":{"name":"result","type":"Number"}}`, missing)
	if _, err = rt.Activate(ctx, "org", "bad", "1.0.0", 0); err == nil {
		t.Fatal("forward variable activated")
	}
	deps, err := rt.Dependencies(ctx, "org", "batch", "1.0.0")
	if err != nil || len(deps) != 1 || deps[0].Version != "1.0.0" {
		t.Fatal(deps, err)
	}
	if _, err = rt.Dependencies(ctx, "other", "batch", "1.0.0"); err == nil {
		t.Fatal("dependency query crossed organization boundary")
	}
	if _, err = nodeArguments(block{ArgumentsJSON: `{"value":4}`}); err == nil {
		t.Fatal("non-expression mapping accepted")
	}
	if supportedType("Number[") {
		t.Fatal("malformed array type accepted")
	}
	tooLarge := []any{}
	for i := 0; i < 10001; i++ {
		tooLarge = append(tooLarge, float64(i))
	}
	if err = boundedGraphValue(tooLarge); err == nil {
		t.Fatal("unbounded output accepted")
	}
	outer := `{"editor":{"blockGraph":{"blocks":[{"id":"batch_call","kind":"logic","logicRef":"batch","version":"1.0.0","arguments":{"values":"values","enabled":"enabled"},"outputName":"out","outputType":"Number[]"}],"output":{"source":"out"}}}}`
	save("outer", "orchestration", contract, outer)
	impact, err := rt.Impact(ctx, "org", "double", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range impact.Items {
		if item.ID == "outer" && item.Version == "1.0.0" {
			found = len(item.Path) == 3
		}
	}
	if !found {
		t.Fatal("transitive reverse impact missing", impact)
	}
	other, err := rt.Impact(ctx, "other", "double", "1.0.0")
	if err != nil || len(other.Items) != 0 {
		t.Fatal("impact crossed organization", other, err)
	}
	unrelated, err := rt.Impact(ctx, "org", "double", "9.0.0")
	if err != nil || len(unrelated.Items) != 0 {
		t.Fatal("impact ignored pinned version", unrelated, err)
	}
}
