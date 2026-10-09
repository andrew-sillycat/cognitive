package cognitive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGiteaRepositoryCreatesReleaseFile(t *testing.T) {
	var sawCreate bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token secret" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		if r.Method == http.MethodGet {
			if r.URL.Query().Get("ref") != "main" {
				t.Fatalf("ref query = %q", r.URL.Query().Get("ref"))
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body["branch"] != "main" || body["message"] != "publish" {
			t.Fatalf("request body = %#v", body)
		}
		if body["content"] == nil || strings.TrimSpace(body["content"].(string)) == "" {
			t.Fatalf("request did not contain encoded content: %#v", body)
		}
		sawCreate = true
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"commit":{"sha":"abc123"}}`))
	}))
	defer server.Close()

	repository, err := NewGiteaRepository(GiteaRepositoryConfig{BaseURL: server.URL, Token: "secret", Owner: "team", Repo: "semantic"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := repository.CommitRelease(context.Background(), FactoryRepositoryCommit{Path: "releases/ws/release:abc.json", Message: "publish", Content: []byte(`{"schema_version":"1"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if !sawCreate || result.CommitSHA != "abc123" || result.Branch != "main" {
		t.Fatalf("unexpected result: %+v create=%v", result, sawCreate)
	}
}

func TestGiteaRepositoryUpdatesExistingReleaseFile(t *testing.T) {
	var update map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"sha":"old-sha"}`))
			return
		}
		if r.Method != http.MethodPut {
			t.Fatalf("method = %s, want PUT", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			t.Fatalf("decode update: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"commit":{"sha":"new-sha"}}`))
	}))
	defer server.Close()

	repository, err := NewGiteaRepository(GiteaRepositoryConfig{BaseURL: server.URL, Token: "secret", Owner: "team", Repo: "semantic", Branch: "release"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := repository.CommitRelease(context.Background(), FactoryRepositoryCommit{Branch: "release", Path: "releases/ws/release.json", Message: "update", Content: []byte("content")})
	if err != nil {
		t.Fatal(err)
	}
	if result.CommitSHA != "new-sha" || update["sha"] != "old-sha" {
		t.Fatalf("unexpected update: result=%+v body=%#v", result, update)
	}
}

func TestGiteaRepositoryStatusDoesNotExposeToken(t *testing.T) {
	repository, err := NewGiteaRepository(GiteaRepositoryConfig{BaseURL: "https://gitea.example.test", Token: "secret", Owner: "team", Repo: "semantic", Branch: "release"})
	if err != nil {
		t.Fatal(err)
	}
	status := repository.Status()
	if !status.Configured || status.Provider != "gitea" || status.Owner != "team" || status.Repository != "semantic" || status.Branch != "release" {
		t.Fatalf("unexpected repository status: %+v", status)
	}
	encoded, _ := json.Marshal(status)
	if strings.Contains(string(encoded), "secret") {
		t.Fatalf("repository status leaked token: %s", encoded)
	}
}
