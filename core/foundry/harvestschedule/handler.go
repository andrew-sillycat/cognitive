package harvestschedule

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/collector"
)

// Handler 把采集调度投影成 /api/harvest/* 与 /api/source/datasources/{id}/objects 路由。
// 仿 collector.Handler：handler 只装配+派发，领域逻辑在 service。
type Handler struct {
	svc   *Service
	idGen func() string
}

func NewHandler(svc *Service, idGen func() string) *Handler {
	return &Handler{svc: svc, idGen: idGen}
}

// Routes 注册路由。
//
//	/api/harvest/schedule/stats        GET
//	/api/harvest/schedules             GET(list) / POST(create)
//	/api/harvest/schedules/{id}        POST(edit)
//	/api/harvest/schedules/{id}/trigger POST
//	/api/harvest/schedules/{id}/toggle  POST
//	/api/source/datasources/{id}/objects GET
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/api/harvest/schedule/stats", h.handleStats)
	mux.HandleFunc("/api/harvest/schedules", h.handleSchedulesRoot) // 无尾斜杠的根
	mux.HandleFunc("/api/harvest/schedules/", h.handleSchedulesByID)
	mux.HandleFunc("/api/source/datasources/", h.handleDatasourceObjects)
}

// --- stats ---

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	st, err := h.svc.Stats(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, st)
}

// --- /api/harvest/schedules (list/create) ---

func (h *Handler) handleSchedulesRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listSchedules(w, r)
	case http.MethodPost:
		h.createSchedule(w, r)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) listSchedules(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	all, err := h.svc.List(r.Context(), q.Get("q"), q.Get("mode"), parseBoolPtr(q.Get("enabled")))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	p := parsePage(r)
	page := slicePage(all, p)
	writeJSON(w, ScheduleListResponse{Items: page, Total: len(all)})
}

func (h *Handler) createSchedule(w http.ResponseWriter, r *http.Request) {
	var p SchedulePayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSchedulePayload(p); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.svc.Create(r.Context(), p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, item)
}

// --- /api/harvest/schedules/{id}[/trigger|/toggle] ---

func (h *Handler) handleSchedulesByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/harvest/schedules/")
	if rest == "" {
		writeErr(w, http.StatusNotFound, "schedule id required")
		return
	}
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	if len(parts) == 1 {
		// /{id} → POST(edit)
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.updateSchedule(w, r, id)
		return
	}
	sub := parts[1]
	switch sub {
	case "trigger":
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.triggerSchedule(w, r, id)
	case "toggle":
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.toggleSchedule(w, r, id)
	default:
		writeErr(w, http.StatusNotFound, "unknown subpath: "+sub)
	}
}

func (h *Handler) updateSchedule(w http.ResponseWriter, r *http.Request, id string) {
	var p SchedulePayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSchedulePayload(p); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.svc.Update(r.Context(), id, p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, item)
}

func (h *Handler) triggerSchedule(w http.ResponseWriter, r *http.Request, id string) {
	// body 约定为 {}，前端只看 state
	var body map[string]any
	_ = decodeJSON(r, &body)
	run, err := h.svc.Trigger(r.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, collector.ErrNotConfigured) {
			status = http.StatusServiceUnavailable
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, run)
}

func (h *Handler) toggleSchedule(w http.ResponseWriter, r *http.Request, id string) {
	var p TogglePayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.svc.Toggle(r.Context(), id, p.Enabled)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, item)
}

// --- /api/source/datasources/{id}/objects ---

func (h *Handler) handleDatasourceObjects(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/source/datasources/")
	if rest == "" {
		writeErr(w, http.StatusNotFound, "datasource id required")
		return
	}
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 || parts[1] != "objects" {
		writeErr(w, http.StatusNotFound, "unknown subpath")
		return
	}
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := h.svc.Objects(r.Context(), parts[0])
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, ObjectsResponse{Items: items})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// parseBoolPtr 解析 enabled query 参数。空串→nil（不过滤）。
// "false"→*false；"true"/"0"/"1" 等按 strconv.ParseBool 处理，失败→nil。
func parseBoolPtr(s string) *bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		return nil
	}
	return &v
}

// 分页 helpers（复制自 cognitive/transport/pagination.go，避免反向依赖 cognitive 包）。
// limit 默认 10，clamp [1,200]；offset<0 归零。

const (
	defaultPageLimit = 10
	maxPageLimit     = 200
)

type pageParams struct {
	Offset int
	Limit  int
}

func parsePage(r *http.Request) pageParams {
	q := r.URL.Query()
	limit := defaultPageLimit
	if raw := q.Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	if limit < 1 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			offset = v
		}
	}
	return pageParams{Offset: offset, Limit: limit}
}

func slicePage[T any](items []T, p pageParams) []T {
	total := len(items)
	if p.Offset >= total {
		return []T{}
	}
	end := p.Offset + p.Limit
	if end > total {
		end = total
	}
	return items[p.Offset:end]
}

// 用 context 包占位避免未用 import（若未来需要）
var _ = context.Background
