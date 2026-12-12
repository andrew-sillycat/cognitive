package copilot

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

type chatFunc func(context.Context, string) (string, error)

func (f chatFunc) Chat(ctx context.Context, prompt string) (string, error) { return f(ctx, prompt) }

func openCopilot(t *testing.T, model Model) (*Service, *snapshot.Live) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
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
	got := modelInput(Turn{Message: "latest"}, questions, "")
	if strings.Contains(got, "first") || !strings.Contains(got, "second") {
		t.Fatalf("history not bounded: %s", got)
	}
}
