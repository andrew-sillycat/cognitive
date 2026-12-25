package skillplaybook_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/harness"
	"dintal.io/harvest/aip/skillplaybook"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/skills"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
)

func setupHarnessPlaybookFixture(t *testing.T) (*skills.Service, string, skills.Definition) {
	t.Helper()
	ctx := t.Context()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "playbook_harness.db"))
	if err != nil {
		t.Fatalf("sqlite.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	model := &schema.OntologyModel{
		Domain:      "credit_test",
		Version:     "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	}
	snap := snapshot.NewLive(model)
	fnSvc, err := functions.NewService(ctx, db, snap)
	if err != nil {
		t.Fatalf("functions.NewService failed: %v", err)
	}
	skillSvc, err := skills.NewService(ctx, db, snap, fnSvc)
	if err != nil {
		t.Fatalf("skills.NewService failed: %v", err)
	}

	ns := "project:ws-harness"
	actor := groups.Actor{ID: "tester", Admin: true}
	fnDef := functions.Definition{
		Spec: schema.FunctionSpec{
			DefinitionEnvelope: schema.DefinitionEnvelope{
				ID:      "calc_ltv_bps",
				Name:    "抵质押率精确核算",
				Version: "1.0.0",
			},
			Mode:          "calculation",
			Deterministic: true,
			Inputs: []schema.FunctionPort{
				{Name: "exposure_fen", Type: "money_fen", Required: true},
				{Name: "appraised_fen", Type: "money_fen", Required: true},
			},
			Outputs: []schema.FunctionPort{
				{Name: "ltv_bps", Type: "rate_bps", Required: true},
			},
		},
		Implementation: functions.Implementation{
			Kind:   "expression",
			Source: "exposure_fen * 10000 / appraised_fen",
		},
	}
	if _, err := fnSvc.Save(ctx, ns, actor, fnDef, true); err != nil {
		t.Fatalf("fnSvc.Save failed: %v", err)
	}
	if _, err := fnSvc.Publish(ctx, ns, actor, "calc_ltv_bps", "1.0.0"); err != nil {
		t.Fatalf("fnSvc.Publish failed: %v", err)
	}

	skillDef := skills.Definition{
		ID:          "skill_ltv_guard",
		Name:        "押品敞口抵质押率核查",
		Version:     "1.0.0",
		Category:    "押品与敞口测算",
		Description: "在线绑定锁定版本 calc_ltv_bps@1.0.0",
		Triggers:    []string{"核查抵质押率"},
		FunctionPin: skills.FunctionPin{
			FunctionID:      "calc_ltv_bps",
			FunctionVersion: "1.0.0",
			ParamBindings: []skills.ParamBinding{
				{FunctionParam: "exposure_fen", PromptIfMissing: "请提供敞口金额（分）"},
				{FunctionParam: "appraised_fen", PromptIfMissing: "请提供评估净值（分）"},
			},
		},
	}
	savedSkill, err := skillSvc.Save(ctx, ns, actor, skillDef, true)
	if err != nil {
		t.Fatalf("skillSvc.Save failed: %v", err)
	}
	return skillSvc, ns, *savedSkill
}

func TestInvokePlaybookEnforcesHarnessSurfaceAcrossClarificationAndExecution(t *testing.T) {
	ctx := t.Context()
	skillSvc, ns, skillDef := setupHarnessPlaybookFixture(t)

	// 1. Missing inputs -> PhaseClarificationRequired narrows visible tools strictly to ["ask_user"]
	clarifyRes, err := skillplaybook.InvokePlaybook(ctx, skillSvc, ns, skillDef, skillplaybook.PlaybookInvokeRequest{
		Message: "帮我核查这笔授信的抵质押率",
	}, aipfunction.EvalScope{})
	if err != nil {
		t.Fatalf("InvokePlaybook clarification failed: %v", err)
	}
	if clarifyRes.Status != "clarification_required" || clarifyRes.HarnessSurface == nil {
		t.Fatalf("expected clarification_required with HarnessSurface, got %+v", clarifyRes)
	}
	if clarifyRes.HarnessSurface.Phase != harness.PhaseClarificationRequired ||
		len(clarifyRes.HarnessSurface.VisibleTools) != 1 ||
		clarifyRes.HarnessSurface.VisibleTools[0] != "ask_user" {
		t.Fatalf("expected visible tools locked to [ask_user], got %+v", clarifyRes.HarnessSurface)
	}

	// 2. Complete inputs -> PhaseFirstToolRequired locks to ["function://calc_ltv_bps@1.0.0"] and TerminalSurface has 0 tools
	execRes, err := skillplaybook.InvokePlaybook(ctx, skillSvc, ns, skillDef, skillplaybook.PlaybookInvokeRequest{
		Message: "核查抵质押率",
		Inputs: map[string]any{
			"exposure_fen":  int64(4500000000),
			"appraised_fen": int64(6000000000),
		},
	}, aipfunction.EvalScope{})
	if err != nil {
		t.Fatalf("InvokePlaybook execution failed: %v", err)
	}
	if execRes.Status != "executed" || execRes.HarnessSurface == nil || execRes.TerminalSurface == nil {
		t.Fatalf("expected executed status with both HarnessSurface and TerminalSurface, got %+v", execRes)
	}
	if execRes.HarnessSurface.Phase != harness.PhaseFirstToolRequired ||
		len(execRes.HarnessSurface.VisibleTools) != 1 ||
		execRes.HarnessSurface.VisibleTools[0] != "function://calc_ltv_bps@1.0.0" {
		t.Fatalf("unexpected first-tool surface: %+v", execRes.HarnessSurface)
	}
	if execRes.TerminalSurface.Phase != harness.PhaseFinalExplanation || len(execRes.TerminalSurface.VisibleTools) != 0 {
		t.Fatalf("expected terminal surface to expose 0 tools, got %+v", execRes.TerminalSurface)
	}
	if execRes.FunctionOutputs["ltv_bps"] != int64(7500) || execRes.ActionsExecuted != 0 {
		t.Fatalf("unexpected function output: %+v", execRes.FunctionOutputs)
	}
}

func TestInvokePlaybookAbortsOnRevokedScopedContext(t *testing.T) {
	ctx := t.Context()
	skillSvc, ns, skillDef := setupHarnessPlaybookFixture(t)

	// Revoke authorization specifically when the pinned Function tool URI is checked
	scoped, err := harness.NewScopedContextBinding(
		"tenant-njcb:case-revoked",
		1024,
		func(_ context.Context, _, _ string) (string, []string, error) {
			return "rev-1", nil, nil
		},
		func(_ context.Context, _, _, _, toolURI string) error {
			if toolURI == "function://calc_ltv_bps@1.0.0" {
				return errors.New("case grant revoked before function execution")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("NewScopedContextBinding failed: %v", err)
	}

	res, invokeErr := skillplaybook.InvokePlaybook(ctx, skillSvc, ns, skillDef, skillplaybook.PlaybookInvokeRequest{
		SessionID: "sess-revoked",
		Message:   "核查抵质押率",
		Inputs: map[string]any{
			"exposure_fen":  int64(4500000000),
			"appraised_fen": int64(6000000000),
		},
		ScopedContext: scoped,
	}, aipfunction.EvalScope{})
	if !errors.Is(invokeErr, harness.ErrScopedContextRevoked) || res != nil {
		t.Fatalf("expected ErrScopedContextRevoked and nil result, got res=%+v err=%v", res, invokeErr)
	}
}
