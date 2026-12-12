package logic

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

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
	Trace          []DryRunStep      `json:"trace"`
	LogicID        string            `json:"logic_id"`
	LogicName      string            `json:"logic_name"`
	LogicVersion   string            `json:"logic_version"`
	IntentRevision string            `json:"intent_revision"`
	Source         *DryRunSource     `json:"source,omitempty"`
	Matched        bool              `json:"matched"`
	Status         string            `json:"status"`                  // matched/unmatched/review — 三态，review 表示不可自动裁定
	ReviewReason   string            `json:"review_reason,omitempty"` // status=review 时的具体原因
	Resolution     string            `json:"resolution"`              // 裁决路径：deterministic/reasoning/hybrid/model
	Result         map[string]string `json:"result"`                  // writes 对应的输出值
	EvidenceRefs   []string          `json:"evidence_refs"`           // 命中的证据片段
	ReviewFlags    []string          `json:"review_flags"`            // 复核标记
	Confidence     float64           `json:"confidence"`              // 置信度（reasoning 时由 LLM 给出）
	Explanation    string            `json:"explanation"`             // 命中/未命中的解释
}

// DryRunStep records only work performed by this invocation. Prompt constraints
// are disclosed separately from deterministic postconditions.
type DryRunStep struct {
	Stage      string  `json:"stage"`
	Status     string  `json:"status"`
	DurationMS float64 `json:"duration_ms"`
	Detail     string  `json:"detail"`
	Prompt     string  `json:"prompt,omitempty"`
	RawOutput  string  `json:"raw_output,omitempty"`
}

// DryRunResponse.Status 三态。二值(命中/未命中)装不下"证据不足、不可自动裁定"——
// 事理的 review_when 和不可求值 operator 都落在 review。
const (
	DryRunStatusMatched   = "matched"
	DryRunStatusUnmatched = "unmatched"
	DryRunStatusReview    = "review"
)

// markReview 把响应置为 review 态并附原因（幂等：首个原因保留）。
func (r *DryRunResponse) markReview(flag, reason string) {
	r.Status = DryRunStatusReview
	r.Matched = false
	if r.ReviewReason == "" {
		r.ReviewReason = reason
	}
	for _, f := range r.ReviewFlags {
		if f == flag {
			return
		}
	}
	r.ReviewFlags = append(r.ReviewFlags, flag)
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
		Trace:          []DryRunStep{{Stage: "inputs", Status: "completed", Detail: "输入契约校验通过；本次只读试跑"}},
		LogicID:        logic.ID,
		LogicName:      logic.Name,
		LogicVersion:   logic.Version,
		IntentRevision: intentRevision,
		Source:         buildDryRunSource(model, logic),
		Result:         map[string]string{},
		EvidenceRefs:   []string{},
		ReviewFlags:    []string{},
		Confidence:     0,
		Status:         DryRunStatusUnmatched,
	}

	switch logic.Resolution.Kind {
	case schema.ResolutionModel:
		// Chat 不能指定或核对模型版本。即使版本已登记，也不能用默认客户端代调。
		resp.Resolution = schema.ResolutionModel
		ref := strings.TrimSpace(logic.ModelRef)
		switch {
		case ref == "":
			resp.markReview("model_ref_missing", "规则缺少 model_ref，请补充模型版本引用。")
		case !slices.ContainsFunc(model.ModelVersions, func(v schema.ModelVersionDef) bool { return v.ID == ref }):
			resp.markReview("model_ref_not_found", fmt.Sprintf("当前快照未登记模型版本 %q，请核对引用。", ref))
		default:
			resp.markReview("model_executor_unavailable", fmt.Sprintf("当前试跑无法调用指定模型版本 %q，请转人工复核。", ref))
		}
		resp.Explanation = resp.ReviewReason
		resp.Trace = append(resp.Trace, DryRunStep{Stage: "llm", Status: "unavailable", Detail: resp.ReviewReason})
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
		// reasoning / orchestrated → 走 LLM
		resp.Resolution = "reasoning"
		if s.chat == nil {
			resp.Explanation = "当前未配置 LLM，无法执行 reasoning 类规则的模拟。"
			resp.markReview("no_llm_configured", "未配置 LLM，reasoning 事理无法裁定")
			resp.Trace = append(resp.Trace, DryRunStep{Stage: "llm", Status: "unavailable", Detail: resp.ReviewReason})
			finalizeDryRunTrace(logic, resp)
			return resp, nil
		}
		s.evalReasoning(ctx, logic, req, resp)
	}

	finalizeDryRunTrace(logic, resp)
	return resp, nil
}

