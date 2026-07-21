package cognitive

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

// LogicDryRunService 提供单条事理规则的模拟执行（dry-run）。
// 只读评估，不写图谱、不触发行动、不改状态。
type LogicDryRunService struct {
	snapshot SnapshotProvider
	chat     DryRunChatClient // 可选，reasoning 类规则需要 LLM
}

// DryRunChatClient dry-run 用的 LLM 接口，兼容 reasoning.ChatClient 的单参数签名。
type DryRunChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

func NewLogicDryRunService(snapshot SnapshotProvider, chat DryRunChatClient) *LogicDryRunService {
	return &LogicDryRunService{snapshot: snapshot, chat: chat}
}

// DryRunRequest 试跑请求
type DryRunRequest struct {
	LogicID string            `json:"logic_id"`
	Input   string            `json:"input"`             // 输入文本（来文正文片段等）
	Context map[string]string `json:"context,omitempty"` // 可选：注入 mock 事实（EntityType.Property → value）
}

// DryRunResponse 试跑响应
type DryRunResponse struct {
	LogicID        string            `json:"logic_id"`
	LogicName      string            `json:"logic_name"`
	LogicVersion   string            `json:"logic_version"`
	IntentRevision string            `json:"intent_revision"`
	Source         *DryRunSource     `json:"source,omitempty"`
	Matched        bool              `json:"matched"`
	Resolution     string            `json:"resolution"`    // 实际走的裁决路径：deterministic/reasoning/hybrid
	Result         map[string]string `json:"result"`        // writes 对应的输出值
	EvidenceRefs   []string          `json:"evidence_refs"` // 命中的证据片段
	ReviewFlags    []string          `json:"review_flags"`  // 复核标记
	Confidence     float64           `json:"confidence"`    // 置信度（reasoning 时由 LLM 给出）
	Explanation    string            `json:"explanation"`   // 命中/未命中的解释
}

type DryRunSource struct {
	SolutionID      string `json:"solution_id"`
	SolutionVersion string `json:"solution_version"`
	DomainRef       string `json:"domain_ref"`
	DomainVersion   string `json:"domain_version"`
	ReleaseStatus   string `json:"release_status"`
	Contract        string `json:"contract"`
}

type DryRunInputError struct {
	LogicID string
	Missing []string
}

func (e *DryRunInputError) Error() string {
	return fmt.Sprintf("logic %q missing required inputs: %s", e.LogicID, strings.Join(e.Missing, ", "))
}

// Run 执行单条规则的 dry-run。
func (s *LogicDryRunService) Run(ctx context.Context, req DryRunRequest) (*DryRunResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	// 查找 logic
	var logic *schema.LogicDef
	for i := range model.Logic {
		if model.Logic[i].ID == req.LogicID {
			logic = &model.Logic[i]
			break
		}
	}
	if logic == nil {
		return nil, fmt.Errorf("logic %q not found", req.LogicID)
	}
	intentRevision := schema.LogicIntentRevision(logic.Intent)
	if intentRevision == "intent@missing" {
		return nil, fmt.Errorf("logic %q intent is required", req.LogicID)
	}
	if err := validateDryRunInputs(logic, req); err != nil {
		return nil, err
	}

	resp := &DryRunResponse{
		LogicID:        logic.ID,
		LogicName:      logic.Name,
		LogicVersion:   logic.Version,
		IntentRevision: intentRevision,
		Source:         buildDryRunSource(model, logic),
		Result:         map[string]string{},
		EvidenceRefs:   []string{},
		ReviewFlags:    []string{},
		Confidence:     0,
	}

	switch logic.Resolution.Kind {
	case schema.ResolutionDeterministic:
		resp.Resolution = "deterministic"
		s.evalDeterministic(logic, req, resp)
	case schema.ResolutionHybrid:
		resp.Resolution = "hybrid"
		// 先走确定性
		matched := s.evalDeterministic(logic, req, resp)
		if !matched && s.chat != nil {
			// condition 不通过，fallback reasoning
			s.evalReasoning(ctx, logic, req, resp)
		}
	default:
		// reasoning / model / orchestrated → 走 LLM
		resp.Resolution = "reasoning"
		if s.chat == nil {
			resp.Explanation = "当前未配置 LLM，无法执行 reasoning 类规则的模拟。"
			resp.ReviewFlags = append(resp.ReviewFlags, "no_llm_configured")
			return resp, nil
		}
		s.evalReasoning(ctx, logic, req, resp)
	}

	return resp, nil
}

