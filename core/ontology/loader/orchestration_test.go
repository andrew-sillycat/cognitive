package loader

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// TestMergeOrchestrationsParsesPipeline 验证编排解析 + on_block_fail 归一。
func TestMergeOrchestrationsParsesPipeline(t *testing.T) {
	yaml := `
orchestrations:
  - id: knowledge_ingestion
    name: 知识入图
    trigger: document_uploaded
    pipeline:
      - block: action_parse
        label: S1 解析
      - block: action_identify_entities
        label: S3 识别
    governance:
      write_gate: change_proposal
`
	model := &schema.OntologyModel{}
	if err := mergeOrchestrationsFile([]byte(yaml), model); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(model.Orchestrations) != 1 {
		t.Fatalf("orchestrations = %d, want 1", len(model.Orchestrations))
	}
	o := model.Orchestrations[0]
	if len(o.Pipeline) != 2 {
		t.Errorf("pipeline steps = %d, want 2", len(o.Pipeline))
	}
	// 未声明 on_block_fail → 归一为 halt（保守默认）
	if o.OnBlockFail != schema.OrchestrationFailHalt {
		t.Errorf("on_block_fail = %q, want halt", o.OnBlockFail)
	}
	if o.Governance == nil || o.Governance.WriteGate != schema.OrchestrationWriteGateChangeProposal {
		t.Errorf("write_gate not parsed: %+v", o.Governance)
	}
}

// TestMergeOrchestrationsRejectsEmptyPipeline 空管道报错。
func TestMergeOrchestrationsRejectsEmptyPipeline(t *testing.T) {
	yaml := `
orchestrations:
  - id: empty_orch
    name: 空编排
`
	if err := mergeOrchestrationsFile([]byte(yaml), &schema.OntologyModel{}); err == nil {
		t.Fatal("expected error for empty pipeline")
	}
}

// TestCheckOrchestrationBlocksClosure 编排引用未声明的 block 应报错。
func TestCheckOrchestrationBlocksClosure(t *testing.T) {
	model := &schema.OntologyModel{
		Actions: []schema.ActionDef{{ID: "action_parse"}},
		Orchestrations: []schema.OrchestrationDef{
			{ID: "o1", Pipeline: []schema.PipelineStep{
				{Block: "action_parse"},
				{Block: "action_ghost"}, // 未声明
			}},
		},
	}
	err := checkOrchestrationBlocks(model)
	if err == nil {
		t.Fatal("expected closure error for undeclared block action_ghost")
	}
}

// TestCheckOrchestrationBlocksAllDeclared 全部声明则通过。
func TestCheckOrchestrationBlocksAllDeclared(t *testing.T) {
	model := &schema.OntologyModel{
		Actions: []schema.ActionDef{{ID: "a1"}, {ID: "a2"}},
		Orchestrations: []schema.OrchestrationDef{
			{ID: "o1", Pipeline: []schema.PipelineStep{{Block: "a1"}, {Block: "a2"}}},
		},
	}
	if err := checkOrchestrationBlocks(model); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
