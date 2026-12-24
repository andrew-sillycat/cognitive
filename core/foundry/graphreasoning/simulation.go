package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"math/bits"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	maxSafe      = 1<<53 - 1
	maxLtvCapBps = 999900
)

func scaled(value, multiplier, divisor int64) (int64, error) {
	if value < 0 || multiplier < 0 || divisor <= 0 {
		return 0, query.ErrInvalid
	}
	high, low := bits.Mul64(uint64(value), uint64(multiplier))
	if high >= uint64(divisor) {
		return 0, query.ErrInvalid
	}
	amount, _ := bits.Div64(high, low, uint64(divisor))
	if amount > maxSafe {
		return 0, query.ErrInvalid
	}
	return int64(amount), nil
}

func ltv(exposure, collateral, warnBps, breachBps int64) (int64, string, error) {
	if exposure <= 0 {
		return 0, "pass", nil
	}
	if collateral <= 0 {
		return maxLtvCapBps, "breach", nil
	}
	ratio, err := scaled(exposure, 10000, collateral)
	if err != nil || ratio > maxLtvCapBps {
		return maxLtvCapBps, "breach", nil
	}
	switch {
	case ratio > breachBps:
		return ratio, "breach", nil
	case ratio > warnBps:
		return ratio, "warn", nil
	default:
		return ratio, "pass", nil
	}
}

func addSaturated(base, delta int64) (int64, bool) {
	if delta <= 0 {
		return base, false
	}
	if base > maxSafe-delta {
		return maxSafe, true
	}
	return base + delta, false
}

func hasFormatDirective(template string) bool {
	for i := 0; i < len(template); i++ {
		if template[i] != '%' {
			continue
		}
		i++
		for i < len(template) && strings.ContainsRune("+-#0 0123456789.*", rune(template[i])) {
			i++
		}
		if i < len(template) && template[i] != '%' {
			return true
		}
	}
	return false
}

func formatCountSummary(template string, count int) string {
	if !hasFormatDirective(template) {
		return template
	}
	return fmt.Sprintf(template, count)
}

// Keep sub-100 yuan edits visible when the general display rounds to 万元.
func formatEditValue(value int64, typ string) string {
	if typ == "money_fen" && value%10000 != 0 {
		return fmt.Sprintf("%d.%02d 元", value/100, value%100)
	}
	return formatMetricDisplay(value, typ)
}

func applyShockToGraph(model *schema.OntologyModel, view *graph, seeds []string, spec *ShockSpec, sourceSummary string) (string, error) {
	if spec == nil || spec.Property == "default_shock" || strings.TrimSpace(spec.Property) == "" {
		if spec != nil && (spec.OverrideValue != nil || spec.DeltaPctBps != 0 || spec.ExpectedValue != nil) {
			return "", query.ErrInvalid
		}
		return formatCountSummary(cmp.Or(sourceSummary, "%d 个源头对象受到假设冲击，沿关联关系传播"), len(seeds)), nil
	}
	propKey := strings.TrimSpace(spec.Property)
	if spec.DeltaPctBps < -10000 || spec.DeltaPctBps > maxSafe ||
		(spec.OverrideValue != nil && (spec.DeltaPctBps != 0 || *spec.OverrideValue < 0 || *spec.OverrideValue > maxSafe)) {
		return "", query.ErrInvalid
	}
	type shockRecord struct {
		nodeLabel string
		propLabel string
		propType  string
		before    int64
		after     int64
	}
	var applied []shockRecord
	for _, id := range seeds {
		if spec.EntityID != "" && id != spec.EntityID {
			continue
		}
		node, ok := view.node(id)
		if !ok {
			return "", query.ErrInvalid
		}
		var def schema.PropertyDef
		var before int64
		if model != nil {
			def, before, ok = simulationProperty(model, node, propKey)
		} else {
			// The internal arithmetic-only path has no published model.
			before, ok = toInt64(node.Properties[propKey])
		}
		if !ok {
			return "", query.ErrInvalid
		}
		if spec.ExpectedValue != nil && before != *spec.ExpectedValue {
			return "", ErrScenarioInputChanged
		}
		after, err := scenario.Adjust(before, spec.OverrideValue, spec.DeltaPctBps)
		if err != nil || !validSimulationValue(def, after) {
			return "", query.ErrInvalid
		}
		node.Properties = maps.Clone(node.Properties)
		node.Properties[propKey] = after
		view.delta.changed[id] = node
		applied = append(applied, shockRecord{
			nodeLabel: node.Label,
			propLabel: cleanPropertyLabel(def, propKey),
			propType:  def.Type,
			before:    before,
			after:     after,
		})
	}
	if len(applied) == 0 {
		return "", query.ErrInvalid
	}
	if len(applied) == 1 {
		rec := applied[0]
		return fmt.Sprintf("%s %s 由 %s 调整为 %s",
			rec.nodeLabel,
			rec.propLabel,
			formatEditValue(rec.before, rec.propType),
			formatEditValue(rec.after, rec.propType),
		), nil
	}
	return fmt.Sprintf("批量调整 %d 个实体的 %s", len(applied), applied[0].propLabel), nil
}

