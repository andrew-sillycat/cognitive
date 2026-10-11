package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/snapshot"
)

// handleModelPacks 分发 /api/cognitive/model-packs[/...]（T-025 本地实例换包工作台 8 端点）。
//
// 路由（对齐 spec §6 Data Binding，路径用连字符）：
//
//	GET    /model-packs/active                       当前激活包元数据+统计
//	GET    /model-packs                              已装包列表（带 load_status）
//	POST   /model-packs/import                       导入 zip 或本地目录
//	GET    /model-packs/{id}/export?scope=...        导出声明资产 zip
//	POST   /model-packs/active                       切换 active（后端强校验）
//	GET    /model-packs/active/verify                重载核对清单
//	GET    /model-packs/diff?from=&to=               前后 diff
//	POST   /model-packs/cache/invalidate             缓存兜底复位
//
// 兼容性判定全在 ModelPackService（红线 4）；handler 只做路由分发 + JSON 编解码 + zip 流写。
func (s *server) handleModelPacks(w http.ResponseWriter, r *http.Request) {
	if s.deps.ModelPack == nil {
		http.Error(w, "model-pack service not configured", http.StatusNotImplemented)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/model-packs")
	rest = strings.Trim(rest, "/")
	parts := strings.Split(rest, "/")

	// /model-packs
	if rest == "" {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		resp, err := s.deps.ModelPack.ListPacks(r.Context())
		writeCognitiveResponse(w, resp, err)
		return
	}

	switch parts[0] {
	case "import":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleModelPackImport(w, r)
	case "diff":
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		from := firstQuery(r, "from", "")
		to := firstQuery(r, "to", "")
		if from == "" || to == "" {
			http.Error(w, "diff requires 'from' and 'to' query params", http.StatusBadRequest)
			return
		}
		resp, err := s.deps.ModelPack.Diff(r.Context(), from, to)
		writeCognitiveResponse(w, resp, err)
	case "cache":
		// /model-packs/cache/invalidate
		if len(parts) < 2 || parts[1] != "invalidate" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req snapshot.CacheInvalidateRequest
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		resp, err := s.deps.ModelPack.InvalidateCache(r.Context(), &req)
		writeCognitiveResponse(w, resp, err)
	case "active":
		// /model-packs/active | /model-packs/active/verify
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				resp, err := s.deps.ModelPack.GetActive(r.Context())
				writeCognitiveResponse(w, resp, err)
			case http.MethodPost:
				var req snapshot.SwitchRequest
				_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
				resp, err := s.deps.ModelPack.SwitchActive(r.Context(), &req)
				writeCognitiveResponse(w, resp, err)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}
		// /model-packs/active/verify
		if len(parts) == 2 && parts[1] == "verify" {
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			resp, err := s.deps.ModelPack.Verify(r.Context())
			writeCognitiveResponse(w, resp, err)
			return
		}
		http.NotFound(w, r)
	default:
		// /model-packs/{id}/export
		if len(parts) == 2 && parts[1] == "export" {
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			s.handleModelPackExport(w, r, parts[0])
			return
		}
		http.NotFound(w, r)
	}
}

// handleModelPackImport 处理导入：multipart zip（字段 file）或 JSON {path}。
func (s *server) handleModelPackImport(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")

	// multipart zip 上传
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			http.Error(w, "parse multipart: "+err.Error(), http.StatusBadRequest)
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing 'file' field", http.StatusBadRequest)
			return
		}
		defer file.Close()
		resp, err := s.deps.ModelPack.Import(r.Context(), nil, file)
		writeCognitiveResponse(w, resp, err)
		return
	}

	// JSON {path}
	var req snapshot.ImportRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := s.deps.ModelPack.Import(r.Context(), &req, nil)
	writeCognitiveResponse(w, resp, err)
}

// handleModelPackExport 导出声明资产为 zip（红线 5：绝不含实例数据）。
func (s *server) handleModelPackExport(w http.ResponseWriter, r *http.Request, packID string) {
	scope := firstQuery(r, "scope", "full")
	data, manifest, err := s.deps.ModelPack.Export(r.Context(), packID, scope)
	if err != nil {
		writeCognitiveResponse(w, nil, err)
		return
	}
	name := packID
	if manifest != nil && manifest.Name != "" {
		name = manifest.Name
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+".zip\"")
	w.Write(data)
}
