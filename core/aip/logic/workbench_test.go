package logic

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestWorkbenchProjectsContractAndPreservesRawTrace(t *testing.T) {
	l := cardStyleLogic()
	l.Version = "1.2.0"
	l.Status = "published"
	l.Inputs = []schema.LogicPortDef{{Name: "report", Type: "ObjectRef<WorkItem>", Required: true}}
	model := &schema.OntologyModel{Logic: []schema.LogicDef{l}}
	item, err := NewLogicListService(&mockLogicSnapshot{model: model}).GetLogicDetail(context.Background(), l.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item.Version != "1.2.0" || item.PublicationStatus != "published" || len(item.Inputs) != 1 || item.Output == nil || item.Output.Type != "RoleSlot" {
		t.Fatalf("contract lost: %+v", item)
	}
	raw := "1. 转人工\n2. 缺乏独立落地证据"
	chat := &mockChat{response: raw}
	result, err := NewLogicDryRunService(&mockLogicSnapshot{model: model}, chat).Run(context.Background(), DryRunRequest{LogicID: l.ID, Input: "报告", Context: map[string]string{"report": "ref-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "review" {
		t.Fatalf("want review: %+v", result)
	}
	if len(result.Trace) != 4 || result.Trace[1].Stage != "llm" || result.Trace[1].RawOutput != raw || result.Trace[1].Prompt != chat.query {
		t.Fatalf("unfaithful trace: %+v", result.Trace)
	}
	if result.Trace[1].DurationMS < 0 {
		t.Fatal("invalid measured duration")
	}
}

func TestWorkbenchUnavailableModelDoesNotFabricateTrace(t *testing.T) {
	l := cardStyleLogic()
	model := &schema.OntologyModel{Logic: []schema.LogicDef{l}}
	result, err := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil).Run(context.Background(), DryRunRequest{LogicID: l.ID, Input: "报告"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "review" {
		t.Fatal("unavailable model must require review")
	}
	for _, step := range result.Trace {
		if step.Stage == "rag" || step.RawOutput != "" || step.Prompt != "" {
			t.Fatalf("fabricated execution: %+v", step)
		}
		if step.Stage == "llm" && step.Status != "unavailable" {
			t.Fatalf("unexpected model stage: %+v", step)
		}
	}
}
