package graphreasoning

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"dintal.io/ontology/query"
)

const guarantee = "external_guarantee"

var controlKindLabels = map[string]string{
	"equity_and_voting": "股权与表决权实控（人工核准）",
	"agreement":         "一致行动/协议控制（人工核准）",
	"board_majority":    "董事会多数席位实控（人工核准）",
}

func (svc *Service) seeds(ctx context.Context, scope Scope, req QueryRequest) ([]string, bool, error) {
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
		asset, err := svc.sets.Resolve(ctx, scope, ref.ID, ref.Revision)
		if err != nil {
			return nil, false, err
		}
		reader := svc.sets.Reader(scope)
		definition := asset.Definition
		definition.GroupBy, definition.Metric = "", ""
		definition.Limit = 100
		for definition.Offset = 0; definition.Offset < limit; definition.Offset += definition.Limit {
			page, err := reader.Execute(ctx, &definition)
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
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	req.MaxHops = cmp.Or(req.MaxHops, 3)
	req.Direction = cmp.Or(req.Direction, "both")
	if req.MaxHops < 1 || req.MaxHops > 6 || req.ThresholdBps < 0 || req.ThresholdBps > 10000 ||
		(req.Direction != "both" && req.Direction != "inbound" && req.Direction != "outbound") ||
		((req.Shock != nil || len(req.DisabledEdgeIDs) > 0 || req.ActionSimulation != nil) && req.Mode != "simulate") ||
		(req.ObjectSet != nil && req.Mode != "simulate" && req.Mode != "expand") {
		return nil, query.ErrInvalid
	}
	var required []string
	var clipped bool
	switch req.Mode {
	case "expand", "simulate":
		if req.Mode == "expand" && req.MaxHops > 4 {
			return nil, query.ErrInvalid
		}
		required, clipped, err = svc.seeds(ctx, scope, req)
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
		if len(req.Relations) == 0 {
			req.Relations = []string{guarantee}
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
		loadRequired = append(loadRequired, cleanedScope...)
	}
	loaded, _, _, err := svc.load(ctx, scope.DataTenant, model, loadRequired, nil)
	if err != nil {
		return nil, err
	}
	authoritative := loaded
	data := loaded
	if len(req.ScopeNodeIDs) > 0 {
		data = loaded.clone()
		if err := data.restrictToNodes(req.ScopeNodeIDs); err != nil {
			return nil, err
		}
		for _, id := range required {
			if _, ok := data.nodes[id]; !ok {
				return nil, query.ErrInvalid
			}
		}
	}
	data.truncated = data.truncated || clipped
	bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
	if err != nil {
		return nil, err
	}
	out := &QueryResponse{Mode: req.Mode, Paths: []PathResult{}, Cycles: []CycleResult{}, Warnings: []string{}}
	switch req.Mode {
	case "expand":
		out.Graph, _ = data.expand(required, req)
		svc.enrichSubgraph(ctx, scope, model, bundle, authoritative, &out.Graph)
	case "simulate":
		if err := svc.simulateWithOntology(ctx, scope, model, bundle, data, required, req, out); err != nil {
			return nil, err
		}
	default:
		data.search(ctx, req, out)
		svc.enrichSubgraph(ctx, scope, model, bundle, authoritative, &out.Graph)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out.Truncated = out.Graph.Truncated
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
		edge := &data.edges[index]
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
			if req.Mode == "expand" && (len(edges) >= 600 || !nodes[link.next] && len(nodes) >= maxSeeds) {
				data.truncated = true
				continue
			}
			edges[link.edge.ID] = true
			if !nodes[link.next] {
				nodes[link.next] = true
				queue = append(queue, visit{id: link.next, path: append(slices.Clone(current.path), link.next), via: link.edge.Label})
			}
		}
	}
	return data.subgraph(nodes, edges), queue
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

func (data *graph) humanActualControllers(targetID string) map[string]string {
	verified := map[string]string{}
	for _, edge := range data.edges {
		if edge.RelationType == "actual_control" && edge.To == targetID {
			basis := ""
			if kind, ok := edge.Properties["control_kind"].(string); ok && kind != "" {
				basis = cmp.Or(controlKindLabels[kind], kind)
			}
			if rawBasis, ok := edge.Properties["control_basis"].(string); ok && rawBasis != "" {
				if basis != "" {
					basis += " · " + rawBasis
				} else {
					basis = rawBasis
				}
			}
			if basis == "" {
				basis = "人工核准实控关系"
			}
			verified[edge.From] = basis
		}
	}
	return verified
}

func (data *graph) search(ctx context.Context, req QueryRequest, out *QueryResponse) {
	switch req.Mode {
	case "paths":
		data.paths(ctx, req, out)
		return
	case "cycles":
		req.Direction = "outbound"
	case "penetrate":
		req.Direction = "inbound"
		req.Relations = data.ownershipRelations(req)
		out.Penetration = &PenetrationReport{TargetID: req.TargetID, TargetLabel: data.nodes[req.TargetID].Label, ThresholdBps: cmp.Or(req.ThresholdBps, 5000), Holders: []PenetrationHolder{}}
	}
	adj := data.adjacency(req.Relations, req.Direction)
	nodes, edges := map[string]bool{}, map[string]bool{}
	holders := map[string]*PenetrationHolder{}
	remaining := maxSearchSteps
	results := 0
	warnedMissingCycleAmount := false
	var walk func([]string, []*Edge, int) bool
	walk = func(path []string, links []*Edge, depth int) bool {
		for _, link := range adj[path[len(path)-1]] {
			remaining--
			if remaining < 0 || ctx.Err() != nil {
				return false
			}
			closing := req.Mode == "cycles" && link.next == path[0] && len(links) > 0
			if req.Mode == "cycles" && link.next < path[0] || !closing && slices.Contains(path, link.next) {
				continue
			}
			if req.Mode == "penetrate" {
				if _, ok := weight(link.edge, req.WeightField); !ok {
					if len(out.Warnings) == 0 {
						out.Warnings = append(out.Warnings, "部分股权/控制边未标注比例，未纳入定量穿透")
					}
					continue
				}
			}
			next, route := append(path, link.next), append(links, link.edge)
			found := closing || req.Mode == "penetrate" && (req.SourceID == "" || link.next == req.SourceID)
			if found {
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
				switch req.Mode {
				case "cycles":
					c, missingAmt := cycle(next, route)
					if missingAmt && !warnedMissingCycleAmount {
						warnedMissingCycleAmount = true
						out.Warnings = append(out.Warnings, "闭环中部分关系边未标注金额，最小锁定敞口仅按已标注正金额边统计")
					}
					out.Cycles = append(out.Cycles, c)
				case "penetrate":
					data.addHolding(holders, next, route, req.WeightField)
				}
			}
			if closing || len(route) >= depth || req.Mode == "penetrate" && link.next == req.SourceID {
				continue
			}
			if !walk(next, route, depth) {
				return false
			}
		}
		return true
	}
	switch req.Mode {
	case "cycles":
		for _, start := range slices.Sorted(maps.Keys(adj)) {
			if !walk([]string{start}, nil, req.MaxHops) {
				data.truncated = true
				break
			}
		}
	case "penetrate":
		if !walk([]string{req.TargetID}, nil, req.MaxHops) {
			data.truncated = true
		}
		humanVerified := data.humanActualControllers(req.TargetID)
		for _, id := range slices.Sorted(maps.Keys(holders)) {
			holder := holders[id]
			if holder.TotalBps > 10000 {
				out.Warnings = append(out.Warnings, fmt.Sprintf("%s 的多路径比例之和超过 100%%，按原值展示", holder.HolderID))
			}
			holder.ExceedsControlThreshold = holder.TotalBps >= out.Penetration.ThresholdBps
			if basis, ok := humanVerified[holder.HolderID]; ok {
				holder.HumanControlVerified = true
				holder.HumanControlBasis = basis
			}
			switch {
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
	}
	out.Graph = data.subgraph(nodes, edges)
}
