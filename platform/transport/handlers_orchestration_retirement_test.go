package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestOrchestrationEndpointsRetiredAsserts404 verifies that the legacy
// capability-orchestration closure (list/stats/detail/import/drafts/runs/
// run/skill preview) is fully retired from the transport routing table. A real
// handler is assembled with no orchestration service; every retired path must
// answer 404 (gone), never 401, 501 (nil service), 503, or a 200 SPA body.
func TestOrchestrationEndpointsRetiredAsserts404(t *testing.T) {
	handler := NewHandler(Deps{})

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"list", http.MethodGet, "/api/cognitive/orchestrations", ""},
		{"stats", http.MethodGet, "/api/cognitive/orchestrations/stats", ""},
		{"detail", http.MethodGet, "/api/cognitive/orchestrations/flow:1", ""},
		{"export", http.MethodGet, "/api/cognitive/orchestrations/flow:1/export", ""},
		{"import", http.MethodPost, "/api/cognitive/orchestrations/import", "orchestrations: []\n"},
		{"draft put", http.MethodPut, "/api/cognitive/orchestrations/drafts/d1", `{"id":"d1"}`},
		{"draft publish", http.MethodPost, "/api/cognitive/orchestrations/drafts/d1/publish", ""},
		{"run", http.MethodPost, "/api/cognitive/orchestrations/flow:1/run", `{"input":{}}`},
		{"run get", http.MethodGet, "/api/cognitive/orchestrations/runs/run:1", ""},
		{"run halt", http.MethodPost, "/api/cognitive/orchestrations/runs/run:1/halt", ""},
		{"skill preview", http.MethodGet, "/api/cognitive/orchestrations/flow:1/blocks/b1/skill", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s %s = %d (want 404), body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); strings.Contains(ct, "text/html") {
				t.Fatalf("%s %s returned an SPA/html body: %s", tc.method, tc.path, rec.Body.String())
			}
		})
	}
}
