package intent

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSynonymIndex_BasicMatch(t *testing.T) {
	si := NewSynonymIndex()
	si.Add("任务", TermEntry{Kind: TermEntity, CanonicalID: "Task", Priority: 10})
	si.Add("任务名称", TermEntry{Kind: TermProperty, CanonicalID: "TASK_NAME", EntityType: "Task", Priority: 8})
	si.Add("任务内容", TermEntry{Kind: TermProperty, CanonicalID: "TASK_CONTENT", EntityType: "Task", Priority: 8})
	si.Add("任务清单", TermEntry{Kind: TermProperty, CanonicalID: "TASK_CONTENT", EntityType: "Task", Priority: 8})
	si.CompileIfDirty()

	hits := si.Match("查看任务清单")
	if len(hits) == 0 {
		t.Fatal("expected hits, got none")
	}

	// 应命中"任务清单"（最长优先，不是"任务"）
	found := false
	for _, h := range hits {
		if h.Entry.CanonicalID == "TASK_CONTENT" && h.Surface == "任务清单" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected TASK_CONTENT via '任务清单', got: %+v", hits)
	}
}

func TestSynonymIndex_LongestMatchWins(t *testing.T) {
	si := NewSynonymIndex()
	si.Add("任务", TermEntry{Kind: TermEntity, CanonicalID: "Task", Priority: 10})
	si.Add("任务名称", TermEntry{Kind: TermProperty, CanonicalID: "TASK_NAME", EntityType: "Task", Priority: 8})
	si.CompileIfDirty()

	hits := si.Match("任务名称是什么")
	// "任务名称" 应该覆盖 "任务"
	for _, h := range hits {
		if h.Surface == "任务" {
			t.Errorf("short '任务' should be suppressed by longer '任务名称', got: %+v", hits)
		}
	}
	found := false
	for _, h := range hits {
		if h.Surface == "任务名称" && h.Entry.CanonicalID == "TASK_NAME" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected '任务名称' hit, got: %+v", hits)
	}
}

func TestBuildSynonymIndex_FromModel(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {
				Alias: "任务",
				Properties: map[string]schema.PropertyDef{
					"TASK_CONTENT": {
						DisplayLabel: "任务清单",
						Semantic: &schema.SemanticDef{
							Alias:   "任务清单",
							Aliases: []string{"任务内容", "清单"},
						},
					},
				},
			},
		},
	}

	si := BuildSynonymIndex(model)
	if si.Size() == 0 {
		t.Fatal("expected non-empty index")
	}

	// "任务内容" 应该命中 TASK_CONTENT
	hits := si.Match("看看任务内容")
	found := false
	for _, h := range hits {
		if h.Entry.CanonicalID == "TASK_CONTENT" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected TASK_CONTENT via synonym '任务内容', got: %+v", hits)
	}
}
