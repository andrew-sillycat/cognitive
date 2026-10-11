package transport

import (
	"net/http"
	"strconv"

	"dintal.io/harvest/foundry/catalog"
)

// GET /api/cognitive/rule-shelf?type=logic&page=1&page_size=10
func (s *server) handleRuleShelf(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.RuleShelf == nil {
		http.Error(w, "rule shelf service not configured", http.StatusServiceUnavailable)
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	result, err := s.deps.RuleShelf.List(r.Context(), catalog.RuleShelfParams{
		AssetType: q.Get("type"), Keyword: q.Get("keyword"), Page: page, PageSize: pageSize,
	})
	writeCognitiveResponse(w, result, err)
}
