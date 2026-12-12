package main

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/aip/km"
	"dintal.io/harvest/aip/km/ragflow"
	"dintal.io/harvest/foundry/pipeline"
)

func TestBuildKnowledgeRAGRegistry_DisabledReturnsNil(t *testing.T) {
	reg, err := buildKnowledgeRAGRegistry(context.Background(), kmRuntimeConfig{Provider: "disabled"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if reg != nil {
		t.Fatal("disabled provider should return nil registry")
	}
}

func TestBuildKnowledgeRAGRegistry_RagflowRegistersSinkAdapter(t *testing.T) {
	dir := t.TempDir()
	cfg := kmRuntimeConfig{
		Provider:       "ragflow",
		RagflowBaseURL: "http://127.0.0.1:9380",
		RagflowAPIKey:  "test-key",
		BindingDBPath:  filepath.Join(dir, "bindings.db"),
	}
	reg, err := buildKnowledgeRAGRegistry(context.Background(), cfg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if reg == nil {
		t.Fatal("ragflow provider should return a registry")
	}
	adapter, ok := reg.ResolveRuntimeAdapter("runtime://pipeline/knowledge-rag-sink@1")
	if !ok {
		t.Fatal("sink adapter not registered")
	}
	if adapter == nil {
		t.Fatal("adapter is nil")
	}
}

// ensure ragflow.Store satisfies km.KnowledgeStore at compile time.
var _ km.KnowledgeStore = (*ragflow.Store)(nil)

// ensure the adapter satisfies pipeline.RuntimeAdapter at compile time.
var _ pipeline.RuntimeAdapter = (*km.KnowledgeRAGSinkAdapter)(nil)
