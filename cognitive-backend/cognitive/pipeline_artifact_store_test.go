package cognitive

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/pipeline"
)

func TestFilePipelineRowArtifactStore_PersistsAndVerifiesDigest(t *testing.T) {
	store, err := NewFilePipelineRowArtifactStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := store.PutRows(context.Background(), "run-1", "mapping", "candidates", "fact_candidate", []pipeline.Row{{"code": "A01"}})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := store.GetRows(context.Background(), artifact)
	if err != nil || len(rows) != 1 || rows[0]["code"] != "A01" {
		t.Fatalf("artifact round trip failed: rows=%#v err=%v", rows, err)
	}
	parts := strings.Split(strings.TrimPrefix(artifact.URI, "artifact://pipeline/"), "/")
	path := filepath.Join(store.root, parts[0], parts[1], parts[2]+"-"+parts[3]+".json")
	if err := os.WriteFile(path, []byte(`[{"code":"tampered"}]`), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetRows(context.Background(), artifact); err == nil || !strings.Contains(err.Error(), "digest verification") {
		t.Fatalf("tampered artifact must fail verification, got %v", err)
	}
}

func TestFilePipelineRowArtifactStore_RejectsUnsafeIdentity(t *testing.T) {
	store, _ := NewFilePipelineRowArtifactStore(t.TempDir())
	if _, err := store.PutRows(context.Background(), "../run", "node", "port", "record_batch", nil); err == nil {
		t.Fatal("unsafe artifact identity must be rejected")
	}
}

func TestFilePipelineRowArtifactStore_PersistsBlobAndVerifiesDigest(t *testing.T) {
	store, err := NewFilePipelineRowArtifactStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := store.PutBlob(context.Background(), "run-doc", "source", "document", "document_blob", []byte("真实文档内容"))
	if err != nil {
		t.Fatal(err)
	}
	content, err := store.GetBlob(context.Background(), artifact)
	if err != nil || string(content) != "真实文档内容" || artifact.Count != int64(len(content)) {
		t.Fatalf("blob round trip failed: content=%q artifact=%#v err=%v", content, artifact, err)
	}
}
