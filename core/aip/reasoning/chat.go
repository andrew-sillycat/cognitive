package reasoning

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ChatClient 对话兜底：当意图无法结构化时直接调 LLM 生成回复。
type ChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

// OpenAIChatClient 调用 OpenAI 兼容 /v1/chat/completions
type OpenAIChatClient struct {
	BaseURL      string
	APIKey       string
	Model        string
	MaxTokens    int
	SystemPrompt string
	Client       *http.Client
}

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
	body, _ := json.Marshal(map[string]any{
		"model":      c.Model,
		"messages":   messages,
		"max_tokens": maxTokens,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("chat: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("chat: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("chat: status %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("chat: decode: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("chat: no choices returned")
	}
	content := result.Choices[0].Message.Content
	if content == "" {
		return "", fmt.Errorf("chat: empty answer")
	}
	return content, nil
}
