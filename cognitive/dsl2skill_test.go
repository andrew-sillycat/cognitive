package cognitive

import (
	"strings"
	"testing"

	"dintal.io/ontology/schema"
)

func TestRenderBlockSkillFrontmatterAndSections(t *testing.T) {
	action := schema.ActionDef{
		ID:          "action_understand_document",
		Name:        "来文理解",
		Description: "从来文中抽取标题、来文单位、正文要点。",
		Instruction: "日期必须是明确日历日期；任务列表逐条编号。",
		IO: &schema.ActionIODef{
			EvalKind: schema.ActionEvalLLM,
			Input:    &schema.ActionIOPort{SchemaRef: "IncomingDocument"},
			Output:   &schema.ActionIOPort{SchemaRef: "DocumentUnderstanding"},
		},
	}
	in := BlockInput{Data: map[string]any{"title": "测试来文", "body": "正文"}}

	md := RenderBlockSkill(action, in, nil)

	// frontmatter
	if !strings.HasPrefix(md, "---\n") {
		t.Fatalf("missing frontmatter:\n%s", md)
	}
	for _, want := range []string{
		"skill: action_understand_document",
		"input_schema: IncomingDocument",
		"output_schema: DocumentUnderstanding",
		"## 任务", "## 方法", "## 输入数据", "## 输出要求",
		"日期必须是明确日历日期", // instruction 渲入
		"schema=DocumentUnderstanding",
		"只输出 JSON",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("rendered skill missing %q", want)
		}
	}
}

func TestRenderBlockSkillFallsBackToDescription(t *testing.T) {
	// 无 instruction → 省略「方法」段，任务用 Description
	action := schema.ActionDef{ID: "x", Name: "块X", Description: "做X的事"}
	md := RenderBlockSkill(action, BlockInput{Data: map[string]any{"a": 1}}, nil)
	if strings.Contains(md, "## 方法") {
		t.Error("no instruction should omit 方法 section")
	}
	if !strings.Contains(md, "做X的事") {
		t.Error("task should fall back to Description")
	}
}

func TestRenderBlockSkillContextIsolation(t *testing.T) {
	// 渲染只用 in.Data + in.ContextView；不含任何外部全量
	action := schema.ActionDef{ID: "classify", Name: "分类"}
	in := BlockInput{
		Data:        map[string]any{"clean_struct": "标题+正文"},
		ContextView: map[string]any{"allowed_entities": "Department"},
	}
	md := RenderBlockSkill(action, in, nil)
	if !strings.Contains(md, "clean_struct") || !strings.Contains(md, "allowed_entities") {
		t.Errorf("should render only in.Data + context_view:\n%s", md)
	}
	// 空 context_view → 注明无，不伪造
	md2 := RenderBlockSkill(action, BlockInput{Data: map[string]any{"x": 1}}, nil)
	if !strings.Contains(md2, "（无额外上下文）") {
		t.Errorf("empty context should note absence, not fabricate:\n%s", md2)
	}
}

func TestRenderBlockSkillDeterministicOutput(t *testing.T) {
	// map 按 key 排序 → 渲染稳定（同输入同输出）
	action := schema.ActionDef{ID: "x", Name: "X"}
	in := BlockInput{Data: map[string]any{"b": 2, "a": 1, "c": 3}}
	md1 := RenderBlockSkill(action, in, nil)
	md2 := RenderBlockSkill(action, in, nil)
	if md1 != md2 {
		t.Error("render should be deterministic for same input")
	}
	// a 在 b 前（排序）
	if strings.Index(md1, "- a:") > strings.Index(md1, "- b:") {
		t.Error("data keys should be sorted")
	}
}
