package action

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// action_block_executor.go —— 驱动 ActionDef 的 io/instruction 作为一个可串接的 block。
//
// 对位 Palantir AIP Logic block：每个 block 吃 input、吐 output，按 io 契约串成管线。
// eval_kind 是防幻觉的结构闸：
//   - llm       → 调 ChatClient，用 Instruction + input 产出结构化输出（唯一允许碰 LLM 的定性）
//   - deterministic/validate → 必须由显式注册的确定性处理器执行；引擎绝不给它注入 LLM
//
// 架构红线（CLAUDE.md）：本执行器只做「计算/推理产出结构化 output」，
// 绝不写回事实存储、绝不执行 side effect——effect 落库仍归 DinTalClaw runtime。
// 且加载 YAML 永不等于授予代码执行：deterministic block 必须显式 RegisterDeterministic，
// 未注册就诚实报错，不臆造结果。

// BlockChatClient block 的 LLM 能力（单参数签名，兼容 reasoning.ChatClient / DryRunChatClient）。
type BlockChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

// DeterministicBlockFn 一个确定性 block 的代码实现（显式注册）。
type DeterministicBlockFn func(ctx context.Context, input map[string]any) (map[string]any, error)

// ActionBlockExecutor 执行单个 ActionDef block，并支持按 io 串接成链。
type ActionBlockExecutor struct {
	snapshot    snapshot.Provider
	chat        BlockChatClient
	determinist map[string]DeterministicBlockFn // action_id → 确定性实现
}

func NewActionBlockExecutor(snapshot snapshot.Provider, chat BlockChatClient) *ActionBlockExecutor {
	return &ActionBlockExecutor{
		snapshot:    snapshot,
		chat:        chat,
		determinist: make(map[string]DeterministicBlockFn),
	}
}

// RegisterDeterministic 显式绑定一个确定性 block 的代码实现。
// 与 skill.RegisterNativeHandler 同理：声明（YAML）不等于可执行（代码），执行需显式注册。
func (x *ActionBlockExecutor) RegisterDeterministic(actionID string, fn DeterministicBlockFn) error {
	actionID = strings.TrimSpace(actionID)
	if actionID == "" || fn == nil {
		return fmt.Errorf("action block: actionID 与实现均必填")
	}
	if _, exists := x.determinist[actionID]; exists {
		return fmt.Errorf("action block: 确定性处理器 %q 已注册", actionID)
	}
	x.determinist[actionID] = fn
	return nil
}

// BlockResult 单个 block 的执行结果。
type BlockResult struct {
	ActionID    string         `json:"action_id"`
	ActionName  string         `json:"action_name"`
	EvalKind    string         `json:"eval_kind"`
	Output      map[string]any `json:"output"`
	Explanation string         `json:"explanation,omitempty"`
}

// BlockChainResult 一条 block 链的执行结果。
type BlockChainResult struct {
	Blocks      []BlockResult  `json:"blocks"`
	FinalOutput map[string]any `json:"final_output"` // 最后一个成功 block 的 output
	Completed   bool           `json:"completed"`    // 是否全链跑完
	StoppedAt   string         `json:"stopped_at,omitempty"`
}

// ExecuteBlock 执行单个 ActionDef block。
func (x *ActionBlockExecutor) ExecuteBlock(ctx context.Context, actionID string, input map[string]any) (*BlockResult, error) {
	model := x.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("action block: 本体快照为空")
	}
	var def *schema.ActionDef
	for i := range model.Actions {
		if model.Actions[i].ID == actionID {
			def = &model.Actions[i]
			break
		}
	}
	if def == nil {
		return nil, fmt.Errorf("action block: 动作 %q 未在模型中定义", actionID)
	}

	// 归一 eval_kind（非法/缺失一律 deterministic，最保守——防未声明的 block 碰 LLM）。
	evalKind := schema.ActionEvalDeterministic
	if def.IO != nil {
		def.IO.NormalizeEvalKind()
		evalKind = def.IO.EvalKind
	}

	res := &BlockResult{
		ActionID:   def.ID,
		ActionName: firstNonEmpty(def.Alias, def.Name),
		EvalKind:   evalKind,
		Output:     map[string]any{},
	}

	switch evalKind {
	case schema.ActionEvalLLM:
		out, expl, err := x.execLLMBlock(ctx, def, input)
		if err != nil {
			return nil, err
		}
		res.Output = out
		res.Explanation = expl
	default: // deterministic / validate —— 绝不碰 LLM
		fn, ok := x.determinist[def.ID]
		if !ok {
			return nil, fmt.Errorf("action block: 确定性动作 %q 无已注册处理器（拒绝用 LLM 兜底）", def.ID)
		}
		out, err := fn(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("action block: 确定性执行 %q: %w", def.ID, err)
		}
		if out == nil {
			out = map[string]any{}
		}
		res.Output = out
		res.Explanation = "确定性处理器执行完成"
	}
	return res, nil
}

