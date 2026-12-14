package graphreasoning

import (
	"fmt"
	"maps"
	"math/bits"
	"slices"

	"dintal.io/ontology/query"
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

func (data *graph) shock(seeds []string, spec *ShockSpec) (map[string]int64, string, error) {
	overrides := map[string]int64{}
	if spec == nil || spec.Property == "default_shock" || spec.Property == "" {
		if spec != nil && (spec.OverrideValue != nil || spec.DeltaPctBps != 0) {
			return nil, "", query.ErrInvalid
		}
		return overrides, fmt.Sprintf("%d 个风险源发生违约，沿关联关系传播", len(seeds)), nil
	}
	if spec.Property != "appraised_value_fen" || spec.DeltaPctBps < -10000 || spec.DeltaPctBps > maxSafe ||
		spec.OverrideValue != nil && (spec.DeltaPctBps != 0 || *spec.OverrideValue < 0 || *spec.OverrideValue > maxSafe) {
		return nil, "", query.ErrInvalid
	}
	for _, id := range seeds {
		if spec.EntityID != "" && id != spec.EntityID {
			continue
		}
		node := data.nodes[id]
		before, ok := node.Properties[spec.Property].(int64)
		if node.EntityType != "CollateralAsset" || !ok || before < 0 {
			return nil, "", query.ErrInvalid
		}
		if spec.OverrideValue != nil {
			overrides[id] = *spec.OverrideValue
		} else {
			after, err := scaled(before, 10000+spec.DeltaPctBps, 10000)
			if err != nil {
				return nil, "", err
			}
			overrides[id] = after
		}
	}
	if len(overrides) == 1 {
		for id, after := range overrides {
			node := data.nodes[id]
			return overrides, fmt.Sprintf("%s 评估值由 %d 分调整为 %d 分", node.Label, node.Properties[spec.Property], after), nil
		}
	}
	return overrides, fmt.Sprintf("调整 %d 项押品的评估值", len(overrides)), nil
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

func (data *graph) facility(node Node, exposure int64, validExposure bool, mitigation []step, overrides map[string]int64, out *QueryResponse) (FacilityImpact, error) {
	impact := FacilityImpact{FacilityID: node.ID, FacilityLabel: node.Label, ExposureAmountFen: exposure}
	seen := map[string]bool{}
	for _, link := range mitigation {
		asset := data.nodes[link.next]
		if asset.EntityType != "CollateralAsset" || seen[link.next] {
			continue
		}
		seen[link.next] = true
		before, _ := asset.Properties["appraised_value_fen"].(int64)
		if before < 0 {
			out.Warnings = append(out.Warnings, asset.ID+" 评估值 appraised_value_fen 为负数，已按 0 分处理")
			before = 0
		}
		after, ok := overrides[asset.ID]
		if !ok {
			after = before
		} else if after < 0 {
			after = 0
		}
		var satBefore, satAfter bool
		impact.BeforeCollateral, satBefore = addSaturated(impact.BeforeCollateral, before)
		impact.AfterCollateral, satAfter = addSaturated(impact.AfterCollateral, after)
		if satBefore || satAfter {
			out.Warnings = append(out.Warnings, node.ID+" 关联押品累计估值超过安全整数上限，已按上限饱和计算")
		}
	}
	if !validExposure {
		impact.BeforeState, impact.AfterState = "unknown", "unknown"
		return impact, nil
	}
	var err error
	impact.BeforeLtvBps, impact.BeforeState, err = ltv(exposure, impact.BeforeCollateral)
	if err != nil {
		return impact, err
	}
	impact.AfterLtvBps, impact.AfterState, err = ltv(exposure, impact.AfterCollateral)
	return impact, err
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

func (data *graph) simulate(seeds []string, req QueryRequest, out *QueryResponse) error {
	overrides, summary, err := data.shock(seeds, req.Shock)
	if err != nil {
		return err
	}
	report := &SimulationReport{ReadOnly: true, ShockSummary: summary, FacilityImpacts: []FacilityImpact{}, ImpactedNodes: []ContagionNodeImpact{}, ImpactedByType: map[string][]string{}}
	if len(req.Relations) == 0 {
		req.Relations = []string{guarantee, "facility_mitigation", "credit_obligation", "equity_ownership", "consolidation"}
	}
	preview, visits := data.expand(seeds, req)
	mitigation := data.adjacency([]string{"facility_mitigation"}, "both")
	affected := map[string]bool{}
	for _, entry := range visits {
		node := data.nodes[entry.id]
		affected[node.ID] = true
		impact := ContagionNodeImpact{NodeID: node.ID, Label: node.Label, EntityType: node.EntityType, Hop: len(entry.path) - 1, ViaPath: entry.path, Severity: "medium", Reason: "经" + entry.via + "关联"}
		switch impact.Hop {
		case 0:
			impact.Severity, impact.Reason = "source", summary
		case 1:
			impact.Severity = "high"
		}
		if node.EntityType == "CreditFacility" {
			exposure, hasExp := node.Properties["exposure_amount_fen"].(int64)
			if !hasExp || exposure < 0 {
				exposure = 0
				hasExp = false
				out.Warnings = append(out.Warnings, node.ID+" 缺少有效授信风险敞口字段 exposure_amount_fen，LTV 判定置为 unknown")
			}
			impact.AtRiskExposureFen = exposure
			var saturated bool
			report.TotalAtRiskExposureFen, saturated = addSaturated(report.TotalAtRiskExposureFen, exposure)
			if saturated {
				out.Warnings = append(out.Warnings, "累计受险授信敞口超过安全整数上限，已按上限饱和计算")
			}
			facility, err := data.facility(node, exposure, hasExp, mitigation[node.ID], overrides, out)
			if err != nil {
				return err
			}
			if facility.AfterState == "breach" && impact.Hop > 0 {
				impact.Severity = "critical"
			}
			report.FacilityImpacts = append(report.FacilityImpacts, facility)
		}
		report.ImpactedNodes = append(report.ImpactedNodes, impact)
		report.ImpactedByType[node.EntityType] = append(report.ImpactedByType[node.EntityType], node.ID)
	}
	for _, ids := range report.ImpactedByType {
		slices.Sort(ids)
	}
	report.ImpactedCount = len(visits)
	report.CycleAmplified = data.guaranteeCycle(affected)
	out.Simulation, out.Graph = report, preview
	return nil
}
