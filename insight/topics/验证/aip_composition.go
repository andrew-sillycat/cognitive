// Standalone research check for the 2026-12-17 AIP study. Run from core.
// Uses the embedded synthetic ledger and a fresh temporary Supabase service.
// The orchestration between graph queries is Go code in this experiment.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"dintal.io/harvest/aip/logicruntime"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func main() {
	if err := verify(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func verify(ctx context.Context) error {
	root, err := os.MkdirTemp("", "aip-research-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	dsn, stop, err := testsupabase.Start(ctx)
	if err != nil {
		return err
	}
	defer stop()
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit")
	cmd.Env = append(os.Environ(), "TMPDIR="+root, "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	dir := strings.TrimSpace(string(out))
	model, err := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	if err != nil {
		return err
	}
	db, err := supabase.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	snap := snapshot.NewLive(model)
	sets, err := objectset.New(ctx, db, snap)
	if err != nil {
		return err
	}
	svc := graph.New(db, snap, sets)
	const tenant = "synthetic-credit"
	scope := graph.Scope{Tenant: tenant, DataTenant: tenant, Org: "demo", User: "research"}

	// Keep the investigation logic separate from the read-only graph fixture.
	rulesDSN, stopRules, err := testsupabase.Start(ctx)
	if err != nil {
		return err
	}
	defer stopRules()
	rules, err := supabase.Open(ctx, rulesDSN)
	if err != nil {
		return err
	}
	defer rules.Close()
	rules.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(ctx, rules)
	if err != nil {
		return err
	}
	runtime := &logicruntime.Runtime{Store: store}
	if err = checkBlocks(ctx, runtime); err != nil {
		return err
	}

	cases := []struct {
		name  string
		nodes []string
		want  measurement
	}{
		{"authorized ledger", nil, measurement{17, 3, 7300, 3, 1, true}},
		{"three-node canvas", []string{"PER-A", "ORG-A", "ASSET-A"}, measurement{3, 1, 2500, 0, 0, false}},
	}
	for _, c := range cases {
		got, err := measure(ctx, svc, scope, c.nodes)
		if err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
		run, err := runtime.Run(ctx, "research", "review_expression", scope.User, map[string]any{"cycleCount": got.DistinctCycles})
		if err != nil {
			return err
		}
		hit, ok := run.Output.(bool)
		if run.Status != "completed" || !ok {
			return fmt.Errorf("unexpected run %s: %v", run.Status, run.Output)
		}
		got.HasVisibleCycle = hit
		fmt.Printf("%s: %+v\n", c.name, got)
		if got != c.want {
			return fmt.Errorf("unexpected measurement, want %+v", c.want)
		}
	}
	return nil
}

// Hold input and output types fixed to isolate dispatch by block kind.
func checkBlocks(ctx context.Context, rt *logicruntime.Runtime) error {
	for _, kind := range []string{"expression", "llm", "search", "ontology", "function", "action"} {
		id := "review_" + kind
		config := fmt.Sprintf(`{"editor":{"blockGraph":{"blocks":[{
            "id":"compose","kind":%q,"outputName":"found","outputType":"Boolean",
            "expression":"cycleCount > 0"
        }],"output":{"source":"found"}}}}`, kind)
		d, err := rt.Store.SaveDraft(ctx, "research", "builder", logicassets.Draft{Definition: logicassets.Definition{
			ID: id, Name: id,
			Contract:       json.RawMessage(`{"inputs":[{"name":"cycleCount","type":"Number","required":true}],"output":{"name":"result","type":"Boolean"}}`),
			Implementation: logicassets.Implementation{Kind: "orchestration", Config: json.RawMessage(config)},
		}})
		if err != nil {
			return err
		}
		_, err = rt.Store.SaveVersion(ctx, "research", id, "builder", "1.0.0", d.Revision)
		if err != nil {
			return err
		}
		_, err = rt.Activate(ctx, "research", id, "1.0.0", 0)
		if kind == "expression" {
			if err != nil {
				return err
			}
			fmt.Println("expression: activated")
		} else {
			if err == nil || !strings.Contains(err.Error(), "block executor is not connected: "+kind) {
				return fmt.Errorf("activation behavior changed for %s: %v, revisit the study", kind, err)
			}
			fmt.Println(err)
		}
	}
	return nil
}

type measurement struct {
	Paths, Companies           int
	LinInManufacturingBps      int64
	MemberHits, DistinctCycles int
	HasVisibleCycle            bool
}

func measure(ctx context.Context, svc *graph.Service, sc graph.Scope, nodes []string) (measurement, error) {
	var result measurement
	if nodes != nil && len(nodes) == 0 {
		return result, fmt.Errorf("empty canvas cannot mean all objects")
	}
	query := func(q graph.QueryRequest) (*graph.QueryResponse, error) {
		q.ScopeNodeIDs = nodes
		x, err := svc.Query(ctx, sc, q)
		if err != nil {
			return nil, err
		}
		if x.Truncated || len(x.Warnings) > 0 {
			return nil, fmt.Errorf("incomplete %s: truncated=%v warnings=%v", q.Mode, x.Truncated, x.Warnings)
		}
		return x, nil
	}
	paths, err := query(graph.QueryRequest{Mode: "paths", SourceID: "PER-A", TargetID: "ASSET-A", Direction: "both", MaxHops: 3})
	if err != nil {
		return result, err
	}
	result.Paths = len(paths.Paths)
	orgs := map[string]bool{}
	for _, p := range paths.Paths {
		for _, n := range paths.Graph.Nodes {
			if n.EntityType == "Organization" && slices.Contains(p.NodeIDs, n.ID) {
				orgs[n.ID] = true
			}
		}
	}
	result.Companies = len(orgs)
	if !orgs["ORG-A"] {
		return result, fmt.Errorf("expected ORG-A in paths")
	}
	equity, err := query(graph.QueryRequest{Mode: "penetrate", Preset: "equity_penetration", TargetID: "ORG-A"})
	if err != nil {
		return result, err
	}
	if equity.Penetration == nil {
		return result, fmt.Errorf("missing equity report")
	}
	for _, h := range equity.Penetration.Holders {
		if h.HolderID == "PER-A" {
			result.LinInManufacturingBps = h.TotalBps
		}
	}
	cycles, err := query(graph.QueryRequest{Mode: "cycles", Preset: "guarantee_cycles"})
	if err != nil {
		return result, err
	}
	// Count each directed cycle in the service result once, even when several
	// path companies participate. The graph service already enumerates cycles.
	for _, c := range cycles.Cycles {
		if len(c.EdgeIDs) == 0 {
			return result, fmt.Errorf("missing cycle evidence")
		}
		hits := 0
		for id := range orgs {
			if slices.Contains(c.NodeIDs, id) {
				hits++
			}
		}
		if hits > 0 {
			result.MemberHits += hits
			result.DistinctCycles++
			fmt.Println("cycle evidence", c.NodeIDs, c.EdgeIDs)
		}
	}
	return result, nil
}
