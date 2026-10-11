package cognitive

import (
	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/lineage"
	"dintal.io/harvest/foundry/snapshot"
)

type KnowledgeLineageService = lineage.KnowledgeLineageService
type ReasoningTraceLookup = lineage.ReasoningTraceLookup
type KnowledgeAsset = lineage.KnowledgeAsset
type KnowledgeAssetList = lineage.KnowledgeAssetList
type SourceRef = lineage.SourceRef
type ValueProvenance = lineage.ValueProvenance
type FieldProvenance = lineage.FieldProvenance
type RelationProvenance = lineage.RelationProvenance
type LogicAssetProvenance = lineage.LogicAssetProvenance
type KnowledgeAssetDetail = lineage.KnowledgeAssetDetail
type ListKnowledgeAssetsParams = lineage.ListKnowledgeAssetsParams

// Keep the old type name available to callers that inspect cross-chain references.
type LineageLinkedTraceRef = trace.LinkedTraceRef

func NewKnowledgeLineageService(snap snapshot.Provider, store datasupply.MappingStore) *lineage.KnowledgeLineageService {
	return lineage.NewKnowledgeLineageService(snap, store)
}
