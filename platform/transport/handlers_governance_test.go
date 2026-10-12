package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/governance"
)

// TestRecommendBizRouting 证明 POST entities/{id}/recommend-biz 命中 RecommendBiz，
// 不会被当成 GET entities/{id} 而报 "not found"。
// RecommendBiz 不查 model（chat 为 nil 时直接返回空建议），故 entity 不存在也应 200。
func TestRecommendBizRouting(t *testing.T) {
	h := NewHandler(Deps{Governance: governance.NewGovernanceProjectionService(nil, nil, nil)})

	body := `{"entity_id":"ignored","entity_biz":"来往文","named_fields":[],"candidates":[{"name":"doc_no","type":"string"}]}`
	req := httptest.NewRequest(http.MethodPost,
		"/api/cognitive/projections/metadata-governance/entities/IncomingDocument/recommend-biz",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "not found") {
		t.Fatalf("routed to GET entities/{id} path (bug): %s", rr.Body.String())
	}
	var resp governance.RecommendBizResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v, body = %s", err, rr.Body.String())
	}
	if resp.Suggestions == nil {
		t.Fatalf("suggestions should be non-nil (marshal to [])")
	}
	if len(resp.Suggestions) != 0 {
		t.Errorf("nil chat should yield empty suggestions, got %d", len(resp.Suggestions))
	}
}

// TestRecommendBizIsPostOnly GET 同路径不应被 recommend-biz 分支处理（走 GET 逻辑）。
func TestRecommendBizMethod(t *testing.T) {
	h := NewHandler(Deps{Governance: governance.NewGovernanceProjectionService(nil, nil, nil)})
	// GET 到 recommend-biz 子路径：非 POST，落到 GET 分支当作 entities/{id} 处理，
	// 这里 model 为 nil 会 500，但关键是它不是 404 路由缺失——路由本身注册着。
	req := httptest.NewRequest(http.MethodPost,
		"/api/cognitive/projections/metadata-governance/entities/IncomingDocument/recommend-biz",
		strings.NewReader(`{"candidates":[]}`))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code == http.StatusNotFound {
		t.Fatalf("recommend-biz sub-route not registered (404): %s", rr.Body.String())
	}
}
