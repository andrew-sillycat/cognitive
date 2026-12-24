package reasoning

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/aip/skill"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// SchemaProvider 本体模型查询接口 — schema_list 目标直接读模型，不走 OAG。
type SchemaProvider interface {
	CurrentModel() *schema.OntologyModel
}

type EngineConfig struct {
	Extractor IntentExtractor
	Planner   *Planner
	OAG       OAGClient
	Schema    SchemaProvider
	Rules     RuleEvaluator
	Answers   AnswerBuilder
	Chat      ChatClient           // 对话兜底（闲聊/低置信意图走 LLM 直接回复）
	Skill     *skill.Engine        // 业务能力执行引擎（可选）
	Logic     skill.LogicEvaluator // Logic 求值器（skill logic_eval 步骤用，可选）
	Now       func() time.Time
}

type Engine struct {
	extractor  IntentExtractor
	planner    *Planner
	pathFinder *PathFinder
	oag        OAGClient
	schema     SchemaProvider
	rules      RuleEvaluator
	answers    AnswerBuilder
	chat       ChatClient
	skill      *skill.Engine
	logic      skill.LogicEvaluator
	now        func() time.Time
}

func NewEngine(cfg EngineConfig) *Engine {
	planner := cfg.Planner
	if planner == nil {
		if cfg.Schema != nil {
			planner = NewPlannerWithSchema(cfg.Schema.CurrentModel())
		} else {
			planner = NewPlanner()
		}
	}
	var pathFinder *PathFinder
	if cfg.Schema != nil {
		pathFinder = NewPathFinder(cfg.Schema.CurrentModel())
	}
	rules := cfg.Rules
	if rules == nil {
		rules = DeterministicRuleEvaluator{}
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Engine{extractor: cfg.Extractor, planner: planner, pathFinder: pathFinder, oag: cfg.OAG, schema: cfg.Schema, rules: rules, answers: cfg.Answers, chat: cfg.Chat, skill: cfg.Skill, logic: cfg.Logic, now: now}
}

func (e *Engine) Ask(ctx context.Context, query string) (AskResult, error) {
	if e.extractor == nil {
		return AskResult{}, fmt.Errorf("intent extractor is nil")
	}
	if e.oag == nil {
		return AskResult{}, fmt.Errorf("oag client is nil")
	}
	intent, err := e.extractor.Extract(ctx, query)
	if err != nil {
		return AskResult{}, err
	}
	if intent.UserQuery == "" {
		intent.UserQuery = query
	}

	// 路径补全：用户提到了一个实例+一个目标类型，自动补全中间跳
	e.completePathIfNeeded(&intent)
	reasoningQuery := BuildOntologyQueryPlan(query, &intent, e.now())

	// 优先检查是否命中业务能力（GraphSkill）
	if e.skill != nil {
		if skillID, conf, ok := e.skill.Match(query); ok && conf > 0.5 {
			return e.executeSkill(ctx, query, skillID, intent)
		}
	}

	// 低置信度 / 无目标实体 / 全部 unresolved → 走 LLM 对话兜底
	if e.shouldChatFallback(intent) {
		return e.chatFallback(ctx, query, intent)
	}

	// 条件1: 纯 schema 查询 — 含本体元词但不含实例词 → 只返回属性定义
	// 不检查 Fields（"字段"可能被 L0 误匹配为 TermProperty 填入 Fields，不应阻断 schema 路由）
	if isListLike(intent) && isSchemaQuery(query) && !isInstanceQuery(query) {
		return e.schemaViaOAG(ctx, query, intent)
	}
	// 条件2: MetaConcept 命中 + 无明确目标实体 → schema_meta（查全局元本体概念）
	if intent.MetaConcept != "" && len(intent.TargetObjects) == 0 {
		return e.metaViaOAG(ctx, query, intent)
	}
	// 条件3: 查实例数据（list-like + 有目标实体）→ 自动带 schema + LLM 整理
	if isListLike(intent) && intent.Goal != GoalEligibilityCheck {
		return e.dataPlusSchemaViaOAG(ctx, query, intent, reasoningQuery)
	}

	plan, err := e.planner.Plan(intent)
	if err != nil {
		return AskResult{}, err
	}

	if reasoningQuery != nil {
		plan.OntologyQuery = reasoningQuery
	}

	results := map[string]*oag.OAGQueryResult{}
	trace := ReasoningTrace{TraceID: "reason_trace_" + nonEmpty(intent.IntentID, "001"), UserQuery: query, Intent: intent, Plan: plan, AnswerID: "answer_" + nonEmpty(intent.IntentID, "001"), CreatedAt: e.now()}
	var lastEval RuleEvaluation
	for _, step := range plan.Steps {
		switch step.Type {
		case StepOAGQuery:
			result, err := e.oag.BusinessGraphQuery(ctx, step.OAGQuery)
			if err != nil {
				return AskResult{}, err
			}
			results[step.StepID] = result
			trace.OAGQueries = append(trace.OAGQueries, OAGQueryTrace{QueryID: step.StepID, QueryType: string(step.OAGQuery.QueryType), ResultRefs: resultRefs(result), ResultCount: resultCount(result)})
		case StepRuleEval:
			lastEval, err = e.rules.Evaluate(ctx, step.RuleID, results)
			if err != nil {
				return AskResult{}, err
			}
			trace.RuleEvaluations = append(trace.RuleEvaluations, lastEval)
			if lastEval.Status == RuleStatusNeedsEvidence {
				trace.GapSignals = append(trace.GapSignals, BuildGapSignal(intent, plan, missingQueryID(results), "object_search", nil))
			}
		case StepGapSignal:
			trace.GapSignals = append(trace.GapSignals, BuildGapSignal(intent, plan, step.StepID, "object_search", nil))
		}
	}

	// OAG 查询全空 + 有 chat client → 也走 LLM 兜底（有意图但图谱无数据）
	if e.chat != nil && allResultsEmpty(results) && lastEval.Status != RuleStatusMatched {
		return e.chatFallbackWithTrace(ctx, query, intent, trace)
	}

	// 有 OAG 结果但无 rule eval（list/lookup 等不走规则的目标）→ 直接从数据组装答案
	if !allResultsEmpty(results) && lastEval.Status == "" {
		answer := e.answers.FromData(intent, results)
		return AskResult{Answer: answer, Trace: trace}, nil
	}

	answer := e.answers.FromRule(intent, lastEval, results)
	return AskResult{Answer: answer, Trace: trace}, nil
}

func resultRefs(result *oag.OAGQueryResult) []string {
	if result == nil {
		return nil
	}
	var refs []string
	for _, object := range result.Objects {
		refs = append(refs, object.ObjectID)
	}
	for _, relation := range result.Relations {
		refs = append(refs, relation.RelationID)
	}
	return refs
}

func resultCount(result *oag.OAGQueryResult) int {
	if result == nil {
		return 0
	}
	count := len(result.Objects) + len(result.Relations)
	if result.Traversal != nil {
		count += len(result.Traversal.Paths)
	}
	if result.Schema != nil {
		count += len(result.Schema.Items)
		if count == 0 {
			count = 1 // schema result 至少算 1（有 Answer 文本）
		}
	}
	return count
}

func missingQueryID(results map[string]*oag.OAGQueryResult) string {
	for id, result := range results {
		if resultCount(result) == 0 {
			return id
		}
	}
	return "q_001"
}

// shouldChatFallback 判断是否应跳过结构化推理，直接走对话。
// 条件：无 chat client 则不走；置信度过低或无目标实体/全部 unresolved 走对话。
func (e *Engine) shouldChatFallback(intent ReasoningIntent) bool {
	if e.chat == nil {
		return false
	}
	// 完全无法识别：目标为空且全部 unresolved
	if len(intent.TargetObjects) == 0 && len(intent.UnresolvedSlots) > 0 {
		return true
	}
	// 置信度过低（< 0.3）视为闲聊/泛问
	if intent.Confidence < 0.3 && len(intent.TargetObjects) == 0 {
		return true
	}
	return false
}

// chatFallback 直接走 LLM 对话（无需图谱查询）
func (e *Engine) chatFallback(ctx context.Context, query string, intent ReasoningIntent) (AskResult, error) {
	reply, err := e.chat.Chat(ctx, query)
	if err != nil {
		// LLM 不可用时降级为默认回复
		reply = "你好！我是认知中心智能助手，有什么可以帮你的？你可以问我关于业务版图中的实体、关系、数据供给等问题。"
	}
	trace := ReasoningTrace{
		TraceID:   "reason_trace_chat_" + nonEmpty(intent.IntentID, "001"),
		UserQuery: query,
		Intent:    intent,
		Plan:      ReasoningPlan{PlanID: "plan_chat", IntentID: intent.IntentID, Steps: []ReasoningStep{{StepID: "chat_fallback", Type: StepAnswerAssembly}}},
		AnswerID:  "answer_chat_" + nonEmpty(intent.IntentID, "001"),
		CreatedAt: e.now(),
	}
	answer := ReasoningAnswer{
		Answer:     reply,
		Conclusion: map[string]any{"status": "chat_response", "source": "llm"},
	}
	return AskResult{Answer: answer, Trace: trace}, nil
}

// chatFallbackWithTrace OAG 查询全空时走 LLM 兜底（保留已有 trace，把图谱结果告知 LLM）
func (e *Engine) chatFallbackWithTrace(ctx context.Context, query string, intent ReasoningIntent, trace ReasoningTrace) (AskResult, error) {
	// 构造带上下文的提问，让 LLM 知道图谱查询结果
	contextQuery := query + "\n\n[系统上下文] 意图已识别: goal=" + string(intent.Goal)
	if len(intent.TargetObjects) > 0 {
		contextQuery += ", entity_type=" + intent.TargetObjects[0].EntityType
	}
	contextQuery += ". 图谱查询结果: 0条匹配记录（该实体类型当前无实例数据）。请基于这些事实回答用户。"

	reply, err := e.chat.Chat(ctx, contextQuery)
	if err != nil {
		reply = "当前图谱中 " + entityTypeLabel(intent) + " 的实例数据为空（0条记录）。数据尚未导入系统。"
	}
	answer := ReasoningAnswer{
		Answer:      reply,
		Conclusion:  map[string]any{"status": "chat_fallback", "source": "llm", "reason": "graph_empty"},
		NextActions: []ActionRequest{{Type: "supply_request", Label: "补充相关实体数据到图谱"}},
	}
	return AskResult{Answer: answer, Trace: trace}, nil
}

func entityTypeLabel(intent ReasoningIntent) string {
	if len(intent.TargetObjects) > 0 {
		return intent.TargetObjects[0].EntityType
	}
	return "目标实体"
}

func allResultsEmpty(results map[string]*oag.OAGQueryResult) bool {
	for _, r := range results {
		if resultCount(r) > 0 {
			return false
		}
	}
	return true
}

// isListLike 判断意图是否为"列举/查看某类实体"（list 或无具体 ObjectID 的 lookup）。
// 这些场景都应走 dataPlusSchemaViaOAG（自动带 schema + LLM 整理）。
func isListLike(intent ReasoningIntent) bool {
	if len(intent.TargetObjects) == 0 {
		return false
	}
	switch intent.Goal {
	case GoalList:
		return true
	case GoalLookup, GoalPropertyLookup, "":
		// 无具体实例 ID 时视为 list（"查看落实情况" / "专项的字段定义"）
		// goal 为空说明无 operation 词但有实体，同样视为 list
		return intent.TargetObjects[0].ObjectID == ""
	default:
		return false
	}
}

// schemaMetaWords 本体元词 — 出现在 query 中说明用户问的是 schema 结构而非实例数据。
var schemaMetaWords = []string{"属性", "字段", "认知", "特征", "定义", "模型", "结构"}

// isSchemaQuery 判断 query 是否在问本体结构（而非实例数据）。
func isSchemaQuery(query string) bool {
	for _, w := range schemaMetaWords {
		if strings.Contains(query, w) {
			return true
		}
	}
	return false
}

// instanceWords 实例数据关键词 — 出现在 query 中说明用户也想看实例。
var instanceWords = []string{"数据", "记录", "实例", "内容", "详情", "列表"}

// isInstanceQuery 判断 query 是否同时在问实例数据。
func isInstanceQuery(query string) bool {
	for _, w := range instanceWords {
		if strings.Contains(query, w) {
			return true
		}
	}
	return false
}

// schemaViaOAG 通过 OAG schema_lookup 查询某实体类型的属性定义。
func (e *Engine) schemaViaOAG(ctx context.Context, query string, intent ReasoningIntent) (AskResult, error) {
	entityType := intent.TargetObjects[0].EntityType
	req := oag.QueryRequest{
		QueryType: oag.QuerySchemaLookup,
		Target:    oag.Target{EntityTypes: []string{entityType}},
	}
	result, err := e.oag.BusinessGraphQuery(ctx, req)
	if err != nil {
		return AskResult{}, err
	}

	trace := ReasoningTrace{
		TraceID:    "reason_trace_schema_" + nonEmpty(intent.IntentID, "001"),
		UserQuery:  query,
		Intent:     intent,
		Plan:       ReasoningPlan{PlanID: "plan_schema_list", IntentID: intent.IntentID, Steps: []ReasoningStep{{StepID: "oag_schema_lookup", Type: StepOAGQuery, OAGQuery: req}}},
		OAGQueries: []OAGQueryTrace{{QueryID: "oag_schema_lookup", QueryType: string(oag.QuerySchemaLookup), ResultCount: len(result.Schema.Items)}},
		AnswerID:   "answer_schema_" + nonEmpty(intent.IntentID, "001"),
		CreatedAt:  e.now(),
	}
	answer := ReasoningAnswer{
		Answer:     result.Schema.Answer,
		Conclusion: map[string]any{"status": "schema_list", "source": "oag", "query_type": "schema_lookup"},
	}
	return AskResult{Answer: answer, Trace: trace}, nil
}

// metaViaOAG 通过 OAG schema_meta 查询系统元本体概念。
func (e *Engine) metaViaOAG(ctx context.Context, query string, intent ReasoningIntent) (AskResult, error) {
	req := oag.QueryRequest{
		QueryType: oag.QuerySchemaMeta,
		Target:    oag.Target{MetaConcept: intent.MetaConcept},
	}
	result, err := e.oag.BusinessGraphQuery(ctx, req)
	if err != nil {
		return AskResult{}, err
	}

	trace := ReasoningTrace{
		TraceID:    "reason_trace_meta_" + nonEmpty(intent.IntentID, "001"),
		UserQuery:  query,
		Intent:     intent,
		Plan:       ReasoningPlan{PlanID: "plan_meta", IntentID: intent.IntentID, Steps: []ReasoningStep{{StepID: "oag_schema_meta", Type: StepOAGQuery, OAGQuery: req}}},
		OAGQueries: []OAGQueryTrace{{QueryID: "oag_schema_meta", QueryType: string(oag.QuerySchemaMeta), ResultCount: len(result.Schema.Items)}},
		AnswerID:   "answer_meta_" + nonEmpty(intent.IntentID, "001"),
		CreatedAt:  e.now(),
	}
	answer := ReasoningAnswer{
		Answer:     result.Schema.Answer,
		Conclusion: map[string]any{"status": "meta_list", "source": "oag", "query_type": "schema_meta", "concept": intent.MetaConcept, "route": intent.MetaRoute},
	}
	return AskResult{Answer: answer, Trace: trace}, nil
}

// dataPlusSchemaViaOAG 查实例数据并自动附带 schema 定义。
// schema 部分用程序格式化（表格），实例部分走 LLM 整理为自然语言。
func (e *Engine) dataPlusSchemaViaOAG(ctx context.Context, query string, intent ReasoningIntent, reasoningQuery *OntologyQueryPlan) (AskResult, error) {
	entityType := intent.TargetObjects[0].EntityType
	filters := copyFilters(intent.TargetObjects[0].Constraints)
	limit := 10
	if reasoningQuery != nil {
		if reasoningQuery.EntityType != "" {
			entityType = reasoningQuery.EntityType
		}
		filters = copyFilters(reasoningQuery.Filters)
		if reasoningQuery.Limit > 0 {
			limit = reasoningQuery.Limit
		}
	}

	// 并行查 schema + instances
	schemaReq := oag.QueryRequest{
		QueryType: oag.QuerySchemaLookup,
		Target:    oag.Target{EntityTypes: []string{entityType}},
	}
	dataReq := oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Query:       oag.Query{Filters: filters},
		Constraints: oag.Constraints{LifecycleStates: []registry.LifecycleState{registry.LifecycleActive}, PermissionScope: oag.ScopeAgentDefault, Limit: limit},
		Output:      oag.Output{Evidence: "summary", IncludeSourceSummary: true},
	}

	schemaResult, err := e.oag.BusinessGraphQuery(ctx, schemaReq)
	if err != nil {
		return AskResult{}, err
	}
	dataResult, err := e.oag.BusinessGraphQuery(ctx, dataReq)
	if err != nil {
		return AskResult{}, err
	}

	schemaItemCount := 0
	if schemaResult.Schema != nil {
		schemaItemCount = len(schemaResult.Schema.Items)
	}

	var answerText string
	status := "data_with_schema"
	if len(dataResult.Objects) > 0 {
		answerText = e.formatDataWithLLM(ctx, entityType, schemaResult.Schema, dataResult.Objects)
	} else {
		status = "no_instance_data"
		answerText = fmt.Sprintf("当前图谱中「%s」暂无实例数据。", entityType)
	}

	trace := ReasoningTrace{
		TraceID:   "reason_trace_data_schema_" + nonEmpty(intent.IntentID, "001"),
		UserQuery: query,
		Intent:    intent,
		Plan:      ReasoningPlan{PlanID: "plan_data_schema", IntentID: intent.IntentID, OntologyQuery: reasoningQuery, Steps: []ReasoningStep{{StepID: "oag_schema_lookup", Type: StepOAGQuery, OAGQuery: schemaReq}, {StepID: "oag_data_search", Type: StepOAGQuery, OAGQuery: dataReq}}},
		OAGQueries: []OAGQueryTrace{
			{QueryID: "oag_schema_lookup", QueryType: string(oag.QuerySchemaLookup), ResultCount: schemaItemCount},
			{QueryID: "oag_data_search", QueryType: string(oag.QueryObjectSearch), ResultCount: len(dataResult.Objects)},
		},
		AnswerID:  "answer_data_schema_" + nonEmpty(intent.IntentID, "001"),
		CreatedAt: e.now(),
	}
	answer := ReasoningAnswer{
		Answer:     answerText,
		Conclusion: map[string]any{"status": status, "source": "oag", "schema_items": schemaItemCount, "instance_count": len(dataResult.Objects)},
		Citations:  buildCitations(map[string]*oag.OAGQueryResult{"data": dataResult}),
	}
	return AskResult{Answer: answer, Trace: trace}, nil
}

