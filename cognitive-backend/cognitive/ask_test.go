package cognitive

import (
	"context"
	"sync"
	"testing"
	"time"

	"dintal.io/harvest/reasoning"
	mysqlstore "dintal.io/ontology/store/mysql"

	"dintal.io/ontology/oag"
)

type fakeQAIndex struct {
	mu      sync.Mutex
	records []mysqlstore.QAIndexRecord
}

func (f *fakeQAIndex) Insert(_ context.Context, records []mysqlstore.QAIndexRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records = append(f.records, records...)
	return nil
}

func TestBuildQAIndexRecords_DedupTargets(t *testing.T) {
	trace := reasoning.ReasoningTrace{
		TraceID: "t1",
		Intent: reasoning.ReasoningIntent{
			Goal: "find owner",
			TargetObjects: []reasoning.TargetObject{
				{EntityType: "Process", ObjectID: "TR_REIMBURSE"},
				{EntityType: "Process", ObjectID: "TR_REIMBURSE"}, // 重复
				{EntityType: "Role", ObjectID: "FinanceManager"},
				{EntityType: "", ObjectID: "skipped"}, // 缺 type，跳过
			},
		},
	}
	now := time.Date(2026, 5, 30, 0, 0, 0, 0, time.UTC)
	records := buildQAIndexRecords(trace, "default", "u1", now)
	if got, want := len(records), 2; got != want {
		t.Fatalf("records len = %d, want %d", got, want)
	}
	if records[0].TraceID != "t1" || records[0].TenantID != "default" || records[0].UserID != "u1" {
		t.Errorf("record[0] = %+v", records[0])
	}
	if records[0].Intent != "find owner" {
		t.Errorf("record[0].Intent = %q, want 'find owner'", records[0].Intent)
	}
	if !records[0].OccurredAt.Equal(now) {
		t.Errorf("record[0].OccurredAt = %v, want %v", records[0].OccurredAt, now)
	}
}

func TestAskService_AskWritesIndexAndReturnsTrace(t *testing.T) {
	engine := reasoning.NewEngine(reasoning.EngineConfig{
		Extractor: stubExtractor{
			intent: reasoning.ReasoningIntent{
				IntentID:  "i1",
				UserQuery: "差旅报销谁负责",
				Goal:      "find owner",
				TargetObjects: []reasoning.TargetObject{
					{EntityType: "Process", ObjectID: "TR_REIMBURSE"},
				},
			},
		},
		OAG:     stubOAG{},
		Answers: reasoning.AnswerBuilder{},
	})

	idx := &fakeQAIndex{}
	svc := NewAskService(engine, nil, idx)

	resp, err := svc.Ask(context.Background(), AskRequest{TenantID: "default", UserID: "u1", Query: "差旅报销谁负责"})
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if resp.TraceID == "" {
		t.Fatal("resp.TraceID empty")
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if got, want := len(idx.records), 1; got != want {
		t.Fatalf("indexed records = %d, want %d", got, want)
	}
	if idx.records[0].EntityType != "Process" || idx.records[0].EntityID != "TR_REIMBURSE" {
		t.Errorf("indexed record = %+v", idx.records[0])
	}
}

type stubExtractor struct {
	intent reasoning.ReasoningIntent
}

func (s stubExtractor) Extract(_ context.Context, _ string) (reasoning.ReasoningIntent, error) {
	return s.intent, nil
}

type stubOAG struct{}

func (stubOAG) BusinessGraphQuery(_ context.Context, _ oag.QueryRequest) (*oag.OAGQueryResult, error) {
	return &oag.OAGQueryResult{}, nil
}
