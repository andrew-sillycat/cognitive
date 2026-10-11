package transport

import (
	"net/http"

	"dintal.io/harvest/foundry/catalog"
)

type marketCatalogResponse struct {
	Configured bool                      `json:"configured"`
	Provider   string                    `json:"provider,omitempty"`
	Packages   []catalog.MarketPackage `json:"packages"`
	Error      string                    `json:"error,omitempty"`
}

// handleMarketPackages 暴露资产市场(外部目录)的提供商包摘要。
// 目录是只读外部源,响应不含任何凭证;导入动作由后续导入流水线承担。
func (s *server) handleMarketPackages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.MarketCatalog == nil {
		writeJSON(w, marketCatalogResponse{Configured: false, Packages: []catalog.MarketPackage{}})
		return
	}
	catalogData, err := s.deps.MarketCatalog.Catalog()
	if err != nil {
		writeJSON(w, marketCatalogResponse{Configured: true, Packages: []catalog.MarketPackage{}, Error: err.Error()})
		return
	}
	packages := catalogData.Packages
	if packages == nil {
		packages = []catalog.MarketPackage{}
	}
	writeJSON(w, marketCatalogResponse{Configured: true, Provider: catalogData.Provider, Packages: packages})
}
