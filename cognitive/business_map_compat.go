package cognitive

import (
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/ontology/schema"
)

// Business-map projections belong to Foundry. These aliases keep the legacy
// HTTP composition and package-local callers source-compatible while the
// implementation lives in foundry/businessmap.
type BusinessMapService = businessmap.BusinessMapService
type BusinessMapSummaryCard = businessmap.BusinessMapSummaryCard
type BusinessMapDomainStat = businessmap.BusinessMapDomainStat
type BusinessMapAttention = businessmap.BusinessMapAttention
type BusinessMapSummary = businessmap.BusinessMapSummary
type EntityTypeLifecycleSummary = businessmap.EntityTypeLifecycleSummary
type EntityTypeLifecycleCounts = businessmap.EntityTypeLifecycleCounts
type BusinessMapCapabilityRef = businessmap.BusinessMapCapabilityRef
type BusinessMapEntity = businessmap.BusinessMapEntity
type BusinessMapEntityList = businessmap.BusinessMapEntityList
type BusinessMapRelation = businessmap.BusinessMapRelation
type BusinessMapRelationList = businessmap.BusinessMapRelationList
type BusinessMapLogic = businessmap.BusinessMapLogic
type BusinessMapLogicList = businessmap.BusinessMapLogicList
type BusinessMapAction = businessmap.BusinessMapAction
type BusinessMapActionList = businessmap.BusinessMapActionList
type ListEntitiesParams = businessmap.ListEntitiesParams
type ListRelationsParams = businessmap.ListRelationsParams
type ListLogicsParams = businessmap.ListLogicsParams
type ListActionsParams = businessmap.ListActionsParams

func NewBusinessMapService(snapshot SnapshotProvider, oag OAGClient, store MappingStore) *BusinessMapService {
	return businessmap.NewBusinessMapService(snapshot, oag, store)
}

// Keep the old package-local helper used by historical cognitive tests.
func capabilityRefsByEntity(capabilities []schema.LegacyScenarioPolicyDef) map[string][]BusinessMapCapabilityRef {
	return businessmap.CapabilityRefsByEntity(capabilities)
}

// These helpers remain in the compatibility package because a few older
// projections still share the historical unexported names.
func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func relationDiscoveryMode(relation schema.RelationDef) string {
	switch relation.Discovery.Mode {
	case "", "declared", "explicit":
		return "declared"
	default:
		return "learned"
	}
}

func discoveryModeLabel(mode string) string {
	switch mode {
	case "declared":
		return "显式声明"
	case "learned":
		return "推断发现"
	default:
		return mode
	}
}