func finalizeDryRunTrace(logic *schema.LogicDef, resp *DryRunResponse) {
	// Natural-language prohibitions are in the model prompt. Do not report an
	// enforced guard or a model-result override when no such evaluator ran.
	detail := "三态结果归一化；自然语言约束不等于独立规则校验"
	modelCalled := false
	for _, step := range resp.Trace {
		if step.Stage == "llm" && step.Prompt != "" {
			modelCalled = true
		}
	}
	if modelCalled {
		detail = fmt.Sprintf("已声明 %d 条禁止推理；约束随 Prompt 发送，未执行独立语义校验", len(logic.Prohibitions))
	}
	resp.Trace = append(resp.Trace, DryRunStep{Stage: "validation", Status: resp.Status, Detail: detail})
	resp.Trace = append(resp.Trace, DryRunStep{Stage: "output", Status: resp.Status, Detail: resp.Explanation})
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
	started := time.Now()
	defer func() {
		resp.Trace = append(resp.Trace, DryRunStep{Stage: "rules", Status: resp.Status, DurationMS: float64(time.Since(started).Microseconds()) / 1000, Detail: resp.Explanation})
	}()
	// calculation 类：Expression 是「本体函数」的确定性计算体（对位 Palantir Ontology Function）。
	// 有 condition 则先作为准入门；门通过（或无门）再对 Expression 求值，把结果写进 Writes。
	if logic.LogicType == "calculation" && strings.TrimSpace(logic.Expression) != "" {
		return s.evalCalculation(logic, req, resp)
	}

	if logic.Condition == nil {
		// 没有 condition，无法确定性评估
		resp.Explanation = "该规则没有结晶态 condition，无法确定性评估。"
		resp.markReview("no_condition", "缺少结晶态 condition，无法确定性裁定")
		return false
	}

	// 构建事实上下文：input 作为主文本，context 作为附加事实
	facts := buildFactContext(logic, req)

	// 评估 All predicates
	allMatched := true
	matchedPredicates := []string{}
	failedPredicates := []string{}
	undecidable := []string{}

	for _, p := range logic.Condition.All {
		ok, undec := evalPredicate(p, facts, req.Input)
		switch {
		case undec:
			undecidable = append(undecidable, fmt.Sprintf("? %s %s", p.Fact, p.Operator))
		case ok:
			matchedPredicates = append(matchedPredicates, fmt.Sprintf("✓ %s %s", p.Fact, p.Operator))
		default:
			allMatched = false
			failedPredicates = append(failedPredicates, fmt.Sprintf("✗ %s %s", p.Fact, p.Operator))
		}
	}

	// 评估 Any predicates
	anyMatched := len(logic.Condition.Any) == 0 // 空 = 不约束
	for _, p := range logic.Condition.Any {
		ok, undec := evalPredicate(p, facts, req.Input)
		if undec {
			undecidable = append(undecidable, fmt.Sprintf("? %s %s", p.Fact, p.Operator))
			continue
		}
		if ok {
			anyMatched = true
			matchedPredicates = append(matchedPredicates, fmt.Sprintf("✓ %s %s", p.Fact, p.Operator))
			break
		}
	}

	// 评估 Not predicates
	noneMatched := true
	for _, p := range logic.Condition.Not {
		ok, undec := evalPredicate(p, facts, req.Input)
		if undec {
			undecidable = append(undecidable, fmt.Sprintf("? NOT %s %s", p.Fact, p.Operator))
			continue
		}
		if ok {
			noneMatched = false
			failedPredicates = append(failedPredicates, fmt.Sprintf("✗ NOT %s %s (但命中了)", p.Fact, p.Operator))
		}
	}

	// 有不可判定谓词且尚未被明确否证 → review，不许当未命中放过。
	if len(undecidable) > 0 && allMatched && noneMatched {
		resp.Explanation = fmt.Sprintf("存在无法确定性求值的谓词：%s", strings.Join(undecidable, "; "))
		resp.markReview("undecidable_predicate", "谓词需语义或图谱能力，确定性路径无法裁定")
		return false
	}

	resp.Matched = allMatched && anyMatched && noneMatched
	if resp.Matched {
		resp.Status = DryRunStatusMatched
	} else {
		resp.Status = DryRunStatusUnmatched
	}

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
			resp.Status = DryRunStatusUnmatched
			resp.Confidence = 1.0
			resp.Explanation = "计算未触发：准入条件未满足。" + gate.Explanation
			return false
		}
	}

	val, err := EvalExpression(logic.Expression, facts)
	if err != nil {
		resp.Confidence = 1.0
		resp.Explanation = fmt.Sprintf("计算失败：%v", err)
		resp.markReview("expression_error", fmt.Sprintf("表达式求值失败：%v", err))
		return false
	}

	resp.Matched = true
	resp.Status = DryRunStatusMatched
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
		if ok, undec := evalPredicate(p, facts, req.Input); undec || !ok {
			allMatched = false
		}
	}
	anyMatched := len(logic.Condition.Any) == 0
	for _, p := range logic.Condition.Any {
		if ok, undec := evalPredicate(p, facts, req.Input); ok && !undec {
			anyMatched = true
			break
		}
	}
	noneMatched := true
	for _, p := range logic.Condition.Not {
		if ok, undec := evalPredicate(p, facts, req.Input); ok && !undec {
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

	started := time.Now()
	answer, err := s.chat.Chat(ctx, fullPrompt)
	step := DryRunStep{Stage: "llm", Status: "completed", DurationMS: float64(time.Since(started).Microseconds()) / 1000, Detail: "调用已配置模型；原始返回保留", Prompt: fullPrompt, RawOutput: answer}
	if err != nil {
		step.Status = "error"
		step.Detail = err.Error()
	}
	resp.Trace = append(resp.Trace, step)
	if err != nil {
		resp.Explanation = fmt.Sprintf("LLM 调用失败: %v", err)
		resp.markReview("llm_error", fmt.Sprintf("LLM 调用失败: %v", err))
		return
	}

	// 解析 LLM 输出的三态判定。
	// 关键:转人工优先;否定("未命中"含"命中"子串)必须先于肯定判断。
	status := parseReasoningStatus(answer)
	resp.Confidence = 0.8 // reasoning 默认 0.8 置信度
	resp.Explanation = answer
	if status == DryRunStatusReview {
		resp.markReview("reasoning_review", "智能裁决判定证据不足或触及转人工条件")
	} else {
		resp.Status = status
		resp.Matched = status == DryRunStatusMatched
	}

	// 无负向下界的 reasoning 命中不能当可信结论 —— 对位 deterministic 缺 expression。
	if resp.Matched && len(logic.Prohibitions) == 0 {
		resp.ReviewFlags = append(resp.ReviewFlags, "no_prohibitions")
	}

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

// parseReasoningVerdict 解析 LLM 回复判断规则是否命中（二值兼容入口）。
func parseReasoningVerdict(answer string) bool {
	return parseReasoningStatus(answer) == DryRunStatusMatched
}

// parseReasoningStatus 解析 LLM 回复的三态判定。
// 提示词要求首行回答"命中/未命中/转人工"。难点:"未命中"含"命中"子串,且自由文本里
// 可能同时出现"命中"和"未满足"(如"虽然条件未满足,但应该命中")。
// 策略:先判转人工(独立信号),再锚定首个非空行的判定词,否定词必须先于肯定词判断。
func parseReasoningStatus(answer string) string {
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

	// 找首个出现的判定词(命中 / 未命中 / 转人工),按位置先到者为准
	posNeg := indexAny(lower, []string{"未命中", "不命中", "没有命中", "not matched", "no match"})
	posPos := indexAny(lower, []string{"命中", "matched"})
	posRev := indexAny(lower, []string{"转人工", "人工复核", "无法判断", "证据不足", "review", "unknown"})

	// 转人工优先：它出现在其它判定词之前，或根本没有明确判定词时都算 review。
	if posRev >= 0 {
		firstVerdict := posNeg
		if posPos >= 0 && (firstVerdict < 0 || posPos < firstVerdict) {
			firstVerdict = posPos
		}
		if firstVerdict < 0 || posRev <= firstVerdict {
			return DryRunStatusReview
		}
	}

	if posNeg >= 0 {
		// 否定词存在:若它出现在肯定词之前(或肯定词就是否定词的子串位置),判未命中
		if posPos < 0 || posNeg <= posPos {
			return DryRunStatusUnmatched
		}
		// 肯定词在否定词之前(如"应该命中...不命中其他"),判命中
		return DryRunStatusMatched
	}
	if posPos >= 0 {
		return DryRunStatusMatched
	}
	return DryRunStatusUnmatched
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

// semanticOperators 需要图谱/语义能力、无法确定性求值的 operator。
// 命中这些必须转 review，绝不能按"未命中"静默放过 —— 否则事理边界静默失效。
var semanticOperators = map[string]string{
	"supports":                             "需按事实语义判断是否支持给定信号",
	"contains_semantics":                   "需概念层语义包含判断",
	"matches_approved_responsibility":      "需查询 approved 职责证据",
	"specific_or_level_relative_territory": "需行政层级与辖域解析",
	"multiple_handoffs_or_receivers":       "需交付物结构中的多接收方/多交接判断",
}

// evalPredicate 求值单条谓词。
// 返回 (matched, undecidable)：undecidable=true 表示该 operator 无法确定性求值，
// 调用方必须转 review 而不是判未命中。
func evalPredicate(p schema.LogicPredicateDef, facts map[string]string, input string) (bool, bool) {
	if _, semantic := semanticOperators[p.Operator]; semantic {
		return false, true
	}

	factValue := ""
	if v, ok := facts[p.Fact]; ok {
		factValue = v
	} else {
		factValue = input // fallback 到 input
	}

	switch p.Operator {
	case "contains_any", "contains":
		// value 应该是 []interface{} 或 []string
		keywords := extractStringSlice(p.Value)
		for _, kw := range keywords {
			if strings.Contains(factValue, kw) {
				return true, false
			}
		}
		return false, false

	case "has_explicit_calendar_date":
		// 简单启发式：查找 yyyy年MM月dd日 或 M月D日 模式
		return containsDatePattern(factValue), false

	case "equals":
		expected := fmt.Sprintf("%v", p.Value)
		return factValue == expected, false

	case "not_null", "non_empty":
		return factValue != "", false

	case "empty", "missing_or_unbound":
		return strings.TrimSpace(factValue) == "", false

	case "in":
		// 事实值需落在给定枚举集合内
		for _, v := range extractStringSlice(p.Value) {
			if factValue == v {
				return true, false
			}
		}
		return false, false

	case "intersects":
		// 事实是多值(顿号/逗号/分号分隔)，与给定集合有交集即成立
		want := extractStringSlice(p.Value)
		for _, got := range splitMultiValue(factValue) {
			for _, w := range want {
				if got == w {
					return true, false
				}
			}
		}
		return false, false

	case "count_gte":
		return len(splitMultiValue(factValue)) >= toInt(p.Value), false

	case "length_gte":
		n := toInt(p.Value)
		return len([]rune(factValue)) >= n, false

	default:
		// 未知 operator 不判未命中 —— 静默 false 会让边界失效，必须转 review。
		return false, true
	}
}

// splitMultiValue 把多值事实切成条目。政务事实常见分隔：顿号/逗号/分号/竖线/换行。
func splitMultiValue(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.FieldsFunc(v, func(r rune) bool {
		switch r {
		case '、', ',', '，', ';', '；', '|', '\n':
			return true
		}
		return false
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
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

	// 负向下界 —— reasoning 型事理的判定边界全在这里。
	// 不发这三段，Intent 的自由度就没有下界，事理等于失效。
	if len(logic.Prohibitions) > 0 {
		sb.WriteString("\n【禁止推理】以下推理路径即使表面成立也不允许，命中任一条必须判未命中或转人工：\n")
		for _, p := range logic.Prohibitions {
			sb.WriteString("- " + p + "\n")
		}
	}
	if len(logic.Boundaries) > 0 {
		sb.WriteString("\n【边界与反例】以下形态不属于本规则适用范围：\n")
		for _, b := range logic.Boundaries {
			sb.WriteString("- " + b + "\n")
		}
	}
	if len(logic.ReviewWhen) > 0 {
		sb.WriteString("\n【转人工条件】出现以下情形时不要强行裁定，直接回答「转人工」：\n")
		for _, rw := range logic.ReviewWhen {
			sb.WriteString("- " + rw + "\n")
		}
	}

	sb.WriteString("\n请判断输入是否满足该规则的 Intent，回答格式：\n")
	sb.WriteString("1. 命中/未命中/转人工\n")
	sb.WriteString("2. 原因（一句话）\n")
	sb.WriteString("3. 如果命中，指出原文证据片段\n")
	sb.WriteString("若证据不足或触及上述转人工条件，第 1 行必须回答「转人工」，不要猜测。\n")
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
