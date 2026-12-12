package jobcenter

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler 把作业中心投影成 /api/jobs/... 路由（统一信封，T-028 Data Binding）。
// 导出 http.Handler 供宿主 mux.Handle 挂载，自身不起进程。
type Handler struct {
	c     *Center
	store Store
}

// NewHandler 构造作业中心 HTTP 适配。
func NewHandler(c *Center, store Store) *Handler { return &Handler{c: c, store: store} }

// Routes 注册到给定 mux（前缀 /api/jobs）。
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/api/jobs/types", h.handleTypes)
	mux.HandleFunc("/api/jobs/schedules", h.handleSchedules)
	mux.HandleFunc("/api/jobs/runs", h.handleRuns)
	mux.HandleFunc("/api/jobs/runs/", h.handleRunDetail) // /runs/{id} 及 /runs/{id}/rerun
}

func (h *Handler) handleTypes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{"types": h.c.Types()})
}

func (h *Handler) handleSchedules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := h.store.ListSchedules(r.Context(), r.URL.Query().Get("job_type"))
		writeOrErr(w, map[string]any{"schedules": list}, err)
	case http.MethodPost:
		var s Schedule
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		created, err := h.c.CreateSchedule(r.Context(), s)
		writeOrErr(w, created, err)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	list, err := h.store.ListRuns(r.Context(), q.Get("job_type"), RunStatus(q.Get("status")))
	writeOrErr(w, map[string]any{"runs": list}, err)
}

// handleRunDetail: GET /runs/{id}；POST /runs/{id}/rerun。
func (h *Handler) handleRunDetail(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/jobs/runs/")
	if rest == "" {
		http.Error(w, "run id required", http.StatusBadRequest)
		return
	}
	if strings.HasSuffix(rest, "/rerun") && r.Method == http.MethodPost {
		runID := strings.TrimSuffix(rest, "/rerun")
		old, err := h.store.GetRun(r.Context(), runID)
		if err != nil || old == nil {
			http.Error(w, "run not found", http.StatusNotFound)
			return
		}
		run, err := h.c.Trigger(r.Context(), old.JobType, nil, "manual", 0, 0)
		writeOrErr(w, run, err)
		return
	}
	if r.Method == http.MethodGet {
		run, err := h.store.GetRun(r.Context(), rest)
		if err != nil || run == nil {
			http.Error(w, "run not found", http.StatusNotFound)
			return
		}
		writeJSON(w, run)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func writeOrErr(w http.ResponseWriter, v any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, v)
}
