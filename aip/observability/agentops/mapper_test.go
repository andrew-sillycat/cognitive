package agentops

import (
	"testing"
	"time"

	"dintal.io/harvest/aip/reasoning"
)

func TestMapReasoningTrace_ProducesTraceObservationsAndScore(t *testing.T) {
	now := time.Date(2026, 5, 30, 10, 0, 0, 0, time.UTC)
	in := MapInput{
		TenantID: "default",
		UserID:   "u1",
		Trace: reasoning.ReasoningTrace{
			TraceID:   "reason_trace_001",
			UserQuery: "差旅报销流程谁负责",
			AnswerID:  "answer_001",
			CreatedAt: now,
			Intent: reasoning.ReasoningIntent{
				IntentID:   "intent_001",
				UserQuery:  "差旅报销流程谁负责",
				Domain:     "process",
				Goal:       "find owner",
				Confidence: 0.8,
			},
			Plan: reasoning.ReasoningPlan{PlanID: "plan_001"},
			OAGQueries: []reasoning.OAGQueryTrace{
				{QueryID: "q1", QueryType: "object_lookup", ResultRefs: []string{"e:Process:TR_REIMBURSE"}, ResultCount: 1},
				{QueryID: "q2", QueryType: "relation_traverse", ResultRefs: []string{"r:OWNED_BY:1"}, ResultCount: 1},
			},
			RuleEvaluations: []reasoning.RuleEvaluation{
				{RuleID: "process_must_have_owner", Status: reasoning.RuleStatusMatched, Confidence: 0.9},
			},
		},
		Answer: reasoning.ReasoningAnswer{
			Answer: "FinanceManager",
			Citations: []reasoning.AnswerCitation{
				{CitationID: "c1", ClaimPath: "owner", ObjectID: "Role:FinanceManager"},
			},
		},
	}

	events := MapReasoningTrace(in)

	// 1 trace + 2 OAG observations + 1 rule observation + 1 score
	if got, want := len(events), 5; got != want {
		t.Fatalf("event count = %d, want %d", got, want)
	}

	if events[0].Type != "trace-create" || events[0].ID != "reason_trace_001" {
		t.Errorf("event[0] expected trace-create root, got type=%s id=%s", events[0].Type, events[0].ID)
	}
	traceBody, ok := events[0].Body.(TraceBody)
	if !ok {
		t.Fatalf("event[0] body is not TraceBody: %T", events[0].Body)
	}
	if traceBody.UserID != "u1" {
		t.Errorf("trace.userId = %q, want u1", traceBody.UserID)
	}
	if traceBody.Metadata["tenant_id"] != "default" {
		t.Errorf("trace.metadata.tenant_id = %v, want default", traceBody.Metadata["tenant_id"])
	}

	if events[1].Type != "observation-create" {
		t.Errorf("event[1] expected observation-create, got %s", events[1].Type)
	}
	obs1, _ := events[1].Body.(ObservationBody)
	if obs1.TraceID != "reason_trace_001" || obs1.Type != "SPAN" {
		t.Errorf("event[1] obs traceId=%s type=%s, want reason_trace_001 SPAN", obs1.TraceID, obs1.Type)
	}

	obs3, _ := events[3].Body.(ObservationBody)
	if obs3.Type != "EVENT" || obs3.Name != "rule.process_must_have_owner" {
		t.Errorf("event[3] rule obs type=%s name=%s", obs3.Type, obs3.Name)
	}
	if obs3.Level != "DEFAULT" {
		t.Errorf("matched rule level = %s, want DEFAULT", obs3.Level)
	}

	if events[4].Type != "score-create" {
		t.Errorf("event[4] expected score-create, got %s", events[4].Type)
	}
	score, _ := events[4].Body.(ScoreBody)
	if score.Name != "confidence" || score.Value != 0.8 || score.DataType != "NUMERIC" {
		t.Errorf("score = %+v, want confidence=0.8 NUMERIC", score)
	}
}

func TestMapReasoningTrace_OmitsScoreWhenConfidenceZero(t *testing.T) {
	in := MapInput{
		Trace: reasoning.ReasoningTrace{
			TraceID:   "t1",
			CreatedAt: time.Now().UTC(),
			Intent:    reasoning.ReasoningIntent{Confidence: 0},
		},
	}
	events := MapReasoningTrace(in)
	for _, e := range events {
		if e.Type == "score-create" {
			t.Fatalf("expected no score-create when confidence=0, got %+v", e)
		}
	}
}

func TestMapReasoningTrace_FailedRuleSetsWarningLevel(t *testing.T) {
	in := MapInput{
		Trace: reasoning.ReasoningTrace{
			TraceID:         "t2",
			CreatedAt:       time.Now().UTC(),
			RuleEvaluations: []reasoning.RuleEvaluation{{RuleID: "r1", Status: reasoning.RuleStatusNeedsEvidence}},
		},
	}
	events := MapReasoningTrace(in)
	var found bool
	for _, e := range events {
		if obs, ok := e.Body.(ObservationBody); ok && obs.Name == "rule.r1" {
			found = true
			if obs.Level != "WARNING" {
				t.Errorf("rule level = %s, want WARNING", obs.Level)
			}
		}
	}
	if !found {
		t.Fatal("rule observation not emitted")
	}
}
