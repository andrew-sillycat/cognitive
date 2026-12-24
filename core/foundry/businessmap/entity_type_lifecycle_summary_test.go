package businessmap

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// TestEntityTypeLifecycleSummary 验证全局三态聚合读真实字段（非启发式）。
func TestEntityTypeLifecycleSummary(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"A": {LifecycleState: schema.EntityLifecycleActive},
			"B": {LifecycleState: schema.EntityLifecycleActive},
			"C": {LifecycleState: schema.EntityLifecycleDeprecated},
			"D": {LifecycleState: schema.EntityLifecycleExperimental},
			"E": {LifecycleState: ""}, // 未声明 → experimental（保守默认）
		},
	}
	svc := NewBusinessMapService(staticSnapshot{model: model}, nil, nil)

	resp, err := svc.GetEntityTypeLifecycleSummary(context.Background())
	if err != nil {
		t.Fatalf("GetEntityTypeLifecycleSummary: %v", err)
	}
	if resp.Lifecycle.Active != 2 {
		t.Errorf("Active = %d, want 2", resp.Lifecycle.Active)
	}
	if resp.Lifecycle.Deprecated != 1 {
		t.Errorf("Deprecated = %d, want 1", resp.Lifecycle.Deprecated)
	}
	if resp.Lifecycle.Experimental != 2 {
		t.Errorf("Experimental = %d, want 2 (含未声明默认)", resp.Lifecycle.Experimental)
	}
}

// TestEntityTypeLifecycleSummaryEmpty 空模型返回全 0（合法事实，不伪造）。
func TestEntityTypeLifecycleSummaryEmpty(t *testing.T) {
	svc := NewBusinessMapService(staticSnapshot{model: &schema.OntologyModel{}}, nil, nil)
	resp, err := svc.GetEntityTypeLifecycleSummary(context.Background())
	if err != nil {
		t.Fatalf("GetEntityTypeLifecycleSummary: %v", err)
	}
	if resp.Lifecycle.Active != 0 || resp.Lifecycle.Deprecated != 0 || resp.Lifecycle.Experimental != 0 {
		t.Errorf("empty model should give all-zero counts, got %+v", resp.Lifecycle)
	}
}
