package oag

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

const defaultFanOutLimit = 200
const defaultMaxPaths = 1000

type TraversalExecutor struct {
	registry  registry.RegistryStore
	relations registry.RelationStore
}

func NewTraversalExecutor(reg registry.RegistryStore, rel registry.RelationStore) *TraversalExecutor {
	return &TraversalExecutor{reg, rel}
}

// Execute is the low-level authorized registry API. Applications use Query
// to bind the model's catalog and resolve per-edge evidence.
func (e *TraversalExecutor) Execute(ctx context.Context, plan TraversalPlan, c Constraints) (*TraversalResult, error) {
	req := QueryRequest{QueryType: QueryGraphTraverse, Constraints: c, Traversal: &plan}
	src, err := registrySource(e.registry, e.relations, nil, req)
	if err != nil {
		return nil, err
	}
	result, err := ReadGraph(ctx, GraphScope{Tenant: c.TenantID}, src, req)
	if err != nil {
		return nil, err
	}
	return result.Traversal, nil
}

func (out *OAGQueryResult) walk(ctx context.Context, source GraphSource, plan TraversalPlan, c Constraints, f query.RelationSelection, want bool) ([]GraphLink, error) {
	start := time.Now()
	if len(plan.Steps) == 0 || len(plan.Steps) > 6 || c.MaxDepth > 0 && len(plan.Steps) > c.MaxDepth || len(plan.Seeds) == 0 {
		return nil, &QueryError{Code: ErrInvalidConstraint, Message: "traversal needs seeds and 1–6 steps within max_depth"}
	}
	if plan.Aggregate != nil {
		return nil, &QueryError{Code: ErrUnsupportedQuery, Message: "use ObjectSet for aggregation"}
	}
	fan := defaultFanOutLimit
	if c.RelationLimitPerNode > 0 {
		fan = min(c.RelationLimitPerNode, fan)
	}
	specs := slices.Clone(plan.Steps)
	steps := make([]graphwalk.Step, len(specs))
	for i, step := range specs {
		if step.StepID == "" {
			step.StepID = fmt.Sprintf("step_%d", i+1)
		}
		if x := step.Existence; x != nil {
			steps[i] = graphwalk.Step{Existence: true, Negate: x.Negate}
			step.Direction, step.RelationType, step.TargetType, step.Filters = x.Direction, x.RelationType, x.TargetType, x.Filters
		}
		dir, err := query.Direction(step.Direction, false)
		if err != nil {
			return nil, &QueryError{Code: ErrInvalidConstraint, Message: err.Error()}
		}
		step.Direction = dir
		specs[i] = step
	}
	tr := &TraversalResult{}
	out.Traversal = tr
	nodes := map[string]BusinessObjectView{}
	var seeds []string
	budget := defaultMaxPaths
	for _, seed := range plan.Seeds {
		budget -= max(1, len(seed.ObjectIDs))
		if len(seed.ObjectIDs) > 500 || budget < 0 {
			return nil, &QueryError{Code: ErrLimitExceeded, Message: "too many traversal seeds"}
		}
	}
	for _, seed := range plan.Seeds {
		rows, more, err := source.Seeds(ctx, seed, f)
		if err != nil {
			return nil, err
		}
		tr.Truncated = tr.Truncated || more
		for _, o := range rows {
			if _, ok := nodes[o.ObjectID]; ok {
				continue
			}
			if len(seeds) == defaultMaxPaths {
				return nil, &QueryError{Code: ErrLimitExceeded, Message: "narrow the seed selection"}
			}
			nodes[o.ObjectID] = o
			seeds = append(seeds, o.ObjectID)
		}
	}
	edges := map[string]GraphLink{}
	expand := func(ctx context.Context, i int, id string) ([]graphwalk.Arc, bool, error) {
		step := specs[i]
		hop := f
		hop.Direction = step.Direction
		hop.ObjectIDs = []string{id}
		hop.EntityTypes = nil
		hop.TargetType = step.TargetType
		if step.RelationType != "" {
			if f.RelationTypes != nil && !slices.Contains(f.RelationTypes, step.RelationType) {
				return nil, false, nil
			}
			hop.RelationTypes = []string{step.RelationType}
		}
		links, err := source.Links(ctx, hop, defaultFanOutLimit+1, want && !steps[i].Existence)
		if err != nil {
			return nil, false, err
		}
		more := len(links) > defaultFanOutLimit
		var arcs []graphwalk.Arc
		for _, l := range links[:min(len(links), defaultFanOutLimit)] {
			next := l.To
			if next.ObjectID == id {
				next = l.From
			}
			if !source.Match(next, step.Filters) {
				continue
			}
			rid := l.Relation.RelationID
			arcs = append(arcs, graphwalk.Arc{ID: rid, Next: next.ObjectID})
			if steps[i].Existence {
				break
			}
			nodes[next.ObjectID] = next
			edges[rid] = l
		}
		return arcs, more, nil
	}
	paths, stats, trunc, err := graphwalk.Paths(ctx, seeds, steps, defaultMaxPaths, fan, expand)
	if err != nil {
		return nil, err
	}
	out.CandidateCount = len(paths)
	for i, stat := range stats {
		tr.StepStats = append(tr.StepStats, StepStat{StepID: specs[i].StepID, InputSize: stat.Input, OutputSize: stat.Output, Truncated: stat.Truncated})
	}
	tr.Truncated = tr.Truncated || trunc || len(paths) > c.Limit
	var links []GraphLink
	used, seen := map[string]bool{}, map[string]bool{}
	for _, p := range paths[:min(c.Limit, len(paths))] {
		path := TraversalPath{RelationIDs: p.RelationIDs}
		for i, id := range p.Nodes {
			step := "seed"
			if i > 0 {
				step = specs[p.Steps[i-1]].StepID
			}
			o := nodes[id]
			path.Nodes = append(path.Nodes, PathNode{StepID: step, ObjectID: id, ObjectType: o.ObjectType, EntityID: id, EntityType: o.ObjectType, Layer: o.Layer, Label: o.Label, Props: o.PrimaryProps})
			if !seen[id] {
				seen[id] = true
				out.Objects = append(out.Objects, o)
			}
		}
		for _, id := range p.RelationIDs {
			edge := edges[id]
			path.Relations = append(path.Relations, edge.Relation.RelationType)
			if !used[id] {
				used[id] = true
				links = append(links, edge)
			}
		}
		tr.Paths = append(tr.Paths, path)
	}
	tr.ElapsedMs = time.Since(start).Milliseconds()
	return links, nil
}
