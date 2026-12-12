package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	foundryassets "dintal.io/harvest/foundry/assets"
	platformerrors "dintal.io/harvest/platform/errors"
)

// handleAssets 路由: /api/cognitive/entities/{type}/{id}/assets[/...]
//
//	GET  .../assets?property=exterior_photos        → 完整性查询
//	GET  .../assets/properties                      → 列出 asset_set 属性
//	POST .../assets?property=exterior_photos        → 上传绑定
func (s *server) handleAssets(w http.ResponseWriter, r *http.Request) {
	if s.deps.Asset == nil {
		http.Error(w, "asset service not configured", http.StatusNotImplemented)
		return
	}

	// 解析路径: /api/cognitive/entities/{type}/{id}/assets[/sub]
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/entities/")
	parts := strings.SplitN(rest, "/", 4) // [type, id, "assets", sub?]
	if len(parts) < 3 || parts[2] != "assets" {
		http.NotFound(w, r)
		return
	}

	entityType := parts[0]
	entityID := parts[1]
	subpath := ""
	if len(parts) > 3 {
		subpath = parts[3]
	}

	switch subpath {
	case "properties":
		// GET /api/cognitive/entities/{type}/{id}/assets/properties
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.Asset.ListAssetProperties(r.Context(), entityType)
		writeEWResponse(w, result, err)

	case "":
		propertyName := r.URL.Query().Get("property")
		if propertyName == "" {
			http.Error(w, "query param 'property' is required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			// 资产完整性查询
			result, err := s.deps.Asset.GetCoverage(r.Context(), entityType, entityID, propertyName)
			writeEWResponse(w, result, err)

		case http.MethodPost:
			// 资产上传绑定
			var req foundryassets.AssetUploadRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, err := s.deps.Asset.Upload(r.Context(), entityType, entityID, propertyName, req)
			if err != nil {
				if ve, ok := err.(*platformerrors.ValidationError); ok {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusBadRequest)
					json.NewEncoder(w).Encode(ve)
					return
				}
				writeEWResponse(w, nil, err)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(result)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}

	default:
		http.NotFound(w, r)
	}
}
