package ragflow

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient_CreateDataset_SendsBearerAndJSON(t *testing.T) {
	var gotPath, gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"id":"ds-1","name":"economic-analysis","chunk_method":"naive"}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "ragflow-xxx")
	ds, err := c.CreateDataset(context.Background(), "economic-analysis", "naive")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ds.ID != "ds-1" {
		t.Fatalf("dataset id = %q, want ds-1", ds.ID)
	}
	if gotPath != "/api/v1/datasets" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer ragflow-xxx" {
		t.Fatalf("auth = %q", gotAuth)
	}
	if !strings.Contains(gotBody, `"name":"economic-analysis"`) || !strings.Contains(gotBody, `"chunk_method":"naive"`) {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestClient_CreateEmptyDocument(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":[{"id":"doc-1","name":"report-2025-03","dataset_id":"ds-1"}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "tok")
	doc, err := c.CreateEmptyDocument(context.Background(), "ds-1", "report-2025-03")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.ID != "doc-1" {
		t.Fatalf("doc id = %q", doc.ID)
	}
	if gotQuery != "type=empty" {
		t.Fatalf("query = %q, want type=empty", gotQuery)
	}
}

func TestClient_CreateDataset_ReturnsErrorOnNonZeroCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":102,"message":"name already exists"}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "tok")
	if _, err := c.CreateDataset(context.Background(), "economic-analysis", "naive"); err == nil {
		t.Fatal("expected error on code!=0")
	}
}
