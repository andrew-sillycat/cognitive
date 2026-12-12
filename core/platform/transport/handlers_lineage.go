package transport

import (
	"net/http"

	"dintal.io/harvest/foundry/lineage"
)

// 知识溯源 — 三模式视图（事实来源 / 设计来源 / 推理溯源）。
// 路由前缀 /api/cognitive/lineage。全部 GET，返回 {items, total} 分页包装。

// lineagePage 是 lineage 三端点的分页响应包装。
// total 为过滤后全量条数,items 为当前 offset/limit 切片。
type lineagePage[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

func writeLineagePage[T any](w http.ResponseWriter, r *http.Request, all []T, err error) {
	if err != nil {
		writeCognitiveResponse(w, nil, err)
		return
	}
	page := slicePage(all, parsePage(r))
	writeJSON(w, lineagePage[T]{Items: page, Total: len(all)})
}

// GET /api/cognitive/lineage/fact-assets?keyword=&type=&status=&offset=&limit=
func (s *server) handleLineageFactAssets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LineageView == nil {
		http.Error(w, "lineage view service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.LineageView.FactAssets(r.Context(), lineage.ListKnowledgeAssetsParams{
		Keyword: r.URL.Query().Get("keyword"),
		Type:    r.URL.Query().Get("type"),
		Status:  r.URL.Query().Get("status"),
	})
	writeLineagePage(w, r, list, err)
}

// GET /api/cognitive/lineage/design-assets?keyword=&type=&status=&offset=&limit=
func (s *server) handleLineageDesignAssets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LineageView == nil {
		http.Error(w, "lineage view service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.LineageView.DesignAssets(r.Context(),
		r.URL.Query().Get("keyword"),
		r.URL.Query().Get("type"),
		r.URL.Query().Get("status"),
	)
	writeLineagePage(w, r, list, err)
}

// GET /api/cognitive/lineage/reasoning-traces?offset=&limit=
func (s *server) handleLineageReasoningTraces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.LineageView == nil {
		http.Error(w, "lineage view service not configured", http.StatusServiceUnavailable)
		return
	}
	list, err := s.deps.LineageView.ReasoningTraces(r.Context())
	writeLineagePage(w, r, list, err)
}