func validateDryRunInputs(logic *schema.LogicDef, req DryRunRequest) error {
	missing := make([]string, 0)
	for _, input := range logic.Inputs {
		if !input.Required {
			continue
		}
		value, ok := req.Context[input.Name]
		if !ok || strings.TrimSpace(value) == "" {
			missing = append(missing, input.Name)
		}
	}
	if len(missing) > 0 {
		return &DryRunInputError{LogicID: logic.ID, Missing: missing}
	}
	return nil
}

// evalDeterministic 确定性评估 condition predicate
func (s *LogicDryRunService) evalDeterministic(logic *schema.LogicDef, req DryRunRequest, resp *DryRunResponse) bool {
	// calculation 类：Expression 是「本体函数」的确定性计算体（对位 Palantir Ontology Function）。
	// 有 condition 则先作为准入门；门通过（或无门）再对 Expression 求值，把结果写进 Writes。
	if logic.LogicType == "calculation" && strings.TrimSpace(logic.Expression) != "" {
		return s.evalCalculation(logic, req, resp)
	}

	if logic.Condition == nil {
		// 没有 condition，无法确定性评估
		resp.Matched = false
		resp.Explanation = "该规则没有结晶态 condition，无法确定性评估。"
		resp.ReviewFlags = append(resp.ReviewFlags, "no_condition")
		return false
	}

	// 构建事实上下文：input 作为主文本，context 作为附加事实
	facts := buildFactContext(logic, req)

	// 评估 All predicates
	allMatched := true
	matchedPredicates := []string{}
	failedPredicates := []string{}

	for _, p := range logic.Condition.All {
		if evalPredicate(p, facts, req.Input) {
			matchedPredicates = append(matchedPredicates, fmt.Sprintf("✓ %s %s", p.Fact, p.Operator))
		} else {
			allMatched = false
			failedPredicates = append(failedPredicates, fmt.Sprintf("✗ %s %s", p.Fact, p.Operator))
		}
	}

	// 评估 Any predicates
	anyMatched := len(logic.Condition.Any) == 0 // 空 = 不约束
	for _, p := range logic.Condition.Any {
		if evalPredicate(p, facts, req.Input) {
			anyMatched = true
			matchedPredicates = append(matchedPredicates, fmt.Sprintf("✓ %s %s", p.Fact, p.Operator))
			break
		}
	}

	// 评估 Not predicates
	noneMatched := true
	for _, p := range logic.Condition.Not {
		if evalPredicate(p, facts, req.Input) {
			noneMatched = false
			failedPredicates = append(failedPredicates, fmt.Sprintf("✗ NOT %s %s (但命中了)", p.Fact, p.Operator))
		}
	}

	resp.Matched = allMatched && anyMatched && noneMatched

	if resp.Matched {
		resp.Confidence = 1.0
		resp.Explanation = fmt.Sprintf("确定性命中。条件全部满足：%s", strings.Join(matchedPredicates, "; "))
		// 提取证据
		if logic.Evidence != nil && logic.Evidence.SourceSpanRequired && req.Input != "" {
			resp.EvidenceRefs = append(resp.EvidenceRefs, truncate(req.Input, 200))
		}
		// 写入 writes 占位
		for _, w := range logic.Writes {
			resp.Result[w] = "(由运行时计算)"
		}
	} else {
		resp.Confidence = 1.0
		parts := append(failedPredicates, matchedPredicates...)
		resp.Explanation = fmt.Sprintf("确定性未命中。评估结果：%s", strings.Join(parts, "; "))
	}

	return resp.Matched
}

