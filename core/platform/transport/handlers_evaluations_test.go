package transport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dintal.io/harvest/aip/eval/decision"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func evaluationClient(t *testing.T) func(string, string, any, int) map[string]any {
	t.Helper()
	db, err := testsupabase.Open(t, filepath.Join(t.TempDir(), "evaluation-library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	fs, err := functions.NewService(t.Context(), db, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{Functions: fs})
	return func(user, path string, body any, want int) map[string]any {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, "/api/cognitive/evaluations/"+path, bytes.NewReader(data))
		p := authn.Principal{Subject: user, TenantID: "bank", OrgID: "org", Permissions: []string{"factory:read", "factory:write"}}
		if user == "reader" {
			p.Permissions = []string{"factory:read"}
		}
		if user == "other" {
			p.TenantID = "bank2"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), p)))
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		if want != 200 {
			return nil
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
}

func TestEvaluationDatasetLifecycle(t *testing.T) {
	call := evaluationClient(t)
	if got := call("dev", "library", nil, 200); len(got["items"].([]any)) != 0 {
		t.Fatal("unexpected automatic demo")
	}
	edit := map[string]any{"name": "收入核对", "origin": "manual", "description": "专家编写", "cases": decision.RevenueExample().Cases}
	call("reader", "datasets", edit, 403)
	first := call("dev", "datasets", edit, 200)
	id := first["id"].(string)
	edit["id"], edit["revision"], edit["name"] = id, 1, "新版"
	second := call("dev", "datasets", edit, 200)
	if second["revision"] != float64(2) {
		t.Fatal(second)
	}
	call("dev", "datasets", edit, 409)
	call("other", "datasets/"+id, nil, 404)
	call("dev", "datasets/"+id+"?scope=project&workspace_id=other", nil, 404)
	old := call("reader", "datasets/"+id+"?revision=1", nil, 200)
	if old["name"] != "收入核对" || len(old["cases"].([]any)) != 3 {
		t.Fatal(old)
	}
	archive := map[string]any{"revision": 2, "archived": true}
	call("reader", "datasets/"+id+"/archive", archive, 403)
	call("dev", "datasets/"+id+"/archive", archive, 200)
	if call("dev", "datasets/"+id, nil, 200)["archived"] != true {
		t.Fatal("still active")
	}
	call("dev", "datasets/"+id+"/archive", map[string]any{"revision": 3, "archived": false}, 200)
	edit["revision"], edit["cases"] = 4, []any{}
	call("dev", "datasets", edit, 422)
}

func TestEvaluationDatasetTemplate(t *testing.T) {
	call := evaluationClient(t)
	template := map[string]any{
		"source": "example", "function_id": "revenue_review",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
	}
	edit := map[string]any{"name": "收入复核", "origin": "manual", "template": template, "cases": decision.RevenueExample().Cases}
	data := call("dev", "datasets", edit, 200)
	reopened := call("reader", "datasets/"+data["id"].(string), nil, 200)
	if reopened["template"].(map[string]any)["function_id"] != "revenue_review" || reopened["origin"] != "manual" {
		t.Fatal("field template and origin must round trip independently")
	}
	template["source"] = "workspace"
	call("dev", "datasets", edit, 404)
	template["source"] = "example"
	ex := decision.RevenueExample()
	delete(ex.Cases[0].Inputs, "audit_fen")
	edit["cases"] = ex.Cases
	call("dev", "datasets", edit, 422)
}

func TestEvaluationPlanRunsPinnedDataset(t *testing.T) {
	call := evaluationClient(t)
	ex := decision.RevenueExample()
	edit := map[string]any{"name": "收入核对", "origin": "example", "cases": ex.Cases}
	data := call("dev", "datasets", edit, 200)
	link := map[string]any{"id": data["id"], "revision": 1}
	plan := map[string]any{
		"name": "复核回归", "dataset": link, "source": "example", "function_id": "revenue_review",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
		"baseline":  map[string]any{"version": "1.0.0", "revision": 1},
	}
	call("other", "plans", plan, 404)
	saved := call("dev", "plans", plan, 200)
	if len(call("dev", "library", nil, 200)["items"].([]any)) != 2 {
		t.Fatal("save must not run")
	}
	id := saved["id"].(string)
	run := "plans/" + id + "/run"
	req := map[string]any{"revision": 1}
	edit["id"], edit["revision"], edit["cases"] = data["id"], 1, ex.Cases[:1]
	call("dev", "datasets", edit, 200)
	call("reader", run, req, 403)
	call("other", run, req, 404)
	call("dev", run, map[string]any{"revision": 2}, 409)
	first := call("dev", run, req, 200)
	second := call("dev", run, req, 200)
	if first["id"] == second["id"] || first["count"] != float64(3) {
		t.Fatal("missing immutable runs")
	}
	call("dev", "plans/"+id+"/archive", map[string]any{"revision": 1, "archived": true}, 200)
	call("dev", run, map[string]any{"revision": 2}, 422)
	path := "runs/" + first["id"].(string)
	call("other", path, nil, 404)
	history := call("reader", path, nil, 200)
	report := history["report"].(map[string]any)
	if report["fixed"] != float64(1) || len(report["rows"].([]any)) != 3 || history["actor"] != "dev" {
		t.Fatal(history)
	}
}

