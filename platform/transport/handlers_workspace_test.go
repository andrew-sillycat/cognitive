package transport

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dintal.io/harvest/fde/factory"
	fderuntime "dintal.io/harvest/fde/runtime"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

func TestWorkspaceReleaseRoute(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	draft := `{"goal":"目标","candidates":[{"id":"x","title":"对象","kind":"Object","source":"材料.pdf","state":"accepted"}]}`
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", draft); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{
		Workspace:      workspaceService,
		FactoryRelease: factory.NewFactoryReleaseService(workspaceService, nil),
		FactoryDiff:    factory.NewFactoryDiffService(workspaceService),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/release", strings.NewReader(`{"environment":"staging","revision":"v1.0.0"}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		ReleaseID string `json:"release_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil || response.ReleaseID == "" {
		t.Fatalf("invalid release response: %s", recorder.Body.String())
	}
	for _, target := range []string{response.ReleaseID, "release-missing"} {
		req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/diff?base_release_id="+response.ReleaseID+"&target_release_id="+target, nil)
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if target == response.ReleaseID {
			var diff factory.FactoryDiffResponse
			if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &diff) != nil || diff.TargetReleaseID != target || len(diff.Items) != 0 {
				t.Fatalf("historical diff = %d, body = %s", recorder.Code, recorder.Body.String())
			}
		} else if recorder.Code != http.StatusBadRequest {
			t.Fatalf("missing release = %d, body = %s", recorder.Code, recorder.Body.String())
		}
	}
	// The project semantic projection is read-only and must be available before
	// a deployment is created.
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/semantic", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"workspace_id":"`+ws.ID+`"`) {
		t.Fatalf("semantic projection = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/deploy", strings.NewReader(`{"release_id":"`+response.ReleaseID+`","environment":"staging"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("deployment = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/deployments", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), response.ReleaseID) {
		t.Fatalf("deployments = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/artifacts", strings.NewReader(`{"release_id":"`+response.ReleaseID+`","format":"html","title":"评审结果","uri":"artifact://reports/review.html"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("artifact = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/artifacts", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "review.html") {
		t.Fatalf("artifacts = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestFactoryRepositoryStatusRouteIsSafeWhenUnconfigured(t *testing.T) {
	handler := NewHandler(Deps{})
	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/factory/repository", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"configured":false`) || strings.Contains(recorder.Body.String(), "token") {
		t.Fatalf("repository status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceRollbackRouteRebindsRelease(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "回滚路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	put := func(raw string) {
		t.Helper()
		if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	releaseService := factory.NewFactoryReleaseService(workspaceService, nil)
	put(`{"goal":"目标","revision":"v1","candidates":[{"id":"x","title":"对象","kind":"object","source":"制度","state":"accepted"}]}`)
	v1, err := releaseService.Release(context.Background(), ws.ID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	put(`{"goal":"目标","revision":"v2","candidates":[{"id":"x","title":"对象增强","kind":"object","source":"制度-v2","state":"accepted"}]}`)
	v2, err := releaseService.Release(context.Background(), ws.ID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "v2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := releaseService.Deploy(context.Background(), ws.ID, factory.FactoryDeploymentRequest{ReleaseID: v2.ReleaseID, Environment: "staging"}); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryRelease: releaseService})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/rollback", strings.NewReader(`{"release_id":"`+v1.ReleaseID+`","environment":"staging"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"status":"rolled_back"`) || !strings.Contains(recorder.Body.String(), v2.ReleaseID) {
		t.Fatalf("rollback = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceReviewRoute(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "评审路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"目标","revision":"rev-1","candidates":[{"id":"x","title":"对象","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryReview: factory.NewFactoryReviewService(workspaceService)})
	req := httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/review", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"status":"draft"`) {
		t.Fatalf("initial review = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	for _, action := range []string{"submit", "approve"} {
		req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/review", strings.NewReader(`{"action":"`+action+`"}`))
		req.Header.Set("Content-Type", "application/json")
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusCreated {
			t.Fatalf("review action %s = %d, body = %s", action, recorder.Code, recorder.Body.String())
		}
	}
	if !strings.Contains(recorder.Body.String(), `"status":"approved"`) {
		t.Fatalf("approved review missing: %s", recorder.Body.String())
	}
}

func TestWorkspaceValidationCasesRoute(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "人工案例路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryValidation: factory.NewFactoryValidationService(workspaceService, nil)})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/validate/cases", strings.NewReader(`{"cases":[{"id":"manual-1","input":"合同金额 20 万","expected_status":{"*":"pass"}}]}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), "manual-1") {
		t.Fatalf("save validation case = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/validate/cases", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "manual-1") {
		t.Fatalf("list validation cases = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceFeedbackCreatesBuildTaskRoute(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "反馈任务路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"目标","candidates":[{"id":"x","title":"对象","kind":"object","source":"材料.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{
		Workspace:       workspaceService,
		FactoryRelease:  factory.NewFactoryReleaseService(workspaceService, nil),
		FactoryFeedback: factory.NewFactoryFeedbackService(workspaceService),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/release", strings.NewReader(`{"environment":"staging"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("release = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var release struct {
		ReleaseID string `json:"release_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &release); err != nil || release.ReleaseID == "" {
		t.Fatalf("release response = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/feedback", strings.NewReader(`{"release_id":"`+release.ReleaseID+`","category":"rule","detail":"需要补充证据"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"build_task_id":"build-task:`) {
		t.Fatalf("feedback = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var feedback struct {
		BuildTaskID string `json:"build_task_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &feedback); err != nil || feedback.BuildTaskID == "" {
		t.Fatalf("feedback response = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/tasks", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), feedback.BuildTaskID) {
		t.Fatalf("build tasks = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceRuntimeRunRouteUsesDeployedRelease(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "运行路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","candidates":[{"id":"journey","title":"合同评审","kind":"journey","source":"制度.md","state":"accepted"},{"id":"review-action","title":"提交人工复核","kind":"action","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	releaseService := factory.NewFactoryReleaseService(workspaceService, nil)
	feedbackService := factory.NewFactoryFeedbackService(workspaceService)
	runtimeRunService := fderuntime.NewFactoryRuntimeRunService(workspaceService).WithFeedbackService(feedbackService)
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryRelease: releaseService, FactoryFeedback: feedbackService, FactoryRuntimeRun: runtimeRunService})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/release", strings.NewReader(`{"environment":"staging"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("release = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var release struct {
		ReleaseID string `json:"release_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &release); err != nil || release.ReleaseID == "" {
		t.Fatalf("release response = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/deploy", strings.NewReader(`{"release_id":"`+release.ReleaseID+`","environment":"staging"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("deploy = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/runs", strings.NewReader(`{"release_id":"`+release.ReleaseID+`","environment":"staging","input":"合同 C-001"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"status":"completed"`) || !strings.Contains(recorder.Body.String(), "journey") {
		t.Fatalf("run = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var runResponse struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &runResponse); err != nil || runResponse.RunID == "" {
		t.Fatalf("run response = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/runs/"+runResponse.RunID+"/actions/review-action", strings.NewReader(`{"decision":"approve","actor":"reviewer","note":"人工确认"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "approved_pending_execution") || !strings.Contains(recorder.Body.String(), "approval_recorded") {
		t.Fatalf("action decision = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/runs", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"run_id":"run:`) {
		t.Fatalf("runs = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/runs/"+runResponse.RunID+"/report.html", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "运行报告") || !strings.Contains(recorder.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("runtime report = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/artifacts", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "/report.html") {
		t.Fatalf("runtime report artifact = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceShadowRunRouteComparesReleaseVersions(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "影子运行路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	put := func(raw string) {
		t.Helper()
		if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", raw); err != nil {
			t.Fatal(err)
		}
	}
	releaseService := factory.NewFactoryReleaseService(workspaceService, nil)
	put(`{"goal":"合同评审","candidates":[{"id":"journey","title":"合同评审","kind":"journey","source":"制度.md","state":"accepted"}]}`)
	base, err := releaseService.Release(context.Background(), ws.ID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	put(`{"goal":"合同评审","candidates":[{"id":"journey","title":"合同评审增强","kind":"journey","source":"制度-v2.md","state":"accepted"},{"id":"notify","title":"通知评审人","kind":"action","source":"制度-v2.md","state":"accepted"}]}`)
	candidate, err := releaseService.Release(context.Background(), ws.ID, factory.FactoryReleaseRequest{Environment: "staging", Revision: "v2"})
	if err != nil {
		t.Fatal(err)
	}
	feedbackService := factory.NewFactoryFeedbackService(workspaceService)
	runtimeRunService := fderuntime.NewFactoryRuntimeRunService(workspaceService).WithFeedbackService(feedbackService)
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryRelease: releaseService, FactoryFeedback: feedbackService, FactoryRuntimeRun: runtimeRunService})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/shadow-runs", strings.NewReader(`{"baseline_release_id":"`+base.ReleaseID+`","candidate_release_id":"`+candidate.ReleaseID+`","environment":"staging","input":"合同 C-001"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"read_only":true`) || !strings.Contains(recorder.Body.String(), "shadow_run_id") {
		t.Fatalf("shadow run = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/shadow-runs/batch", strings.NewReader(`{"baseline_release_id":"`+base.ReleaseID+`","candidate_release_id":"`+candidate.ReleaseID+`","environment":"staging","inputs":["合同 C-001","合同 C-002"]}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"sample_count":2`) || !strings.Contains(recorder.Body.String(), "shadow-batch:") {
		t.Fatalf("shadow batch = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var batch struct {
		BatchID string `json:"batch_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &batch); err != nil || batch.BatchID == "" {
		t.Fatalf("shadow batch response = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/shadow-runs/batch/"+batch.BatchID+"/assess", strings.NewReader(`{"max_changed_ratio":0.05}`))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"status":"threshold_exceeded"`) || !strings.Contains(recorder.Body.String(), `"feedback_id"`) {
		t.Fatalf("shadow batch assessment = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/shadow-runs/batch", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "shadow-batch:") {
		t.Fatalf("shadow batch history = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/shadow-runs", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), base.ReleaseID) || !strings.Contains(recorder.Body.String(), candidate.ReleaseID) {
		t.Fatalf("shadow history = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceJourneyRoutePersistsStagesAndEvidence(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaceService := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaceService.Create(context.Background(), "Journey 路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaceService})

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/journey", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"state":"intake"`) {
		t.Fatalf("initial journey = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	eventBody := `{"type":"goal_defined","note":"确认目标","evidence_ref":"brief://goal"}`
	req = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/journey/events", strings.NewReader(eventBody))
	req.Header.Set("Content-Type", "application/json")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("event journey = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var journey struct {
		State  string `json:"state"`
		Events []struct {
			EvidenceRef string `json:"evidence_ref"`
		} `json:"events"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &journey); err != nil {
		t.Fatal(err)
	}
	if journey.State != "research" || len(journey.Events) != 1 || journey.Events[0].EvidenceRef != "brief://goal" {
		t.Fatalf("journey state/evidence = %+v", journey)
	}
}
