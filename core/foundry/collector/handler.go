package collector

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Handler 把采集器投影成 /api/collectors/... 路由。
// 设计态/执行态分离：执行态 PUT config 被拒（Red Line 2）。
type Handler struct {
	svc      *Service
	store    CollectorStore
	taxonomy TaxonomyProvider
	idGen    func() string
}

// NewHandler 构造采集器 HTTP 适配。
func NewHandler(svc *Service, store CollectorStore, tax TaxonomyProvider, idGen func() string) *Handler {
	return &Handler{svc: svc, store: store, taxonomy: tax, idGen: idGen}
}

// Routes 注册路由。
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/api/collectors", h.handleRoot)  // GET list / POST create
	mux.HandleFunc("/api/collectors/", h.handleByID) // /{id}/config|files|status-tree|trigger
}

func (h *Handler) handleRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := h.store.List(r.Context())
		writeOrErr(w, map[string]any{"collectors": list}, err)
	case http.MethodPost:
		var c Collector
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if c.ID == "" {
			c.ID = h.idGen()
		}
		if existing, err := h.store.Get(r.Context(), c.ID); err != nil {
			writeOrErr(w, nil, err)
			return
		} else if existing != nil {
			http.Error(w, "采集器编号已存在", http.StatusConflict)
			return
		}
		if c.Status == "" {
			c.Status = CollectorDraft
		}
		writeOrErr(w, c, h.store.Save(r.Context(), c))
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleByID: /api/collectors/{id}/{sub}
func (h *Handler) handleByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/collectors/")
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = parts[1]
	}
	col, err := h.store.Get(r.Context(), id)
	if err != nil || col == nil {
		http.Error(w, "collector not found", http.StatusNotFound)
		return
	}

	switch sub {
	case "config":
		h.handleConfig(w, r, col)
	case "files":
		h.handleFiles(w, r, *col)
	case "status-tree":
		h.handleStatusTree(w, r, *col)
	case "trigger":
		h.handleTrigger(w, r, *col)
	default:
		http.Error(w, "unknown sub-resource", http.StatusNotFound)
	}
}

func (h *Handler) handleConfig(w http.ResponseWriter, r *http.Request, col *Collector) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, col.Config)
	case http.MethodPut:
		// Red Line 2：执行态（active）拒改 config，设计态才可改。
		if col.Status == CollectorActive {
			http.Error(w, "执行态不可改配置；先暂停采集器", http.StatusConflict)
			return
		}
		var cfg CollectConfig
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&cfg); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		col.Config = cfg
		col.ConfigRev++ // 配置版本化：改规则不影响已 profile 文件
		writeOrErr(w, col, h.store.Save(r.Context(), *col))
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleFiles(w http.ResponseWriter, r *http.Request, col Collector) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	items, err := h.svc.Latest(col)
	writeOrErr(w, map[string]any{"items": items, "total": len(items)}, err)
}

func (h *Handler) handleStatusTree(w http.ResponseWriter, r *http.Request, col Collector) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	groupBy := r.URL.Query().Get("groupBy")
	if groupBy == "" {
		groupBy = col.Config.TaxonomyBinding.PrimaryKind
	}
	if groupBy == "" {
		groupBy = "dept"
	}
	items, err := h.svc.Latest(col)
	if err != nil {
		writeOrErr(w, nil, err)
		return
	}
	root, err := h.taxonomy.Tree(r.Context(), groupBy)
	if err != nil {
		writeOrErr(w, nil, err)
		return
	}
	writeJSON(w, BuildStatusTree(root, items, groupBy))
}

func (h *Handler) handleTrigger(w http.ResponseWriter, r *http.Request, col Collector) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	items, err := h.svc.Profile(r.Context(), col)
	writeOrErr(w, map[string]any{"triggered": true, "processed": len(items)}, err)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func writeOrErr(w http.ResponseWriter, v any, err error) {
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotConfigured) || errors.Is(err, ErrNoProfile) {
			status = http.StatusServiceUnavailable
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, v)
}
