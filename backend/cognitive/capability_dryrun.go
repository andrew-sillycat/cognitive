package cognitive

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/ontology/schema"
)

// CapabilityDryRunService 能力级 dry-run —— 把一个业务能力的 rule_set 跑完整条链:
// 投影事实 → 逐条评估规则(复用 LogicDryRunService)→ 冲突裁决 → 投递计算 → 拟办生成,
// 全程留痕成 CapabilityTrace(推理追溯)。只读,不落库(设计态 Simulation)。
type CapabilityDryRunService struct {
	snapshot SnapshotProvider
	logic    *LogicDryRunService
	oag      OAGClient // 可选:查责任单位→部门→负责人实例;nil 时用 context 原值
}

func NewCapabilityDryRunService(snapshot SnapshotProvider, logic *LogicDryRunService, oag OAGClient) *CapabilityDryRunService {
	return &CapabilityDryRunService{snapshot: snapshot, logic: logic, oag: oag}
}

// CapabilityDryRunRequest 能力试跑请求。
type CapabilityDryRunRequest struct {
	CapabilityID string            `json:"capability_id"`
	Input        string            `json:"input"`             // 任务/来文正文
	Context      map[string]string `json:"context,omitempty"` // 结构化事实:responsible_unit/leader/...
}

// CapabilityTrace 一次能力执行的完整推理追溯（对齐 reasoning-trace-standard-spec）。
type CapabilityTrace struct {
	TraceID            string          `json:"trace_id"`    // 本次推理唯一标识(可重放/审计锚点)
	OccurredAt         string          `json:"occurred_at"` // 推理发生时间 RFC3339
	CapabilityID       string          `json:"capability_id"`
	CapabilityName     string          `json:"capability_name"`
	Matched            bool            `json:"matched"`
	Input              string          `json:"input"`
	ProjectedFacts     []ProjectedFact `json:"projected_facts"`
	RuleEvaluations    []RuleEvalEntry `json:"rule_evaluations"`
	ConflictResolution []ConflictEntry `json:"conflict_resolution,omitempty"`
	Routing            *RoutingResult  `json:"routing,omitempty"`
	Opinion            string          `json:"opinion,omitempty"`
	Confidence         float64         `json:"confidence"`
	ReviewFlags        []string        `json:"review_flags,omitempty"`
}

// ProjectedFact 投影进决策的一条事实（双追溯交汇锚点）。
// entity_id + property 是知识追溯入口:推理追溯到这里,知识追溯从这里继续往下。
type ProjectedFact struct {
	FactKey       string `json:"fact_key"`
	Value         string `json:"value"`
	EntityID      string `json:"entity_id,omitempty"`      // 知识追溯锚点(best-effort,查不到留空)
	Property      string `json:"property,omitempty"`       // 知识追溯锚点
	ProvenanceRef string `json:"provenance_ref,omitempty"` // 可跳台账
	Source        string `json:"source"`                   // context / ontology / input
}

// RuleEvalEntry 单条规则的评估留痕(命中/未命中/被覆盖,都记录)。
type RuleEvalEntry struct {
	RuleID       string            `json:"rule_id"`
	RuleName     string            `json:"rule_name"`
	Matched      bool              `json:"matched"`
	Status       string            `json:"status"` // matched/unmatched/skipped
	Reason       string            `json:"reason,omitempty"`
	Reads        []string          `json:"reads,omitempty"`  // 这条规则读取的事实字段(entity.property)
	Output       map[string]string `json:"output,omitempty"` // 这条规则写入的目标
	EvidenceRefs []string          `json:"evidence_refs,omitempty"`
	Priority     int               `json:"priority"`
	Strength     string            `json:"strength"`
	Confidence   float64           `json:"confidence"`
	IsRouting    bool              `json:"is_routing"` // 是否为投递类规则(writes 含 RoutingPlan)
	OverriddenBy string            `json:"overridden_by,omitempty"`
}

// ConflictEntry 冲突裁决记录。
type ConflictEntry struct {
	ConflictRules []string `json:"conflict_rules"`
	Strategy      string   `json:"strategy"`
	Winner        string   `json:"winner"`
}

// RoutingResult 投递计算结果。
type RoutingResult struct {
	Departments []string `json:"departments"`
	Persons     []string `json:"persons"`
	Sequence    []string `json:"sequence"`
}

