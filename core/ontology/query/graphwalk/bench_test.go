package graphwalk_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
)

func BenchmarkCyclesMutualGuaranteeRing(b *testing.B) {
	type edge struct{ to string }
	adj := make(map[string][]edge, 500)
	for i := 0; i < 500; i++ {
		u := fmt.Sprintf("ORG-%04d", i)
		v := fmt.Sprintf("ORG-%04d", (i+1)%500)
		// Chain broken every 25 nodes plus embedded 2-hop and 3-hop mutual guarantee rings.
		if i%25 != 24 {
			adj[u] = append(adj[u], edge{to: v})
		}
		if i%50 == 0 {
			adj[v] = append(adj[v], edge{to: u})
		}
		if i%100 == 10 {
			w := fmt.Sprintf("ORG-%04d", i+2)
			adj[w] = append(adj[w], edge{to: u})
		}
	}
	ctx := b.Context()
	opt := graphwalk.Options{MaxHops: 4, ByNodes: true}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		found := 0
		err := graphwalk.Cycles(ctx, adj, func(e edge) string { return e.to }, opt, func(_ []string, _ []edge) {
			found++
		})
		if err != nil || found != 15 {
			b.Fatalf("expected 15 embedded mutual rings, got %d (%v)", found, err)
		}
	}
}

func BenchmarkCyclesDenseClusterBounded(b *testing.B) {
	type edge struct{ to string }
	adj := make(map[string][]edge, 48)
	for i := 0; i < 48; i++ {
		u := fmt.Sprintf("N-%02d", i)
		for j := 1; j <= 8; j++ {
			v := fmt.Sprintf("N-%02d", (i+j)%48)
			adj[u] = append(adj[u], edge{to: v})
		}
	}
	ctx := b.Context()
	opt := graphwalk.Options{MaxHops: 4, ByNodes: true, MaxSteps: 4000, MaxResults: 64}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := graphwalk.Cycles(ctx, adj, func(e edge) string { return e.to }, opt, func(_ []string, _ []edge) {})
		if !errors.Is(err, graphwalk.ErrLimit) {
			b.Fatalf("expected bounded circuit breaker ErrLimit, got %v", err)
		}
	}
}

func BenchmarkPathsBoundedMultiHop(b *testing.B) {
	adj := make(map[string][]graphwalk.Arc, 200)
	for i := 0; i < 200; i++ {
		u := fmt.Sprintf("E-%03d", i)
		for k := 1; k <= 4; k++ {
			v := fmt.Sprintf("E-%03d", (i+k)%200)
			adj[u] = append(adj[u], graphwalk.Arc{
				ID:   fmt.Sprintf("REL-%03d-%d", i, k),
				Next: v,
			})
		}
	}
	steps := []graphwalk.Step{{}, {}, {}}
	expand := func(_ context.Context, _ int, id string) ([]graphwalk.Arc, bool, error) {
		return adj[id], false, nil
	}
	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		paths, _, _, err := graphwalk.Paths(ctx, []string{"E-000", "E-050"}, steps, 128, 4, expand)
		if err != nil || len(paths) != 128 {
			b.Fatalf("unexpected paths count %d (%v)", len(paths), err)
		}
	}
}
