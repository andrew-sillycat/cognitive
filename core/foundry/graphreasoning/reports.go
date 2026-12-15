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

func edgeAmount(edge *Edge, fields []string) (int64, bool) {
	for _, key := range fields {
		if amount, ok := edge.Properties[key].(int64); ok {
			return amount, true
		}
	}
	return 0, false
}

func cycle(path []string, links []*Edge, amountFields []string) (CycleResult, bool) {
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
		amount, ok := edgeAmount(edge, amountFields)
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

func (spec *searchSpec) edgeWeight(edge *Edge, field string) (int64, bool) {
	fields := []string{field}
	if field == "" {
		fields = spec.WeightFields
	}
	for _, key := range fields {
		if value, ok := edge.Properties[key].(int64); ok && value >= 0 && value <= spec.WeightBasisBps {
			return value, true
		}
	}
	return 0, false
}

func percent(bps int64) string {
	return fmt.Sprintf("%d.%02d%%", bps/100, bps%100)
}

func (data *graph) addHolding(holders map[string]*PenetrationHolder, path []string, links []*Edge, spec *searchSpec, field string) {
	result := PenetrationPath{NodeIDs: slices.Clone(path), EdgeIDs: []string{}, StepWeightsBps: []int64{}, EffectiveBps: spec.WeightBasisBps}
	slices.Reverse(result.NodeIDs)
	parts := []string{}
	for index := len(links) - 1; index >= 0; index-- {
		edge := links[index]
		bps, _ := spec.edgeWeight(edge, field)
		result.EdgeIDs = append(result.EdgeIDs, edge.ID)
		result.StepWeightsBps = append(result.StepWeightsBps, bps)
		result.EffectiveBps = result.EffectiveBps * bps / spec.WeightBasisBps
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
