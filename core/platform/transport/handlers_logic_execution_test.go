package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/logicassets"
)

func TestLogicActivationAndExecutionHTTP(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{LogicAssets: store, LogicRuntime: &logicruntime.Runtime{Store: store}})
	call := func(method, path string, body any, status int) []byte {
		t.Helper()
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	d := logicassets.Draft{Definition: logicassets.Definition{ID: "eligible", Name: "开户资格", Contract: json.RawMessage(`{"inputs":[{"name":"age","type":"Integer","required":true}],"output":{"name":"eligible","type":"Boolean"}}`), Implementation: logicassets.Implementation{Kind: "rule", Config: json.RawMessage(`{"editor":{"rules":[{"fact":"age","operator":"gt","value":"17"}]}}`)}}}
	call("PUT", "/api/cognitive/logic-assets/drafts/eligible", d, 200)
	call("POST", "/api/cognitive/logic-assets/versions/eligible", map[string]any{"version": "1.0.0", "revision": 1}, 200)
	call("GET", "/api/cognitive/logic-assets/active/eligible", nil, 404)
	call("POST", "/api/cognitive/logic-assets/active/eligible", map[string]any{"version": "1.0.0", "revision": 0}, 200)
	call("POST", "/api/cognitive/logic-assets/active/eligible", map[string]any{"version": "1.0.0", "revision": 0}, 409)
	raw := call("POST", "/api/cognitive/logic-assets/run/eligible", map[string]any{"inputs": map[string]any{"age": 16}}, 200)
	var run logicassets.Run
	if err = json.Unmarshal(raw, &run); err != nil || run.Status != "completed" || run.Output != false {
		t.Fatal(string(raw), err)
	}
	call("GET", "/api/cognitive/logic-assets/runs/eligible?run_id="+run.ID, nil, 200)
	call("GET", "/api/cognitive/logic-assets/runs/another?run_id="+run.ID, nil, 404)
	call("GET", "/api/cognitive/logic-assets/runs/eligible", nil, 200)
	raw = call("POST", "/api/cognitive/logic-assets/run/eligible", map[string]any{"inputs": map[string]any{}}, 200)
	if err = json.Unmarshal(raw, &run); err != nil || run.Status != "failed" || run.Error == "" {
		t.Fatal(string(raw), err)
	}
	d.ID = "unbound"
	d.Implementation.Kind = "code"
	call("PUT", "/api/cognitive/logic-assets/drafts/unbound", d, 200)
	call("POST", "/api/cognitive/logic-assets/versions/unbound", map[string]any{"version": "1.0.0", "revision": 1}, 200)
	call("POST", "/api/cognitive/logic-assets/active/unbound", map[string]any{"version": "1.0.0", "revision": 0}, 422)
	call("GET", "/api/cognitive/logic-assets/active/unbound", nil, 404)
}
