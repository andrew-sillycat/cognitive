package collector

import (
	"net/http"
	"strings"
)

// PresentationHandler 把采集器投影成前端契约路由：
//
//	GET /api/harvest/collector/{id}/header     → HeaderMeta
//	GET /api/harvest/collector/{id}/dashboard  → DashboardContract
//	GET /api/harvest/collector/{id}/files      → []FileItemView
//	GET /api/harvest/collector/{id}/config     → ConfigContract
//
// 与 Handler（/api/collectors/... 设计态 CRUD）职责分离：本层只读投影，喂前端展示。
// 只展示当前配置已完成的采集结果。
type PresentationHandler struct {
	svc   *Service
	store CollectorStore
}

// NewPresentationHandler 构造前端契约投影适配。
func NewPresentationHandler(svc *Service, store CollectorStore) *PresentationHandler {
	return &PresentationHandler{svc: svc, store: store}
}

// Routes 注册前端契约路由。
func (h *PresentationHandler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/api/harvest/collector/", h.handle)
}

func (h *PresentationHandler) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/harvest/collector/")
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}
	if id == "" {
		http.Error(w, "collector id required", http.StatusBadRequest)
		return
	}
	col, err := h.store.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if col == nil {
		http.Error(w, "collector not found", http.StatusNotFound)
		return
	}

	if sub == "config" {
		writeJSON(w, ProjectConfig(col.Config))
		return
	}
	if sub != "header" && sub != "files" && sub != "dashboard" && sub != "report" {
		http.Error(w, "unknown sub-resource", http.StatusNotFound)
		return
	}
	items, err := h.svc.Latest(*col)
	if err != nil {
		writeOrErr(w, nil, err)
		return
	}
	switch sub {
	case "header":
		writeJSON(w, ProjectHeader(*col, len(items)))
	case "files":
		writeJSON(w, ProjectFiles(items))
	case "dashboard":
		writeJSON(w, ProjectDashboard(items))
	case "report":
		writeJSON(w, map[string]any{"dashboard": ProjectDashboard(items), "files": ProjectFiles(items)})
	}
}
