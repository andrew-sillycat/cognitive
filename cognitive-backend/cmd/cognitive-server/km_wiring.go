package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dintal.io/harvest/cognitive/km"
	"dintal.io/harvest/cognitive/km/ragflow"
	"dintal.io/harvest/pipeline"

	_ "modernc.org/sqlite"
)

type kmRuntimeConfig struct {
	Backend        string
	RagflowBaseURL string
	RagflowAPIKey  string
	BindingDBPath  string
}

// buildKnowledgeRAGRegistry 构造 km 运行时适配器注册表。
// disabled -> nil（km 关闭，sink 算子不可运行，但进程仍可启动）。
// ragflow  -> 注册 sink.knowledge-rag@1 的 RuntimeAdapter。
func buildKnowledgeRAGRegistry(ctx context.Context, cfg kmRuntimeConfig) (pipeline.RuntimeAdapterRegistry, error) {
	backend := strings.ToLower(strings.TrimSpace(cfg.Backend))
	if backend == "" || backend == "disabled" {
		return nil, nil
	}
	if backend != "ragflow" {
		return nil, fmt.Errorf("unsupported km backend %q (use disabled|ragflow)", cfg.Backend)
	}
	if cfg.RagflowBaseURL == "" || cfg.RagflowAPIKey == "" {
		return nil, fmt.Errorf("ragflow km backend requires base url and api key")
	}
	if cfg.BindingDBPath == "" {
		return nil, fmt.Errorf("ragflow km backend requires binding db path")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.BindingDBPath), 0o750); err != nil {
		return nil, fmt.Errorf("km binding db dir: %w", err)
	}
	db, err := sql.Open("sqlite", cfg.BindingDBPath)
	if err != nil {
		return nil, fmt.Errorf("km binding db open: %w", err)
	}
	bindings, err := ragflow.NewBindingStore(ctx, db)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("km binding store: %w", err)
	}
	store := ragflow.NewStore(cfg.RagflowBaseURL, cfg.RagflowAPIKey, bindings)
	// artifactStore 在 main.go 装配时通过 WithArtifactStore 注入（避免本函数依赖 cognitive 包的具体 store 类型）。
	adapter := km.NewKnowledgeRAGSinkAdapter(store, nil)
	adapters := map[string]pipeline.RuntimeAdapter{
		"runtime://pipeline/knowledge-rag-sink@1": adapter,
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters), nil
}