func applyRelationEdits(scenario *graph, seeds []string, req QueryRequest, model *schema.OntologyModel, asOf string) (string, error) {
	if req.RelationShock == nil && len(req.DisabledEdgeIDs)+len(req.ExcludedBackingIDs) == 0 {
		return "", nil
	}
	if scenario.truncated || req.Spec == nil {
		return "", query.ErrInvalid
	}
	for _, kind := range req.Relations {
		if !slices.Contains(req.Spec.Relations, kind) {
			return "", query.ErrInvalid
		}
	}
	if req.RelationShock != nil {
		if len(req.DisabledEdgeIDs)+len(req.ExcludedBackingIDs) > 0 {
			return "", query.ErrInvalid
		}
		return applyRelationShock(model, scenario, seeds, req.Relations, req.RelationShock, asOf)
	}
	if err := validateScenarioExclusions(scenario.edges, seeds, req.Relations, req.DisabledEdgeIDs, req.ExcludedBackingIDs); err != nil {
		return "", err
	}
	disabled := map[string]bool{}
	contracts := map[string]bool{}
	for _, id := range req.DisabledEdgeIDs {
		disabled[id] = true
	}
	for _, id := range req.ExcludedBackingIDs {
		contracts[id] = true
	}
	// Only edges projected for this scope and business time are addressable.
	changed := map[string]bool{}
	for i := range scenario.edges {
		e := scenario.edgeAt(i)
		if e == nil {
			continue
		}
		if disabled[e.ID] {
			scenario.delta.edges[e.ID] = nil
		}
		for _, src := range e.BackingSources {
			if contracts[src.ContractID] {
				changed[e.ID] = true
				scenario.delta.edges[e.ID] = nil
			}
		}
	}
	if len(contracts) > 0 {
		at, err := BusinessTime(asOf)
		if err != nil {
			return "", err
		}
		remaining := overlay.State{Backings: scenario.backing.Backings, LinkEvidence: scenario.backing.LinkEvidence}
		for _, l := range scenario.backing.Links {
			if _, drop := contracts[l.Bridge]; !drop && changed[fmt.Sprintf("rel_backed:%s:%s:%s", l.Type, l.From, l.To)] {
				remaining.Links = append(remaining.Links, l)
			}
		}
		folded, err := foldBacking(remaining, model, at)
		if err != nil {
			return "", err
		}
		for i := range folded {
			scenario.delta.edges[folded[i].ID] = &folded[i]
		}
	}
	return fmt.Sprintf("临时解除 %d 条直接关系，排除 %d 份合同", len(disabled), len(contracts)), nil
}

func normalizeActionSimulation(model *schema.OntologyModel, sim *ActionSimulationSpec) (*schema.ActionDef, string, string, map[string]any, error) {
	if sim == nil {
		return nil, "", "", nil, nil
	}
	actionID := strings.TrimSpace(sim.ActionID)
	targetID := strings.TrimSpace(sim.TargetID)
	if model == nil || actionID == "" || targetID == "" || len(targetID) > 128 {
		return nil, "", "", nil, query.ErrInvalid
	}
	var act *schema.ActionDef
	for i := range model.Actions {
		if model.Actions[i].ID == actionID {
			act = &model.Actions[i]
			break
		}
	}
	if act == nil {
		return nil, "", "", nil, query.ErrInvalid
	}
	paramDefs := make(map[string]schema.ActionParamDef, len(act.Parameters))
	for _, p := range act.Parameters {
		paramDefs[p.Name] = p
	}
	normalizedParams := make(map[string]any, len(sim.Parameters))
	for k, v := range sim.Parameters {
		pDef, exists := paramDefs[k]
		if !exists {
			return nil, "", "", nil, query.ErrInvalid
		}
		if isNumericOntologyType(pDef.Type) {
			num, ok := toInt64(v)
			if !ok || num < 0 || num > maxSafe || (pDef.Type == "rate_bps" && num > 10000) {
				return nil, "", "", nil, query.ErrInvalid
			}
			normalizedParams[k] = num
		} else {
			str, ok := v.(string)
			if !ok || utf8.RuneCountInString(str) > 240 || (pDef.Required && strings.TrimSpace(str) == "") {
				return nil, "", "", nil, query.ErrInvalid
			}
			normalizedParams[k] = strings.TrimSpace(str)
		}
	}
	for _, p := range act.Parameters {
		if p.Required {
			if _, ok := normalizedParams[p.Name]; !ok {
				return nil, "", "", nil, query.ErrInvalid
			}
		}
	}
	return act, actionID, targetID, normalizedParams, nil
}

func actionTargetsEntityType(model *schema.OntologyModel, act *schema.ActionDef, entityType string) bool {
	if model == nil || act == nil || entityType == "" {
		return false
	}
	if act.TargetEntity == entityType {
		return true
	}
	return slices.Contains(model.ExpandSubjectTypes(act.TargetEntity), entityType)
}

