package copilot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/reasoning"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type chatFunc func(context.Context, string) (string, error)

func (f chatFunc) Chat(ctx context.Context, prompt string) (string, error) { return f(ctx, prompt) }

func openCopilot(t *testing.T, model Model) (*Service, *snapshot.Live) {
	t.Helper()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	snap := snapshot.NewLive(&schema.OntologyModel{Domain: "example", Version: "1", EntityTypes: map[string]schema.EntityTypeDef{
		"Account": {Alias: "账户", IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string", Required: true}}},
	}, Relations: []schema.RelationDef{{Type: "owns", SourceTypes: []string{"Person", "Organization"}, TargetEntity: "Account", Cardinality: "1:N"}}})
	s, err := New(t.Context(), db, snap, model)
	if err != nil {
		t.Fatal(err)
	}
	return s, snap
}

func TestPublishedOntologyAndHistory(t *testing.T) {
	var prompts []string
	s, snap := openCopilot(t, chatFunc(func(_ context.Context, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		return "已查阅生效模型", nil
	}))
	send := func(req Request) *Conversation {
		t.Helper()
		c, err := s.Send(t.Context(), "owner", req)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	first := send(Request{Message: "账户如何关联？", Context: &Reference{Kind: "entity", ID: "Account"}})
	if !strings.Contains(prompts[0], "Person / Organization → Account") || !strings.Contains(prompts[0], "id（string · 必填）") {
		t.Fatalf("missing fields or links: %s", prompts[0])
	}
	send(Request{ConversationID: first.ID, Message: "私人草稿问题", Context: &Reference{Kind: "draft_entity", ID: "Example"}, LocalSummary: "未发布字段"})
	send(Request{ConversationID: first.ID, Message: "这个关系的基数呢？", Context: &Reference{Kind: "relation", ID: "owns"}})
	if len(prompts) != 2 || !strings.Contains(prompts[1], "账户如何关联") || strings.Contains(prompts[1], "私人草稿") || strings.Contains(prompts[1], "未发布字段") {
		t.Fatalf("unexpected context: %v", prompts)
	}
	snap.SetModel(&schema.OntologyModel{Domain: "example", Version: "2"})
	send(Request{ConversationID: first.ID, Message: "请概述当前模型"})
	if strings.Contains(prompts[2], "账户如何关联") {
		t.Fatal("sent stale model context")
	}
	if _, err := s.Send(t.Context(), "owner", Request{Message: "解释", Context: &Reference{Kind: "entity", ID: "Account"}}); !errors.Is(err, ErrUnknownRef) || len(prompts) != 3 {
		t.Fatalf("unknown ref reached model: %v", err)
	}
}

func TestConcurrentTurnAndCancelledReply(t *testing.T) {
	waiting := make(chan struct{})
	release := make(chan struct{})
	s, _ := openCopilot(t, chatFunc(func(ctx context.Context, prompt string) (string, error) {
		if strings.Contains(prompt, "slow") {
			close(waiting)
			select {
			case <-release:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		return "ok", nil
	}))
	ctx := t.Context()
	first, err := s.Send(ctx, "owner", Request{Message: "first"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.Send(ctx, "owner", Request{ConversationID: first.ID, Message: "slow"})
		done <- err
	}()
	select {
	case <-waiting:
	case err := <-done:
		t.Fatalf("slow call failed: %v", err)
	}
	_, err = s.Send(ctx, "owner", Request{ConversationID: first.ID, Message: "fast"})
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrConflict) {
		t.Fatalf("stale result accepted: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Send(cancelled, "owner", Request{ConversationID: first.ID, Message: "stop"}); err == nil {
		t.Fatal("cancelled request saved")
	}
	result, err := s.Get(ctx, "owner", first.ID)
	if err != nil || len(result.Turns) != 2 || result.Turns[1].Message != "fast" {
		t.Fatalf("unexpected conversation: %+v %v", result, err)
	}
}

func TestBoundedRecentTurns(t *testing.T) {
	questions := []Turn{{Source: "model", Message: "first"}, {Source: "model", Message: "second"}, {Source: "model"}, {Source: "model"}, {Source: "model"}}
	got := modelInput(Turn{Message: "latest"}, questions, "", false)
	if strings.Contains(got, "first") || !strings.Contains(got, "second") {
		t.Fatalf("history not bounded: %s", got)
	}
}

func TestHistoryDoesNotCrossModelNames(t *testing.T) {
	history := []Turn{
		{Source: "model", Message: "unattributed"},
		{Source: "model", ModelName: "other", Message: "unrelated"},
		{Source: "model", ModelName: "Pangu_505B_ultra", Message: "relevant"},
	}
	got := modelInput(Turn{ModelName: "Pangu_505B_ultra"}, history, "", true)
	if strings.Contains(got, "unattributed") || strings.Contains(got, "unrelated") || !strings.Contains(got, "relevant") {
		t.Fatalf("incorrect history selection: %s", got)
	}
}

type labeledChat struct {
	chatFunc
	name string
}

func (c labeledChat) ModelName() string { return c.name }

func TestSelectedModelIsPerRequestAndRetainsFullQuestion(t *testing.T) {
	s, _ := openCopilot(t, nil)
	question := strings.Repeat("输入", 9000) + "末尾"
	s.models = []ModelPair{
		{Chat: labeledChat{func(ctx context.Context, input string) (string, error) {
			if !strings.Contains(input, question) {
				t.Fatal("long question truncated")
			}
			return "first provider", nil
		}, "long"}, ContextWindow: 262144},
		{Chat: labeledChat{func(ctx context.Context, input string) (string, error) {
			if strings.Contains(input, "first provider") || strings.Contains(input, "输入") {
				t.Fatal("model switch forwarded private history")
			}
			return "second provider", nil
		}, "short"}},
	}
	if s.RequestLimit() < int64(len(question)) || s.Offline().RequestLimit() != 32<<10 || len(s.Offline().Models()) != 0 {
		t.Fatal("request limits do not follow model access")
	}
	first, err := s.Send(t.Context(), "owner", Request{Message: question})
	if err != nil || first.Turns[0].ModelName != "long" || first.Turns[0].Message != question {
		t.Fatalf("long message failed: %v", err)
	}
	if _, err := s.Send(t.Context(), "owner", Request{ModelName: "short", Message: question}); !errors.Is(err, ErrInvalid) {
		t.Fatal("ordinary model inherited relaxed input limit")
	}
	second, err := s.Send(t.Context(), "owner", Request{ConversationID: first.ID, ModelName: "short", Message: "询问"})
	if err != nil || len(second.Turns) != 2 || second.Turns[1].ModelName != "short" || s.ModelName() != "long" {
		t.Fatalf("model selection changed default or history: %v", err)
	}
	if _, err := s.Offline().Send(t.Context(), "owner", Request{Message: "test", ModelName: "long"}); !errors.Is(err, ErrUnknownModel) {
		t.Fatal("an offline request selected a model")
	}
}

func TestLongHistoryDropsOldestOnlyWhenNeeded(t *testing.T) {
	s, _ := openCopilot(t, nil)
	first := strings.Repeat("长文", 2000) + "末尾编号"
	calls := 0
	s.models = []ModelPair{{ContextWindow: 262144, Chat: chatFunc(func(ctx context.Context, input string) (string, error) {
		calls++
		switch calls {
		case 2:
			if !strings.Contains(input, "末尾编号") || !strings.Contains(input, "追问") {
				t.Fatal("prior long message was clipped")
			}
			return "", reasoning.ErrContextWindow
		case 3:
			if strings.Contains(input, "末尾编号") || !strings.Contains(input, "追问") {
				t.Fatal("incorrect turn removed to fit budget")
			}
		}
		return "完成", nil
	})}}
	c, err := s.Send(t.Context(), "owner", Request{Message: first})
	if err != nil {
		t.Fatal(err)
	}
	next, err := s.Send(t.Context(), "owner", Request{Message: "追问", ConversationID: c.ID})
	if err != nil || calls != 3 || len(next.Turns) != 2 || next.Turns[0].Message != first {
		t.Fatalf("unexpected persisted history or request count: %v", err)
	}
}