// DryRunCapability 跑完一个能力的 rule_set,返回完整追溯。
func (s *CapabilityDryRunService) DryRunCapability(ctx context.Context, req CapabilityDryRunRequest) (*CapabilityTrace, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	var cap *schema.LegacyScenarioPolicyDef
	for i := range model.LegacyScenarioPolicies {
		if model.LegacyScenarioPolicies[i].ID == req.CapabilityID {
			cap = &model.LegacyScenarioPolicies[i]
			break
		}
	}
	if cap == nil {
		return nil, fmt.Errorf("capability %q not found", req.CapabilityID)
	}
	if cap.RuleSet == nil || len(cap.RuleSet.Rules) == 0 {
		return nil, fmt.Errorf("capability %q has no rule_set", req.CapabilityID)
	}

	trace := &CapabilityTrace{
		TraceID:         "captrace_" + randHex(8),
		OccurredAt:      time.Now().Format(time.RFC3339),
		CapabilityID:    cap.ID,
		CapabilityName:  firstNonEmpty(cap.Alias, cap.Name),
		Input:           req.Input,
		ProjectedFacts:  []ProjectedFact{},
		RuleEvaluations: []RuleEvalEntry{},
		ReviewFlags:     []string{},
	}

	// 投影事实:input 作为主文本 + context 结构化事实(带交汇锚点)
	trace.ProjectedFacts = append(trace.ProjectedFacts, ProjectedFact{
		FactKey: "input", Value: req.Input, Source: "input",
	})
	for k, v := range req.Context {
		trace.ProjectedFacts = append(trace.ProjectedFacts, s.buildProjectedFact(ctx, k, v))
	}

	// 逐条评估 rule_set(复用 LogicDryRunService.Run)
	logicByID := map[string]schema.LogicDef{}
	for _, l := range model.Logic {
		logicByID[l.ID] = l
	}

	var matchedRules []RuleEvalEntry
	for _, ruleID := range cap.RuleSet.Rules {
		def, ok := logicByID[ruleID]
		if !ok {
			trace.RuleEvaluations = append(trace.RuleEvaluations, RuleEvalEntry{
				RuleID: ruleID, Status: "skipped", Reason: "规则未在模型中定义",
			})
			continue
		}
		resp, err := s.logic.Run(ctx, DryRunRequest{
			LogicID: ruleID,
			Input:   req.Input,
			Context: req.Context,
		})
		entry := RuleEvalEntry{
			RuleID:    ruleID,
			RuleName:  def.Name,
			Reads:     nonNilSlice(def.Reads),
			Priority:  def.Priority,
			Strength:  defaultStr2(def.Strength, "soft"),
			IsRouting: isRoutingRule(def),
		}
		if err != nil {
			entry.Status = "skipped"
			entry.Reason = err.Error()
			trace.RuleEvaluations = append(trace.RuleEvaluations, entry)
			continue
		}
		entry.Matched = resp.Matched
		entry.Reason = resp.Explanation
		entry.Output = resp.Result
		entry.EvidenceRefs = resp.EvidenceRefs
		entry.Confidence = resp.Confidence
		if resp.Matched {
			entry.Status = "matched"
			matchedRules = append(matchedRules, entry)
		} else {
			entry.Status = "unmatched"
		}
		trace.RuleEvaluations = append(trace.RuleEvaluations, entry)
	}

	// 冲突裁决 + 投递 + 拟办
	s.resolveAndRoute(trace, matchedRules, req)

	return trace, nil
}

