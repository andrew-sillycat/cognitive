package action

import (
	"fmt"
	"sort"
	"strings"

	"dintal.io/ontology/schema"
)

// --- dsl2skill：编排执行态渲染器 ---
//
// 设计态是 YAML（block 声明），执行态是 markdown。llm block 执行时，
// 把 block 声明 + 结构化 input + context_view 渲染成一份 markdown 指令喂 runtime LLM。
// 上下文隔离：只用 in.Data + in.ContextView 渲染，物理上渲不进越界数据。
//
// deterministic/validate block 不渲染（它们零 LLM，纯结构化执行）——dsl2skill 只服务 llm block。

// BlockInput 是一个 block 的受限输入投影。
// action 包只关心渲染所需的数据，不依赖编排服务所在的兼容包。
type BlockInput struct {
	Data        map[string]any
	ContextView map[string]any
}

// RenderBlockSkill 把一个 llm block 渲染成 markdown 执行指令（frontmatter + 正文段）。
// model 用于反查 output schema_ref 对应 EntityType 的字段，引导 LLM 产出对应 JSON。
func RenderBlockSkill(action schema.ActionDef, in BlockInput, model *schema.OntologyModel) string {
	var b strings.Builder

	// frontmatter：结构契约（skill 标识 + I/O schema）
	b.WriteString("---\n")
	fmt.Fprintf(&b, "skill: %s\n", action.ID)
	if action.Name != "" {
		fmt.Fprintf(&b, "name: %s\n", action.Name)
	}
	if action.IO != nil {
		if action.IO.Input != nil && action.IO.Input.SchemaRef != "" {
			fmt.Fprintf(&b, "input_schema: %s\n", action.IO.Input.SchemaRef)
		}
		if action.IO.Output != nil && action.IO.Output.SchemaRef != "" {
			fmt.Fprintf(&b, "output_schema: %s\n", action.IO.Output.SchemaRef)
		}
	}
	b.WriteString("---\n\n")

	// 任务
	b.WriteString("## 任务\n")
	if action.Description != "" {
		b.WriteString(action.Description)
	} else {
		b.WriteString(action.Name)
	}
	b.WriteString("\n\n")

	// 方法（block 的 markdown 方法论；无则省略）
	if action.Instruction != "" {
		b.WriteString("## 方法\n")
		b.WriteString(action.Instruction)
		b.WriteString("\n\n")
	}

	// 输入数据（结构化渲染，非裸 %v）
	b.WriteString("## 输入数据\n")
	b.WriteString(renderDataBlock(in.Data))
	b.WriteString("\n")

	// 可见上下文（边界内；空则注明，不伪造）
	b.WriteString("## 可见上下文（边界内，不得越界引用）\n")
	if len(in.ContextView) == 0 {
		b.WriteString("（无额外上下文）\n\n")
	} else {
		b.WriteString(renderDataBlock(in.ContextView))
		b.WriteString("\n")
	}

	// 输出要求：引导 LLM 产出 JSON。能反查到 EntityType 则列字段；否则要求自由 JSON object。
	b.WriteString("## 输出要求\n")
	outRef := ""
	if action.IO != nil && action.IO.Output != nil {
		outRef = action.IO.Output.SchemaRef
	}
	fields := outputSchemaFields(outRef, model)
	if len(fields) > 0 {
		fmt.Fprintf(&b, "产出 JSON object（schema=%s），包含以下字段：\n", outRef)
		for _, f := range fields {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	} else if outRef != "" {
		fmt.Fprintf(&b, "产出 JSON object（schema=%s）。\n", outRef)
	} else {
		b.WriteString("产出 JSON object。\n")
	}
	b.WriteString("\n**只输出 JSON，不要解释性文字、不要 markdown 代码块标记。**\n")

	return b.String()
}

// outputSchemaFields 反查 schema_ref 对应 EntityType 的属性 key 列表（排序）。
// schema_ref 非真实 EntityType（编排中间态虚拟类型）时返回 nil。
func outputSchemaFields(schemaRef string, model *schema.OntologyModel) []string {
	if schemaRef == "" || model == nil {
		return nil
	}
	et, ok := model.EntityTypes[schemaRef]
	if !ok {
		return nil
	}
	keys := make([]string, 0, len(et.Properties))
	for k := range et.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// renderDataBlock 把 map 按 key 排序渲染成稳定的 markdown 列表（确定性，便于测试与缓存）。
func renderDataBlock(data map[string]any) string {
	if len(data) == 0 {
		return "（空）\n"
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s: %v\n", k, data[k])
	}
	return b.String()
}
