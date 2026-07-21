package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

// tools_logic.go —— 把本体里的确定性 Logic 暴露成 MCP tool（对位 Palantir AIP 的 Ontology Function）。
//
// 让 LLM 不用自己算业务数，而是调用本体预定义、可审计、全局统一口径的 Logic 拿确定性结果。
//
// 只暴露「可确定性求值」的 Logic：resolution.kind ∈ {deterministic, hybrid} 且
// logic_type ∈ {calculation, validation}。reasoning-only 的 Logic 不暴露为函数——
// 那类结果本质是判断而非精确计算，若当函数会把不确定当确定（防幻觉红线）。

// LogicToolEvaluator 是 Logic tool 执行所需的求值能力，由装配层注入
// （cognitive.LogicEvaluatorAdapter 满足此接口）。
type LogicToolEvaluator interface {
	Eval(ctx context.Context, logicRef string, inputs map[string]any) (map[string]any, error)
}

// logicExposable 判断一条 Logic 是否可暴露为确定性函数 tool。
func logicExposable(l schema.LogicDef) bool {
	if strings.TrimSpace(l.Intent) == "" {
		return false
	}
	switch l.Resolution.Kind {
	case schema.ResolutionDeterministic, schema.ResolutionHybrid:
	default:
		return false
	}
	switch l.LogicType {
	case "calculation", "validation":
		return true
	default:
		return false
	}
}

// BuildLogicTools 从本体快照筛出可暴露的 Logic，构建 MCP 动态 tool 定义 + 处理器。
// 返回的 tools/handlers 交给 Registry.ReplaceDynamic 注册。
func BuildLogicTools(model *schema.OntologyModel, eval LogicToolEvaluator) ([]Tool, map[string]ToolHandler) {
	if model == nil || eval == nil {
		return nil, nil
	}
	var tools []Tool
	handlers := make(map[string]ToolHandler)
	for _, l := range model.Logic {
		if !logicExposable(l) {
			continue
		}
		name := "logic_" + l.ID
		intentRevision := schema.LogicIntentRevision(l.Intent)
		tools = append(tools, Tool{
			Name:        name,
			Description: logicToolDescription(l),
			InputSchema: logicInputSchema(l),
			Annotations: map[string]any{
				"readOnlyHint":   true,
				"intentRevision": intentRevision,
			}, // Logic 只算不写库；revision 锁定实际使用的 Intent
		})
		handlers[name] = logicToolHandler(l.ID, intentRevision, eval)
	}
	return tools, handlers
}

func logicToolDescription(l schema.LogicDef) string {
	// Intent is the tool contract. Missing Intent is rejected by logicExposable.
	return strings.TrimSpace(l.Intent)
}

// logicInputSchema 从 Reads 声明生成 JSON Schema。
// 红线：绝不含 tenant_id（AUTH-2，tenant 由 server 从 token 注入）。
func logicInputSchema(l schema.LogicDef) json.RawMessage {
	props := make(map[string]any, len(l.Reads))
	for _, r := range l.Reads {
		if r == "tenant_id" {
			continue
		}
		props[r] = map[string]any{
			"type":        "string",
			"description": "本体字段 " + r + "（EntityType.Property）",
		}
	}
	schemaObj := map[string]any{
		"type":       "object",
		"properties": props,
	}
	b, err := json.Marshal(schemaObj)
	if err != nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	return b
}

// logicToolHandler 解析入参 → 调 Logic 求值 → 返回 Writes 结果 + 元信息（含可审计解释）。
func logicToolHandler(logicID, intentRevision string, eval LogicToolEvaluator) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) ToolResult {
		if _, ok := AuthFrom(ctx); !ok {
			return errResult("unauthenticated")
		}
		inputs := map[string]any{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &inputs); err != nil {
				return errResult("invalid arguments: " + err.Error())
			}
		}
		// tenant_id 若混入参数一律剔除（AUTH-2：绝不从参数取 tenant）。
		delete(inputs, "tenant_id")

		out, err := eval.Eval(ctx, logicID, inputs)
		if err != nil {
			return errResult(fmt.Sprintf("logic %s eval: %v", logicID, err))
		}
		out["_intent_revision"] = intentRevision
		return textResult(out)
	}
}
