package reasoning

import (
	"encoding/json"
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
		var body struct {
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.Messages[0].Content != "Cognitive Copilot" || body.Messages[1].Content != "question" {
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
