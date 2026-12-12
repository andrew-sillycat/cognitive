package reasoning

func BuildGapSignal(intent ReasoningIntent, plan ReasoningPlan, queryID string, queryType string, filters map[string]any) GapSignal {
	return GapSignal{
		GapID:    "gap_" + nonEmpty(intent.IntentID, "001"),
		GapType:  "missing_fact",
		IntentID: intent.IntentID,
		PlanID:   plan.PlanID,
		Missing: map[string]any{
			"goal": intent.Goal,
		},
		EvidenceOfAbsence: []EvidenceOfAbsence{{QueryID: queryID, QueryType: queryType, Filters: filters, ResultCount: 0}},
		Reason:            "OAG 查询结果不足，无法形成确定回答。",
		SuggestedAction:   ActionRequest{Type: "supply_request", Label: "补齐缺失事实或证据"},
	}
}