// resolveAndRoute 冲突裁决 + 投递计算 + 拟办生成。
func (s *CapabilityDryRunService) resolveAndRoute(trace *CapabilityTrace, matched []RuleEvalEntry, req CapabilityDryRunRequest) {
	if len(matched) == 0 {
		trace.Matched = false
		trace.ReviewFlags = append(trace.ReviewFlags, "no_rule_matched")
		return
	}
	trace.Matched = true

	// 按 priority 降序
	sort.SliceStable(matched, func(i, j int) bool { return matched[i].Priority > matched[j].Priority })

	// 冲突裁决:多条命中规则写同一目标时,按 on_conflict 裁决。
	// 最小实现:最高优先级规则为 winner;其余按 strength 标记是否被覆盖。
	winner := matched[0]
	if len(matched) > 1 {
		conflictIDs := make([]string, 0, len(matched))
		for _, m := range matched {
			conflictIDs = append(conflictIDs, m.RuleID)
		}
		trace.ConflictResolution = append(trace.ConflictResolution, ConflictEntry{
			ConflictRules: conflictIDs,
			Strategy:      "higher_priority_wins",
			Winner:        winner.RuleID,
		})
		// 标记被覆盖的规则
		for i := range trace.RuleEvaluations {
			e := &trace.RuleEvaluations[i]
			if e.Matched && e.RuleID != winner.RuleID && e.Priority < winner.Priority {
				e.OverriddenBy = winner.RuleID
			}
		}
	}

	// 投递计算:责任单位 → 部门 → 负责人。最小实现用 context.responsible_unit,
	// oag 可用时查实例补负责人。
	routing := &RoutingResult{Departments: []string{}, Persons: []string{}, Sequence: []string{}}
	unit := req.Context["responsible_unit"]
	if unit != "" {
		routing.Departments = append(routing.Departments, unit)
		routing.Sequence = append(routing.Sequence, unit)
		if person := s.lookupUnitHead(unit); person != "" {
			routing.Persons = append(routing.Persons, person)
		}
	}
	if leader := req.Context["leader"]; leader != "" {
		routing.Persons = append(routing.Persons, leader)
	}
	trace.Routing = routing

	// 置信度:取命中规则的最低置信(最弱一环)
	trace.Confidence = 1.0
	for _, m := range matched {
		if m.Confidence > 0 && m.Confidence < trace.Confidence {
			trace.Confidence = m.Confidence
		}
	}

	// 拟办意见生成:依据应是"真正决定投递的路由类规则",不是冲突裁决的 winner
	// (winner 常是校验/真实性类高优先级规则,不该作为投递依据展示)。
	basis := pickRoutingBasis(matched)
	trace.Opinion = buildOpinionText(routing, basis)
}

// pickRoutingBasis 从命中规则里挑真正决定投递的路由类规则作为拟办依据。
// 优先取 is_routing 且优先级最高者;没有路由类规则则回退到优先级最高的命中规则。
func pickRoutingBasis(matched []RuleEvalEntry) RuleEvalEntry {
	var best *RuleEvalEntry
	for i := range matched {
		if !matched[i].IsRouting {
			continue
		}
		if best == nil || matched[i].Priority > best.Priority {
			best = &matched[i]
		}
	}
	if best != nil {
		return *best
	}
	return matched[0] // matched 已按 priority 降序
}

// lookupUnitHead 用 oag 查单位/部门负责人;oag 为 nil 或查不到返回空。
func (s *CapabilityDryRunService) lookupUnitHead(unit string) string {
	if s.oag == nil {
		return ""
	}
	// 最小实现:不强依赖 oag 的复杂查询,留待实例查询接口完善后增强。
	return ""
}

// buildProjectedFact 把一条 context 事实构造成带交汇锚点的 ProjectedFact。
// entity_id/property 为 best-effort:能映射到本体属性就填,查不到留空(诚实,不编)。
func (s *CapabilityDryRunService) buildProjectedFact(_ context.Context, key, value string) ProjectedFact {
	f := ProjectedFact{FactKey: key, Value: value, Source: "context"}
	// 已知 context key → 本体属性的映射(交汇锚点)。
	// entity_id 需实例查询补全,当前实例查询未接入,留空但保留 property 锚点。
	switch key {
	case "responsible_unit":
		f.Property = "Unit.name"
	case "leader":
		f.Property = "Person.name"
	case "department":
		f.Property = "Department.name"
	}
	return f
}

// isRoutingRule 判断一条规则是否为投递类(writes 含 RoutingPlan / 拟办投递目标)。
func isRoutingRule(def schema.LogicDef) bool {
	for _, w := range def.Writes {
		if strings.HasPrefix(w, "RoutingPlan.") {
			return true
		}
	}
	return false
}

// randHex 生成 n 字节的随机 hex(trace_id 用)。
func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// buildOpinionText 用投递结果拼装拟办意见文本,依据是真正决定投递的路由类规则。
func buildOpinionText(routing *RoutingResult, basis RuleEvalEntry) string {
	if routing == nil || len(routing.Departments) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("拟请")
	b.WriteString(strings.Join(routing.Departments, "、"))
	if len(routing.Persons) > 0 {
		b.WriteString(strings.Join(routing.Persons, "、"))
		b.WriteString("同志")
	}
	b.WriteString("阅处。")
	if basis.RuleName != "" {
		b.WriteString(fmt.Sprintf("（投递依据:%s）", basis.RuleName))
	}
	return b.String()
}
