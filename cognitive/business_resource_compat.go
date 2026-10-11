package cognitive

import (
	"dintal.io/harvest/foundry/catalog"
	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
)

type RuntimeBusinessResource = catalog.RuntimeBusinessResource
type RuntimeBusinessResourceRegistry = catalog.RuntimeBusinessResourceRegistry
type BusinessResourceCatalogItem = catalog.BusinessResourceCatalogItem
type BusinessResourceCatalogSource = catalog.BusinessResourceCatalogSource
type BusinessResourceCatalogResponse = catalog.BusinessResourceCatalogResponse
type BusinessResourceSummaryResponse = catalog.BusinessResourceSummaryResponse
type BusinessResourceListRequest = catalog.BusinessResourceListRequest
type BusinessResourceService = catalog.BusinessResourceService

const (
	BusinessResourceReady       = catalog.BusinessResourceReady
	BusinessResourcePreparing   = catalog.BusinessResourcePreparing
	BusinessResourceUnavailable = catalog.BusinessResourceUnavailable
	BusinessResourceError       = catalog.BusinessResourceError
	BusinessResourceDeprecated  = catalog.BusinessResourceDeprecated
)

func NewRuntimeBusinessResourceRegistry() *catalog.RuntimeBusinessResourceRegistry {
	return catalog.NewRuntimeBusinessResourceRegistry()
}
func NewBusinessResourceService(data datasupply.DataSupplyStore, snap snapshot.Provider, runtime *catalog.RuntimeBusinessResourceRegistry) *catalog.BusinessResourceService {
	return catalog.NewBusinessResourceService(data, snap, runtime)
}
