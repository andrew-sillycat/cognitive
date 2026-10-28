package changeflow

import (
	"encoding/json"
	"testing"
	"time"
)

func TestChangeFlowStatusConstants(t *testing.T) {
	if StatusOntologyAppliedDataIncomplete != "ontology_applied_data_incomplete" {
		t.Fatalf("StatusOntologyAppliedDataIncomplete = %q", StatusOntologyAppliedDataIncomplete)
	}
	if StatusClosed != "closed" {
		t.Fatalf("StatusClosed = %q", StatusClosed)
	}
}

func TestOntologyChangeFlowJSONPreservesTraceLinks(t *testing.T) {
	fixed := time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
	flow := OntologyChangeFlow{
		ID:     "flow-001",
		Status: StatusCollectionSucceeded,
		Draft: OntologyChangeDraft{
			ID:          "draft-001",
			Kind:        DraftAddProperty,
			EntityType:  "VehicleRecall",
			Field:       "affected_count",
			FieldType:   "integer",
			Description: "召回影响数量",
			Reason:      "用户频繁查询召回数量",
			Source: DraftSourceContext{
				Type:  "question",
				ID:    "qt-001",
				Title: "宝马X3召回数量",
			},
			CreatedBy: "mentor-001",
			CreatedAt: fixed,
		},
		Plan: &ChangePlan{
			ID:      "plan-001",
			FlowID:  "flow-001",
			DraftID: "draft-001",
			Diff: OntologyDiff{
				Kind:        DraftAddProperty,
				EntityType:  "VehicleRecall",
				Field:       "affected_count",
				FieldType:   "integer",
				Description: "召回影响数量",
			},
			Impact: ImpactAnalysis{
				AffectedEntityTypes: []string{"VehicleRecall"},
				AffectedQueries:     []string{"qt-001"},
				RequiresCollection:  true,
				Notes:               []string{"需要补采召回数量"},
			},
			Risk: RiskMedium,
			CollectionSuggestions: []CollectionSuggestion{{
				EntityType: "VehicleRecall",
				Field:      "affected_count",
				Source:     "samr",
				Schedule:   "once",
				Reason:     "补齐新增字段",
			}},
			CreatedAt: fixed,
		},
		AppliedChangeID: "chg-001",
		CollectionTasks: []CollectionTask{{
			ID:              "collect-001",
			FlowID:          "flow-001",
			AppliedChangeID: "chg-001",
			EntityType:      "VehicleRecall",
			Field:           "affected_count",
			Source:          "samr",
			Status:          CollectionTaskSucceeded,
			Attempt:         1,
			CreatedAt:       fixed,
			UpdatedAt:       fixed,
		}},
		DataReviews: []DataReviewTask{{
			ID:               "data-review-001",
			FlowID:           "flow-001",
			CollectionTaskID: "collect-001",
			AppliedChangeID:  "chg-001",
			EntityID:         "recall-001",
			EntityType:       "VehicleRecall",
			Status:           DataReviewVerified,
			Verdict:          VerdictApproved,
			ReviewerRole:     "Reviewer",
			ReviewedBy:       "reviewer-001",
			ReviewedAt:       &fixed,
			CreatedAt:        fixed,
		}},
		Transitions: []StateTransition{{
			ID:     "transition-001",
			FlowID: "flow-001",
			Event:  EventCollectionSucceeded,
			From:   StatusCollectionRunning,
			To:     StatusCollectionSucceeded,
			Actor:  "harvest",
			At:     fixed,
		}},
		CreatedBy: "mentor-001",
		CreatedAt: fixed,
		UpdatedAt: fixed,
	}

	payload, err := json.Marshal(flow)
	if err != nil {
		t.Fatalf("marshal flow: %v", err)
	}

	var got OntologyChangeFlow
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("unmarshal flow: %v", err)
	}

	if got.Draft.Source.Type != "question" || got.Draft.Source.ID != "qt-001" || got.Draft.Source.Title != "宝马X3召回数量" {
		t.Fatalf("draft source not preserved: %#v", got.Draft.Source)
	}
	if got.Plan == nil || got.Plan.Risk != RiskMedium {
		t.Fatalf("plan risk not preserved: %#v", got.Plan)
	}
	if len(got.CollectionTasks) != 1 || got.CollectionTasks[0].FlowID != "flow-001" || got.CollectionTasks[0].AppliedChangeID != "chg-001" {
		t.Fatalf("collection linkage not preserved: %#v", got.CollectionTasks)
	}
	if len(got.DataReviews) != 1 || got.DataReviews[0].CollectionTaskID != "collect-001" || got.DataReviews[0].AppliedChangeID != "chg-001" {
		t.Fatalf("data review linkage not preserved: %#v", got.DataReviews)
	}
	if len(got.Transitions) != 1 || got.Transitions[0].Event != EventCollectionSucceeded || got.Transitions[0].From != StatusCollectionRunning || got.Transitions[0].To != StatusCollectionSucceeded {
		t.Fatalf("transition not preserved: %#v", got.Transitions)
	}
}