// formatDataWithLLM 把结构化实例数据交给 LLM 整理为自然语言。
// 如果 LLM 不可用或调用失败，降级为程序格式化。
func (e *Engine) formatDataWithLLM(ctx context.Context, entityType string, schema *oag.SchemaResult, objects []oag.BusinessObjectView) string {
	// 构造 context 给 LLM
	var objectSummaries []string
	for i, obj := range objects {
		if i >= 5 {
			objectSummaries = append(objectSummaries, fmt.Sprintf("... 另有 %d 条", len(objects)-5))
			break
		}
		props := []string{}
		for k, v := range obj.PrimaryProps {
			if k == "GUID0" || strings.HasSuffix(k, "_GUID") {
				continue
			}
			vs := fmt.Sprint(v)
			if vs == "" || vs == "<nil>" {
				continue
			}
			if len(vs) > 60 {
				vs = vs[:57] + "..."
			}
			props = append(props, fmt.Sprintf("%s=%s", k, vs))
		}
		objectSummaries = append(objectSummaries, fmt.Sprintf("[%d] %s", i+1, strings.Join(props, ", ")))
	}

	prompt := fmt.Sprintf(`根据以下实体数据，用简洁中文向用户呈现查询结果。

实体类型: %s
实例数量: %d 条
实例数据:
%s

要求：
- 简洁自然地描述每条记录的关键信息
- 不要重复属性定义（上方已有表格）
- 突出关键字段（名称、状态、日期等）
- 如果超过5条只展示前5条并说明总数`, entityType, len(objects), strings.Join(objectSummaries, "\n"))

	if e.chat != nil {
		reply, err := e.chat.Chat(ctx, prompt)
		if err == nil && reply != "" {
			return reply
		}
	}

	// LLM 不可用时降级为程序格式化
	return e.fallbackFormatData(entityType, objects)
}

