package cognitive

import (
	"context"
	"strings"
	"testing"
)

func TestFactoryCopilotPersistsWorkspaceScopedTurn(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"message":"当前设计缺少合同金额证据。","intent":"validate","next_actions":["补充合同制度条款","运行规则评测"]}`})
	copilot := NewFactoryCopilotService(service.workspace, nil, service.chat)
	result, err := copilot.Converse(context.Background(), workspaceID, FactoryCopilotRequest{
		Message: "检查当前合同评审设计还缺什么",
		Goal:    "建立合同评审 Journey",
		Evidence: []FactorySemanticBuilderEvidence{{
			ID: "evidence:contract-policy", SourceRef: "合同制度.pdf", Locator: "page:3", Excerpt: "合同金额需要经过复核",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.WorkspaceID != workspaceID || result.TurnID == "" || result.Intent != "validate" || len(result.NextActions) != 2 {
		t.Fatalf("unexpected copilot response: %+v", result)
	}
	turns, err := copilot.ListTurns(context.Background(), workspaceID)
	if err != nil || len(turns) != 1 {
		t.Fatalf("expected one persisted turn, turns=%+v err=%v", turns, err)
	}
	if turns[0].EvidenceRefs[0] != "evidence:contract-policy" || !strings.Contains(turns[0].Response, "缺少合同金额") {
		t.Fatalf("turn lost audit context: %+v", turns[0])
	}
}

func TestFactoryCopilotRequiresModel(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, nil)
	copilot := NewFactoryCopilotService(service.workspace, nil, nil)
	_, err := copilot.Converse(context.Background(), workspaceID, FactoryCopilotRequest{Message: "下一步是什么"})
	if err == nil || !strings.Contains(err.Error(), "factory copilot requires a configured model") {
		t.Fatalf("expected model configuration error, got %v", err)
	}
}
