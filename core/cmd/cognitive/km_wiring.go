package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"dintal.io/harvest/aip/km"
	"dintal.io/harvest/aip/km/ragflow"
	"dintal.io/harvest/foundry/pipeline"
)

type kmRuntimeConfig struct {
	Provider       string
	RagflowBaseURL string
	RagflowAPIKey  string
	BindingDB      *sql.DB
}

// buildKnowledgeRAGRegistry 构造 km 运行时适配器注册表。
// disabled -> nil（km 关闭，sink 算子不可运行，但进程仍可启动）。
// ragflow  -> 注册 sink.knowledge-rag@1 的 RuntimeAdapter。
func buildKnowledgeRAGRegistry(ctx context.Context, cfg kmRuntimeConfig) (pipeline.RuntimeAdapterRegistry, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" || provider == "disabled" {
		return nil, nil
	}
	if provider != "ragflow" {
		return nil, fmt.Errorf("unsupported knowledge provider %q (use disabled|ragflow)", cfg.Provider)
	}
	if cfg.RagflowBaseURL == "" || cfg.RagflowAPIKey == "" {
		return nil, fmt.Errorf("ragflow knowledge provider requires base url and api key")
	}
	if cfg.BindingDB == nil {
		return nil, fmt.Errorf("Supabase binding store required")
	}
	db := cfg.BindingDB
	bindings, err := ragflow.NewBindingStore(ctx, db)
	if err != nil {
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
