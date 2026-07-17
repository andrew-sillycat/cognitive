package agentops

import (
	"fmt"
	"time"

	"dintal.io/harvest/reasoning"
)

// MapInput 是 MapReasoningTrace 的输入封装。
type MapInput struct {
	Trace    reasoning.ReasoningTrace
	Answer   reasoning.ReasoningAnswer
	TenantID string
	UserID   string
}

// MapReasoningTrace 把一条 ReasoningTrace 拆成 agentops ingestion 批次：
//   - 1 个 trace-create（根）
//   - N 个 observation-create SPAN（每个 OAGQuery 一条）
//   - M 个 observation-create EVENT（每个 RuleEvaluation 一条）
//   - 1 个 score-create（intent.confidence）
//
// 所有 observation/score 的 traceId 指向 Trace.TraceID。事件 id 用确定性派生，便于幂等重放。
func MapReasoningTrace(in MapInput) []Event {
	traceID := in.Trace.TraceID
	createdAt := in.Trace.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	events := make([]Event, 0, 2+len(in.Trace.OAGQueries)+len(in.Trace.RuleEvaluations))

	events = append(events, Event{
		ID:        traceID,
		Timestamp: createdAt,
		Type:      "trace-create",
		Body: TraceBody{
			ID:        traceID,
			Timestamp: createdAt,
			Name:      string(in.Trace.Intent.Goal),
			UserID:    in.UserID,
			Input:     map[string]any{"query": in.Trace.UserQuery},
			Output:    map[string]any{"answer": in.Answer.Answer, "conclusion": in.Answer.Conclusion},
			Metadata: map[string]any{
				"tenant_id":         in.TenantID,
				"intent_id":         in.Trace.Intent.IntentID,
				"intent_domain":     in.Trace.Intent.Domain,
				"requested_output":  in.Trace.Intent.RequestedOutput,
				"unresolved_slots":  in.Trace.Intent.UnresolvedSlots,
				"plan_id":           in.Trace.Plan.PlanID,
				"plan_step_count":   len(in.Trace.Plan.Steps),
				"gap_signals":       in.Trace.GapSignals,
				"citations":         in.Answer.Citations,
				"warnings":          in.Answer.Warnings,
				"answer_id":         in.Trace.AnswerID,
			},
		},
	})

	for i, q := range in.Trace.OAGQueries {
		obsID := fmt.Sprintf("%s.oag.%d", traceID, i)
		events = append(events, Event{
			ID:        obsID,
			Timestamp: createdAt,
			Type:      "observation-create",
			Body: ObservationBody{
				ID:        obsID,
				TraceID:   traceID,
				Type:      "SPAN",
				Name:      "oag." + q.QueryType,
				StartTime: createdAt,
				Input:     map[string]any{"query_id": q.QueryID, "query_type": q.QueryType},
				Output:    map[string]any{"result_count": q.ResultCount, "result_refs": q.ResultRefs},
			},
		})
	}

	for i, eval := range in.Trace.RuleEvaluations {
		obsID := fmt.Sprintf("%s.rule.%d", traceID, i)
		level := "DEFAULT"
		if eval.Status != "" && eval.Status != reasoning.RuleStatusMatched {
			level = "WARNING"
		}
		events = append(events, Event{
			ID:        obsID,
			Timestamp: createdAt,
			Type:      "observation-create",
			Body: ObservationBody{
				ID:            obsID,
				TraceID:       traceID,
				Type:          "EVENT",
				Name:          "rule." + eval.RuleID,
				StartTime:     createdAt,
				Input:         map[string]any{"input_refs": eval.InputRefs},
				Output:        map[string]any{"output": eval.Output, "confidence": eval.Confidence},
				Level:         level,
				StatusMessage: eval.Reason,
				Metadata:      map[string]any{"status": string(eval.Status)},
			},
		})
	}

	if in.Trace.Intent.Confidence > 0 {
		scoreID := traceID + ".score.confidence"
		events = append(events, Event{
			ID:        scoreID,
			Timestamp: createdAt,
			Type:      "score-create",
			Body: ScoreBody{
				ID:       scoreID,
				TraceID:  traceID,
				Name:     "confidence",
				Value:    in.Trace.Intent.Confidence,
				DataType: "NUMERIC",
			},
		})
	}

	return events
}
