package cognitive

import "dintal.io/harvest/foundry/catalog"

type MarketPackage = catalog.MarketPackage
type MarketCatalog = catalog.MarketCatalog
type MarketCatalogService = catalog.MarketCatalogService

func NewMarketCatalogService(root string) *catalog.MarketCatalogService {
	return catalog.NewMarketCatalogService(root)
}
