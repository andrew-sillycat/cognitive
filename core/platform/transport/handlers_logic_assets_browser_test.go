package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Opt-in because the browser runtime is a local developer dependency, not Go's.
func TestLogicAssetBrowserWorkflow(t *testing.T) {
	if os.Getenv("LOGIC_BROWSER_TEST") != "1" {
		t.Skip("set LOGIC_BROWSER_TEST=1 with Playwright/Chrome installed")
	}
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
	runtime := &logicruntime.Runtime{Store: store}
	if image := os.Getenv("LOGIC_CODE_TEST_IMAGE"); image != "" {
		runtime.Code, err = logicruntime.NewDockerCodeExecutor(image)
		if err != nil {
			t.Fatal(err)
		}
	}
	model := snapshot.NewLive(&schema.OntologyModel{Logic: []schema.LogicDef{{ID: "legacy_identity", Name: "旧基础逻辑", Version: "1.0.0", Intent: "返回输入", Expression: "input", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Inputs: []schema.LogicPortDef{{Name: "input", Type: "String", Required: true}}, Output: &schema.LogicPortDef{Name: "result", Type: "String"}}}})
	fs, err := functions.NewService(context.Background(), db, model)
	if err != nil {
		t.Fatal(err)
	}
	ns, ok := groupNamespace(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/cognitive/functions", nil))
	if !ok {
		t.Fatal("legacy namespace")
	}
	legacy := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "legacy_format", Name: "旧文本处理", Version: "1.0.0"}, Inputs: []schema.FunctionPort{{Name: "input", Type: "string", Required: true, Validation: &schema.ValidationDef{Pattern: "^.{1,8}$"}}}, Outputs: []schema.FunctionPort{{Name: "result", Type: "string", Validation: &schema.ValidationDef{Pattern: "!$"}}}}, Implementation: functions.Implementation{Kind: "expression", Source: "input + '!'"}, Revision: 1}
	raw, _ := json.Marshal(legacy)
	if _, err = db.Exec(`INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`, ns, legacy.Spec.ID, legacy.Spec.Version, legacy.Revision, string(raw)); err != nil {
		t.Fatal(err)
	}
	api := NewHandler(Deps{LogicAssets: store, LogicRuntime: runtime, Functions: fs, Snapshot: model, LogicList: aiplogic.NewLogicListService(model)})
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
