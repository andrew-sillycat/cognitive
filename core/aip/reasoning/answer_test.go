package reasoning

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

func TestAnswerBuilderIncludesOAGWarnings(t *testing.T) {
	builder := AnswerBuilder{}
	answer := builder.FromRule(ReasoningIntent{IntentID: "intent_001"}, RuleEvaluation{RuleID: "rule_001", Status: RuleStatusMatched, Output: map[string]any{"eligible": true}, Confidence: 0.9}, map[string]*oag.OAGQueryResult{
		"q1": {Warnings: []oag.Warning{{Code: "projection_stale", Message: "投影过期"}}},
	})
	if len(answer.Warnings) != 1 || answer.Warnings[0] != "projection_stale: 投影过期" {
		t.Fatalf("warnings = %#v", answer.Warnings)
	}
}

func TestAnswerBuilderDoesNotClaimCertaintyWithoutCitation(t *testing.T) {
	builder := AnswerBuilder{}
	answer := builder.FromRule(ReasoningIntent{IntentID: "intent_001"}, RuleEvaluation{RuleID: "rule_001", Status: RuleStatusNeedsEvidence, Reason: "missing policy"}, nil)
	if answer.Conclusion["status"] != "unable_to_confirm" {
		t.Fatalf("conclusion = %#v", answer.Conclusion)
	}
	if len(answer.Citations) != 0 {
		t.Fatalf("citations = %#v", answer.Citations)
	}
}