func applySimulatedAction(model *schema.OntologyModel, scenario *graph, sim *ActionSimulationSpec) (*schema.ActionDef, string, error) {
	if sim == nil {
		return nil, "", nil
	}
	act, _, targetID, normalizedParams, err := normalizeActionSimulation(model, sim)
	if err != nil {
		return nil, "", err
	}
	targetNode, ok := scenario.node(targetID)
	if !ok {
		return nil, "", sql.ErrNoRows
	}
	if !actionTargetsEntityType(model, act, targetNode.EntityType) {
		return nil, "", query.ErrInvalid
	}
	targetNode.Properties = maps.Clone(targetNode.Properties)
	if targetNode.Properties == nil {
		targetNode.Properties = map[string]any{}
	}
	effectParts := []string{}
	for _, ef := range act.Effects {
		if ef.EffectType != "update_property" {
			continue
		}
		owner, propName, hasDot := strings.Cut(ef.Target, ".")
		if !hasDot || (owner != targetNode.EntityType && !slices.Contains(model.ExpandSubjectTypes(owner), targetNode.EntityType)) {
			continue
		}
		paramKey, hasPrefix := strings.CutPrefix(strings.TrimSpace(ef.Expression), "params.")
		if !hasPrefix {
			continue
		}
		val, exists := normalizedParams[paramKey]
		if !exists {
			continue
		}
		targetNode.Properties[propName] = val
		propLabel := propName
		propType := ""
		if pDef, owns := entityOwnsProperty(model, targetNode.EntityType, propName); owns {
			propLabel = cleanPropertyLabel(pDef, propName)
			propType = pDef.Type
		}
		effectParts = append(effectParts, fmt.Sprintf("%s → %s", propLabel, formatMetricDisplay(val, propType)))
	}
	for _, st := range act.StateTransitions {
		if st.ObjectType != targetNode.EntityType && !slices.Contains(model.ExpandSubjectTypes(st.ObjectType), targetNode.EntityType) {
			continue
		}
		cur, _ := targetNode.Properties[st.Property].(string)
		if st.From == "" || cur == st.From {
			targetNode.Properties[st.Property] = st.To
		}
	}
	scenario.delta.changed[targetID] = targetNode
	actLabel := cmp.Or(act.Alias, act.Name, act.ID)
	summary := fmt.Sprintf("模拟执行本体行动「%s」作用于 %s", actLabel, targetNode.Label)
	if len(effectParts) > 0 {
		summary += "（" + strings.Join(effectParts, "；") + "）"
	}
	return act, summary, nil
}

type stageCycleSummary struct {
	amplified   bool
	count       int
	limitHit    bool
	activeEdges int
	relations   []string
	contracts   []string
	evidence    []string
}

func (data *graph) stageCycles(ctx context.Context, affected map[string]bool, relation string, maxHops int) stageCycleSummary {
	if relation == "" || len(affected) == 0 {
		return stageCycleSummary{}
	}
	rawAdj := data.adjacency([]string{relation}, "outbound")
	adj := make(map[string][]step, len(affected))
	activeEdges := 0
	for id := range affected {
		for _, link := range rawAdj[id] {
			if link.next != id && affected[link.next] {
				adj[id] = append(adj[id], link)
				activeEdges++
			}
		}
	}
	rels, contracts, ev := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var count int
	opts := graphwalk.Options{
		MaxHops:    max(maxHops, 6),
		MaxSteps:   maxSearchSteps,
		MaxResults: maxScannedEdges,
	}
	err := graphwalk.Cycles(ctx, adj, func(s step) string { return s.next }, opts, func(_ []string, route []step) {
		count++
		for _, s := range route {
			rels[s.edge.ID] = true
			for _, src := range s.edge.BackingSources {
				contracts[src.ContractID] = true
				rels[src.SourceRelationID] = true
				rels[src.TargetRelationID] = true
			}
			for _, item := range s.edge.Evidence {
				if item.EvidenceID != "" {
					ev[item.EvidenceID] = true
				}
			}
		}
	})
	limitHit := err != nil
	if !limitHit && count == 0 && data.cycleWithin(affected, relation) {
		limitHit = true
	}
	return stageCycleSummary{
		amplified:   count > 0,
		count:       count,
		limitHit:    limitHit,
		activeEdges: activeEdges,
		relations:   slices.Sorted(maps.Keys(rels)),
		contracts:   slices.Sorted(maps.Keys(contracts)),
		evidence:    slices.Sorted(maps.Keys(ev)),
	}
}

func (data *graph) cycleWithin(affected map[string]bool, relation string) bool {
	adj := data.adjacency([]string{relation}, "outbound")
	state := map[string]int{}
	var visitNode func(string) bool
	visitNode = func(id string) bool {
		if state[id] != 0 {
			return state[id] == 1
		}
		state[id] = 1
		for _, link := range adj[id] {
			if link.next != id && affected[link.next] && visitNode(link.next) {
				return true
			}
		}
		state[id] = 2
		return false
	}
	return slices.ContainsFunc(slices.Sorted(maps.Keys(affected)), visitNode)
}

func sumLinkedMitigantValue(g GraphView, exposureID string, mitigationAdj map[string][]step, finance *schema.GraphReasoningFinance) (int64, bool) {
	seen := map[string]bool{}
	var sum int64
	for _, link := range mitigationAdj[exposureID] {
		if link.edge.RelationType != finance.MitigationRelation {
			continue
		}
		asset, ok := g.node(link.next)
		if !ok || asset.EntityType != finance.MitigantEntity || seen[link.next] {
			continue
		}
		seen[link.next] = true
		val, ok := toInt64(asset.Properties[finance.MitigantValueProperty])
		if !ok || val < 0 {
			return 0, false
		}
		var sat bool
		sum, sat = addSaturated(sum, val)
		if sat {
			return 0, false
		}
	}
	return sum, len(seen) > 0
}