// evalCalculation 对 calculation 类 Logic 的 Expression 求值，把结果写进 Writes。
// 这是「本体函数」的确定性计算路径：确定、无副作用、可复盘。
// 有 condition 时先当准入门评估——门不通过则不计算（Matched=false），门通过或无门再算。
func (s *LogicDryRunService) evalCalculation(logic *schema.LogicDef, req DryRunRequest, resp *DryRunResponse) bool {
	// 事实上下文：Context 显式事实优先；数值型字符串由求值器按需转数。
	facts := make(map[string]any, len(req.Context))
	for k, v := range req.Context {
		facts[k] = v
	}

	// 可选准入门：condition 不通过则不计算。
	if logic.Condition != nil {
		gate := &DryRunResponse{Result: map[string]string{}, EvidenceRefs: []string{}, ReviewFlags: []string{}}
		if !s.evalConditionOnly(logic, req, gate) {
			resp.Matched = false
			resp.Confidence = 1.0
			resp.Explanation = "计算未触发：准入条件未满足。" + gate.Explanation
			return false
		}
	}

	val, err := EvalExpression(logic.Expression, facts)
	if err != nil {
		resp.Matched = false
		resp.Confidence = 1.0
		resp.Explanation = fmt.Sprintf("计算失败：%v", err)
		resp.ReviewFlags = append(resp.ReviewFlags, "expression_error")
		return false
	}

	resp.Matched = true
	resp.Confidence = 1.0
	resp.Explanation = fmt.Sprintf("确定性计算完成：%s = %s", logic.Expression, toStr(val))

	// 写入 Writes。单目标 → 直接赋值；多目标 → 同一标量广播（Expression 只有一个结果）；
	// 无 Writes 声明 → 收在 result 键。
	strVal := toStr(val)
	switch len(logic.Writes) {
	case 0:
		resp.Result["result"] = strVal
	default:
		for _, w := range logic.Writes {
			resp.Result[w] = strVal
		}
	}
	if logic.Evidence != nil && logic.Evidence.SourceSpanRequired && req.Input != "" {
		resp.EvidenceRefs = append(resp.EvidenceRefs, truncate(req.Input, 200))
	} else if logic.Evidence != nil && logic.Evidence.Required {
		resp.ReviewFlags = append(resp.ReviewFlags, "evidence_missing")
	}
	return true
}

func buildDryRunSource(model *schema.OntologyModel, logic *schema.LogicDef) *DryRunSource {
	if model.Source == nil {
		return nil
	}
	domain := ""
	if logic.Scope != nil {
		domain = logic.Scope.Domain
	}
	if domain == "" && logic.Supply.Descriptor != nil {
		domain = logic.Supply.Descriptor["domain"]
	}
	for _, release := range model.Source.DomainReleases {
		if release.Domain != domain {
			continue
		}
		return &DryRunSource{
			SolutionID: model.Source.SolutionID, SolutionVersion: model.Source.SolutionVersion,
			DomainRef: release.Ref, DomainVersion: release.Version, ReleaseStatus: release.Status,
			Contract: release.Contract,
		}
	}
	return &DryRunSource{SolutionID: model.Source.SolutionID, SolutionVersion: model.Source.SolutionVersion}
}

// evalConditionOnly 只评估 condition 谓词（不写 Writes），供 calculation 的准入门复用。
func (s *LogicDryRunService) evalConditionOnly(logic *schema.LogicDef, req DryRunRequest, resp *DryRunResponse) bool {
	facts := buildFactContext(logic, req)
	allMatched := true
	for _, p := range logic.Condition.All {
		if !evalPredicate(p, facts, req.Input) {
			allMatched = false
		}
	}
	anyMatched := len(logic.Condition.Any) == 0
	for _, p := range logic.Condition.Any {
		if evalPredicate(p, facts, req.Input) {
			anyMatched = true
			break
		}
	}
	noneMatched := true
	for _, p := range logic.Condition.Not {
		if evalPredicate(p, facts, req.Input) {
			noneMatched = false
		}
	}
	return allMatched && anyMatched && noneMatched
}

