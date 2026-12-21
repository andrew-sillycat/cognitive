package graphwalk

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type edge struct{ to, id string }

func TestCycleIdentityAndOwnership(t *testing.T) {
	adj := map[string][]edge{
		"A": {{"C", "ac"}},
		"B": {{"B", "self"}, {"A", "ba1"}, {"A", "ba2"}},
		"C": {{"B", "cb"}},
		"X": {{"Y", "xy"}}, "Y": {{"X", "yx"}},
	}
	for _, test := range []struct {
		opts Options
		want []string
	}{
		{Options{MaxHops: 3, Contains: "C"}, []string{"ACBA:ac,cb,ba1", "ACBA:ac,cb,ba2"}},
		{Options{MaxHops: 3, Starts: map[string]bool{"B": true, "C": true}, ByNodes: true}, []string{"BACB:ba1,ac,cb"}},
		{Options{MaxHops: 2}, []string{"XYX:xy,yx"}},
		{Options{MaxHops: 3, Starts: map[string]bool{}}, nil},
		{Options{MaxHops: 1}, nil},
	} {
		var paths [][]string
		var links [][]edge
		err := Cycles(t.Context(), adj, func(e edge) string { return e.to }, test.opts, func(nodes []string, route []edge) {
			paths = append(paths, nodes)
			links = append(links, route)
		})
		var got []string
		for i, p := range paths {
			var ids []string
			for j, e := range links[i] {
				if e.to != p[j+1] {
					t.Fatal("wrong hop", e, p)
				}
				ids = append(ids, e.id)
			}
			got = append(got, strings.Join(p, "")+":"+strings.Join(ids, ","))
		}
		if err != nil || !slices.Equal(got, test.want) {
			t.Fatalf("%+v: got %v, err %v, want %v", test.opts, got, err, test.want)
		}
	}
	if !reflect.DeepEqual(adj["B"], []edge{{"B", "self"}, {"A", "ba1"}, {"A", "ba2"}}) {
		t.Fatal("modified input")
	}
}

func TestCycleLimits(t *testing.T) {
	adj := map[string][]string{"B": {"A"}, "A": {"C", "B"}, "C": {"A"}}
	run := func(ctx context.Context, o Options) (int, error) {
		count := 0
		err := Cycles(ctx, adj, func(to string) string { return to }, o, func([]string, []string) { count++ })
		return count, err
	}
	if n, err := run(t.Context(), Options{MaxHops: 2, MaxResults: 2}); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if n, err := run(t.Context(), Options{MaxHops: 2, MaxResults: 1}); n != 1 || !errors.Is(err, ErrLimit) {
		t.Fatal(n, err)
	}
	if n, err := run(t.Context(), Options{MaxHops: 2, MaxSteps: 1}); n != 0 || !errors.Is(err, ErrLimit) {
		t.Fatal(n, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if n, err := run(ctx, Options{MaxHops: 2}); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatal(n, err)
	}
}

// Check every directed graph on three vertices, both orientations and all
// allowed-start sets against a list of elementary cycles, independent of DFS.
func TestAllThreeNodeGraphs(t *testing.T) {
	nodes := []string{"a", "b", "c"}
	for mask := 0; mask < 1<<9; mask++ {
		adj := map[string][]string{}
		for i, from := range nodes {
			for j, to := range nodes {
				if mask&(1<<(i*3+j)) != 0 {
					adj[from] = append(adj[from], to)
				}
			}
		}
		for allowed := 0; allowed < 8; allowed++ {
			starts := map[string]bool{}
			for i, n := range nodes {
				starts[n] = allowed&(1<<i) != 0
			}
			var want, got []string
			for _, p := range []string{"ab", "ac", "bc", "abc", "acb"} {
				first := ""
				for i := range p {
					n := p[i : i+1]
					if !slices.Contains(adj[n], string(p[(i+1)%len(p)])) {
						first = ""
						break
					}
					if starts[n] && (first == "" || n < first) {
						first = n
					}
				}
				if first != "" {
					k := strings.Index(p, first)
					want = append(want, p[k:]+p[:k]+first)
				}
			}
			slices.Sort(want)
			err := Cycles(t.Context(), adj, func(n string) string { return n }, Options{MaxHops: 3, Starts: starts}, func(ns, _ []string) { got = append(got, strings.Join(ns, "")) })
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("graph=%v starts=%v: got %v, want %v, err %v", adj, starts, got, want, err)
			}
		}
	}
}
