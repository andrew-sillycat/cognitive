package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/schema"
)

// Opt-in because the browser runtime is a local developer dependency, not Go's.
func TestLogicAssetBrowserWorkflow(t *testing.T) {
	if os.Getenv("LOGIC_BROWSER_TEST") != "1" {
		t.Skip("set LOGIC_BROWSER_TEST=1 with Playwright/Chrome installed")
	}
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "browser.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &logicruntime.Runtime{Store: store}
	if image := os.Getenv("LOGIC_CODE_TEST_IMAGE"); image != "" {
		runtime.Code, err = logicruntime.NewDockerCodeExecutor(image)
		if err != nil {
			t.Fatal(err)
		}
	}
	model := snapshot.NewLive(&schema.OntologyModel{Logic: []schema.LogicDef{{ID: "legacy_identity", Name: "旧基础逻辑", Version: "1.0.0", Intent: "返回输入", Expression: "input", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Inputs: []schema.LogicPortDef{{Name: "input", Type: "String", Required: true}}, Output: &schema.LogicPortDef{Name: "result", Type: "String"}}}})
	fs, err := functions.NewService(context.Background(), db, nil, model)
	if err != nil {
		t.Fatal(err)
	}
	ns, ok := groupNamespace(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/cognitive/functions", nil))
	if !ok {
		t.Fatal("legacy namespace")
	}
	values, err := valuetypes.NewService(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	runtime.Values = values
	for _, v := range []valuetypes.ValueType{{ID: "LegacyInput", Name: "旧输入", Version: "1.0.0", BaseType: "string", Constraints: map[string]any{"min_length": float64(1), "max_length": float64(8)}}, {ID: "LegacyOutput", Name: "旧输出", Version: "1.0.0", BaseType: "string", Constraints: map[string]any{"regex": "!$", "max_length": float64(9)}}} {
		if _, err = values.Create(context.Background(), ns, v); err != nil {
			t.Fatal(err)
		}
	}
	legacy := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "legacy_format", Name: "旧文本处理", Version: "1.0.0"}, Inputs: []schema.FunctionPort{{Name: "input", Type: "string", Required: true, ValueTypeRef: "LegacyInput", ValueTypeVersion: "1.0.0"}}, Outputs: []schema.FunctionPort{{Name: "result", Type: "string", ValueTypeRef: "LegacyOutput", ValueTypeVersion: "1.0.0"}}}, Implementation: functions.Implementation{Kind: "expression", Source: "input + '!'"}, Revision: 1}
	raw, _ := json.Marshal(legacy)
	if _, err = db.Exec(`INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`, ns, legacy.Spec.ID, legacy.Spec.Version, legacy.Revision, string(raw)); err != nil {
		t.Fatal(err)
	}
	api := NewHandler(Deps{LogicAssets: store, LogicRuntime: runtime, Functions: fs, ValueTypes: values, Snapshot: model, LogicList: aiplogic.NewLogicListService(model)})
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	files := http.FileServer(http.Dir(filepath.Join(root, "web/public")))
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(`<link rel="stylesheet" href="/logic-workbench.css"><div data-logic-workbench></div><script src="/logic-workbench.js"></script>`))
			return
		}
		files.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cmd := exec.Command("node", "scripts/verify-logic-server-drafts.mjs")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "LOGIC_BASE="+srv.URL)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser/HTTP/SQL workflow: %v\n%s", err, out)
	}
	t.Log(string(out))
}
