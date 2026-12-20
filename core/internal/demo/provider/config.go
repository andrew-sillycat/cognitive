package provider

// Config 模型调用配置（OpenAI 兼容协议）
type Config struct {
	Embedding EmbeddingConfig `yaml:"embedding"`
	LLM       LLMConfig       `yaml:"llm"`
	Copilot   *CopilotConfig  `yaml:"copilot"`
}

// Copilot is a complete override. Never inherit a key from another provider.
type CopilotConfig struct {
	CopilotEndpoint `yaml:",inline"`
	AllowLocalDemo  bool              `yaml:"allow_local_demo"`
	Alternatives    []CopilotEndpoint `yaml:"alternatives"`
}

type CopilotEndpoint struct {
	LLMConfig           `yaml:",inline"`
	AllowPrivateNetwork bool   `yaml:"allow_private_network"`
	EnableThinking      *bool  `yaml:"enable_thinking"`
	TimeoutSeconds      int    `yaml:"timeout_seconds"`
	ContextWindow       int    `yaml:"context_window"`
	Tokenizer           string `yaml:"tokenizer"`
}

type EmbeddingConfig struct {
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
}

type LLMConfig struct {
	BaseURL   string `yaml:"base_url"`
	APIKey    string `yaml:"api_key"`
	Model     string `yaml:"model"`
	MaxTokens int    `yaml:"max_tokens"`
}
