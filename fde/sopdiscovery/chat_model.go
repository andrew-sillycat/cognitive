package sopdiscovery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// TextChatClient matches the existing reasoning.ChatClient without importing
// the reasoning package. It lets the server reuse its configured model client.
type TextChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

type ChatStructuredModel struct {
	Client TextChatClient
}

func (m ChatStructuredModel) GenerateJSON(ctx context.Context, request ModelRequest) ([]byte, error) {
	if m.Client == nil {
		return nil, fmt.Errorf("structured chat model: client is required")
	}
	query := strings.Join([]string{
		request.System,
		"JSON Schema：",
		request.JSONSchema,
		"输入：",
		request.Input,
		"只返回一个符合 Schema 的 JSON 对象。",
	}, "\n\n")
	response, err := m.Client.Chat(ctx, query)
	if err != nil {
		return nil, err
	}
	response = stripJSONFence(response)
	if !json.Valid([]byte(response)) {
		return nil, fmt.Errorf("structured chat model: response is not valid JSON")
	}
	var object map[string]any
	if err := json.Unmarshal([]byte(response), &object); err != nil || object == nil {
		return nil, fmt.Errorf("structured chat model: response must be a JSON object")
	}
	return []byte(response), nil
}

func stripJSONFence(value string) string {
	value = strings.TrimSpace(value)
	fence := strings.Repeat(string(rune(96)), 3)
	if !strings.HasPrefix(value, fence) {
		return value
	}
	lines := strings.Split(value, "\n")
	if len(lines) < 3 || !strings.HasPrefix(strings.TrimSpace(lines[0]), fence) ||
		strings.TrimSpace(lines[len(lines)-1]) != fence {
		return value
	}
	return strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
}
