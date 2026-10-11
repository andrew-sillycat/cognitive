package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	platformerrors "dintal.io/harvest/platform/errors"
)

// handleDatasources E-01/E-02/E-05 路由分发: GET=list, POST=register
// 前缀: /api/cognitive/datasources
func (s *server) handleDatasources(w http.ResponseWriter, r *http.Request) {
	if s.deps.DataSupply == nil {
		http.Error(w, "data supply service not configured", http.StatusNotImplemented)
		return
	}

	switch r.Method {
	case http.MethodGet:
		category := r.URL.Query().Get("category")
		result, err := s.deps.DataSupply.ListSources(r.Context(), category)
		writeEWResponse(w, result, err)
	case http.MethodPost:
		var req foundrydatasupply.DataSupplyRegisterRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.DataSupply.Register(r.Context(), req)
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
}

// handleDatasourcesSummary E-01: GET /api/cognitive/datasources/summary
func (s *server) handleDatasourcesSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSupply == nil {
		http.Error(w, "data supply service not configured", http.StatusNotImplemented)
		return
	}
	result, err := s.deps.DataSupply.GetSummary(r.Context())
	writeEWResponse(w, result, err)
}

// handleDatasourcesAnalyzeFile E-13: POST /api/cognitive/datasources/analyze-file
func (s *server) handleDatasourcesAnalyzeFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSupply == nil {
		http.Error(w, "data supply service not configured", http.StatusNotImplemented)
		return
	}

	// 限制 10MB
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "file_too_large",
			"message": "文件大小超过 10MB 限制",
		})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "missing_file",
			"message": "未找到上传文件，字段名应为 file",
		})
		return
	}
	defer file.Close()

	suggestedName := r.FormValue("name")

	result, err := s.deps.DataSupply.AnalyzeFile(r.Context(), header.Filename, file, suggestedName)
	if err != nil {
		if _, ok := err.(*foundrydatasupply.ImportFormatError); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]string{
				"error":   "unrecognized_format",
				"message": err.Error(),
			})
			return
		}
		writeEWResponse(w, nil, err)
		return
	}
	writeEWResponse(w, result, nil)
}

// handleDatasourcesImportConfirm E-14: POST /api/cognitive/datasources/import-confirm
func (s *server) handleDatasourcesImportConfirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSupply == nil {
		http.Error(w, "data supply service not configured", http.StatusNotImplemented)
		return
	}

	var req foundrydatasupply.ImportConfirmRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.deps.DataSupply.ImportConfirm(r.Context(), req)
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
	writeEWResponse(w, result, nil)
}

// handleDatasourcesDetail E-03/E-04/E-06/E-07/E-08/E-09/E-10/E-11/E-12 路由: /api/cognitive/datasources/{id}/...
func (s *server) handleDatasourcesDetail(w http.ResponseWriter, r *http.Request) {
	if s.deps.DataSupply == nil {
		http.Error(w, "data supply service not configured", http.StatusNotImplemented)
		return
	}

	// 解析: /api/cognitive/datasources/{id}[/subpath]
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/datasources/")
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	if id == "" || id == "summary" {
		http.NotFound(w, r)
		return
	}

	// E-13 / E-14: 特殊子路径拦截
	if id == "import-template" || id == "import" {
		http.NotFound(w, r)
		return
	}
	if id == "analyze-file" {
		s.handleDatasourcesAnalyzeFile(w, r)
		return
	}
	if id == "import-confirm" {
		s.handleDatasourcesImportConfirm(w, r)
		return
	}

	subpath := ""
	if len(parts) > 1 {
		subpath = parts[1]
	}

	switch subpath {
	case "", "detail":
		switch r.Method {
		case http.MethodGet:
			result, err := s.deps.DataSupply.GetDetail(r.Context(), id)
			writeEWResponse(w, result, err)
		case http.MethodPatch:
			// E-08: PATCH 编辑数据源
			var req foundrydatasupply.DataSupplyUpdateRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, err := s.deps.DataSupply.UpdateSource(r.Context(), id, req)
			if err != nil {
				if _, ok := err.(*foundrydatasupply.DuplicateNameError); ok {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusConflict)
					json.NewEncoder(w).Encode(map[string]string{
						"error":   "duplicate_name",
						"message": "名称已存在",
					})
					return
				}
				writeEWResponse(w, nil, err)
				return
			}
			writeEWResponse(w, result, nil)
		case http.MethodDelete:
			// E-09: DELETE 删除数据源
			result, conflict, err := s.deps.DataSupply.DeleteSource(r.Context(), id)
			if err != nil {
				writeEWResponse(w, nil, err)
				return
			}
			if conflict != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusConflict)
				json.NewEncoder(w).Encode(conflict)
				return
			}
			writeEWResponse(w, result, nil)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}

	case "permissions":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.DataSupply.GetPermissions(r.Context(), id)
		writeEWResponse(w, result, err)

	case "test-connection":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.DataSupply.TestConnection(r.Context(), id)
		writeEWResponse(w, result, err)

	case "refresh-schema":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		result, err := s.deps.DataSupply.RefreshSchema(r.Context(), id)
		if err != nil {
			writeEWResponse(w, nil, err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(result)

	case "field-mapping":
		switch r.Method {
		case http.MethodPost:
			// E-10: POST 批量映射字段
			var req foundrydatasupply.FieldMappingRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, invalid, err := s.deps.DataSupply.UpdateFieldMapping(r.Context(), id, req)
			if err != nil {
				writeEWResponse(w, nil, err)
				return
			}
			if invalid != nil {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusUnprocessableEntity)
				json.NewEncoder(w).Encode(invalid)
				return
			}
			writeEWResponse(w, result, nil)
		case http.MethodDelete:
			// E-11: DELETE 批量取消映射
			var req foundrydatasupply.FieldUnmappingRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			result, err := s.deps.DataSupply.RemoveFieldMapping(r.Context(), id, req)
			writeEWResponse(w, result, err)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}

	case "mapping-targets":
		// E-12: GET 映射目标列表
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		keyword := r.URL.Query().Get("keyword")
		result, err := s.deps.DataSupply.GetMappingTargets(r.Context(), keyword)
		writeEWResponse(w, result, err)

	default:
		http.NotFound(w, r)
	}
}