func TestEvaluationTrialIsolation(t *testing.T) {
	db, err := testsupabase.Open(t, filepath.Join(t.TempDir(), "evaluation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fs, err := functions.NewService(t.Context(), db, nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Functions: fs})
	actor := authn.Principal{Subject: "dev", TenantID: "bank", OrgID: "team", Permissions: []string{"factory:read", "factory:write"}}
	workspace := "credit"
	request := func(method, path string, body any, want int) []byte {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, "/api/cognitive/"+path+"?scope=project&workspace_id="+workspace, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), actor)))
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d: %s", path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}
	ex := decision.RevenueExample()
	for _, def := range []functions.Definition{ex.Candidate, ex.Baseline} {
		def.Spec.ID = "saved_review"
		def.Revision = 0
		request("POST", "functions", def, 200)
	}
	actor.Permissions = []string{"factory:read"}
	raw := request("GET", "evaluations/catalog", nil, 200)
	if !bytes.Contains(raw, []byte("saved_review")) || bytes.Contains(raw, []byte("logic_graph")) {
		t.Fatalf("unexpected catalog: %s", raw)
	}
	candidate := map[string]any{"version": "1.1.0", "revision": 1}
	req := map[string]any{
		"source": "workspace", "function_id": "saved_review", "candidate": candidate,
		"baseline": map[string]any{"version": "1.0.0", "revision": 1}, "cases": ex.Cases,
	}
	run := func(want int) []byte { return request("POST", "evaluations/run", req, want) }
	var report decision.Report
	if err := json.Unmarshal(run(200), &report); err != nil || report.Fixed != 1 || report.Mode != "development" ||
		report.Candidate.FunctionID != "saved_review" || report.Rows[2].Expected["review"] != true {
		t.Fatalf("bad comparison: %+v, %v", report, err)
	}
	if runs := request("GET", "functions/saved_review/runs", nil, 200); !bytes.Contains(runs, []byte(`"total":0`)) {
		t.Fatalf("trial polluted function run history: %s", runs)
	}
	workspace = "other"
	run(404)
	workspace = "credit"
	actor.TenantID = "another-bank"
	run(404)
	actor.TenantID = "bank"
	req["implementation"] = "not allowed"
	run(400)
	delete(req, "implementation")
	candidate["revision"] = 2
	run(409)
	candidate["revision"] = 1
	req["source"] = "example"
	run(404)
	req["function_id"] = "revenue_review"
	delete(req, "baseline")
	ex.Cases[0].Inputs["audit_fen"] = int64(9007199254740992)
	ex.Cases[0].Inputs["reported_fen"] = int64(9007199254740993)
	ex.Cases[0].Expected["review"] = true
	var single decision.Report
	if err := json.Unmarshal(run(200), &single); err != nil || single.Candidate.Passed != 3 || single.Baseline != nil {
		t.Fatalf("lost one-fen conflict: %+v, %v", single, err)
	}
	actor.Permissions = nil
	run(http.StatusForbidden)
	request("GET", "evaluations/catalog", nil, http.StatusForbidden)
}

