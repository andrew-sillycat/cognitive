package cognitive

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

// --- 3 类 BlockExecutor，按 eval_kind 注册到 OrchestrationEngine ---
//
// 防幻觉结构闸：deterministic/validate 零 LLM（引擎不给它们 LLM 通路）；
// 只有 llm executor 持框架 chatClient，且上下文隔离由引擎保证（只见 block input + context_view）。

// OrchestrationChatClient 编排 llm block 的框架 LLM 接口 —
// 单参数 Chat，签名兼容 reasoning.ChatClient（同 RefinerChatClient/DryRunChatClient 模式）。
// 真正调 LLM 的实现在框架 provider 包；cognitive 不 import LLM SDK（CLAUDE.md 红线）。
type OrchestrationChatClient interface {
	Chat(ctx context.Context, prompt string) (string, error)
}

// --- deterministic executor（纯 Go，零 LLM）---

// DeterministicExecutor 确定性 block：CSV 解析 / 字段映射等通用框架能力。
// 领域特有规则（如 futian 路由规划/时限计算）作为可注册 handler 接入，未注册则占位透传。
type DeterministicExecutor struct {
	// handlers 按 block id 注册领域特有确定性逻辑；未命中则默认透传 carry。
	handlers map[string]func(ctx context.Context, in BlockInput) (map[string]any, error)
}

func NewDeterministicExecutor() *DeterministicExecutor {
	return &DeterministicExecutor{handlers: map[string]func(context.Context, BlockInput) (map[string]any, error){}}
}

// Register 注册某 block 的确定性领域逻辑。
func (e *DeterministicExecutor) Register(blockID string, fn func(ctx context.Context, in BlockInput) (map[string]any, error)) {
	e.handlers[blockID] = fn
}

func (e *DeterministicExecutor) Execute(ctx context.Context, action schema.ActionDef, in BlockInput) (BlockOutput, error) {
	if fn, ok := e.handlers[action.ID]; ok {
		data, err := fn(ctx, in)
		if err != nil {
			return BlockOutput{}, err
		}
		return BlockOutput{Data: data, ResolvedBy: RecallResolvedLexical, Evidence: []string{"deterministic:" + action.ID}}, nil
	}
	// 未注册领域逻辑：透传上游产出（占位，标 gap，不伪造）。
	return BlockOutput{
		Data:       in.Data,
		ResolvedBy: "deterministic",
		Evidence:   []string{"deterministic:passthrough:" + action.ID + " (no handler registered)"},
	}, nil
}

// ParseCSVColumns 通用 CSV 解析 helper — 供确定性 handler 复用（表头 + 首行样本）。
// 领域无关：任何 CSV 文本进来，返回列名 + 首行样本，零 LLM。
func ParseCSVColumns(content string) (columns []string, sample []string, err error) {
	r := csv.NewReader(strings.NewReader(content))
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("csv header: %w", err)
	}
	columns = header
	if row, err := r.Read(); err == nil {
		sample = row
	}
	return columns, sample, nil
}

// --- validate executor（schema/证据校验，零 LLM）---

// ValidateExecutor 校验 block：检查上游产出是否满足 schema / 证据要求。
type ValidateExecutor struct{}

func NewValidateExecutor() *ValidateExecutor { return &ValidateExecutor{} }

func (e *ValidateExecutor) Execute(_ context.Context, action schema.ActionDef, in BlockInput) (BlockOutput, error) {
	// 通用校验：产出非空。具体 schema 校验规则待按 action.IO.Output.SchemaRef 接入。
	if len(in.Data) == 0 {
		return BlockOutput{}, fmt.Errorf("validate %s: empty upstream output", action.ID)
	}
	return BlockOutput{
		Data:       in.Data,
		ResolvedBy: "validate",
		Evidence:   []string{"validate:" + action.ID},
	}, nil
}

// --- llm executor（走框架 chatClient，不 import LLM SDK）---

// LLMExecutor 归因判断 block：调框架 LLM。上下文隔离由引擎保证（只见 in.Data + in.ContextView）。
type LLMExecutor struct {
	chat     OrchestrationChatClient
	snapshot SnapshotProvider // 反查 output schema_ref 字段，引导 LLM 产 JSON
}

func NewLLMExecutor(chat OrchestrationChatClient, snapshot SnapshotProvider) *LLMExecutor {
	return &LLMExecutor{chat: chat, snapshot: snapshot}
}

func (e *LLMExecutor) Execute(ctx context.Context, action schema.ActionDef, in BlockInput) (BlockOutput, error) {
	if e.chat == nil {
		return BlockOutput{}, fmt.Errorf("llm executor %s: chat client not configured", action.ID)
	}
	var model *schema.OntologyModel
	if e.snapshot != nil {
		model = e.snapshot.CurrentModel()
	}
	// 执行态：把 block 声明渲染成 markdown 指令（dsl2skill）喂 runtime，非裸 prompt。
	prompt := RenderBlockSkill(action, in, model)
	resp, err := e.chat.Chat(ctx, prompt)
	if err != nil {
		return BlockOutput{}, fmt.Errorf("llm executor %s: %w", action.ID, err)
	}

	// 上游数据保留（不丢链路），本步解析结果平铺合并。
	out := map[string]any{}
	for k, v := range in.Data {
		out[k] = v
	}

	parsed, perr := parseJSONObject(resp)
	if perr != nil {
		// 降级兜底：保留原文本 + 标 parse_failed，不丢数据、不伪造结构（红线）。
		out["result"] = resp
		out["_parse_error"] = perr.Error()
		return BlockOutput{
			Data:       out,
			ResolvedBy: "llm",
			Evidence:   []string{"llm:" + action.ID, "parse_failed"},
		}, nil
	}
	// 结构化字段平铺进 out（下游 block 按字段名直取）。
	for k, v := range parsed {
		out[k] = v
	}
	ev := "llm:parsed:" + action.ID
	if action.IO != nil && action.IO.Output != nil && action.IO.Output.SchemaRef != "" {
		ev = "llm:parsed:" + action.IO.Output.SchemaRef
	}
	return BlockOutput{
		Data:       out,
		ResolvedBy: "llm",
		Evidence:   []string{ev},
	}, nil
}

// parseJSONObject 从 LLM 回复中容错提取 JSON object：剥 ```json fence，截取首个 { 到末个 }。
func parseJSONObject(resp string) (map[string]any, error) {
	s := strings.TrimSpace(resp)
	// 剥 ```json ... ``` 或 ``` ... ``` fence
	if strings.HasPrefix(s, "```") {
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			s = s[nl+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		s = strings.TrimSpace(s)
	}
	// 截取首个 { 到末个 }（LLM 可能裹解释文字）
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start < 0 || end <= start {
		return nil, fmt.Errorf("no json object found in response")
	}
	s = s[start : end+1]
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	return m, nil
}

// buildBlockPrompt 已被 dsl2skill.RenderBlockSkill 取代（执行态渲染 markdown 指令）。
