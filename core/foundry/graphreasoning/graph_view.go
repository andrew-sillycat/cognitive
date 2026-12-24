package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// GraphView is a request-scoped read capability. All stages see the same
// authorized record versions. Returned property maps are read-only.
type GraphView interface {
	node(string) (Node, bool)
	adjacency([]string, string) map[string][]step
}

// OverlayGraphView keeps only edited properties and replacement edges.
// Parent nodes and edge storage stay immutable for the entire request.
type OverlayGraphView struct {
	parent  *graph
	changed map[string]Node
	edges   map[string]*Edge // nil masks one logical edge
}

func (g *graph) fork() *graph {
	child := *g
	child.delta = &OverlayGraphView{parent: g, changed: map[string]Node{}, edges: map[string]*Edge{}}
	return &child
}
func (g *graph) node(id string) (Node, bool) {
	if g.delta != nil {
		if n, ok := g.delta.changed[id]; ok {
			return n, true
		}
		return g.delta.parent.node(id)
	}
	n, ok := g.nodes[id]
	return n, ok
}
func (g *graph) edgeAt(i int) *Edge {
	if g.delta != nil {
		if edge, ok := g.delta.edges[g.edges[i].ID]; ok {
			return edge
		}
		return g.delta.parent.edgeAt(i)
	}
	return &g.edges[i]
}

// readClosure expands the requested impact frontier, then reads ALL incident
// inputs even for the last hop. Thus ASSET-A -> FIN-A always loads ASSET-B,
// rank and parallel guarantees, even when the preview stops at one hop.
// The transaction and business clock are shared with ObjectSet resolution.
func readClosure(ctx context.Context, tx *sqlutil.Tx, tenant string, m *schema.OntologyModel, required, seeds []string, req QueryRequest, at time.Time) (*graph, error) {
	nodes, err := readNodes(ctx, tx, tenant, m, required, false)
	if err != nil {
		return nil, err
	}
	for _, id := range required {
		if _, ok := nodes[id]; !ok {
			return nil, sql.ErrNoRows
		}
	}
	g := &graph{nodes: nodes, edges: []Edge{}}
	kinds := req.Relations
	if len(kinds) == 0 && req.Spec != nil {
		kinds = req.Spec.Relations
	}
	frontier := seeds
	scanned := map[string]bool{}
	edges := map[string]Edge{}
	seenLinks := map[overlay.BackingLink]bool{}
	g.backing.Backings = map[string]overlay.Record{}
	g.backing.LinkEvidence = map[string][]int64{}
	for depth := 0; depth <= req.MaxHops && len(frontier) > 0; depth++ {
		var capture overlay.State
		batch, err := readProjection(ctx, tx, tenant, m, frontier, true, at, maxScannedEdges+1, &capture)
		if errors.Is(err, errBackingBudget) || len(batch) > maxScannedEdges {
			g.truncated = true
			break
		}
		if err != nil {
			return nil, err
		}
		for _, id := range frontier {
			scanned[id] = true
		}
		maps.Copy(g.backing.Backings, capture.Backings)
		maps.Copy(g.backing.LinkEvidence, capture.LinkEvidence)
		for _, l := range capture.Links {
			if !seenLinks[l] {
				seenLinks[l] = true
				g.backing.Links = append(g.backing.Links, l)
			}
		}
		next := map[string]bool{}
		for _, e := range batch {
			edges[e.ID] = e
			if len(kinds) > 0 && !slices.Contains(kinds, e.RelationType) {
				continue
			}
			if !scanned[e.To] && req.Direction != "inbound" {
				next[e.To] = true
			}
			if !scanned[e.From] && req.Direction != "outbound" {
				next[e.From] = true
			}
		}
		if len(edges) > maxScannedEdges || len(seenLinks) > maxScannedEdges {
			g.truncated = true
			break
		}
		if req.ActionSimulation != nil && (depth+1 == req.MaxHops || len(next) == 0) && depth < req.MaxHops {
			for _, id := range required {
				if !scanned[id] {
					next[id] = true
				}
			}
		}
		frontier = slices.Sorted(maps.Keys(next))
	}
	// Never pass an arbitrary prefix to the calculation or to contract exclusion.
	if g.truncated {
		g.backing = overlay.State{}
		if len(edges) > maxScannedEdges || len(seenLinks) > maxScannedEdges {
			return g, nil
		}
	}
	missing := map[string]bool{}
	for _, e := range edges {
		g.edges = append(g.edges, e)
		for _, id := range []string{e.From, e.To} {
			if _, ok := nodes[id]; !ok {
				missing[id] = true
			}
		}
	}
	slices.SortFunc(g.edges, func(a, b Edge) int { return cmp.Compare(a.ID, b.ID) })
	extra, err := readNodes(ctx, tx, tenant, m, slices.Sorted(maps.Keys(missing)), false)
	if err != nil {
		return nil, err
	}
	if len(extra) != len(missing) {
		return nil, sql.ErrNoRows
	}
	maps.Copy(nodes, extra)
	return g, nil
}

// A scoped calculation must not expand the canvas to complete its inputs.
// Keep only the proof of coverage in the frozen snapshot. A missing proof
// (including older snapshots) is never treated as a complete dependency.
func captureBoundary(ctx context.Context, tx *sqlutil.Tx, tenant string, m *schema.OntologyModel, canvas []string, at time.Time, state *overlay.State) error {
	state.Boundary = map[string][]string{}
	for _, preset := range offeredPresets(m) {
		if preset.Algorithm != schema.GraphReasoningAlgorithmSimulate || preset.Finance == nil {
			continue
		}
		kind := preset.Finance.MitigationRelation
		if kind == "" {
			continue
		}
		if _, done := state.Boundary[kind]; done {
			continue
		}
		var ids []string
		var err error
		if idx := slices.IndexFunc(m.Relations, func(r schema.RelationDef) bool {
			return r.Type == kind && r.Mapping != nil && r.Mapping.Mode == "backing_object"
		}); idx >= 0 {
			ids, err = backingBoundary(ctx, tx, tenant, m, m.Relations[idx], canvas, at)
		} else {
			ids, err = query.RelationBoundary(ctx, tx, tenant, oag.GraphCatalog(m, tenant, nil), canvas, kind, at)
		}
		if err != nil {
			return err
		}
		state.Boundary[kind] = ids
	}
	return nil
}
