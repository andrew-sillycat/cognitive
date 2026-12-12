package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"dintal.io/harvest/aip/intent"
)

// LLMClient 实现 intent.LLMResolver，调用 OpenAI 兼容 /v1/chat/completions
type LLMClient struct {
	baseURL   string
	apiKey    string
	model     string
	maxTokens int
	client    *http.Client
}

func NewLLMClient(cfg LLMConfig) *LLMClient {
	maxTokens := cfg.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}
	return &LLMClient{
		baseURL:   cfg.BaseURL,
		apiKey:    cfg.APIKey,
		model:     cfg.Model,
		maxTokens: maxTokens,
		client:    &http.Client{},
	}
}

const systemPrompt = `你是一个意图识别引擎。根据用户查询，输出 JSON 格式的意图结构。

输出格式（严格 JSON，不要 markdown）：
{
  "entities": [{"type": "实体类型", "name": "实体名", "confidence": 0.9}],
  "operation": "lookup|compare|list|filter|traverse|invoke",
  "properties": ["属性名"],
  "constraints": {},
  "confidence": 0.8
}

如果无法识别，返回 {"entities":[],"operation":"","confidence":0}`

func (l *LLMClient) Resolve(query string, ctx string) (*intent.Intent, error) {
	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}
	if ctx != "" {
		messages = append(messages, map[string]string{"role": "system", "content": "上下文：" + ctx})
	}
	messages = append(messages, map[string]string{"role": "user", "content": query})

	body, _ := json.Marshal(map[string]any{
		"model":      l.model,
		"messages":   messages,
		"max_tokens": l.maxTokens,
	})

	req, _ := http.NewRequest("POST", l.baseURL+"/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+l.apiKey)

	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("llm: status %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("llm decode: %w", err)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("llm: no choices")
	}

	content := result.Choices[0].Message.Content
	if content == "" {
		content = result.Choices[0].Message.ReasoningContent
	}
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var parsed struct {
		Entities    []intent.EntityRef `json:"entities"`
		Operation   string             `json:"operation"`
		Properties  []string           `json:"properties"`
		Constraints map[string]any     `json:"constraints"`
		Confidence  float64            `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("llm parse intent: %w (raw: %s)", err, content)
	}

	return &intent.Intent{
		Entities:    parsed.Entities,
		Operation:   parsed.Operation,
		Properties:  parsed.Properties,
		Constraints: parsed.Constraints,
		Confidence:  parsed.Confidence,
		ResolvedBy:  "llm",
		Trace:       []string{"L3:llm_resolve", "model:" + l.model},
	}, nil
}