func extractRatioFromNode(enriched Node, exposure, collateral int64, finance *schema.GraphReasoningFinance) (int64, string, string, string, error) {
	if finance.RatioRule == "" {
		ratio, state, err := ltv(exposure, collateral, finance.WarnBps, finance.BreachBps)
		return ratio, state, "", "", err
	}
	var ratio int64
	found := false
	for _, m := range enriched.FunctionMetrics {
		if m.FunctionID == finance.RatioFunction && m.State == "computed" {
			if fnBps, ok := toInt64(m.Value); ok {
				ratio, found = fnBps, fnBps >= 0
			}
			break
		}
	}
	if finance.RatioFunction != "" && !found {
		return 0, unevaluated, finance.RatioRule, "", nil
	}
	if finance.RatioFunction == "" {
		var err error
		ratio, _, err = ltv(exposure, collateral, finance.WarnBps, finance.BreachBps)
		if err != nil {
			return 0, unevaluated, finance.RatioRule, "", err
		}
	}
	for _, v := range enriched.RuleVerdicts {
		if v.RuleID == finance.RatioRule {
			switch v.State {
			case "violation":
				return ratio, "breach", v.RuleID, v.Severity, nil
			case "pass":
				return ratio, "pass", v.RuleID, v.Severity, nil
			case "missing_evidence":
				return 0, unevaluated, v.RuleID, v.Severity, nil
			}
		}
	}
	return 0, unevaluated, finance.RatioRule, "", nil
}

func formatEffectPreview(model *schema.OntologyModel, act schema.ActionDef, target Node, params map[string]any) string {
	parts := []string{}
	for _, ef := range act.Effects {
		if ef.EffectType != "update_property" {
			continue
		}
		_, propName, hasDot := strings.Cut(ef.Target, ".")
		paramKey, hasPrefix := strings.CutPrefix(strings.TrimSpace(ef.Expression), "params.")
		if !hasDot || !hasPrefix {
			continue
		}
		val, ok := params[paramKey]
		if !ok {
			continue
		}
		propLabel := propName
		propType := ""
		if model != nil {
			if pDef, owns := entityOwnsProperty(model, target.EntityType, propName); owns {
				propLabel = cleanPropertyLabel(pDef, propName)
				propType = pDef.Type
			}
		}
		parts = append(parts, fmt.Sprintf("%s → %s", propLabel, formatMetricDisplay(val, propType)))
	}
	return cmp.Or(strings.Join(parts, " · "), act.Description)
}

func (data *graph) simulate(seeds []string, req QueryRequest, out *QueryResponse) error {
	return (*Service)(nil).simulateWithOntology(context.Background(), Scope{}, nil, nil, data, seeds, req, out)
}

// Both sides of a removed link must stay comparable, even when the
// original target is no longer reachable on the scenario canvas.
func simulationScope(baseline, shocked *graph, req QueryRequest, seeds []string, finance *schema.GraphReasoningFinance, out *QueryResponse) (Subgraph, []visit, map[string]bool) {
	shockedPreview, visits := shocked.expand(seeds, req)
	if len(shocked.delta.edges) > 0 {
		// A removed edge may disconnect a previously exposed facility. Keep its
		// comparison in the report without putting a deleted edge back on canvas.
		_, before := baseline.expand(seeds, req)
		seen := map[string]bool{}
		for _, v := range visits {
			seen[v.id] = true
		}
		for _, v := range before {
			if !seen[v.id] {
				visits = append(visits, v)
				seen[v.id] = true
			}
		}
		// A changed incoming edge still belongs in the comparison when
		// propagation is outbound only. Do not expand from its other end.
		if req.RelationShock != nil {
			shown := map[string]bool{}
			for _, edge := range shockedPreview.Edges {
				shown[edge.ID] = true
			}
			for _, id := range slices.Sorted(maps.Keys(shocked.delta.edges)) {
				edge := shocked.delta.edges[id]
				if edge == nil || shown[id] || !slices.Contains(req.Relations, edge.RelationType) {
					continue
				}
				from, to := edge.From, edge.To
				if !slices.Contains(seeds, from) {
					from, to = to, from
				}
				if !slices.Contains(seeds, from) {
					continue
				}
				shockedPreview.Edges = append(shockedPreview.Edges, *edge)
				if !seen[to] {
					visits = append(visits, visit{id: to, path: []string{from, to}, via: edge.Label})
					seen[to] = true
				}
			}
		}
	}
	extraActionTarget := map[string]bool{}
	if req.ActionSimulation != nil && strings.TrimSpace(req.ActionSimulation.TargetID) != "" {
		tid := strings.TrimSpace(req.ActionSimulation.TargetID)
		if !slices.ContainsFunc(visits, func(v visit) bool { return v.id == tid }) {
			if _, ok := baseline.node(tid); ok {
				visits = append(visits, visit{id: tid, path: []string{tid}, via: "模拟行动目标"})
				extraActionTarget[tid] = true
			}
		}
	}

	if finance != nil && (req.ScopeNodeIDs != nil || out.Baseline != nil) {
		anchors, checked := baseline.backing.Boundary[finance.MitigationRelation]
		for _, v := range visits {
			n, _ := baseline.node(v.id)
			if (n.EntityType == finance.ExposureEntity || n.EntityType == finance.MitigantEntity) && (!checked || slices.Contains(anchors, v.id)) {
				baseline.truncated, shocked.truncated = true, true
				out.Warnings = append(out.Warnings, "当前范围无法覆盖全部授信与押品，请在有权访问的完整范围内重新推演。")
				break
			}
		}
	}
	return shockedPreview, visits, extraActionTarget
}

