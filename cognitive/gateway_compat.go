package cognitive

import (
	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
)

// Object and relation write admission belongs to Foundry. The compatibility
// aliases keep pipeline/runtime callers source-compatible during migration.
type ObjectWriteRequest = foundrygateway.ObjectWriteRequest
type ObjectWriteResponse = foundrygateway.ObjectWriteResponse
type RelationWriteRequest = foundrygateway.RelationWriteRequest
type RelationWriteResponse = foundrygateway.RelationWriteResponse
type ChangeEvent = foundrygateway.ChangeEvent
type ChangeListener = foundrygateway.ChangeListener
type GatewayStore = foundrygateway.GatewayStore
type TimelineStore = foundrygateway.TimelineStore
type GatewayProvenanceRecorder = foundrygateway.GatewayProvenanceRecorder
type ObjectGateway = foundrygateway.ObjectGateway
type RegistryGatewayAdapter = foundrygateway.RegistryGatewayAdapter
type RegistryRW = foundrygateway.RegistryRW

func NewObjectGateway(snap SnapshotProvider, store GatewayStore) *ObjectGateway {
	return foundrygateway.NewObjectGateway(snapshot.Provider(snap), store)
}

func NewRegistryGatewayAdapter(store RegistryRW) *RegistryGatewayAdapter {
	return foundrygateway.NewRegistryGatewayAdapter(store)
}

func generateEntityID(entityType string, identityFields map[string]any) string {
	return foundrygateway.GenerateEntityID(entityType, identityFields)
}