// execLLMBlock 调 ChatClient，用 Instruction + input 产出结构化 JSON 输出。
func (x *ActionBlockExecutor) execLLMBlock(ctx context.Context, def *schema.ActionDef, input map[string]any) (map[string]any, string, error) {
	if x.chat == nil {
		return nil, "", fmt.Errorf("action block: llm 动作 %q 需要 ChatClient，但未配置", def.ID)
	}
	prompt := buildBlockPrompt(def, input)
	answer, err := x.chat.Chat(ctx, prompt)
	if err != nil {
		return nil, "", fmt.Errorf("action block: llm 调用 %q: %w", def.ID, err)
	}
	out, perr := parseJSONObject(answer)
	if perr != nil {
		// 诚实：解析不出结构化输出就报错，不把自由文本当结构塞下去。
		return nil, "", fmt.Errorf("action block: llm 动作 %q 输出非结构化 JSON: %w", def.ID, perr)
	}
	return out, "llm 结构化输出", nil
}

// buildBlockPrompt 用 Instruction（方法论正文）+ input + 输出 schema 提示，构建 LLM 提示词。
func parseJSONObject(resp string) (map[string]any, error) {
	s := strings.TrimSpace(resp)
	if strings.HasPrefix(s, "```") {
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			s = s[nl+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		s = strings.TrimSpace(s)
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start < 0 || end <= start {
		return nil, fmt.Errorf("no json object found in response")
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(s[start:end+1]), &out); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	return out, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func buildBlockPrompt(def *schema.ActionDef, input map[string]any) string {
	var sb strings.Builder
	sb.WriteString("你在执行一个业务动作 block。严格按方法论产出结果。\n\n")
	sb.WriteString("动作：" + firstNonEmpty(def.Alias, def.Name) + "\n")
	if strings.TrimSpace(def.Instruction) != "" {
		sb.WriteString("\n方法论：\n" + def.Instruction + "\n")
	}
	inBytes, _ := json.Marshal(input)
	sb.WriteString("\n输入（JSON）：\n")
	sb.Write(inBytes)
	sb.WriteString("\n")
	if def.IO != nil && def.IO.Output != nil && def.IO.Output.SchemaRef != "" {
		sb.WriteString("\n输出必须是符合类型 " + def.IO.Output.SchemaRef + " 的 JSON 对象。\n")
	}
	sb.WriteString("\n只返回一个 JSON 对象，不要额外解释、不要 markdown 代码块。抽取不到的字段填 \"未提供\"，不得臆造。")
	return sb.String()
}

// ExecuteChain 按顺序执行一条 block 链，把上一 block 的 output 喂给下一 block 的 input。
// 任一 block 出错即停止（不静默跳过），已完成的 block 结果保留。
// 注意：本链只产出结构化 output；effect 写回事实存储不在此，仍归 DinTalClaw runtime。
func (x *ActionBlockExecutor) ExecuteChain(ctx context.Context, actionIDs []string, seed map[string]any) *BlockChainResult {
	result := &BlockChainResult{Blocks: make([]BlockResult, 0, len(actionIDs))}
	cur := seed
	if cur == nil {
		cur = map[string]any{}
	}
	for _, id := range actionIDs {
		res, err := x.ExecuteBlock(ctx, id, cur)
		if err != nil {
			result.StoppedAt = id
			result.Completed = false
			// 记录失败 block（output 空 + 解释）。
			result.Blocks = append(result.Blocks, BlockResult{
				ActionID:    id,
				EvalKind:    "",
				Output:      map[string]any{},
				Explanation: "执行失败：" + err.Error(),
			})
			return result
		}
		result.Blocks = append(result.Blocks, *res)
		cur = res.Output // 串接：上一 block output → 下一 block input
	}
	result.Completed = true
	result.FinalOutput = cur
	return result
}
