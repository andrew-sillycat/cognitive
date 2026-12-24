package overlay_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
)

func build10kOverlayState(edgeCount int) (overlay.Binding, time.Time, overlay.State, []string) {
	binding := overlay.Binding{
		Tenant:      "credit",
		DataTenant:  "credit",
		Org:         "njcb-branch",
		User:        "analyst",
		CaseID:      "DD-BENCH-10K",
		ScopeDigest: "sha256:scope-10k",
		ModelDigest: "sha256:model-2.1.1",
	}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	nodeCount := max(200, edgeCount/10)
	entities := make(map[string]overlay.Record, nodeCount)
	canvas := make([]string, 0, nodeCount)
	for i := 0; i < nodeCount; i++ {
		id := fmt.Sprintf("ORG-%05d", i)
		canvas = append(canvas, id)
		entities[id] = overlay.Record{
			Type:       "Organization",
			Properties: map[string]any{"exposure_amount_fen": int64(3000000000 + i*10000)},
		}
	}
	slices.Sort(canvas)

	relations := make(map[string]overlay.Record, edgeCount)
	for i := 0; i < edgeCount; i++ {
		rid := fmt.Sprintf("REL-%05d", i)
		from := fmt.Sprintf("ORG-%05d", i%nodeCount)
		to := fmt.Sprintf("ORG-%05d", (i*7+1)%nodeCount)
		relations[rid] = overlay.Record{
			Type:       "external_guarantee",
			From:       from,
			To:         to,
			Confidence: 1.0,
			Properties: map[string]any{"amount_fen": int64(1500000000 + i)},
		}
	}
	state := overlay.State{
		Entities:  entities,
		Relations: relations,
		Boundary:  map[string][]string{"external_guarantee": {"ORG-00000"}},
	}
	return binding, at, state, canvas
}

func BenchmarkOverlay10kEdgesFreezeAndFork(b *testing.B) {
	binding, at, state, _ := build10kOverlayState(10000)
	edits := []changeset.Edit{
		{Target: changeset.Target{Kind: changeset.Entity, ID: "ORG-00001", Property: "exposure_amount_fen"}, Value: int64(2100000000)},
		{Target: changeset.Target{Kind: changeset.Relation, ID: "REL-00010"}},
		{Target: changeset.Target{Kind: changeset.Relation, ID: "REL-05000", Property: "amount_fen"}, Value: int64(900000000)},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		base, err := overlay.Freeze(binding, at, state)
		if err != nil {
			b.Fatal(err)
		}
		branch, err := base.Fork(binding, edits...)
		if err != nil || branch.ID() == "" {
			b.Fatalf("fork failed: %v", err)
		}
	}
}

func BenchmarkOverlay10kEdgesReadSelectedAndDiff(b *testing.B) {
	binding, at, state, canvas := build10kOverlayState(10000)
	base, err := overlay.Freeze(binding, at, state)
	if err != nil {
		b.Fatal(err)
	}
	branch, err := base.Fork(
		binding,
		changeset.Edit{Target: changeset.Target{Kind: changeset.Entity, ID: "ORG-00001", Property: "exposure_amount_fen"}, Value: int64(2100000000)},
		changeset.Edit{Target: changeset.Target{Kind: changeset.Relation, ID: "REL-00001"}},
	)
	if err != nil {
		b.Fatal(err)
	}
	selected := canvas[:32]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sub, err := branch.ReadSelected(binding, canvas, selected)
		if err != nil || len(sub.Entities) != 32 {
			b.Fatalf("ReadSelected failed: %v", err)
		}
		deltas, err := branch.Diff(binding)
		if err != nil || len(deltas) != 2 {
			b.Fatalf("Diff failed: %v", err)
		}
	}
}

func BenchmarkOverlayExportAndRestore(b *testing.B) {
	binding, at, state, _ := build10kOverlayState(2000)
	base, err := overlay.Freeze(binding, at, state)
	if err != nil {
		b.Fatal(err)
	}
	id := base.ID()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		raw, err := base.ExportBase(binding)
		if err != nil {
			b.Fatal(err)
		}
		restored, err := overlay.Restore(binding, id, raw)
		if err != nil || restored.ID() != id {
			b.Fatalf("Restore failed: %v", err)
		}
	}
}
