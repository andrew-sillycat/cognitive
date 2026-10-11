package tools

import (
	"context"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/fde/refinement"
)

type fakeRegistry struct {
	tools map[string]Tool
}

func (r *fakeRegistry) Register(tool Tool) error {
	if r.tools == nil {
		r.tools = map[string]Tool{}
	}
	r.tools[tool.Name()] = tool
	return nil
}

func TestRegisterRefinementToolsDispatchesCreateDraftAndGetFlow(t *testing.T) {
	svc := refinement.NewService(refinement.NewMemoryStore(), func() time.Time {
		return time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
	})
	reg := &fakeRegistry{}
	if err := RegisterRefinementTools(reg, svc); err != nil {
		t.Fatalf("register: %v", err)
	}
	create := reg.tools["harvest.refinement.create_draft"]
	if create == nil {
		t.Fatal("create draft tool not registered")
	}
	out, err := create.Execute(context.Background(), map[string]any{
		"actor":       "mentor-001",
		"entityType":  "VehicleRecall",
		"field":       "affected_count",
		"fieldType":   "int",
		"description": "召回影响数量",
		"reason":      "历史问题频繁询问召回数量",
	})
	if err != nil {
		t.Fatalf("execute create: %v", err)
	}
	if !strings.Contains(out, "flow-001") {
		t.Fatalf("create output = %s", out)
	}
	get := reg.tools["harvest.refinement.get_flow"]
	if get == nil {
		t.Fatal("get flow tool not registered")
	}
	out, err = get.Execute(context.Background(), map[string]any{"flowId": "flow-001"})
	if err != nil {
		t.Fatalf("execute get: %v", err)
	}
	if !strings.Contains(out, "affected_count") {
		t.Fatalf("get output = %s", out)
	}
}