type graphCalculation struct {
	adj   map[string][]step
	nodes map[string]Node
}

func (svc *Service) simulateWithOntology(
	ctx context.Context,
	scope Scope,
	model *schema.OntologyModel,
	bundle *ontologyAssetBundle,
	baseline *graph,
	seeds []string,
	req QueryRequest,
	out *QueryResponse,
) error {
	// Completeness belongs to this request, not to the shared input.
	view := *baseline
	baseline = &view
	var sourceSummary, shockSummary, actionSummary, cycleRelation string
	var finance *schema.GraphReasoningFinance
	var simulatedAct *schema.ActionDef
	if req.Spec != nil {
		sourceSummary, finance, cycleRelation = req.Spec.Labels.SourceShockSummary, req.Spec.Finance, req.Spec.CycleRelation
		if len(req.Relations) == 0 {
			req.Relations = req.Spec.Relations
		}
	}
	var canvasPreview Subgraph
	var visits []visit
	var extraActionTarget map[string]bool
	var previous graphCalculation
	plan := scenario.Plan[*graph, graphCalculation]{
		Base: baseline,
		Fork: (*graph).fork,
		Shock: scenario.Edit[*graph]{
			Inputs: []any{req.Shock, req.DisabledEdgeIDs, req.ExcludedBackingIDs, req.RelationShock},
			Apply: func(child *graph) error {
				var err error
				shockSummary, err = applyShockToGraph(model, child, seeds, req.Shock, sourceSummary)
				if err != nil {
					return err
				}
				edgeSummary, err := applyRelationEdits(child, seeds, req, model, out.AsOf)
				if err != nil {
					return err
				}
				if edgeSummary != "" && req.Shock == nil {
					shockSummary = edgeSummary
				} else if edgeSummary != "" {
					shockSummary += "；" + edgeSummary
				}
				canvasPreview, visits, extraActionTarget = simulationScope(baseline, child, req, seeds, finance, out)
				return nil
			},
		},
		Evaluate: func(ctx context.Context, stage string, view *graph) (graphCalculation, error) {
			adj := previous.adj
			if stage == scenario.Baseline || len(view.delta.edges) > 0 {
				adj = view.adjacency(nil, "both")
			} else if len(view.delta.changed) == 0 {
				return previous, nil
			}
			nodes := make(map[string]Node, len(visits))
			for _, v := range visits {
				if err := ctx.Err(); err != nil {
					return graphCalculation{}, err
				}
				n, _ := view.node(v.id)
				if svc != nil && model != nil && bundle != nil {
					n = svc.enrichNodeWithAdj(ctx, scope, model, bundle, view, adj, n)
				}
				nodes[v.id] = n
			}
			previous = graphCalculation{adj: adj, nodes: nodes}
			return previous, nil
		},
	}
	if out.Baseline != nil {
		plan.Basis = out.Baseline.ChangesDigest
	}
	if req.ActionSimulation != nil {
		plan.Action = &scenario.Edit[*graph]{Inputs: req.ActionSimulation, Apply: func(child *graph) error {
			var err error
			simulatedAct, actionSummary, err = applySimulatedAction(model, child, req.ActionSimulation)
			return err
		}}
	}
	stages, err := scenario.Run(ctx, plan)
	if err != nil {
		return err
	}
	// The canvas always has three slots. Without an action the last slot
	// displays the shocked result, without executing or recording an action.
	base, shock, final := stages[0], stages[1], stages[len(stages)-1]
	shocked, finalScenario := shock.View, final.View
	baseAllAdj, shockedAllAdj, finalAllAdj := base.Result.adj, shock.Result.adj, final.Result.adj
	baselineEnriched, shockedEnriched, finalEnriched := base.Result.nodes, shock.Result.nodes, final.Result.nodes
	canvasPreview.Nodes = canvasPreview.Nodes[:0]
	for _, id := range slices.Sorted(maps.Keys(finalEnriched)) {
		canvasPreview.Nodes = append(canvasPreview.Nodes, finalEnriched[id])
	}
	report := &SimulationReport{
		ReadOnly:        true,
		ShockSummary:    shockSummary,
		ActionSummary:   actionSummary,
		Stages:          []SimulationStageSnapshot{},
		FacilityImpacts: []FacilityImpact{},
		ImpactedNodes:   []ContagionNodeImpact{},
		ImpactedByType:  map[string][]string{},
		RuleTransitions: []RuleTransition{},
		ActionProposals: []ActionProposal{},
	}

	incomplete := baseline.truncated
	addTotal := func(total *int64, n int64) {
		v, overflow := addSaturated(*total, n)
		*total = v
		incomplete = incomplete || overflow
	}
	var applicableFacilityCount int
	var baseStageExp, shockStageExp, finalStageExp int64
	var baseStageColl, shockStageColl, finalStageColl int64
	var baseStageShortfall, shockStageShortfall, finalStageShortfall int64
	var baseStageBreaches, shockStageBreaches, finalStageBreaches int

	affected := map[string]bool{}
	for _, entry := range visits {
		baseNode := baselineEnriched[entry.id]
		shockNode := shockedEnriched[entry.id]
		finalNode := finalEnriched[entry.id]
		affected[baseNode.ID] = true

		impact := ContagionNodeImpact{
			NodeID:     baseNode.ID,
			Label:      baseNode.Label,
			EntityType: baseNode.EntityType,
			Hop:        len(entry.path) - 1,
			ViaPath:    entry.path,
			Severity:   "medium",
			Reason:     "经" + entry.via + "关联传导",
		}
		if extraActionTarget[baseNode.ID] {
			impact.Severity = "medium"
			impact.Reason = cmp.Or(actionSummary, "模拟行动作用目标")
		} else if impact.Hop > 0 && (req.RelationShock != nil || len(req.DisabledEdgeIDs)+len(req.ExcludedBackingIDs) > 0) {
			impact.Severity = "related"
			impact.Reason = "经" + entry.via + "关联，风险以规则判定为准"
		} else {
			switch impact.Hop {
			case 0:
				impact.Severity, impact.Reason = "source", shockSummary
			case 1:
				impact.Severity = "high"
			}
		}

		if finance != nil && baseNode.EntityType == finance.ExposureEntity {
			beforeExp, hasBeforeExp := toInt64(baseNode.Properties[finance.ExposureProperty])
			shockedExp, hasShockedExp := toInt64(shockNode.Properties[finance.ExposureProperty])
			afterExp, hasAfterExp := toInt64(finalNode.Properties[finance.ExposureProperty])
			validExp := hasBeforeExp && beforeExp >= 0 && hasShockedExp && shockedExp >= 0 && hasAfterExp && afterExp >= 0
			if !validExp {
				beforeExp, shockedExp, afterExp = 0, 0, 0
				out.Warnings = append(out.Warnings, baseNode.ID+" 缺少有效的"+finance.ExposureEntity+"."+finance.ExposureProperty+"，敞口/缓释比规则置为缺证停算")
			}
			impact.AtRiskExposureFen = afterExp
			var saturated bool
			report.TotalAtRiskExposureFen, saturated = addSaturated(report.TotalAtRiskExposureFen, afterExp)
			if saturated {
				incomplete = true
			}

			beforeColl, bOK := sumLinkedMitigantValue(baseline, baseNode.ID, baseAllAdj, finance)
			shockedColl, sOK := sumLinkedMitigantValue(shocked, shockNode.ID, shockedAllAdj, finance)
			afterColl, aOK := sumLinkedMitigantValue(finalScenario, finalNode.ID, finalAllAdj, finance)

			fac := FacilityImpact{
				FacilityID:         baseNode.ID,
				FacilityLabel:      baseNode.Label,
				ExposureAmountFen:  beforeExp,
				ShockedExposureFen: shockedExp,
				AfterExposureFen:   afterExp,
				BeforeCollateral:   beforeColl,
				ShockedCollateral:  shockedColl,
				AfterCollateral:    afterColl,
			}
			if baseline.truncated || !validExp || !bOK || !sOK || !aOK {
				incomplete = true
			} else {
				var baseEval Evaluator
				if svc != nil {
					baseEval = svc.eval
				}
				if bundle != nil {
					beforeLimit, bValid := computeEffectiveMitigationLimit(ctx, baseEval, bundle, baseline, baseAllAdj[baseNode.ID], finance)
					shockedLimit, sValid := computeEffectiveMitigationLimit(ctx, baseEval, bundle, shocked, shockedAllAdj[shockNode.ID], finance)
					afterLimit, aValid := computeEffectiveMitigationLimit(ctx, baseEval, bundle, finalScenario, finalAllAdj[finalNode.ID], finance)
					if !bValid || !sValid || !aValid {
						incomplete = true
					}
					fac.BeforeEffectiveLimitFen = beforeLimit
					fac.ShockedEffectiveLimitFen = shockedLimit
					fac.EffectiveLimitFen = afterLimit
					fac.BeforeShortfallFen = max(0, beforeExp-beforeLimit)
					fac.ShockedShortfallFen = max(0, shockedExp-shockedLimit)
					fac.AfterShortfallFen = max(0, afterExp-afterLimit)
				}
				bLtv, bState, bRule, bSev, err := extractRatioFromNode(baselineEnriched[baseNode.ID], beforeExp, beforeColl, finance)
				if err != nil {
					return err
				}
				sLtv, sState, sRule, sSev, err := extractRatioFromNode(shockedEnriched[shockNode.ID], shockedExp, shockedColl, finance)
				if err != nil {
					return err
				}
				aLtv, aState, aRule, aSev, err := extractRatioFromNode(finalEnriched[finalNode.ID], afterExp, afterColl, finance)
				if err != nil {
					return err
				}
				fac.BeforeLtvBps, fac.BeforeState = bLtv, bState
				fac.ShockedLtvBps, fac.ShockedState = sLtv, sState
				fac.AfterLtvBps, fac.AfterState = aLtv, aState
				fac.RuleID = cmp.Or(aRule, sRule, bRule)
				fac.RuleSeverity = cmp.Or(aSev, sSev, bSev)

				if bState == unevaluated || sState == unevaluated || aState == unevaluated {
					incomplete = true
				}
				applicableFacilityCount++
				addTotal(&baseStageExp, beforeExp)
				addTotal(&shockStageExp, shockedExp)
				addTotal(&finalStageExp, afterExp)
				addTotal(&baseStageColl, beforeColl)
				addTotal(&shockStageColl, shockedColl)
				addTotal(&finalStageColl, afterColl)
				addTotal(&baseStageShortfall, fac.BeforeShortfallFen)
				addTotal(&shockStageShortfall, fac.ShockedShortfallFen)
				addTotal(&finalStageShortfall, fac.AfterShortfallFen)
				if fac.BeforeState == "breach" {
					baseStageBreaches++
				}
				if fac.ShockedState == "breach" {
					shockStageBreaches++
				}
				if fac.AfterState == "breach" {
					finalStageBreaches++
				}
			}
			if fac.AfterState == "breach" && impact.Hop > 0 && (impact.Severity != "related" || fac.BeforeState != "breach") {
				impact.Severity = "critical"
			}
			report.FacilityImpacts = append(report.FacilityImpacts, fac)
		}

		// Compare Baseline -> Shocked -> Final Scenario Ontology Rule Verdicts on this node.
		baseVerdicts := map[string]NodeRuleVerdict{}
		for _, v := range baselineEnriched[baseNode.ID].RuleVerdicts {
			baseVerdicts[v.RuleID] = v
		}
		shockVerdicts := map[string]NodeRuleVerdict{}
		for _, v := range shockedEnriched[baseNode.ID].RuleVerdicts {
			shockVerdicts[v.RuleID] = v
		}
		for _, afterV := range finalEnriched[finalNode.ID].RuleVerdicts {
			if afterV.State == "inactive_draft" {
				continue
			}
			beforeV := baseVerdicts[afterV.RuleID]
			shockV := shockVerdicts[afterV.RuleID]
			beforeState := cmp.Or(beforeV.State, shockV.State, afterV.State)
			shockedState := cmp.Or(shockV.State, afterV.State)
			resolvedByAction := simulatedAct != nil && shockedState == "violation" && afterV.State == "pass"
			changed := beforeState != shockedState || shockedState != afterV.State
			if !changed && shockedState != "violation" && afterV.State != "violation" {
				continue
			}
			summary := afterV.Summary
			if resolvedByAction {
				summary = fmt.Sprintf("假设冲击下命中阻断，经模拟执行「%s」后恢复通过", cmp.Or(simulatedAct.Alias, simulatedAct.Name, simulatedAct.ID))
			}
			report.RuleTransitions = append(report.RuleTransitions, RuleTransition{
				NodeID:           finalNode.ID,
				NodeLabel:        finalNode.Label,
				EntityType:       finalNode.EntityType,
				RuleID:           afterV.RuleID,
				RuleName:         afterV.Name,
				Severity:         afterV.Severity,
				BeforeState:      beforeState,
				ShockedState:     shockedState,
				AfterState:       afterV.State,
				Changed:          changed,
				ResolvedByAction: resolvedByAction,
				Summary:          summary,
			})
		}

		// Collect Ontology Action Proposals triggered in the shocked scenario.
		if model != nil {
			finalVerdictByRule := map[string]NodeRuleVerdict{}
			for _, fv := range finalEnriched[finalNode.ID].RuleVerdicts {
				finalVerdictByRule[fv.RuleID] = fv
			}
			for _, cand := range shockedEnriched[baseNode.ID].CandidateActions {
				var actDef schema.ActionDef
				for _, a := range model.Actions {
					if a.ID == cand.ActionID {
						actDef = a
						break
					}
				}
				isSimulated := req.ActionSimulation != nil &&
					strings.TrimSpace(req.ActionSimulation.ActionID) == cand.ActionID &&
					strings.TrimSpace(req.ActionSimulation.TargetID) == baseNode.ID
				paramsUsed := cand.SuggestedParameters
				if isSimulated && len(req.ActionSimulation.Parameters) > 0 {
					paramsUsed = maps.Clone(req.ActionSimulation.Parameters)
				}
				if paramsUsed == nil {
					paramsUsed = map[string]any{}
				}
				resolved := false
				if isSimulated && cand.TriggerRuleID != "" {
					resolved = finalVerdictByRule[cand.TriggerRuleID].State == "pass"
				}
				report.ActionProposals = append(report.ActionProposals, ActionProposal{
					ActionID:            cand.ActionID,
					Label:               cand.Label,
					Description:         cand.Description,
					TargetID:            baseNode.ID,
					TargetLabel:         baseNode.Label,
					TargetEntity:        baseNode.EntityType,
					RequiresApproval:    cand.RequiresApproval,
					TriggerRuleID:       cand.TriggerRuleID,
					SuggestedParameters: paramsUsed,
					EffectPreview:       formatEffectPreview(model, actDef, baseNode, paramsUsed),
					Simulated:           isSimulated,
					ResolvedViolation:   resolved,
					SceneViewID:         cand.SceneViewID,
				})
			}
		}

		report.ImpactedNodes = append(report.ImpactedNodes, impact)
		report.ImpactedByType[baseNode.EntityType] = append(report.ImpactedByType[baseNode.EntityType], baseNode.ID)
	}
	for _, ids := range report.ImpactedByType {
		slices.Sort(ids)
	}
	slices.SortStableFunc(report.RuleTransitions, func(a, b RuleTransition) int {
		return cmp.Or(cmp.Compare(a.NodeID, b.NodeID), cmp.Compare(a.RuleID, b.RuleID))
	})
	slices.SortStableFunc(report.ActionProposals, func(a, b ActionProposal) int {
		aHasRule := a.TriggerRuleID != ""
		bHasRule := b.TriggerRuleID != ""
		if aHasRule != bHasRule {
			if aHasRule {
				return -1
			}
			return 1
		}
		return 0
	})
	countStageViolations := func(enriched map[string]Node) int {
		count := 0
		for _, entry := range visits {
			for _, v := range enriched[entry.id].RuleVerdicts {
				if v.State == "violation" {
					count++
				}
			}
		}
		return count
	}
	if !incomplete && applicableFacilityCount > 1 {
		out.Warnings = append(out.Warnings, "合计按授信逐笔相加，共用押品可能重复计入，不能据此判断可用额度。")
	}
	aggLtv := func(stage int, exp, coll int64) int64 {
		if incomplete || applicableFacilityCount == 0 || finance == nil {
			return 0
		}
		// A single facility has already been rounded by the published function.
		if applicableFacilityCount == 1 {
			f := report.FacilityImpacts[0]
			return [3]int64{f.BeforeLtvBps, f.ShockedLtvBps, f.AfterLtvBps}[stage]
		}
		ratio, _, err := ltv(exp, coll, finance.WarnBps, finance.BreachBps)
		if err != nil {
			return maxLtvCapBps
		}
		return ratio
	}
	stageLabels := [3]string{"现状基线", "冲击后（无应对）", "叠加行动后"}
	if req.Spec != nil {
		stageLabels = [3]string{
			cmp.Or(req.Spec.Labels.StageBaseline, stageLabels[0]),
			cmp.Or(req.Spec.Labels.StageShocked, stageLabels[1]),
			cmp.Or(req.Spec.Labels.StageRemediated, stageLabels[2]),
		}
	}
	var cyclesByStage [3]stageCycleSummary
	if cycleRelation != "" && !incomplete {
		cyclesByStage[0] = baseline.stageCycles(ctx, affected, cycleRelation, req.MaxHops)
		cyclesByStage[1] = shocked.stageCycles(ctx, affected, cycleRelation, req.MaxHops)
		cyclesByStage[2] = cyclesByStage[1]
		if final.Name == scenario.Remediated {
			cyclesByStage[2] = finalScenario.stageCycles(ctx, affected, cycleRelation, req.MaxHops)
		}
		if cyclesByStage[0].limitHit || cyclesByStage[1].limitHit || cyclesByStage[2].limitHit {
			incomplete = true
		}
	}
	report.Stages = []SimulationStageSnapshot{
		{
			Stage:                   base.Name,
			Label:                   stageLabels[0],
			Applied:                 true,
			CycleAmplified:          cyclesByStage[0].amplified,
			CycleCount:              cyclesByStage[0].count,
			ApplicableFacilityCount: applicableFacilityCount,
			AtRiskExposureFen:       baseStageExp,
			TotalCollateralFen:      baseStageColl,
			TotalShortfallFen:       baseStageShortfall,
			AggregateLtvBps:         aggLtv(0, baseStageExp, baseStageColl),
			FacilityBreachCount:     baseStageBreaches,
			RuleViolationCount:      countStageViolations(baselineEnriched),
		},
		{
			Stage:                   shock.Name,
			Label:                   stageLabels[1],
			Applied:                 true,
			CycleAmplified:          cyclesByStage[1].amplified,
			CycleCount:              cyclesByStage[1].count,
			ApplicableFacilityCount: applicableFacilityCount,
			AtRiskExposureFen:       shockStageExp,
			TotalCollateralFen:      shockStageColl,
			TotalShortfallFen:       shockStageShortfall,
			AggregateLtvBps:         aggLtv(1, shockStageExp, shockStageColl),
			FacilityBreachCount:     shockStageBreaches,
			RuleViolationCount:      countStageViolations(shockedEnriched),
		},
		{
			Stage:                   scenario.Remediated,
			Label:                   stageLabels[2],
			Applied:                 final.Name == scenario.Remediated,
			CycleAmplified:          cyclesByStage[2].amplified,
			CycleCount:              cyclesByStage[2].count,
			ApplicableFacilityCount: applicableFacilityCount,
			AtRiskExposureFen:       finalStageExp,
			TotalCollateralFen:      finalStageColl,
			TotalShortfallFen:       finalStageShortfall,
			AggregateLtvBps:         aggLtv(2, finalStageExp, finalStageColl),
			FacilityBreachCount:     finalStageBreaches,
			RuleViolationCount:      countStageViolations(finalEnriched),
		},
	}
	report.ImpactedCount = len(visits)
	if cycleRelation != "" {
		report.CycleAmplified = cyclesByStage[2].amplified
	}
	report.State = "evaluated"
	for i := range report.Stages {
		report.Stages[i].State = report.State
	}
	out.Simulation, out.Graph = report, canvasPreview
	hasRuleTrace := finance != nil && finance.RatioRule != "" && len(report.FacilityImpacts) > 0
	hasCycleTrace := cycleRelation != "" && len(affected) > 0
	if model != nil && (hasRuleTrace || hasCycleTrace) {
		if err := recordSimulation(scope, model, req, seeds, out, stages, simulatedAct, cycleRelation, len(affected), cyclesByStage, incomplete); err != nil {
			return err
		}
	}
	if incomplete {
		out.withholdSimulation()
	}
	out.limitSimulationPreview(visits)
	return nil
}
