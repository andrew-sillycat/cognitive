package reasoning

import "dintal.io/ontology/oag"

type AnswerBuilder struct{}

func (b AnswerBuilder) FromRule(intent ReasoningIntent, evaluation RuleEvaluation, results map[string]*oag.OAGQueryResult) ReasoningAnswer {
	warnings := collectWarnings(results)
	if evaluation.Status != RuleStatusMatched || evaluation.Output == nil {
		return ReasoningAnswer{Answer: "无法确认该问题的结论，当前可信事实或证据不足。", Conclusion: map[string]any{"status": "unable_to_confirm"}, Warnings: warnings, NextActions: []ActionRequest{{Type: "supply_request", Label: "补齐缺失事实或证据"}}}
	}
	answer := ReasoningAnswer{Conclusion: evaluation.Output, Warnings: warnings, Citations: buildCitations(results)}
	if eligible, _ := evaluation.Output["eligible"].(bool); eligible {
		answer.Answer = "当前可信事实显示符合条件，具体金额和政策依据请以引用证据为准。"
	} else {
		answer.Answer = "当前可信事实显示不符合条件，具体依据请以引用证据为准。"
	}
	if amount, ok := evaluation.Output["amount"]; ok {
		answer.Conclusion["amount"] = amount
	}
	if intent.RequestedOutput.Format == "" {
		answer.NextActions = []ActionRequest{{Type: "ask_user", Label: "是否需要查看政策依据详情？"}}
	}
	return answer
}

func collectWarnings(results map[string]*oag.OAGQueryResult) []string {
	var warnings []string
	for _, result := range results {
		if result == nil {
			continue
		}
		for _, warning := range result.Warnings {
			warnings = append(warnings, warning.Code+": "+warning.Message)
		}
	}
	return warnings
}

func buildCitations(results map[string]*oag.OAGQueryResult) []AnswerCitation {
	var citations []AnswerCitation
	for queryID, result := range results {
		if result == nil {
			continue
		}
		for _, object := range result.Objects {
			citation := AnswerCitation{CitationID: "cite_" + queryID + "_" + object.ObjectID, ClaimPath: "conclusion", QueryID: queryID, ObjectID: object.ObjectID, Usage: "supports"}
			citations = append(citations, citation)
		}
		for _, relation := range result.Relations {
			citation := AnswerCitation{CitationID: "cite_" + queryID + "_" + relation.RelationID, ClaimPath: "conclusion", QueryID: queryID, RelationID: relation.RelationID, Usage: "supports"}
			citations = append(citations, citation)
		}
	}
	return citations
}
