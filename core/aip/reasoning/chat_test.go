package reasoning

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type chatTransport func(*http.Request) (*http.Response, error)

func (f chatTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestChatUsesConfiguredPersonaAndOnlyAnswerContent(t *testing.T) {
	// The fake transport never opens a socket or reads deployment credentials.
	response := `{"choices":[{"message":{"content":"答案","reasoning_content":"hidden"}}]}`
	client := OpenAIChatClient{BaseURL: "https://model.invalid/v1", SystemPrompt: "Cognitive Copilot", Model: "test", Client: &http.Client{Transport: chatTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" {
			t.Fatal("keyless proxy should receive no authorization header")
		}
		var body struct {
			Messages []struct{ Role, Content string }
			Template json.RawMessage `json:"chat_template_kwargs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Template != nil || len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.Messages[0].Content != "Cognitive Copilot" || body.Messages[1].Content != "question" {
			t.Fatalf("unexpected prompt: %+v", body.Messages)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}}
	answer, err := client.Chat(t.Context(), "question")
	if err != nil || answer != "答案" {
		t.Fatalf("unexpected reply: %q %v", answer, err)
	}
	response = `{"choices":[{"message":{"reasoning_content":"hidden"}}]}`
	if text, err := client.Chat(t.Context(), "question"); err == nil || text != "" {
		t.Fatal("reasoning-only response accepted as final answer")
	}
}

func TestLlamaPromptReservesReplyBeforeGeneration(t *testing.T) {
	thinking := false
	calls := 0
	var renderedRequest string
	client := OpenAIChatClient{BaseURL: "http://127.0.0.1/v1", Model: "qwen4-35b-a3b", EnableThinking: &thinking,
		MaxTokens: 1024, LlamaContextWindow: 1026, Client: &http.Client{Transport: chatTransport(func(r *http.Request) (*http.Response, error) {
			body, _ := io.ReadAll(r.Body)
			var response string
			switch r.URL.Path {
			case "/apply-template":
				renderedRequest = string(body)
				if !strings.Contains(renderedRequest, `"enable_thinking":false`) || !strings.Contains(renderedRequest, `"max_tokens":1024`) {
					t.Fatal("missing model options")
				}
				response = `{"prompt":"formatted"}`
			case "/tokenize":
				if !strings.Contains(string(body), `"content":"formatted"`) {
					t.Fatal("raw rather than rendered prompt counted")
				}
				response = `{"tokens":[1,2,3]}`
			case "/v1/chat/completions":
				calls++
				if string(body) != renderedRequest {
					t.Fatal("token check and generation inputs differ")
				}
				response = `{"choices":[{"message":{"content":"ok"}}]}`
			default:
				t.Fatal("unexpected path")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
		})}}
	if _, err := client.Chat(t.Context(), "问题"); !errors.Is(err, ErrContextWindow) || calls != 0 {
		t.Fatal("over-budget request reached generation")
	}
	client.LlamaContextWindow++
	if answer, err := client.Chat(t.Context(), "问题"); err != nil || answer != "ok" || calls != 1 {
		t.Fatal("exact-fit prompt should succeed")
	}
}
