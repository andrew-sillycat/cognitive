package governance

import (
	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/entityworkbench"
	"dintal.io/harvest/foundry/snapshot"
	ontologyoag "github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type SnapshotProvider = snapshot.Provider
type MappingStore = datasupply.MappingStore
type DataSupplyStore = datasupply.DataSupplyStore
type DataSourceRecord = datasupply.DataSourceRecord
type DataSourceObject = datasupply.DataSourceObject
type CognitionOverlay = entityworkbench.CognitionOverlay
type CognitionOverlayStore = entityworkbench.CognitionOverlayStore

func buildCoveredByMap(bindings []*schema.SourceMappingDef) map[string][]string {
	return entityworkbench.BuildCoveredByMap(bindings)
}

func effectiveSupplyKind(kind string) string {
	return entityworkbench.EffectiveSupplyKind(kind)
}

func newAgentDefaultConstraints(tenantID string, limit int) ontologyoag.Constraints {
	return ontologyoag.Constraints{TenantID: tenantID, PermissionScope: ontologyoag.ScopeAgentDefault, Limit: limit}
}
