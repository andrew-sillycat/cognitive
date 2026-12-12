	fderuntime "dintal.io/harvest/fde/runtime"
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