// fallbackFormatData LLM 不可用时的降级格式化。
func (e *Engine) fallbackFormatData(entityType string, objects []oag.BusinessObjectView) string {
	var lines []string
	lines = append(lines, fmt.Sprintf("共 %d 条「%s」实例数据：\n", len(objects), entityType))
	for i, obj := range objects {
		name := propString(obj.PrimaryProps, "name")
		if name == "" {
			name = obj.ObjectID
		}
		lines = append(lines, fmt.Sprintf("%d. %s（%s）", i+1, name, obj.ObjectID))
	}
	return strings.Join(lines, "\n")
}

// executeSkill 执行业务能力并返回 AskResult。
func (e *Engine) executeSkill(ctx context.Context, query, skillID string, intent ReasoningIntent) (AskResult, error) {
	// 从意图中解析 target entity
	var target skill.SkillTarget
	if len(intent.TargetObjects) > 0 {
		target.EntityID = intent.TargetObjects[0].ObjectID
		target.EntityType = intent.TargetObjects[0].EntityType
	}

	// 执行技能：注入 Logic 求值器（本体函数）；OAG 仍走 stub，待后续接入。
	result, err := e.skill.Execute(ctx, skillID, target, nil, e.logic)
	if err != nil {
		return AskResult{}, fmt.Errorf("skill execute %s: %w", skillID, err)
	}

	// 构建 AskResult
	return AskResult{
		Answer: ReasoningAnswer{
			Answer:     formatSkillResult(result),
			Conclusion: result.Output,
		},
		Trace: ReasoningTrace{
			UserQuery: query,
			Intent:    intent,
			OAGQueries: []OAGQueryTrace{{
				QueryID:   "skill_exec_" + skillID,
				QueryType: string(StepSkillExec),
			}},
		},
	}, nil
}

