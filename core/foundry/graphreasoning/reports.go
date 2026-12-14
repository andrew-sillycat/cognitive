package graphreasoning

import (
	"fmt"
	"slices"
	"strings"
)

func describe(path []string, links []*Edge) PathResult {
	result := PathResult{Hops: len(links), NodeIDs: slices.Clone(path), EdgeIDs: []string{}, Summary: path[0]}
	for index, edge := range links {
		result.EdgeIDs = append(result.EdgeIDs, edge.ID)
		if edge.From == path[index] {
			result.Summary += " —[" + edge.Label + "]→ " + path[index+1]
		} else {
			result.Summary += " ←[" + edge.Label + "]— " + path[index+1]
		}
	}
	return result
}

func cycle(path []string, links []*Edge) (CycleResult, bool) {
	detail := describe(path, links)
	result := CycleResult{
		Length:    detail.Hops,
		NodeIDs:   detail.NodeIDs,
		EdgeIDs:   detail.EdgeIDs,
		Summary:   detail.Summary,
		Relations: []string{},
		RiskLevel: "medium",
	}
	hasPositive := false
	missingAmount := false
	for _, edge := range links {
		result.Relations = append(result.Relations, edge.RelationType)
		amount, ok := edge.Properties["amount_fen"].(int64)
		if !ok {
			amount, ok = edge.Properties["guarantee_amount_fen"].(int64)
		}
		if !ok || amount <= 0 {
			missingAmount = true
			continue
		}
		if !hasPositive || amount < result.MinAmountFen {
			result.MinAmountFen = amount
			hasPositive = true
		}
		if result.TotalAmountFen > maxSafe-amount {
			result.TotalAmountFen = maxSafe
		} else {
			result.TotalAmountFen += amount
		}
	}
	if result.MinAmountFen > 0 {
		result.RiskLevel = "high"
	}
	return result, hasPositive && missingAmount
}

func (data *graph) ownershipRelations(req QueryRequest) []string {
	const equity, control = "equity_ownership", "actual_control"
	if len(req.Relations) > 0 && !(slices.Contains(req.Relations, equity) && slices.Contains(req.Relations, control)) {
		return req.Relations
	}
	preferred := control
	for _, edge := range data.edges {
		if edge.To == req.TargetID && edge.RelationType == equity {
			preferred = equity
			break
		}
	}
	selected := []string{preferred}
	for _, key := range req.Relations {
		if key != equity && key != control {
			selected = append(selected, key)
		}
	}
	return selected
}

func weight(edge *Edge, field string) (int64, bool) {
	value, ok := edge.Properties[field].(int64)
	if field == "" {
		value, ok = edge.Properties["share_bps"].(int64)
		if !ok {
			value, ok = edge.Properties["beneficial_bps"].(int64)
		}
	}
	return value, ok && value >= 0 && value <= 10000
}

func percent(bps int64) string {
	return fmt.Sprintf("%d.%02d%%", bps/100, bps%100)
}

func (data *graph) addHolding(holders map[string]*PenetrationHolder, path []string, links []*Edge, field string) {
	result := PenetrationPath{NodeIDs: slices.Clone(path), EdgeIDs: []string{}, StepWeightsBps: []int64{}, EffectiveBps: 10000}
	slices.Reverse(result.NodeIDs)
	parts := []string{}
	for index := len(links) - 1; index >= 0; index-- {
		edge := links[index]
		bps, _ := weight(edge, field)
		result.EdgeIDs = append(result.EdgeIDs, edge.ID)
		result.StepWeightsBps = append(result.StepWeightsBps, bps)
		result.EffectiveBps = result.EffectiveBps * bps / 10000
		parts = append(parts, percent(bps))
	}
	result.Formula = strings.Join(parts, " × ") + " = " + percent(result.EffectiveBps)
	id := result.NodeIDs[0]
	holder := holders[id]
	if holder == nil {
		node := data.nodes[id]
		holder = &PenetrationHolder{HolderID: id, HolderLabel: node.Label, HolderType: node.EntityType, Paths: []PenetrationPath{}}
		holders[id] = holder
	}
	if len(links) == 1 {
		holder.DirectBps += result.EffectiveBps
	} else {
		holder.IndirectBps += result.EffectiveBps
	}
	holder.TotalBps = holder.DirectBps + holder.IndirectBps
	holder.Paths = append(holder.Paths, result)
}
