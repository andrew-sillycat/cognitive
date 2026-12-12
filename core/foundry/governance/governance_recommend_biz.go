package governance

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// 字段中文名 AI 推荐（POST .../metadata-governance/entities/{id}/recommend-biz）。
//
// 治理视图里字段常只有英文/拼音原名，缺业务中文名。本能力让框架 LLM 参考
// 对象业务名 + 已命名字段的风格 + 候选字段的名/类型/高频样本值，给出中文名建议。
//
// 红线（不伪造）：
//   - chat 为 nil（未接框架 LLM）→ 返回空建议，绝不编造。
//   - LLM 回传的 name 必须逐字匹配输入候选，匹配不上一律丢弃（不凭空造字段）。
//   - confidence 落在 (0,1]，否则丢弃该条。

// BizRecommendChat 是字段中文名推荐用的框架 LLM 接口（与 reasoning.ChatClient 同签名）。
type BizRecommendChat interface {
	Chat(ctx context.Context, query string) (string, error)
}

// RecommendBizRequest 请求体（对应前端 RecommendBizRequest）。
type RecommendBizRequest struct {
	EntityID    string                `json:"entity_id"`
	EntityBiz   string                `json:"entity_biz"`
	NamedFields []RecommendNamedField `json:"named_fields"`
	Candidates  []RecommendCandidate  `json:"candidates"`
}

// RecommendNamedField 已命名字段（作为风格示例）。
type RecommendNamedField struct {
	Name string `json:"name"`
	Biz  string `json:"biz"`
}

// RecommendCandidate 待命名候选字段（对应前端 RecommendCandidate）。
type RecommendCandidate struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	TopVals     []RecommendTopVal `json:"top_vals"`
	NullPct     *int              `json:"null_pct"`
	UniqueCount *int              `json:"unique_count"`
	MappedTo    *string           `json:"mapped_to"`
}

// RecommendTopVal 高频样本值。
type RecommendTopVal struct {
	V   string `json:"v"`
	Pct int    `json:"pct"`
}

// RecommendBizResponse 响应体（对应前端 RecommendBizResponse）。
type RecommendBizResponse struct {
	Suggestions []RecommendSuggestion `json:"suggestions"`
}

// RecommendSuggestion 单条中文名建议（对应前端 RecommendSuggestion）。
type RecommendSuggestion struct {
	Name       string  `json:"name"`
	Biz        string  `json:"biz"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason,omitempty"`
}

// RecommendBiz 为候选字段生成中文业务名建议。
// chat 未接入时返回空建议（不伪造）。
func (s *GovernanceProjectionService) RecommendBiz(ctx context.Context, req RecommendBizRequest) (*RecommendBizResponse, error) {
	empty := &RecommendBizResponse{Suggestions: []RecommendSuggestion{}}
	if len(req.Candidates) == 0 {
		return empty, nil
	}
	if s.chat == nil {
		return empty, nil // 未接框架 LLM：诚实空态，不编造
	}

	raw, err := s.chat.Chat(ctx, buildRecommendBizPrompt(req))
	if err != nil {
		return empty, nil // LLM 不可用：退化空态
	}

	parsed, err := parseRecommendBizResponse(raw)
	if err != nil || len(parsed) == 0 {
		return empty, nil
	}

	return &RecommendBizResponse{Suggestions: filterRecommendSuggestions(parsed, req.Candidates)}, nil
}

// buildRecommendBizPrompt 拼推荐提示：给对象业务名 + 已命名风格样例 + 候选字段信息。
func buildRecommendBizPrompt(req RecommendBizRequest) string {
	var b strings.Builder
	b.WriteString("你是数据治理专家。请为下列数据库字段推荐简洁准确的中文业务名称。\n\n")
	if req.EntityBiz != "" {
		b.WriteString("所属业务对象：" + req.EntityBiz + "\n")
	}
	if len(req.NamedFields) > 0 {
		b.WriteString("\n已命名字段（参考命名风格，勿重复推荐）：\n")
		for _, f := range req.NamedFields {
			if f.Name == "" || f.Biz == "" {
				continue
			}
			fmt.Fprintf(&b, "- %s → %s\n", f.Name, f.Biz)
		}
	}
	b.WriteString("\n待推荐字段：\n")
	for i, c := range req.Candidates {
		if c.Name == "" {
			continue
		}
		fmt.Fprintf(&b, "%d. %s（类型 %s", i+1, c.Name, c.Type)
		if len(c.TopVals) > 0 {
			samples := make([]string, 0, len(c.TopVals))
			for _, tv := range c.TopVals {
				if tv.V != "" {
					samples = append(samples, tv.V)
				}
			}
			if len(samples) > 0 {
				b.WriteString("，高频值 " + strings.Join(samples, "/"))
			}
		}
		b.WriteString("）\n")
	}
	b.WriteString("\n严格约束：\n")
	b.WriteString("1. 只为上面列出的字段推荐，name 必须与输入字段名逐字一致。\n")
	b.WriteString("2. biz 为中文业务名称，简洁（一般 2-8 字）。\n")
	b.WriteString("3. confidence 为 0 到 1 的小数，反映把握程度。\n")
	b.WriteString("只返回 JSON 数组：[{\"name\":\"字段名\",\"biz\":\"中文名\",\"confidence\":0.9,\"reason\":\"简短理由\"}]，不要解释。\n")
	return b.String()
}

// parseRecommendBizResponse 容错解析 LLM 回复：剥围栏、截取首个 JSON 数组。
func parseRecommendBizResponse(raw string) ([]RecommendSuggestion, error) {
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
	var out []RecommendSuggestion
	if err := json.Unmarshal([]byte(s[start:end+1]), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// filterRecommendSuggestions 只保留 name 能逐字匹配候选、且 confidence 合法的建议（不伪造）。
func filterRecommendSuggestions(parsed []RecommendSuggestion, candidates []RecommendCandidate) []RecommendSuggestion {
	valid := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		if c.Name != "" {
			valid[c.Name] = true
		}
	}
	out := make([]RecommendSuggestion, 0, len(parsed))
	for _, sug := range parsed {
		name := strings.TrimSpace(sug.Name)
		if !valid[name] || strings.TrimSpace(sug.Biz) == "" {
			continue // 匹配不上或空建议：丢弃
		}
		if sug.Confidence <= 0 || sug.Confidence > 1 {
			continue // 非法置信度：丢弃
		}
		sug.Name = name
		out = append(out, sug)
	}
	return out
}
