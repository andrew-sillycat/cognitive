package reasoning

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ChatClient 对话兜底：当意图无法结构化时直接调 LLM 生成回复。
type ChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

// OpenAIChatClient 调用 OpenAI 兼容 /v1/chat/completions
type OpenAIChatClient struct {
	BaseURL            string
	APIKey             string
	Model              string
	MaxTokens          int
	EnableThinking     *bool
	LlamaContextWindow int
	SystemPrompt       string
	Client             *http.Client
}

func (c *OpenAIChatClient) ModelName() string { return c.Model }

var ErrContextWindow = errors.New("chat context limit exceeded")

const chatSystemPrompt = `你是 Cognitive 的智能助手。你的职责：
1. 友好地回答用户的问候和闲聊
2. 介绍认知中心的核心能力：业务版图（实体/关系/规则的图谱化管理）、数据供给、孪生推演、智能问答
3. 引导用户提出具体的业务问题（如查询实体属性、关系、对比分析等）
4. 对于无法回答的专业问题，建议用户提供更具体的实体或业务上下文

保持简洁友好，用中文回复。`

func (c *OpenAIChatClient) Chat(ctx context.Context, query string) (string, error) {
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	maxTokens := c.MaxTokens
	if maxTokens == 0 {
		maxTokens = 512
	}

	system := c.SystemPrompt
	if system == "" {
		system = chatSystemPrompt
	}
	messages := []map[string]string{
		{"role": "system", "content": system},
		{"role": "user", "content": query},
	}
	payload := map[string]any{
		"model":      c.Model,
		"messages":   messages,
		"max_tokens": maxTokens,
	}
	if c.EnableThinking != nil {
		payload["chat_template_kwargs"] = map[string]bool{"enable_thinking": *c.EnableThinking}
	}
	body, _ := json.Marshal(payload)
	if c.LlamaContextWindow > 0 {
		if err := c.checkLlamaContext(ctx, client, body, maxTokens); err != nil {
			return "", err
		}
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := c.post(ctx, client, c.BaseURL+"/chat/completions", body, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("chat: no choices returned")
	}
	content := result.Choices[0].Message.Content
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("chat: empty answer")
	}
	return content, nil
}

// llama.cpp applies the model's own chat template and tokenizer, including
// special tokens. Count the complete prompt before starting generation.
func (c *OpenAIChatClient) checkLlamaContext(ctx context.Context, client *http.Client, body []byte, reserve int) error {
	root := strings.TrimSuffix(c.BaseURL, "/v1")
	var rendered struct {
		Prompt string `json:"prompt"`
	}
	if err := c.post(ctx, client, root+"/apply-template", body, &rendered); err != nil {
		return err
	}
	if rendered.Prompt == "" {
		return errors.New("chat: missing rendered prompt")
	}
	input, _ := json.Marshal(map[string]any{"content": rendered.Prompt, "add_special": false, "parse_special": true})
	var result struct {
		Tokens []int `json:"tokens"`
	}
	if err := c.post(ctx, client, root+"/tokenize", input, &result); err != nil {
		return err
	}
	if len(result.Tokens) == 0 {
		return errors.New("chat: missing token count")
	}
	if len(result.Tokens) > c.LlamaContextWindow-reserve {
		return ErrContextWindow
	}
	return nil
}

func (c *OpenAIChatClient) post(ctx context.Context, client *http.Client, endpoint string, body []byte, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("chat: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(c.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("chat: request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("chat: status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(target); err != nil {
		return fmt.Errorf("chat: decode: %w", err)
	}
	return nil
}