func formatSkillResult(result *skill.SkillResult) string {
	var lines []string
	lines = append(lines, fmt.Sprintf("【%s】执行结果：", result.SkillID))
	for k, v := range result.Output {
		lines = append(lines, fmt.Sprintf("  %s: %v", k, v))
	}
	if result.Governance.Status == "awaiting_confirmation" {
		lines = append(lines, fmt.Sprintf("\n⏳ 建议行动「%s」等待确认", result.Governance.PendingAction))
	}
	return strings.Join(lines, "\n")
}

// completePathIfNeeded 当 intent 有一个实例起点和一个不同类型的目标时，
// 用 PathFinder 补全中间跳，使 planMultiHopTraverse 能正确规划。
func (e *Engine) completePathIfNeeded(intent *ReasoningIntent) {
	if e.pathFinder == nil {
		return
	}
	if len(intent.TargetObjects) < 2 {
		return
	}
	// 条件：第一个有 ObjectID（实例），最后一个只有 EntityType（目标类型）
	start := intent.TargetObjects[0]
	end := intent.TargetObjects[len(intent.TargetObjects)-1]
	if start.ObjectID == "" || start.EntityType == "" {
		return
	}
	if end.EntityType == "" || end.EntityType == start.EntityType {
		return
	}
	// 只有 2 个 targets 且不相邻（schema 中无直接关系）时才补全
	if len(intent.TargetObjects) == 2 {
		completed := e.pathFinder.CompleteTargetObjects(start.EntityType, start.ObjectID, end.EntityType)
		if completed != nil && len(completed) > 2 {
			// 补全成功，路径多于直接连接
			intent.TargetObjects = completed
			intent.Goal = GoalTraverse
		}
	}
}
