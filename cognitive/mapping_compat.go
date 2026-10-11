package cognitive

import (
	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
)

type MappingStore = datasupply.MappingStore
type MappingService = datasupply.MappingService
type UpsertResult = datasupply.UpsertResult

func NewMappingService(snap snapshot.Provider, store datasupply.MappingStore, version string) *datasupply.MappingService {
	return datasupply.NewMappingService(snap, store, version)
}
