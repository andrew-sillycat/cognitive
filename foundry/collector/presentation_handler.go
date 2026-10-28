package collector

import (
	"context"
	"errors"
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
// files/dashboard 依赖 svc.Profile；OBS connector（T-026）未接时 profile 报 ErrNotConfigured，
// 本层按空态返回（200 + 空契约），不 500，也不静默假装成功——空态即诚实呈现"未就绪"。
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

	switch sub {
	case "header":
		total, perr := h.fileCount(r.Context(), *col)
		if perr != nil {
			http.Error(w, perr.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, ProjectHeader(*col, total))
	case "config":
		writeJSON(w, ProjectConfig(col.Config))
	case "files":
		items, perr := h.profile(r.Context(), *col)
		if perr != nil {
			http.Error(w, perr.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, ProjectFiles(items))
	case "dashboard":
		items, perr := h.profile(r.Context(), *col)
		if perr != nil {
			http.Error(w, perr.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, ProjectDashboard(items))
	default:
		http.Error(w, "unknown sub-resource", http.StatusNotFound)
	}
}

// profile 跑 profile 取文件项；OBS connector 未接（ErrNotConfigured）时返回空列表（空态）。
func (h *PresentationHandler) profile(ctx context.Context, col Collector) ([]FileItem, error) {
	items, err := h.svc.Profile(ctx, col)
	if err != nil {
		if errors.Is(err, ErrNotConfigured) {
			return nil, nil // 空态：依赖未就绪，诚实返回空
		}
		return nil, err
	}
	return items, nil
}

func (h *PresentationHandler) fileCount(ctx context.Context, col Collector) (int, error) {
	items, err := h.profile(ctx, col)
	if err != nil {
		return 0, err
	}
	return len(items), nil
}
