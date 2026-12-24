package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

func TestWorkspaceCommitRoutesAndCommitDiff(t *testing.T) {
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
	ws, err := workspaceService.Create(context.Background(), "提交路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"目标","revision":"draft-1","candidates":[{"id":"x","title":"对象","kind":"Object","source":"材料.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	commitService := factory.NewFactoryCommitService(workspaceService)
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryCommit: commitService, FactoryDiff: factory.NewFactoryDiffService(workspaceService)})
	commit := func(message string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/commits", strings.NewReader(`{"branch":"main","message":"`+message+`"}`))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusCreated {
			t.Fatalf("commit status = %d, body = %s", recorder.Code, recorder.Body.String())
		}
		var body struct {
			CommitID string `json:"commit_id"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.CommitID == "" {
			t.Fatalf("invalid commit response: %s", recorder.Body.String())
		}
		return body.CommitID
	}
	first := commit("初始")
	if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"目标","revision":"draft-2","candidates":[{"id":"x","title":"新对象","kind":"Object","source":"材料.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	second := commit("修订")

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/commits?branch=main", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), first) || !strings.Contains(recorder.Body.String(), second) {
		t.Fatalf("commit list = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/diff?base_commit_id="+first+"&target_commit_id="+second, nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"base_commit_id":"`+first+`"`) || !strings.Contains(recorder.Body.String(), `"changed":1`) {
		t.Fatalf("commit diff = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceMergeRoutePreviewsConflict(t *testing.T) {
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
	ws, err := workspaceService.Create(context.Background(), "合并路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	commitService := factory.NewFactoryCommitService(workspaceService)
	mergeService := factory.NewFactoryMergeService(workspaceService, commitService)
	putDraft := func(title string) {
		t.Helper()
		if err := workspaceService.PutCognition(context.Background(), ws.ID, "solution", "draft", "primitive_draft", `{"goal":"目标","revision":"draft","candidates":[{"id":"x","title":"`+title+`","kind":"Object","source":"材料.md","state":"accepted"}]}`); err != nil {
			t.Fatal(err)
		}
	}
	putDraft("对象")
	base, err := commitService.Commit(context.Background(), ws.ID, factory.FactoryCommitRequest{Branch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft("我方对象")
	ours, err := commitService.Commit(context.Background(), ws.ID, factory.FactoryCommitRequest{Branch: "feature/ours"})
	if err != nil {
		t.Fatal(err)
	}
	putDraft("对方对象")
	theirs, err := commitService.Commit(context.Background(), ws.ID, factory.FactoryCommitRequest{Branch: "feature/theirs"})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaceService, FactoryMerge: mergeService})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/merge", strings.NewReader(`{"base_commit_id":"`+base.CommitID+`","ours_commit_id":"`+ours.CommitID+`","theirs_commit_id":"`+theirs.CommitID+`"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"status":"conflicted"`) {
		t.Fatalf("merge response = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}
