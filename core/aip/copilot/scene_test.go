package copilot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/sceneview"
)

func TestSceneModelUsesOnePublishedProjectionByExplicitRequest(t *testing.T) {
	var prompts []string
	s, _ := openCopilot(t, chatFunc(func(_ context.Context, prompt string) (string, error) {
		if strings.Contains(prompt, "M77") || strings.Contains(prompt, "场景解读") {
			t.Fatal("scene details leaked into global history")
		}
		return "定义", nil
	}))
	s = s.WithSceneModel(chatFunc(func(_ context.Context, input string) (string, error) {
		prompts = append(prompts, input)
		return "场景解读", nil
	}))
	view := sceneview.View{Name: "租赁", Fields: []string{"lease_info.is_leased"}}
	r := sceneview.Record{Label: "厂房", Values: map[string]any{"lease_info.is_leased": true, "book_value_fen": int64(987654)}, Evidence: map[string]string{"lease_info.is_leased": "M77", "book_value_fen": "M09"}}
	if got := InspectScene(FocusScene(view, "账面净值有多少？"), r); len(got.Facts) != 0 || !strings.Contains(got.Findings[0], "无法核对") {
		t.Fatalf("out-of-view field: %+v", got)
	}
	req := Request{Context: &Reference{Kind: "scene_view", ID: "lease", Base: "a", Revision: 1, RecordID: "DD-001"}, Scene: InspectScene(view, r), Message: "本地核对"}
	send := func(req Request) *Conversation {
		t.Helper()
		c, err := s.Send(t.Context(), "owner", req)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	req.ConversationID = send(req).ID
	if len(prompts) != 0 {
		t.Fatal("scene model called by default")
	}
	req.Message = "是否出租？"
	req.UseSceneModel = true
	if _, err := s.Offline().Send(t.Context(), "owner", req); !errors.Is(err, ErrInvalid) {
		t.Fatal("model allowed in local demo")
	}
	c := send(req)
	if len(prompts) != 1 || !strings.Contains(prompts[0], "M77") || !strings.Contains(prompts[0], "是否出租") || c.Turns[1].Scene.Explanation != "场景解读" {
		t.Fatalf("missing scope or answer: %v", prompts)
	}
	for _, hidden := range []string{"本地核对", "987654", "book_value_fen", "M09", "owner"} {
		if strings.Contains(prompts[0], hidden) {
			t.Fatalf("unexpected context: %s", hidden)
		}
	}
	send(Request{Message: "解释生效本体", ConversationID: c.ID})
}
