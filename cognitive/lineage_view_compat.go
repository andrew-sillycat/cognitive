package cognitive

import (
	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/lineage"
	"dintal.io/harvest/foundry/snapshot"
)

// Compatibility aliases. Lineage projections are owned by Foundry.
type LineageViewService = lineage.LineageViewService
type FactField = lineage.FactField
type FactAsset = lineage.FactAsset
type DesignMaterial = lineage.DesignMaterial
type DesignAsset = lineage.DesignAsset
type ReasoningFact = lineage.ReasoningFact
type ReasoningRule = lineage.ReasoningRule
type ReasoningTraceView = lineage.ReasoningTraceView

func NewLineageViewService(k *lineage.KnowledgeLineageService, r *trace.ReasoningLineageService, s snapshot.Provider) *lineage.LineageViewService {
	return lineage.NewLineageViewService(k, r, s)
}
