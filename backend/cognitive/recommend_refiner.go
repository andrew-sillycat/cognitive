package cognitive

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"dintal.io/harvest/cognitive/recommend"
)

// RefinerChatClient 是 L3 语义精修用的框架 LLM 接口。
// 签名兼容 reasoning.ChatClient（单参数 Chat），cmd 装配时喂同一个 chatClient。
// 本类型守 recommend 包的边界：recommend 只定义 Refiner 接口、不 import LLM SDK；
// 真正调 LLM 的适配器落在 cognitive 层（与 DryRunChatClient / ChatPolisher 同模式）。
type RefinerChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

// MetricRefiner 实现 recommend.Refiner（L3 语义精修，规格 §3/§7）。
//
// 红线（不伪造）：L3 只对确定性产出的候选做「重排序 + 置信度微调」，
// 绝不新增候选——LLM 返回的名字必须能在输入候选里按名匹配上，匹配不到一律丢弃。
// 任何失败（LLM 不可用 / 返回非法 / 解析失败）都退化到原确定性结果，不致命
// （引擎侧已保证 err==nil && refined!=nil 才采用本结果）。
type MetricRefiner struct {
	chat RefinerChatClient
}

// NewMetricRefiner 构造 L3 精修器。chat 为 nil 时返回 nil（引擎收到 nil refiner 即退化）。
func NewMetricRefiner(chat RefinerChatClient) *MetricRefiner {
	if chat == nil {
		return nil
	}
	return &MetricRefiner{chat: chat}
}

// llmCandidateAdjust 是 LLM 回传的单条调整（按 name 匹配已有候选）。
type llmCandidateAdjust struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason,omitempty"`
}

// Refine 让框架 LLM 对候选做语义级重排与置信度微调。
func (r *MetricRefiner) Refine(ctx context.Context, cands []recommend.Candidate, rc *recommend.RecommendContext) ([]recommend.Candidate, error) {
	if r == nil || r.chat == nil || len(cands) == 0 {
		return cands, nil
	}

	prompt := buildRefinePrompt(cands, rc)
	raw, err := r.chat.Chat(ctx, prompt)
	if err != nil {
		return cands, nil // LLM 不可用：退化
	}

	adjusts, err := parseRefineResponse(raw)
	if err != nil || len(adjusts) == 0 {
		return cands, nil // 解析失败/空：退化
	}

	return applyAdjusts(cands, adjusts), nil
}

// buildRefinePrompt 拼装精修提示。强约束 LLM：只能在给定候选里挑、不许新增。
func buildRefinePrompt(cands []recommend.Candidate, rc *recommend.RecommendContext) string {
	var b strings.Builder
	b.WriteString("你是业务指标治理专家。下面是系统用确定性规则探查出的指标/维度候选。\n")
	b.WriteString("请基于业务语义判断每个候选的合理性，调整其置信度（0-1），并按重要性重排。\n\n")
	b.WriteString("严格约束：\n")
	b.WriteString("1. 只能评估下列已给出的候选，禁止新增任何候选。\n")
	b.WriteString("2. 返回的 name 必须与输入候选完全一致（逐字），匹配不上的会被丢弃。\n")
	b.WriteString("3. confidence 反映该候选作为业务指标/维度的合理程度。\n\n")

	if rc != nil && len(rc.EntityIDs) > 0 {
		b.WriteString("目标业务对象：" + strings.Join(rc.EntityIDs, "、") + "\n\n")
	}

	b.WriteString("候选清单：\n")
	for i, c := range cands {
		name := candidatePayloadName(c)
		if name == "" {
			continue
		}
		fmt.Fprintf(&b, "%d. [%s] %s (当前置信度 %.2f, 来源 %s)\n", i+1, c.Kind, name, c.Confidence, c.ResolvedBy)
	}

	b.WriteString("\n只返回 JSON 数组，格式：[{\"name\":\"候选名\",\"confidence\":0.85,\"reason\":\"简短理由\"}]，不要解释。\n")
	return b.String()
}

// parseRefineResponse 容错解析 LLM 回复：剥 ```json 围栏、截取首个 JSON 数组。
func parseRefineResponse(raw string) ([]llmCandidateAdjust, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	start := strings.Index(s, "[")
	end := strings.LastIndex(s, "]")
	if start < 0 || end < 0 || end <= start {
		return nil, fmt.Errorf("no json array in response")
	}
	s = s[start : end+1]

	var adjusts []llmCandidateAdjust
	if err := json.Unmarshal([]byte(s), &adjusts); err != nil {
		return nil, err
	}
	return adjusts, nil
}

// applyAdjusts 按 name 把 LLM 调整回填到原候选，并按 LLM 给定顺序重排。
//   - 只调整能匹配上的候选的 Confidence，并追加 llm 到 ResolvedBy（可追溯）。
//   - LLM 未提及的候选保留原值，按原相对序排在 LLM 提及的之后（不丢确定性产出）。
//   - 绝不依据 LLM 名字新增候选（红线：不伪造）。
func applyAdjusts(cands []recommend.Candidate, adjusts []llmCandidateAdjust) []recommend.Candidate {
	byName := map[string]int{} // name → 原候选下标
	for i, c := range cands {
		if n := candidatePayloadName(c); n != "" {
			byName[n] = i
		}
	}

	out := make([]recommend.Candidate, 0, len(cands))
	used := make([]bool, len(cands))
	for _, a := range adjusts {
		idx, ok := byName[strings.TrimSpace(a.Name)]
		if !ok || used[idx] {
			continue // 匹配不上或重复：丢弃（不伪造）
		}
		used[idx] = true
		c := cands[idx]
		if a.Confidence > 0 && a.Confidence <= 1 {
			c.Confidence = a.Confidence
		}
		c.ResolvedBy = mergeResolvedBy(c.ResolvedBy, recommend.ResolvedByLLM)
		out = append(out, c)
	}

	// 保留 LLM 未提及的确定性候选（按原序补在后面）。
	for i, c := range cands {
		if !used[i] {
			out = append(out, c)
		}
	}
	return out
}

// mergeResolvedBy 把 llm 并入既有来源标注（如 "structural" → "structural+llm"），去重。
func mergeResolvedBy(existing, add string) string {
	if existing == "" {
		return add
	}
	for _, part := range strings.Split(existing, "+") {
		if part == add {
			return existing
		}
	}
	return existing + "+" + add
}

// candidatePayloadName 从候选 payload 取 name（与 recommend 内部去重口径一致）。
func candidatePayloadName(c recommend.Candidate) string {
	if c.Payload != nil {
		if n, ok := c.Payload["name"].(string); ok {
			return n
		}
	}
	return ""
}
