package cognitive

import (
	foundryassets "dintal.io/harvest/foundry/assets"
	"dintal.io/harvest/foundry/snapshot"
)

// Asset types now belong to Foundry because they describe ontology-declared
// asset slots and their evidence. These aliases keep the existing transport
// wiring source-compatible while callers migrate to foundry/assets.
type AssetStore = foundryassets.AssetStore
type AssetRecord = foundryassets.AssetRecord
type AssetCoverageResponse = foundryassets.AssetCoverageResponse
type AssetSlotStatus = foundryassets.AssetSlotStatus
type AssetFileView = foundryassets.AssetFileView
type AssetUploadRequest = foundryassets.AssetUploadRequest
type AssetUploadResponse = foundryassets.AssetUploadResponse
type AssetPropertyInfo = foundryassets.AssetPropertyInfo
type AssetService = foundryassets.AssetService
type MemAssetStore = foundryassets.MemAssetStore

func NewAssetService(snap SnapshotProvider, store AssetStore) *AssetService {
	return foundryassets.NewAssetService(snapshot.Provider(snap), store)
}

var NewMemAssetStore = foundryassets.NewMemAssetStore
