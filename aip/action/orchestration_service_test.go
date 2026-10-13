package action

import (
	"context"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/entityworkbench"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

func orchServiceModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0", Domain: "test",
		Actions: []schema.ActionDef{
			{ID: "s1", IO: &schema.ActionIODef{EvalKind: schema.ActionEvalDeterministic}},
			{ID: "s2", IO: &schema.ActionIODef{EvalKind: schema.ActionEvalValidate}},
		},
		Orchestrations: []schema.OrchestrationDef{
			{
				ID: "test_pipeline", Name: "测试编排",
				Pipeline:    []schema.PipelineStep{{Block: "s1", Label: "S1"}, {Block: "s2", Label: "S2"}},
				OnBlockFail: schema.OrchestrationFailHalt,
				Governance:  &schema.OrchestrationGovernance{WriteGate: schema.OrchestrationWriteGateChangeProposal},
			},
		},
	}
}

func newOrchService(t *testing.T) *OrchestrationService {
	t.Helper()
	snap := snapshot.Static{Model: orchServiceModel()}
	det := NewDeterministicExecutor()
	val := NewValidateExecutor()
	eng := NewOrchestrationEngine(snap, map[string]BlockExecutor{
		schema.ActionEvalDeterministic: det,
		schema.ActionEvalValidate:      val,
	})
	return NewOrchestrationService(snap, eng, NewMemOrchestrationDraftStore(), NewMemOrchestrationRunStore(), migrationProposalAdapter{store: entityworkbench.NewMemProposalStore()})
}

func TestOrchServiceListAndDetail(t *testing.T) {
	svc := newOrchService(t)
	list, err := svc.List(context.Background())
	if err != nil || list.Total != 1 {
		t.Fatalf("List total=%d err=%v", list.Total, err)
	}
	d, err := svc.Detail(context.Background(), "test_pipeline")
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if len(d.Blocks) != 2 || d.Blocks[0].EvalKind != schema.ActionEvalDeterministic || d.Blocks[1].EvalKind != schema.ActionEvalValidate {
		t.Errorf("blocks eval_kind wrong: %+v", d.Blocks)
	}
	if d.WriteGate != schema.OrchestrationWriteGateChangeProposal {
		t.Errorf("write_gate = %q", d.WriteGate)
	}
}

func TestOrchServiceExportImportRoundtrip(t *testing.T) {
	svc := newOrchService(t)
	yamlText, err := svc.ExportYAML(context.Background(), "test_pipeline")
	if err != nil {
		t.Fatalf("ExportYAML: %v", err)
	}
	if !strings.Contains(yamlText, "test_pipeline") || !strings.Contains(yamlText, "pipeline") {
		t.Fatalf("exported yaml missing content:\n%s", yamlText)
	}
	// 导入回来 → 存草稿
	d, err := svc.ImportYAML(context.Background(), yamlText, "tester")
	if err != nil {
		t.Fatalf("ImportYAML: %v", err)
	}
	if d.ID == "" || d.Status != OrchestrationDraftStatusDraft {
		t.Errorf("draft not created properly: %+v", d)
	}
	if d.Spec.ID != "test_pipeline" || len(d.Spec.Pipeline) != 2 {
		t.Errorf("draft spec wrong: %+v", d.Spec)
	}
}

func TestOrchServiceImportRejectsUnknownBlock(t *testing.T) {
	svc := newOrchService(t)
	bad := "orchestrations:\n  - id: x\n    name: X\n    pipeline:\n      - block: ghost_block\n"
	_, err := svc.ImportYAML(context.Background(), bad, "tester")
	if err == nil {
		t.Fatal("import should reject undeclared block")
	}
}

func TestOrchServicePublishProducesProposal(t *testing.T) {
	svc := newOrchService(t)
	yamlText, _ := svc.ExportYAML(context.Background(), "test_pipeline")
	d, _ := svc.ImportYAML(context.Background(), yamlText, "tester")

	approvalID, err := svc.Publish(context.Background(), d.ID)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if approvalID == "" {
		t.Error("publish should return approval id (ChangeProposal)")
	}
	// 草稿状态翻为 published
	got, _ := svc.drafts.Get(context.Background(), d.ID)
	if got.Status != OrchestrationDraftStatusPublished {
		t.Errorf("draft status = %q, want published", got.Status)
	}
}

func TestOrchServiceRunAll(t *testing.T) {
	svc := newOrchService(t)
	run, err := svc.RunAll(context.Background(), "test_pipeline", map[string]any{"seed": "x"})
	if err != nil {
		t.Fatalf("RunAll: %v", err)
	}
	if run.Status != schema.CapRunCompleted {
		t.Errorf("status = %q, want completed", run.Status)
	}
	steps, _ := run.ContextSnapshot["steps"].([]any)
	if len(steps) != 2 {
		t.Fatalf("steps = %d, want 2", len(steps))
	}
}

func TestOrchServiceHalt(t *testing.T) {
	svc := newOrchService(t)
	run, _ := svc.RunAll(context.Background(), "test_pipeline", map[string]any{"seed": "x"})
	held, err := svc.Halt(context.Background(), run.ID)
	if err != nil {
		t.Fatalf("Halt: %v", err)
	}
	if held.Status != schema.CapRunHeld {
		t.Errorf("status = %q, want held", held.Status)
	}
}
