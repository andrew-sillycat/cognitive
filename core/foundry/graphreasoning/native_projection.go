package graphreasoning

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/cypherlite"
)

// projectTopology builds a private directed graph for one authorized read.
// Object properties, evidence, amounts and user identifiers never enter the
// graph files. The native engine indexes each ordered pair once. All parallel
// relations retain their own identity, validity, labels and exact measures.
func (data *graph) projectTopology(ctx context.Context) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "cognitive-graph-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	indexes := map[string]int64{}
	ids := []string{}
	intern := func(id string) int64 {
		if n, ok := indexes[id]; ok {
			return n
		}
		n := int64(len(ids) + 1)
		ids = append(ids, id)
		indexes[id] = n
		return n
	}
	buckets := make(map[pair][]int)
	var pairs []pair
	for i, e := range data.edges {
		key := pair{intern(e.From), intern(e.To)}
		if len(buckets[key]) == 0 {
			pairs = append(pairs, key)
		}
		buckets[key] = append(buckets[key], i)
	}
	// The embedded engine scans the current adjacency when creating a
	// relationship. Bound the per-file import cost even for a star graph.
	// Partition by pair, never by path. All partitions feed a single walk.
	edges := make([]Edge, 0, len(data.edges))
	for index := 0; ; index++ {
		batch := pairs[:min(len(pairs), 512)]
		arcs, e := readArcs(ctx, filepath.Join(dir, strconv.Itoa(index)+".cyl"), batch)
		if e != nil {
			return e
		}
		for _, key := range arcs {
			group, ok := buckets[key]
			if !ok {
				return errors.New("unexpected or duplicate CypherLite arc")
			}
			delete(buckets, key)
			for _, i := range group {
				e := data.edges[i]
				e.From, e.To = ids[key.src-1], ids[key.dst-1]
				edges = append(edges, e)
			}
		}
		pairs = pairs[len(batch):]
		if len(pairs) == 0 {
			break
		}
	}
	if len(buckets) != 0 {
		return errors.New("incomplete CypherLite projection")
	}
	slices.SortFunc(edges, func(a, b Edge) int { return cmp.Compare(a.ID, b.ID) })
	data.edges = edges
	return ctx.Err()
}

type pair struct{ src, dst int64 }

func readArcs(ctx context.Context, path string, pairs []pair) ([]pair, error) {
	db, err := cypherlite.OpenProjection(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err = db.BeginImport(); err != nil {
		return nil, err
	}
	// One native CREATE per batch. Use only process-local, positive
	// ordinals. Never concatenate application data into Cypher.
	if len(pairs) > 0 {
		seen := map[int64]bool{}
		var patterns []string
		for _, p := range pairs {
			for _, n := range []int64{p.src, p.dst} {
				if !seen[n] {
					patterns = append(patterns, fmt.Sprintf("(v%d:Object {idx:%d})", n, n))
					seen[n] = true
				}
			}
			patterns = append(patterns, fmt.Sprintf("(v%d)-[:ARC]->(v%d)", p.src, p.dst))
		}
		if _, _, err = db.Exec("CREATE "+strings.Join(patterns, ","), map[string]any{"__query_start_ms__": int64(0)}); err != nil {
			return nil, fmt.Errorf("project directed links: %w", err)
		}
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	if err = db.CommitImport(); err != nil {
		return nil, err
	}
	rows, _, err := db.Exec("MATCH (a)-[r:ARC]->(b) RETURN a.idx AS src,b.idx AS dst", nil)
	if err != nil {
		return nil, fmt.Errorf("read directed graph: %w", err)
	}
	if len(rows) != len(pairs) {
		return nil, fmt.Errorf("incomplete CypherLite graph: %d of %d arcs", len(rows), len(pairs))
	}
	arcs := make([]pair, 0, len(rows))
	for _, row := range rows {
		src, _ := row["src"].(int64)
		dst, _ := row["dst"].(int64)
		arcs = append(arcs, pair{src, dst})
	}
	return arcs, nil
}
