package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

func (svc *Service) seeds(ctx context.Context, tx *sqlutil.Tx, scope Scope, req QueryRequest, at time.Time) ([]string, bool, error) {
	limit := maxSeeds
	if req.Mode == "simulate" {
		limit = maxScannedEdges
	}
	ids := slices.Clone(req.SeedIDs)
	clipped := false
	pinnedShock := ""
	if req.Shock != nil && req.Shock.EntityID != "" {
		pinnedShock = strings.TrimSpace(req.Shock.EntityID)
		if pinnedShock == "" {
			return nil, false, query.ErrInvalid
		}
		ids = append(ids, pinnedShock)
	}
	if len(ids) == 0 && req.ObjectSet == nil {
		return nil, false, query.ErrInvalid
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return nil, false, query.ErrInvalid
		}
	}
	if ref := req.ObjectSet; ref != nil {
		asset, err := svc.sets.ResolveIn(ctx, tx, scope, ref.ID, ref.Revision)
		if err != nil {
			return nil, false, err
		}
		reader := svc.sets.Reader(scope)
		reader.AsOf = at
		definition := asset.Definition
		definition.GroupBy, definition.Metric = "", ""
		definition.Limit = 100
		for definition.Offset = 0; definition.Offset < limit; definition.Offset += definition.Limit {
			page, err := reader.ExecuteIn(ctx, tx, &definition)
			if err != nil {
				return nil, false, err
			}
			for _, member := range page.Entities {
				id, ok := member["primaryKey"].(string)
				if !ok || id == "" {
					return nil, false, query.ErrInvalid
				}
				ids = append(ids, id)
			}
			clipped = page.Total > limit
			if definition.Offset+definition.Limit >= page.Total {
				break
			}
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	wasClipped := clipped || len(ids) > limit
	ids = ids[:min(len(ids), limit)]
	// Never let seed truncation drop an explicit shock target.
	if pinnedShock != "" && !slices.Contains(ids, pinnedShock) {
		ids[len(ids)-1] = pinnedShock
		slices.Sort(ids)
	}
	return ids, wasClipped, nil
}

func (svc *Service) Query(ctx context.Context, scope Scope, req QueryRequest) (*QueryResponse, error) {
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	return svc.queryModel(ctx, scope, model, req)
}

func (svc *Service) queryModel(ctx context.Context, scope Scope, model *schema.OntologyModel, req QueryRequest) (*QueryResponse, error) {
	return svc.queryGraph(ctx, scope, model, req, nil)
}

func (svc *Service) queryGraph(ctx context.Context, scope Scope, model *schema.OntologyModel, req QueryRequest, branch *GraphBranch) (*QueryResponse, error) {
	var err error
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	if isReasoningMode(req.Mode) {
		if err := resolveSearchSpec(model, &req); err != nil {
			return nil, err
		}
		req.MaxHops = cmp.Or(req.MaxHops, req.Spec.MaxHops)
	}
	req.MaxHops = cmp.Or(req.MaxHops, 3)
	req.Direction = cmp.Or(req.Direction, "both")
	basis := int64(defaultWeightBasisBps)
	if req.Spec != nil {
		basis = req.Spec.WeightBasisBps
	}
	if (req.ScopeNodeIDs != nil && len(req.ScopeNodeIDs) == 0) || req.MaxHops < 1 || req.MaxHops > 6 || req.ThresholdBps < 0 || req.ThresholdBps > basis ||
		(req.Direction != "both" && req.Direction != "inbound" && req.Direction != "outbound") ||
		((req.Shock != nil || req.RelationShock != nil || len(req.DisabledEdgeIDs) > 0 || len(req.ExcludedBackingIDs) > 0 || req.ActionSimulation != nil) && req.Mode != "simulate") ||
		(req.RelationShock != nil && len(req.DisabledEdgeIDs)+len(req.ExcludedBackingIDs) > 0) ||
		(req.ObjectSet != nil && req.Mode != "simulate" && req.Mode != "expand") {
		return nil, query.ErrInvalid
	}
	if req.AnchorID != "" {
		switch req.Mode {
		case "penetrate":
			if req.SourceID != "" && req.SourceID != req.AnchorID {
				return nil, query.ErrInvalid
			}
			req.SourceID = req.AnchorID
		case "cycles":
		default:
			return nil, query.ErrInvalid
		}
	}
	at, err := BusinessTime(req.AsOf)
	if err != nil || branch != nil && !at.IsZero() && !at.Equal(branch.facts.AsOf()) {
		return nil, query.ErrInvalid
	}
	if at.IsZero() && branch == nil {
		at = time.Now().UTC().Truncate(time.Microsecond)
	}
	var tx *sqlutil.Tx
	if branch == nil {
		tx, err = svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
	}
	var required []string
	var clipped bool
	switch req.Mode {
	case "expand", "simulate":
		if req.Mode == "expand" && req.MaxHops > 4 {
			return nil, query.ErrInvalid
		}
		required, clipped, err = svc.seeds(ctx, tx, scope, req, at)
		if err != nil {
			return nil, err
		}
	case "paths", "penetrate":
		if strings.TrimSpace(req.TargetID) == "" || req.Mode == "paths" && strings.TrimSpace(req.SourceID) == "" {
			return nil, query.ErrInvalid
		}
		required = []string{req.TargetID}
		if req.SourceID != "" {
			required = append(required, req.SourceID)
		}
	case "cycles":
		if req.AnchorID != "" {
			required = []string{req.AnchorID}
		}
	default:
		return nil, query.ErrInvalid
	}
	loadRequired := slices.Clone(required)
	if req.ActionSimulation != nil && strings.TrimSpace(req.ActionSimulation.TargetID) != "" {
		loadRequired = append(loadRequired, strings.TrimSpace(req.ActionSimulation.TargetID))
	}
	if len(req.ScopeNodeIDs) > 0 {
		cleanedScope, err := cleanIDs(req.ScopeNodeIDs, maxSeeds)
		if err != nil {
			return nil, err
		}
		req.ScopeNodeIDs = cleanedScope
		for _, id := range loadRequired {
			if !slices.Contains(cleanedScope, id) {
				return nil, query.ErrInvalid
			}
		}
		loadRequired = cleanedScope
	}
	data, bundle, info, err := svc.readQueryGraph(ctx, tx, scope, model, loadRequired, required, req, branch, at)
	if err != nil {
		return nil, err
	}
	if req.Mode == "penetrate" && len(req.Spec.TargetTypes) > 0 && !slices.Contains(req.Spec.TargetTypes, data.nodes[req.TargetID].EntityType) {
		return nil, query.ErrInvalid
	}
	data.truncated = data.truncated || clipped
	// The scan cap still covers the whole authorized graph. Only import the
	// contract types selected for cycle detection. Enrichment below needs
	// the original graph (including other relation types) for rule inputs.
	fullGraph := data
	if req.Mode == "cycles" {
		if kinds := req.Spec.resolveRelations(data, req.Relations, ""); len(kinds) != 0 {
			data = &graph{nodes: fullGraph.nodes, truncated: fullGraph.truncated}
			for _, edge := range fullGraph.edges {
				if slices.Contains(kinds, edge.RelationType) {
					data.edges = append(data.edges, edge)
				}
			}
		}
	}
	// Simulation consumes the authorized view directly. Native projection is
	// still used by the existing exploration modes as a topology check.
	if req.Mode != "simulate" {
		if err := data.projectTopology(ctx); err != nil {
			return nil, err
		}
	}
	if branch != nil {
		at = branch.facts.AsOf()
	}
	out := &QueryResponse{AsOf: at.UTC().Format(time.RFC3339Nano), Baseline: info, Mode: req.Mode, Paths: []PathResult{}, Cycles: []CycleResult{}, Warnings: []string{}}
	switch req.Mode {
	case "expand":
		out.Graph, _ = data.expand(required, req)
		out.DisplayTruncated = out.Graph.Truncated && !data.truncated
		svc.enrichSubgraph(ctx, scope, model, bundle, data, &out.Graph)
	case "simulate":
		if err := svc.simulateWithOntology(ctx, scope, model, bundle, data, required, req, out); err != nil {
			return nil, err
		}
	default:
		data.search(ctx, req, out)
		svc.enrichSubgraph(ctx, scope, model, bundle, fullGraph, &out.Graph)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out.DependencyIncomplete = out.DependencyIncomplete || data.truncated
	out.Truncated = out.Graph.Truncated || out.DependencyIncomplete || out.DisplayTruncated
	out.Graph.Truncated = out.Truncated
	if out.DisplayTruncated && !out.DependencyIncomplete {
		out.Warnings = append(out.Warnings, "画布仅显示部分对象或关系，计算使用了完整的查询范围。")
	} else if out.Truncated && out.Simulation == nil {
		out.Warnings = append(out.Warnings, "结果不完整，仅展示已返回的关联。请缩小范围后重查。")
	}
	return out, nil
}

type step struct {
	next string
	edge *Edge
}

func (data *graph) adjacency(relations []string, direction string) map[string][]step {
	allowed := map[string]bool{}
	for _, key := range relations {
		allowed[key] = true
	}
	adj := map[string][]step{}
	for index := range data.edges {
		edge := data.edgeAt(index)
		if edge == nil {
			continue
		}
		if len(allowed) > 0 && !allowed[edge.RelationType] {
			continue
		}
		if direction != "inbound" {
			adj[edge.From] = append(adj[edge.From], step{edge.To, edge})
		}
		if direction != "outbound" {
			adj[edge.To] = append(adj[edge.To], step{edge.From, edge})
		}
	}
	for _, steps := range adj {
		slices.SortFunc(steps, func(left, right step) int {
			return cmp.Or(cmp.Compare(left.next, right.next), cmp.Compare(left.edge.ID, right.edge.ID))
		})
	}
	return adj
}

type visit struct {
	id   string
	path []string
	via  string
}

func (data *graph) expand(seeds []string, req QueryRequest) (Subgraph, []visit) {
	adj := data.adjacency(req.Relations, req.Direction)
	nodes, edges := map[string]bool{}, map[string]bool{}
	queue := []visit{}
	displayLimited := false
	for _, id := range seeds {
		nodes[id] = true
		queue = append(queue, visit{id: id, path: []string{id}})
	}
	for index := 0; index < len(queue); index++ {
		current := queue[index]
		if len(current.path) > req.MaxHops {
			break
		}
		for _, link := range adj[current.id] {
			if edges[link.edge.ID] {
				continue
			}
			if req.Mode == "expand" && (len(edges) >= maxPreviewEdges || !nodes[link.next] && len(nodes) >= maxSeeds) {
				displayLimited = true
				continue
			}
			edges[link.edge.ID] = true
			if !nodes[link.next] {
				nodes[link.next] = true
				queue = append(queue, visit{id: link.next, path: append(slices.Clone(current.path), link.next), via: link.edge.Label})
			}
		}
	}
	preview := data.subgraph(nodes, edges)
	preview.Truncated = preview.Truncated || displayLimited
	return preview, queue
}

const maxSearchSteps = 1000000

func (data *graph) paths(ctx context.Context, req QueryRequest, out *QueryResponse) {
	adj := data.adjacency(req.Relations, req.Direction)
	nodes, edges := map[string]bool{}, map[string]bool{}
	remaining := maxSearchSteps
	var emit func([]string, [][]step, []*Edge) bool
	emit = func(path []string, choices [][]step, route []*Edge) bool {
		if len(choices) == 0 {
			if len(out.Paths) == 50 {
				return false
			}
			out.Paths = append(out.Paths, describe(path, route))
			for _, id := range path {
				nodes[id] = true
			}
			for _, edge := range route {
				edges[edge.ID] = true
			}
			return true
		}
		for _, link := range choices[0] {
			if !emit(path, choices[1:], append(route, link.edge)) {
				return false
			}
		}
		return true
	}
	var walk func([]string, [][]step, int) bool
	walk = func(path []string, choices [][]step, depth int) bool {
		links := adj[path[len(path)-1]]
		for len(links) > 0 {
			remaining--
			if remaining < 0 || ctx.Err() != nil {
				return false
			}
			next := links[0].next
			end := 1
			for end < len(links) && links[end].next == next {
				end++
			}
			parallel := links[:end]
			links = links[end:]
			if slices.Contains(path, next) {
				continue
			}
			if depth == 1 {
				if next == req.TargetID && !emit(append(path, next), append(choices, parallel), nil) {
					return false
				}
			} else if next != req.TargetID && !walk(append(path, next), append(choices, parallel), depth-1) {
				return false
			}
		}
		return true
	}
	for depth := 1; depth <= req.MaxHops; depth++ {
		if !walk([]string{req.SourceID}, nil, depth) {
			data.truncated = true
			break
		}
	}
	out.Graph = data.subgraph(nodes, edges)
}

func (data *graph) verifiedBy(verification *schema.GraphReasoningVerification, targetID string) map[string]string {
	verified := map[string]string{}
	if verification == nil || verification.Relation == "" {
		return verified
	}
	for _, edge := range data.edges {
		if edge.RelationType != verification.Relation || edge.To != targetID {
			continue
		}
		basis := ""
		if kind, ok := edge.Properties[verification.BasisField].(string); ok && kind != "" {
			basis = cmp.Or(verification.BasisLabels[kind], kind)
		}
		if detail, ok := edge.Properties[verification.DetailField].(string); ok && detail != "" {
			basis = cmp.Or(basis+" · "+detail, detail)
		}
		verified[edge.From] = cmp.Or(basis, verification.DefaultBasis)
	}
	return verified
}

func (data *graph) search(ctx context.Context, req QueryRequest, out *QueryResponse) {
	if req.Mode == "paths" {
		data.paths(ctx, req, out)
		return
	}
	spec := req.Spec
	if spec == nil {
		return
	}
	if spec.Algorithm == schema.GraphReasoningAlgorithmCycles {
		data.searchCycles(ctx, req, out)
		return
	}
	if spec.Algorithm != schema.GraphReasoningAlgorithmPenetrate {
		return
	}
	out.Penetration = &PenetrationReport{TargetID: req.TargetID, TargetLabel: data.nodes[req.TargetID].Label, ThresholdBps: cmp.Or(req.ThresholdBps, spec.ThresholdBps), Holders: []PenetrationHolder{}}
	adj := data.adjacency(spec.resolveRelations(data, req.Relations, req.TargetID), spec.Direction)
	nodes, edges := map[string]bool{}, map[string]bool{}
	holders := map[string]*PenetrationHolder{}
	remaining := maxSearchSteps
	results := 0
	var walk func([]string, []*Edge) bool
	walk = func(path []string, links []*Edge) bool {
		for _, link := range adj[path[len(path)-1]] {
			remaining--
			if remaining < 0 || ctx.Err() != nil {
				return false
			}
			if slices.Contains(path, link.next) {
				continue
			}
			if _, ok := spec.edgeWeight(link.edge, req.WeightField); !ok {
				if len(out.Warnings) == 0 && spec.Labels.MissingWeight != "" {
					out.Warnings = append(out.Warnings, spec.Labels.MissingWeight)
				}
				continue
			}
			next, route := append(path, link.next), append(links, link.edge)
			if req.SourceID == "" || link.next == req.SourceID {
				if results >= maxScannedEdges {
					return false
				}
				results++
				for _, id := range next {
					nodes[id] = true
				}
				for _, edge := range route {
					edges[edge.ID] = true
				}
				data.addHolding(holders, next, route, spec, req.WeightField)
			}
			if len(route) < req.MaxHops && link.next != req.SourceID && !walk(next, route) {
				return false
			}
		}
		return true
	}
	if !walk([]string{req.TargetID}, nil) {
		data.truncated = true
	}
	humanVerified := data.verifiedBy(spec.Verification, req.TargetID)
	for _, id := range slices.Sorted(maps.Keys(holders)) {
		holder := holders[id]
		if holder.TotalBps > spec.WeightBasisBps {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s 的多路径权重之和超过 %d%%，按原值展示", holder.HolderID, spec.WeightBasisBps/100))
		}
		holder.ExceedsControlThreshold = holder.TotalBps >= out.Penetration.ThresholdBps
		if basis, ok := humanVerified[holder.HolderID]; ok {
			holder.HumanControlVerified = true
			holder.HumanControlBasis = basis
		}
		switch {
		case data.truncated:
			holder.VerificationState = "incomplete"
		case holder.HumanControlVerified && holder.ExceedsControlThreshold:
			holder.VerificationState = "verified_match"
		case holder.HumanControlVerified:
			holder.VerificationState = "verified_human_only"
		case holder.ExceedsControlThreshold:
			holder.VerificationState = "unverified_candidate"
		default:
			holder.VerificationState = "below_threshold"
		}
		out.Penetration.Holders = append(out.Penetration.Holders, *holder)
	}
	out.Graph = data.subgraph(nodes, edges)
}

func (data *graph) searchCycles(ctx context.Context, req QueryRequest, out *QueryResponse) {
	spec := req.Spec
	adj := data.adjacency(spec.resolveRelations(data, req.Relations, ""), spec.Direction)
	nodes, edges := map[string]bool{}, map[string]bool{}
	opts := graphwalk.Options{MaxHops: req.MaxHops, Contains: req.AnchorID, MaxSteps: maxSearchSteps, MaxResults: maxScannedEdges}
	warned := false
	err := graphwalk.Cycles(ctx, adj, func(s step) string { return s.next }, opts, func(path []string, steps []step) {
		links := make([]*Edge, len(steps))
		for i, s := range steps {
			nodes[path[i]] = true
			edges[s.edge.ID] = true
			links[i] = s.edge
		}
		c, missing := cycle(path, links, spec.AmountFields)
		if missing && !warned && spec.Labels.MissingAmount != "" {
			warned = true
			out.Warnings = append(out.Warnings, spec.Labels.MissingAmount)
		}
		out.Cycles = append(out.Cycles, c)
	})
	if err != nil {
		data.truncated = true
	}
	out.Graph = data.subgraph(nodes, edges)
}