// evalReasoning LLM 推理评估
func (s *LogicDryRunService) evalReasoning(ctx context.Context, logic *schema.LogicDef, req DryRunRequest, resp *DryRunResponse) {
	systemPrompt := buildReasoningSystemPrompt(logic)
	userPrompt := buildReasoningUserPrompt(logic, req)

	// 合并为单个 query 调用
	fullPrompt := systemPrompt + "\n---\n" + userPrompt

	answer, err := s.chat.Chat(ctx, fullPrompt)
	if err != nil {
		resp.Explanation = fmt.Sprintf("LLM 调用失败: %v", err)
		resp.ReviewFlags = append(resp.ReviewFlags, "llm_error")
		return
	}

	// 解析 LLM 输出判断是否命中。
	// 关键:先判否定("未命中"含"命中"子串,必须先排除),再判肯定。
	resp.Matched = parseReasoningVerdict(answer)
	resp.Confidence = 0.8 // reasoning 默认 0.8 置信度
	resp.Explanation = answer

	// reasoning 结果中提取证据
	if resp.Matched && logic.Evidence != nil && logic.Evidence.SourceSpanRequired && req.Input != "" {
		resp.EvidenceRefs = append(resp.EvidenceRefs, truncate(req.Input, 200))
	}
	if resp.Matched {
		for _, w := range logic.Writes {
			resp.Result[w] = "(由 reasoning 推导)"
		}
	}
}

// --- helpers ---

// parseReasoningVerdict 解析 LLM 回复判断规则是否命中。
// 提示词要求首行回答"命中/未命中"。难点:"未命中"含"命中"子串,且自由文本里
// 可能同时出现"命中"和"未满足"(如"虽然条件未满足,但应该命中")。
// 策略:锚定首个非空行的判定词,去掉序号前缀后看它以肯定还是否定开头;
// 否定词(未/不命中)必须先于肯定词判断。
func parseReasoningVerdict(answer string) bool {
	verdictLine := ""
	for _, line := range strings.Split(answer, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		verdictLine = t
		break
	}
	// 去掉 "1." "1、" 等序号前缀
	verdictLine = strings.TrimLeft(verdictLine, "0123456789.、 ：:")
	lower := strings.ToLower(verdictLine)

	// 找首个出现的判定词(命中 / 未命中),按位置先到者为准
	posNeg := indexAny(lower, []string{"未命中", "不命中", "没有命中", "not matched", "no match"})
	posPos := indexAny(lower, []string{"命中", "matched"})

	if posNeg >= 0 {
		// 否定词存在:若它出现在肯定词之前(或肯定词就是否定词的子串位置),判未命中
		if posPos < 0 || posNeg <= posPos {
			return false
		}
		// 肯定词在否定词之前(如"应该命中...不命中其他"),判命中
		return true
	}
	if posPos >= 0 {
		return true
	}
	return false
}

// indexAny 返回 s 中任一 substr 首次出现的最小下标,都不存在返回 -1。
func indexAny(s string, subs []string) int {
	min := -1
	for _, sub := range subs {
		if i := strings.Index(s, sub); i >= 0 {
			if min < 0 || i < min {
				min = i
			}
		}
	}
	return min
}

func buildFactContext(logic *schema.LogicDef, req DryRunRequest) map[string]string {
	facts := map[string]string{}
	// 把 reads 声明的字段映射到 input 或 context
	for _, r := range logic.Reads {
		if v, ok := req.Context[r]; ok {
			facts[r] = v
		} else {
			// 默认把 input 作为主要文本类事实
			facts[r] = req.Input
		}
	}
	// 额外 context 补充
	for k, v := range req.Context {
		facts[k] = v
	}
	return facts
}

