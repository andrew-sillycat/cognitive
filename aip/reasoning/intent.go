package reasoning

import (
	"context"
	"fmt"

	"dintal.io/harvest/aip/intent"
)

type IntentExtractor interface {
	Extract(ctx context.Context, query string) (ReasoningIntent, error)
}

type RouterIntentExtractor struct {
	Router *intent.Router
}

func (e RouterIntentExtractor) Extract(_ context.Context, query string) (ReasoningIntent, error) {
	if e.Router == nil {
		return ReasoningIntent{}, fmt.Errorf("intent router is nil")
	}
	return FromIntent(query, e.Router.Route(query)), nil
}

func FromIntent(query string, src *intent.Intent) ReasoningIntent {
	if src == nil {
		return ReasoningIntent{UserQuery: query, Goal: GoalLookup, UnresolvedSlots: []string{query}}
	}
	targets := make([]TargetObject, 0, len(src.Entities))
	for _, entity := range src.Entities {
		targets = append(targets, TargetObject{EntityType: entity.Type, ObjectID: entity.ID, Constraints: map[string]any{"name": entity.Name}})
	}
	return ReasoningIntent{IntentID: "intent_001", UserQuery: query, Goal: mapGoal(src.Operation), TargetObjects: targets, RequestedOutput: RequestedOutput{Format: "answer_with_evidence", Fields: src.Properties}, Constraints: src.Constraints, Confidence: src.Confidence, UnresolvedSlots: src.UnresolvedSpans, MetaConcept: src.MetaConcept, MetaRoute: src.MetaRoute}
}

func mapGoal(operation string) Goal {
	switch operation {
	case "lookup":
		return GoalLookup
	case "list":
		return GoalList
	case "traverse":
		return GoalRelationLookup
	case "compare":
		return GoalCompare
	case "eligibility_check":
		return GoalEligibilityCheck
	default:
		return Goal(operation)
	}
}
