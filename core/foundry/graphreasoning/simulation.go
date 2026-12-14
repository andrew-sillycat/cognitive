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

	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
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

func ltv(exposure, collateral int64) (int64, string, error) {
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
	case ratio > 8500:
		return ratio, "breach", nil
	case ratio > 7000:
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

func applyShockToGraph(model *schema.OntologyModel, scenario *graph, seeds []string, spec *ShockSpec) (string, error) {
	if spec == nil || spec.Property == "default_shock" || strings.TrimSpace(spec.Property) == "" {
		if spec != nil && (spec.OverrideValue != nil || spec.DeltaPctBps != 0) {
			return "", query.ErrInvalid
		}
		return fmt.Sprintf("%d 个风险源主体发生违约，沿本体关联关系传播", len(seeds)), nil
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
		node, ok := scenario.nodes[id]
		if !ok {
			return "", query.ErrInvalid
		}
		propLabel := propKey
		propType := "money_fen"
		if model != nil {
			propDef, owns := entityOwnsProperty(model, node.EntityType, propKey)
			if !owns || !isNumericOntologyType(propDef.Type) {
				return "", query.ErrInvalid
			}
			propLabel = cleanPropertyLabel(propDef, propKey)
			propType = propDef.Type
		}
		before, ok := toInt64(node.Properties[propKey])
		if !ok || before < 0 {
			return "", query.ErrInvalid
		}
		var after int64
		if spec.OverrideValue != nil {
			after = *spec.OverrideValue
			if propType == "rate_bps" && after > 10000 {
				return "", query.ErrInvalid
			}
		} else {
			var err error
			after, err = scaled(before, 10000+spec.DeltaPctBps, 10000)
			if err != nil {
				return "", err
			}
			if propType == "rate_bps" && after > 10000 {
				after = 10000
			}
		}
		node.Properties[propKey] = after
		scenario.nodes[id] = node
		applied = append(applied, shockRecord{
			nodeLabel: node.Label,
			propLabel: propLabel,
			propType:  propType,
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
			formatMetricDisplay(rec.before, rec.propType),
			formatMetricDisplay(rec.after, rec.propType),
		), nil
	}
	return fmt.Sprintf("批量调整 %d 个实体的 %s", len(applied), applied[0].propLabel), nil
}

func applyDisabledEdges(scenario *graph, disabledIDs []string) (string, error) {
	if len(disabledIDs) == 0 {
		return "", nil
	}
	cleaned, err := cleanIDs(disabledIDs, 50)
	if err != nil {
		return "", err
	}
	drop := make(map[string]bool, len(cleaned))
	for _, id := range cleaned {
		drop[id] = true
	}
	kept := make([]Edge, 0, len(scenario.edges))
	found := 0
	for _, e := range scenario.edges {
		if drop[e.ID] {
			found++
			continue
		}
		kept = append(kept, e)
	}
	if found != len(cleaned) {
		return "", sql.ErrNoRows
	}
	scenario.edges = kept
	return fmt.Sprintf("临时解除 %d 条本体关联边", found), nil
}

func applySimulatedAction(model *schema.OntologyModel, scenario *graph, sim *ActionSimulationSpec) (*schema.ActionDef, string, error) {
	if sim == nil {
		return nil, "", nil
	}
	actionID := strings.TrimSpace(sim.ActionID)
	targetID := strings.TrimSpace(sim.TargetID)
	if model == nil || actionID == "" || targetID == "" {
		return nil, "", query.ErrInvalid
	}
	var act *schema.ActionDef
	for i := range model.Actions {
		if model.Actions[i].ID == actionID {
			act = &model.Actions[i]
			break
		}
	}
	if act == nil {
		return nil, "", query.ErrInvalid
	}
	targetNode, ok := scenario.nodes[targetID]
	if !ok {
		return nil, "", sql.ErrNoRows
	}
	allowedTargets := model.ExpandSubjectTypes(act.TargetEntity)
	if act.TargetEntity != targetNode.EntityType && !slices.Contains(allowedTargets, targetNode.EntityType) {
		return nil, "", query.ErrInvalid
	}
	paramDefs := make(map[string]schema.ActionParamDef, len(act.Parameters))
	for _, p := range act.Parameters {
		paramDefs[p.Name] = p
	}
	normalizedParams := make(map[string]any, len(sim.Parameters))
	for k, v := range sim.Parameters {
		pDef, exists := paramDefs[k]
		if !exists {
			return nil, "", query.ErrInvalid
		}
		if isNumericOntologyType(pDef.Type) {
			num, ok := toInt64(v)
			if !ok || num < 0 || num > maxSafe || (pDef.Type == "rate_bps" && num > 10000) {
				return nil, "", query.ErrInvalid
			}
			normalizedParams[k] = num
		} else {
			str, ok := v.(string)
			if !ok || utf8.RuneCountInString(str) > 240 || (pDef.Required && strings.TrimSpace(str) == "") {
				return nil, "", query.ErrInvalid
			}
			normalizedParams[k] = strings.TrimSpace(str)
		}
	}
	for _, p := range act.Parameters {
		if p.Required {
			if _, ok := normalizedParams[p.Name]; !ok {
				return nil, "", query.ErrInvalid
			}
		}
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
	scenario.nodes[targetID] = targetNode
	actLabel := cmp.Or(act.Alias, act.Name, act.ID)
	summary := fmt.Sprintf("模拟执行本体行动「%s」作用于 %s", actLabel, targetNode.Label)
	if len(effectParts) > 0 {
		summary += "（" + strings.Join(effectParts, "；") + "）"
	}
	return act, summary, nil
}

func (data *graph) guaranteeCycle(affected map[string]bool) bool {
	adj := data.adjacency([]string{guarantee}, "outbound")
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

func sumLinkedCollateral(g *graph, facilityID string, mitigationAdj map[string][]step, warnings *[]string) int64 {
	seen := map[string]bool{}
	var sum int64
	for _, link := range mitigationAdj[facilityID] {
		asset, ok := g.nodes[link.next]
		if !ok || asset.EntityType != "CollateralAsset" || seen[link.next] {
			continue
		}
		seen[link.next] = true
		val, _ := toInt64(asset.Properties["appraised_value_fen"])
		if val < 0 {
			if warnings != nil {
				*warnings = append(*warnings, asset.ID+" 评估净值为负数，已按 0 处理")
			}
			val = 0
		}
		var sat bool
		sum, sat = addSaturated(sum, val)
		if sat && warnings != nil {
			*warnings = append(*warnings, facilityID+" 关联押品累计估值超过安全整数上限，已按上限饱和计算")
		}
	}
	return sum
}

func extractLtvFromNode(enriched Node, exposure, collateral int64) (int64, string, string, string, error) {
	ratio, fallbackState, err := ltv(exposure, collateral)
	if err != nil {
		return 0, "", "", "", err
	}
	for _, m := range enriched.FunctionMetrics {
		if m.FunctionID == "calc_collateral_ltv_bps" && m.State == "computed" {
			if fnBps, ok := toInt64(m.Value); ok {
				ratio = min(fnBps, maxLtvCapBps)
			}
			break
		}
	}
	for _, v := range enriched.RuleVerdicts {
		if v.RuleID == "RULE_FACILITY_COLLATERAL_LTV" {
			switch v.State {
			case "violation":
				return ratio, "breach", v.RuleID, v.Severity, nil
			case "pass":
				return ratio, "pass", v.RuleID, v.Severity, nil
			case "missing_evidence":
				return ratio, "unknown", v.RuleID, v.Severity, nil
			}
		}
	}
	return ratio, fallbackState, "", "", nil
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
	shocked := baseline.clone()
	shockSummary, err := applyShockToGraph(model, shocked, seeds, req.Shock)
	if err != nil {
		return err
	}
	edgeSummary, err := applyDisabledEdges(shocked, req.DisabledEdgeIDs)
	if err != nil {
		return err
	}
	if edgeSummary != "" {
		shockSummary += "；" + edgeSummary
	}

	finalScenario := shocked
	var simulatedAct *schema.ActionDef
	actionSummary := ""
	if req.ActionSimulation != nil {
		finalScenario = shocked.clone()
		simulatedAct, actionSummary, err = applySimulatedAction(model, finalScenario, req.ActionSimulation)
		if err != nil {
			return err
		}
	}

	if len(req.Relations) == 0 {
		req.Relations = []string{guarantee, "facility_mitigation", "credit_obligation", "equity_ownership", "consolidation"}
	}
	shockedPreview, visits := shocked.expand(seeds, req)
	extraActionTarget := map[string]bool{}
	if req.ActionSimulation != nil && strings.TrimSpace(req.ActionSimulation.TargetID) != "" {
		tid := strings.TrimSpace(req.ActionSimulation.TargetID)
		if !slices.ContainsFunc(visits, func(v visit) bool { return v.id == tid }) {
			if _, ok := baseline.nodes[tid]; ok {
				visits = append(visits, visit{id: tid, path: []string{tid}, via: "模拟行动目标"})
				extraActionTarget[tid] = true
			}
		}
	}

	visitNodeSet := make(map[string]bool, len(visits))
	for _, v := range visits {
		visitNodeSet[v.id] = true
	}
	baselineSub := baseline.subgraph(visitNodeSet, nil)
	shockedSub := shocked.subgraph(visitNodeSet, nil)
	finalSub := finalScenario.subgraph(visitNodeSet, nil)
	// Preserve expand's exact edge selection on the post-shock topology.
	previewEdgeSet := make(map[string]bool, len(shockedPreview.Edges))
	for _, e := range shockedPreview.Edges {
		previewEdgeSet[e.ID] = true
	}
	canvasPreview := finalScenario.subgraph(visitNodeSet, previewEdgeSet)
	canvasPreview.Truncated = shockedPreview.Truncated

	if svc != nil && model != nil && bundle != nil {
		svc.enrichSubgraph(ctx, scope, model, bundle, baseline, &baselineSub)
		svc.enrichSubgraph(ctx, scope, model, bundle, shocked, &shockedSub)
		svc.enrichSubgraph(ctx, scope, model, bundle, finalScenario, &finalSub)
		svc.enrichSubgraph(ctx, scope, model, bundle, finalScenario, &canvasPreview)
	}

	baselineEnriched := make(map[string]Node, len(baselineSub.Nodes))
	for _, n := range baselineSub.Nodes {
		baselineEnriched[n.ID] = n
	}
	shockedEnriched := make(map[string]Node, len(shockedSub.Nodes))
	for _, n := range shockedSub.Nodes {
		shockedEnriched[n.ID] = n
	}
	finalEnriched := make(map[string]Node, len(finalSub.Nodes))
	for _, n := range finalSub.Nodes {
		finalEnriched[n.ID] = n
	}

	baseMitAdj := baseline.adjacency([]string{"facility_mitigation"}, "both")
	finalMitAdj := finalScenario.adjacency([]string{"facility_mitigation"}, "both")
	finalAllAdj := finalScenario.adjacency(nil, "both")
	baseAllAdj := baseline.adjacency(nil, "both")

	report := &SimulationReport{
		ReadOnly:        true,
		ShockSummary:    shockSummary,
		ActionSummary:   actionSummary,
		FacilityImpacts: []FacilityImpact{},
		ImpactedNodes:   []ContagionNodeImpact{},
		ImpactedByType:  map[string][]string{},
		RuleTransitions: []RuleTransition{},
		ActionProposals: []ActionProposal{},
	}

	affected := map[string]bool{}
	for _, entry := range visits {
		baseNode := baseline.nodes[entry.id]
		finalNode := finalScenario.nodes[entry.id]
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
		} else {
			switch impact.Hop {
			case 0:
				impact.Severity, impact.Reason = "source", shockSummary
			case 1:
				impact.Severity = "high"
			}
		}

		if baseNode.EntityType == "CreditFacility" {
			beforeExp, hasBeforeExp := toInt64(baseNode.Properties["exposure_amount_fen"])
			afterExp, hasAfterExp := toInt64(finalNode.Properties["exposure_amount_fen"])
			validExp := hasBeforeExp && beforeExp >= 0 && hasAfterExp && afterExp >= 0
			if !validExp {
				beforeExp, afterExp = 0, 0
				out.Warnings = append(out.Warnings, baseNode.ID+" 缺少有效风险敞口/存续余额，LTV 规则置为缺证停算")
			}
			impact.AtRiskExposureFen = afterExp
			var saturated bool
			report.TotalAtRiskExposureFen, saturated = addSaturated(report.TotalAtRiskExposureFen, afterExp)
			if saturated {
				out.Warnings = append(out.Warnings, "累计受险授信敞口超过安全整数上限，已按上限饱和计算")
			}

			beforeColl := sumLinkedCollateral(baseline, baseNode.ID, baseMitAdj, &out.Warnings)
			afterColl := sumLinkedCollateral(finalScenario, finalNode.ID, finalMitAdj, nil)

			fac := FacilityImpact{
				FacilityID:        baseNode.ID,
				FacilityLabel:     baseNode.Label,
				ExposureAmountFen: beforeExp,
				AfterExposureFen:  afterExp,
				BeforeCollateral:  beforeColl,
				AfterCollateral:   afterColl,
			}
			if !validExp {
				fac.BeforeState, fac.AfterState = "unknown", "unknown"
			} else {
				var baseEval Evaluator
				if svc != nil {
					baseEval = svc.eval
				}
				if bundle != nil {
					beforeLimit := computeFacilityEffectiveLimit(ctx, baseEval, bundle, baseline, baseAllAdj[baseNode.ID], baseNode)
					afterLimit := computeFacilityEffectiveLimit(ctx, baseEval, bundle, finalScenario, finalAllAdj[finalNode.ID], finalNode)
					fac.EffectiveLimitFen = afterLimit
					if beforeExp > beforeLimit && beforeLimit > 0 {
						fac.BeforeShortfallFen = beforeExp - beforeLimit
					}
					if afterExp > afterLimit && afterLimit > 0 {
						fac.AfterShortfallFen = afterExp - afterLimit
					} else if afterColl == 0 && afterExp > 0 {
						fac.AfterShortfallFen = afterExp
					}
				}
				bLtv, bState, bRule, bSev, err := extractLtvFromNode(baselineEnriched[baseNode.ID], beforeExp, beforeColl)
				if err != nil {
					return err
				}
				aLtv, aState, aRule, aSev, err := extractLtvFromNode(finalEnriched[finalNode.ID], afterExp, afterColl)
				if err != nil {
					return err
				}
				fac.BeforeLtvBps, fac.BeforeState = bLtv, bState
				fac.AfterLtvBps, fac.AfterState = aLtv, aState
				fac.RuleID = cmp.Or(aRule, bRule)
				fac.RuleSeverity = cmp.Or(aSev, bSev)
			}
			if fac.AfterState == "breach" && impact.Hop > 0 {
				impact.Severity = "critical"
			}
			report.FacilityImpacts = append(report.FacilityImpacts, fac)
		}

		// Compare Baseline vs Final Scenario Ontology Rule Verdicts on this node.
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
			resolvedByAction := simulatedAct != nil && shockV.State == "violation" && afterV.State == "pass"
			changed := beforeV.State != afterV.State || resolvedByAction
			if !changed && afterV.State != "violation" {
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
				BeforeState:      cmp.Or(beforeV.State, afterV.State),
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
	report.ImpactedCount = len(visits)
	report.CycleAmplified = finalScenario.guaranteeCycle(affected)
	out.Simulation, out.Graph = report, canvasPreview
	return nil
}