func evalPredicate(p schema.LogicPredicateDef, facts map[string]string, input string) bool {
	factValue := ""
	if v, ok := facts[p.Fact]; ok {
		factValue = v
	} else {
		factValue = input // fallback 到 input
	}

	switch p.Operator {
	case "contains_any":
		// value 应该是 []interface{} 或 []string
		keywords := extractStringSlice(p.Value)
		for _, kw := range keywords {
			if strings.Contains(factValue, kw) {
				return true
			}
		}
		return false

	case "has_explicit_calendar_date":
		// 简单启发式：查找 yyyy年MM月dd日 或 M月D日 模式
		return containsDatePattern(factValue)

	case "equals":
		expected := fmt.Sprintf("%v", p.Value)
		return factValue == expected

	case "not_null":
		return factValue != ""

	case "length_gte":
		n := toInt(p.Value)
		return len([]rune(factValue)) >= n

	default:
		// 未知 operator 按未命中处理
		return false
	}
}

func buildReasoningSystemPrompt(logic *schema.LogicDef) string {
	var sb strings.Builder
	sb.WriteString("你是一个业务规则评估引擎。你的任务是判断给定的输入是否满足以下业务规则的 Intent。\n\n")
	sb.WriteString(fmt.Sprintf("规则名称: %s\n", logic.Name))
	sb.WriteString(fmt.Sprintf("规则 Intent: %s\n", logic.Intent))
	sb.WriteString(fmt.Sprintf("规则类型: %s\n", logic.LogicType))
	sb.WriteString(fmt.Sprintf("规则强度: %s\n", logic.Strength))
	if len(logic.Reads) > 0 {
		sb.WriteString(fmt.Sprintf("读取字段: %s\n", strings.Join(logic.Reads, ", ")))
	}
	if len(logic.Writes) > 0 {
		sb.WriteString(fmt.Sprintf("写入字段: %s\n", strings.Join(logic.Writes, ", ")))
	}
	if logic.Evidence != nil && logic.Evidence.SourceSpanRequired {
		sb.WriteString("要求: 必须指出原文中的证据片段。\n")
	}
	sb.WriteString("\n请判断输入是否满足该规则的 Intent，回答格式：\n")
	sb.WriteString("1. 命中/未命中\n")
	sb.WriteString("2. 原因（一句话）\n")
	sb.WriteString("3. 如果命中，指出原文证据片段\n")
	return sb.String()
}

func buildReasoningUserPrompt(logic *schema.LogicDef, req DryRunRequest) string {
	var sb strings.Builder
	sb.WriteString("输入文本:\n")
	sb.WriteString(req.Input)
	if len(req.Context) > 0 {
		sb.WriteString("\n\n附加上下文:\n")
		for k, v := range req.Context {
			sb.WriteString(fmt.Sprintf("- %s = %s\n", k, v))
		}
	}
	return sb.String()
}

func extractStringSlice(v interface{}) []string {
	switch val := v.(type) {
	case []interface{}:
		result := make([]string, 0, len(val))
		for _, item := range val {
			result = append(result, fmt.Sprintf("%v", item))
		}
		return result
	case []string:
		return val
	case string:
		return []string{val}
	default:
		return nil
	}
}

func containsDatePattern(s string) bool {
	// 启发式：包含"月"+"日"+"前" 或 yyyy年/MM月/dd日 模式
	if strings.Contains(s, "月") && strings.Contains(s, "日") {
		if strings.Contains(s, "前") || strings.Contains(s, "截至") || strings.Contains(s, "不晚于") {
			return true
		}
	}
	// 数字日期 2026-06-20 等
	for i := 0; i < len(s)-9; i++ {
		if s[i] >= '0' && s[i] <= '9' && s[i+4] == '-' && s[i+7] == '-' {
			return true
		}
	}
	return false
}

func toInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case int64:
		return int(val)
	default:
		return 0
	}
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
