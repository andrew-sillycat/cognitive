//go:build industry

package factory

import (
	"context"
	"testing"

	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/foundry/snapshot"
)

func TestFactoryValidationEvaluatesManualCases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"规则评测","candidates":[{"id":"period-growth-delta","title":"增长差额","kind":"logic","source":"指标定义.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	dryRun := aiplogic.NewLogicDryRunService(snapshot.Static{Model: loadEconomicRuleShelfModel(t)}, nil)
	result, err := NewFactoryValidationService(workspaces, nil).WithLogicDryRun(dryRun).Validate(context.Background(), workspaceID, FactoryValidationRequest{
		Mode:  "eval",
		Cases: []FactoryValidationCase{{ID: "growth-1", Facts: map[string]string{"current_growth_rate": "10.5", "baseline_growth_rate": "7.0"}, ExpectedStatus: map[string]string{"period-growth-delta": "matched"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Evaluation == nil || result.Evaluation.Passed != 1 || result.Evaluation.Failed != 0 || result.Checks[5].State != "passed" {
		t.Fatalf("manual case evaluation mismatch: %+v", result)
	}
}
