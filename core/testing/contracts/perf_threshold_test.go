package contracts_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
)

// TestPerfGate_ExactMoneyArithmeticZeroAlloc enforces hard zero-allocation
// regression thresholds on core int64 financial arithmetic.
func TestPerfGate_ExactMoneyArithmeticZeroAlloc(t *testing.T) {
	addRes := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v, err := exact.Add(3150000000, 1350000000)
			if err != nil || v != 4500000000 {
				b.Fatal(v, err)
			}
		}
	})
	if got := addRes.AllocsPerOp(); got != 0 {
		t.Fatalf("perf threshold breach: exact.Add allocated %d allocs/op (must be 0)", got)
	}

	adjRes := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v, err := scenario.Adjust(6000000000, nil, -2500)
			if err != nil || v != 4500000000 {
				b.Fatal(v, err)
			}
		}
	})
	if got := adjRes.AllocsPerOp(); got > 4 {
		t.Fatalf("perf threshold breach: scenario.Adjust allocated %d allocs/op (max 4)", got)
	}
}

// TestPerfGate_OverlaySubgraphSelectionSublinearScaling enforces that reading
// an induced 16-node subgraph from a 10,000-edge frozen Overlay branch does not
// clone all 10,000 relation property maps.
func TestPerfGate_OverlaySubgraphSelectionSublinearScaling(t *testing.T) {
	binding := overlay.Binding{
		Tenant: "credit", DataTenant: "credit", Org: "njcb", User: "analyst",
		CaseID: "DD-PERF", ScopeDigest: "sha256:scope", ModelDigest: "sha256:model",
	}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	const nodes = 500
	const edges = 10000
	entities := make(map[string]overlay.Record, nodes)
	canvas := make([]string, 0, nodes)
	for i := 0; i < nodes; i++ {
		id := fmt.Sprintf("ORG-%04d", i)
		canvas = append(canvas, id)
		entities[id] = overlay.Record{
			Type:       "Organization",
			Properties: map[string]any{"exposure_amount_fen": int64(1000000000 + i)},
		}
	}
	slices.Sort(canvas)
	relations := make(map[string]overlay.Record, edges)
	for i := 0; i < edges; i++ {
		relations[fmt.Sprintf("R-%05d", i)] = overlay.Record{
			Type:       "external_guarantee",
			From:       fmt.Sprintf("ORG-%04d", i%nodes),
			To:         fmt.Sprintf("ORG-%04d", (i*7+3)%nodes),
			Confidence: 1.0,
			Properties: map[string]any{"amount_fen": int64(500000000 + i)},
		}
	}
	base, err := overlay.Freeze(binding, at, overlay.State{Entities: entities, Relations: relations})
	if err != nil {
		t.Fatal(err)
	}
	branch, err := base.Fork(
		binding,
		changeset.Edit{Target: changeset.Target{Kind: changeset.Entity, ID: "ORG-0001", Property: "exposure_amount_fen"}, Value: int64(900000000)},
	)
	if err != nil {
		t.Fatal(err)
	}
	selected := canvas[:16]

	res := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sub, sErr := branch.ReadSelected(binding, canvas, selected)
			if sErr != nil || len(sub.Entities) != 16 {
				b.Fatal(sErr)
			}
		}
	})
	// Cloning all 10,000 edges would exceed 10,000 allocs/op; induced selection must stay <= 1,500 allocs/op.
	if got := res.AllocsPerOp(); got > 1500 {
		t.Fatalf("perf threshold breach: 16-node ReadSelected on 10k-edge overlay used %d allocs/op (max 1500)", got)
	}
	if ns := res.NsPerOp(); ns > int64(40*time.Millisecond) {
		t.Fatalf("perf threshold breach: 16-node ReadSelected took %d ns/op (max 40ms)", ns)
	}
}

// TestPerfGate_GraphwalkDenseCycleBudgetCircuitBreaker ensures dense guarantee
// clusters deterministically trip MaxSteps within bounded allocations and latency.
func TestPerfGate_GraphwalkDenseCycleBudgetCircuitBreaker(t *testing.T) {
	type arc struct{ to string }
	adj := make(map[string][]arc, 48)
	for i := 0; i < 48; i++ {
		u := fmt.Sprintf("N-%02d", i)
		for j := 1; j <= 8; j++ {
			adj[u] = append(adj[u], arc{to: fmt.Sprintf("N-%02d", (i+j)%48)})
		}
	}
	opt := graphwalk.Options{MaxHops: 4, ByNodes: true, MaxSteps: 2000, MaxResults: 32}
	ctx := context.Background()

	res := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			err := graphwalk.Cycles(ctx, adj, func(a arc) string { return a.to }, opt, func(_ []string, _ []arc) {})
			if !errors.Is(err, graphwalk.ErrLimit) {
				b.Fatalf("expected ErrLimit, got %v", err)
			}
		}
	})
	if got := res.AllocsPerOp(); got > 2000 {
		t.Fatalf("perf threshold breach: bounded cycle breaker used %d allocs/op (max 2000)", got)
	}
	if ns := res.NsPerOp(); ns > int64(25*time.Millisecond) {
		t.Fatalf("perf threshold breach: bounded cycle breaker took %d ns/op (max 25ms)", ns)
	}
}

// TestPerfGate_DerivationDAGValidationLinearBound enforces bounded allocations
// when validating a 50-step formal derivation DAG.
func TestPerfGate_DerivationDAGValidationLinearBound(t *testing.T) {
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	steps := make([]derivation.DerivationStep, 0, 50)
	for i := 0; i < 50; i++ {
		val := derivation.Value{Type: "money_fen", Text: strconv.FormatInt(1000000+int64(i), 10)}
		in := derivation.Input{Value: val, Source: "FIN-A.exposure_amount_fen"}
		if i > 0 {
			in = derivation.Input{Value: steps[i-1].Outputs["out"], From: &derivation.OutputRef{StepID: steps[i-1].ID, Port: "out"}}
		}
		steps = append(steps, derivation.DerivationStep{
			ID:      fmt.Sprintf("s-%02d", i),
			Key:     derivation.AlignmentKey{OperatorID: "op", TargetID: fmt.Sprintf("T-%02d", i), Site: "gate"},
			Version: "1.0.0",
			Status:  derivation.Evaluated,
			Inputs:  map[string]derivation.Input{"in": in},
			Outputs: map[string]derivation.Value{"out": val},
		})
	}
	rec := derivation.DerivationRecord{
		Schema: 1, RunID: "r1", Host: "action_log", Tenant: "t", DataTenant: "t",
		Org: "o", Actor: "u", Stage: "formal", AsOf: now, ExecutedAt: now,
		ScopeDigest: "sha256:s", ModelVersion: "2.1.1", Steps: steps,
	}

	res := testing.Benchmark(func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := rec.Validate(); err != nil {
				b.Fatal(err)
			}
		}
	})
	if got := res.AllocsPerOp(); got > 300 {
		t.Fatalf("perf threshold breach: 50-step derivation Validate used %d allocs/op (max 300)", got)
	}
	if ns := res.NsPerOp(); ns > int64(5*time.Millisecond) {
		t.Fatalf("perf threshold breach: 50-step derivation Validate took %d ns/op (max 5ms)", ns)
	}
}
