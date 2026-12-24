package graphreasoning

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/cypherlite"
)

func TestNativeTopology(t *testing.T) {
	backend, version, _ := cypherlite.CypherLiteBackendInfo()
	if backend != "cypherlite" || version == "" {
		t.Fatal("missing native engine")
	}
	t.Log(backend, version)
	original := []Edge{
		{ID: "1", From: "a", To: "b", Properties: map[string]any{"amount_fen": int64(math.MaxInt64)}},
		{ID: "2", From: "a", To: "b"},
		{ID: "3", From: "b", To: "a"},
		{ID: "4", From: "b", To: "b"},
	}
	g := graph{edges: slices.Clone(original), truncated: true}
	if err := g.projectTopology(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.edges, original) || !g.truncated {
		t.Fatal("lost parallel relation, direction, self-loop or exact amount")
	}
	empty := graph{}
	if err := empty.projectTopology(t.Context()); err != nil || len(empty.edges) != 0 {
		t.Fatal("projection not isolated", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := g.projectTopology(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation", err)
	}
	t.Setenv("TMPDIR", t.TempDir()+"/missing")
	if err := g.projectTopology(t.Context()); err == nil {
		t.Fatal("silently used an alternate store")
	}
}
