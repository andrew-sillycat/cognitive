package main

import (
	"context"
	"strings"

	"dintal.io/harvest/reasoning"
)

type demoReasoningExtractor struct{}

func (demoReasoningExtractor) Extract(_ context.Context, query string) (reasoning.ReasoningIntent, error) {
	intent := reasoning.ReasoningIntent{
		IntentID:  "intent_demo_subsidy",
		UserQuery: query,
		Domain:    "auto_retail",
		Goal:      reasoning.GoalEligibilityCheck,
		TargetObjects: []reasoning.TargetObject{{
			EntityType: "VehicleTrim",
			Constraints: map[string]any{
				"brand":  "比亚迪",
				"series": "汉",
			},
		}},
		RequestedOutput: reasoning.RequestedOutput{Format: "answer_with_evidence", Fields: []string{"eligible", "amount", "policy_basis"}},
		Constraints:     map[string]any{"region": "广东"},
		Confidence:      0.92,
	}
	if !strings.Contains(query, "补贴") {
		intent.Goal = reasoning.GoalLookup
	}
	return intent, nil
}
