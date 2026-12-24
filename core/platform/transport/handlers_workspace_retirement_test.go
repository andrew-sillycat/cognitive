package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

// TestFactoryRuntimeEndpointsRetiredAsserts404 verifies that the FDE runtime
// closure (Run / decision / execute / shadow / report) is fully retired from the
// transport routing table. A real handler is assembled with the still-active
// workspace/release dependencies but no runtime control; every retired path must
// answer 404 (gone), never 401 (auth), 501 (nil service), 503, or a 200 SPA body.
func TestFactoryRuntimeEndpointsRetiredAsserts404(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSupabaseStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "退役路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{
		Workspace:      workspaceService,
		FactoryRelease: factory.NewFactoryReleaseService(workspaceService, nil),
		FactoryDiff:    factory.NewFactoryDiffService(workspaceService),
	})

	base := "/api/workspace/" + ws.ID
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"run create", http.MethodPost, base + "/runs", `{"release_id":"release:x","environment":"staging"}`},
		{"run list", http.MethodGet, base + "/runs", ""},
		{"run detail", http.MethodGet, base + "/runs/run:1", ""},
		{"run report", http.MethodGet, base + "/runs/run:1/report.html", ""},
		{"action decide", http.MethodPost, base + "/runs/run:1/actions/a1", `{"decision":"approve"}`},
		{"action execute", http.MethodPost, base + "/runs/run:1/actions/a1/execute", ""},
		{"shadow run list", http.MethodGet, base + "/shadow-runs", ""},
		{"shadow run create", http.MethodPost, base + "/shadow-runs", `{"baseline_release_id":"b","candidate_release_id":"c"}`},
		{"shadow batch list", http.MethodGet, base + "/shadow-runs/batch", ""},
		{"shadow batch create", http.MethodPost, base + "/shadow-runs/batch", `{"baseline_release_id":"b","candidate_release_id":"c","inputs":["x"]}`},
		{"shadow batch assess", http.MethodPost, base + "/shadow-runs/batch/b1/assess", `{"max_changed_ratio":0.05}`},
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
