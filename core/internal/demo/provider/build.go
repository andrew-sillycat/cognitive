package provider

import "dintal.io/harvest/aip/intent"

// NewFromConfig 从配置构建 EmbeddingMatcher 和 LLMResolver
func NewFromConfig(cfg Config) (intent.EmbeddingMatcher, intent.LLMResolver) {
	var emb intent.EmbeddingMatcher
	var llm intent.LLMResolver

	if cfg.Embedding.BaseURL != "" && cfg.Embedding.APIKey != "" {
		emb = NewEmbeddingClient(cfg.Embedding)
	}
	if cfg.LLM.BaseURL != "" && cfg.LLM.APIKey != "" {
		llm = NewLLMClient(cfg.LLM)
	}
	return emb, llm
}