func TestEvaluationGovernanceRedlineAntiSelfGradeAndGates(t *testing.T) {
	db, err := testsupabase.Open(t, filepath.Join(t.TempDir(), "eval-gov.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fs, err := functions.NewService(t.Context(), db, nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Functions: fs})
	actor := authn.Principal{Subject: "lead", TenantID: "bank", OrgID: "org", Permissions: []string{"factory:read", "factory:write"}}
	call := func(method, path string, body any, want int) map[string]any {
		t.Helper()
		raw, mErr := json.Marshal(body)
		if mErr != nil {
			t.Fatal(mErr)
		}
		r := httptest.NewRequest(method, "/api/cognitive/"+path, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), actor)))
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		if want != 200 {
			return nil
		}
		var out map[string]any
		if uErr := json.Unmarshal(w.Body.Bytes(), &out); uErr != nil {
			t.Fatal(uErr)
		}
		return out
	}

	gBase := decision.RevenueExample().Baseline
	gRed := decision.RevenueExample().Candidate
	gOracle := decision.RevenueExample().Candidate
	gBase.Spec.ID, gBase.Revision = "ws_check", 0
	gRed.Spec.ID, gRed.Revision = "ws_check", 0
	gOracle.Spec.ID, gOracle.Spec.Version, gOracle.Revision = "ws_independent_oracle", "1.0.0", 0
	for _, def := range []functions.Definition{gBase, gRed, gOracle} {
		call("POST", "functions", def, 200)
	}
	gCases := decision.RevenueExample().Cases

	// 1. Reject unimplemented sealed_holdout tier and self-loop base_case_id
	call("POST", "evaluations/datasets", map[string]any{
		"name": "封存未实现", "origin": "manual", "tier": "sealed_holdout", "cases": gCases,
	}, 422)
	call("POST", "evaluations/datasets", map[string]any{
		"name": "错误派生自环", "origin": "manual", "tier": "regression", "cases": gCases,
		"case_specs": map[string]decision.CaseSpec{"REV-01": {BaseCaseID: "REV-01"}},
	}, 422)

	regDS := call("POST", "evaluations/datasets", map[string]any{
		"name": "回归样本集", "origin": "example", "tier": "regression", "cases": gCases[:2],
		"case_specs": map[string]decision.CaseSpec{"REV-02": {BaseCaseID: "REV-01"}},
	}, 200)

	// 2. Reject binding unimplemented evaluators (ev_ontology_edits_diff) and self-referencing functions (AE08)
	call("POST", "evaluations/plans", map[string]any{
		"name": "未实现评测器拦截",
		"dataset": map[string]any{"id": regDS["id"], "revision": 1},
		"source": "workspace", "function_id": "ws_check",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
		"criteria": []map[string]any{{"id": "C-UNIMPL", "title": "本体差分待实现", "evaluator_id": "ev_ontology_edits_diff", "severity": "must"}},
	}, 422)

	call("POST", "evaluations/plans", map[string]any{
		"name": "自评拦截测试",
		"dataset": map[string]any{"id": regDS["id"], "revision": 1},
		"source": "workspace", "function_id": "ws_check",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
		"criteria": []map[string]any{{
			"id": "C-SELF", "title": "禁止自评", "evaluator_id": "ev_independent_recalc", "severity": "must",
			"ref_function": map[string]any{"source": "workspace", "function_id": "ws_check", "candidate": map[string]any{"version": "1.0.0", "revision": 1}},
		}},
	}, 422)

	// 3. Boolean output port redline hard veto: when review=true is marked forbidden,整批一票否决 (AE03)
	redlinePlan := call("POST", "evaluations/plans", map[string]any{
		"name": "布尔红线否决测试",
		"dataset": map[string]any{"id": regDS["id"], "revision": 1},
		"source": "workspace", "function_id": "ws_check",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
		"criteria": []map[string]any{{
			"id": "C-RED", "title": "布尔红线端口监控", "evaluator_id": "ev_redline_port_guard",
			"severity": "redline", "redline_port": "review", "forbidden_bool": true,
		}},
	}, 200)
	redRun := call("POST", "evaluations/plans/"+redlinePlan["id"].(string)+"/run", map[string]any{"revision": 1}, 200)
	if redRun["verdict"] != "failed" || redRun["redline_violations"].(float64) < 1 {
		t.Fatalf("expected redline hard failure, got %+v", redRun)
	}

	// 4. Review attribution & atomic promote to Regression Dataset v1 -> v2, then pass independent oracle recalculation
	review := call("POST", "evaluations/reviews", map[string]any{
		"name":             "原件缺失边界沉淀",
		"failure_category": "logic_error",
		"decision":         "confirmed_issue",
		"run_id":           redRun["id"],
		"case_id":          "REV-03",
		"production_diff":  "旧版未核查原件缺失，补入回归集",
		"reviewer_notes":   "追加至回归集 v2",
		"proposed_case":    gCases[2],
	}, 200)
	promoted := call("POST", "evaluations/reviews/"+review["id"].(string)+"/promote", map[string]any{
		"revision":       1,
		"target_dataset": map[string]any{"id": regDS["id"], "revision": 1},
	}, 200)
	if promoted["dataset"].(map[string]any)["revision"] != float64(2) {
		t.Fatalf("expected promoted dataset revision 2, got %+v", promoted)
	}

	oracleEval := call("POST", "evaluations/evaluators", map[string]any{
		"name":              "独立交叉复算裁判",
		"category":          "function_recalc",
		"passing_condition": "与独立复算函数一致",
		"ref_function": map[string]any{
			"source": "workspace", "function_id": "ws_independent_oracle",
			"candidate": map[string]any{"version": "1.0.0", "revision": 1},
		},
	}, 200)

	formalPlan := call("POST", "evaluations/plans", map[string]any{
		"name": "独立复算回归套件",
		"dataset": map[string]any{"id": regDS["id"], "revision": 2},
		"source": "workspace", "function_id": "ws_check",
		"candidate": map[string]any{"version": "1.1.0", "revision": 1},
		"baseline":  map[string]any{"version": "1.0.0", "revision": 1},
		"criteria": []map[string]any{
			{"id": "C01", "title": "独立交叉复算", "evaluator_id": oracleEval["id"], "severity": "must"},
		},
	}, 200)
	formalRun := call("POST", "evaluations/plans/"+formalPlan["id"].(string)+"/run", map[string]any{"revision": 1}, 200)
	if formalRun["verdict"] != "passed" || formalRun["count"] != float64(3) {
		t.Fatalf("expected 3/3 passed on promoted regression dataset with independent oracle: %+v", formalRun)
	}
}
