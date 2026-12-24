package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	d "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type ExplainRuleRequest struct {
	TargetID     string        `json:"targetId"`
	RuleID       string        `json:"ruleId,omitempty"`
	Stage        string        `json:"stage,omitempty"`
	AsOf         string        `json:"as_of,omitempty"`
	ScopeNodeIDs []string      `json:"scopeNodeIds,omitempty"`
	Scenario     *QueryRequest `json:"scenario,omitempty"`
}

type RuleExplanation struct {
	Simulated          bool     `json:"simulated"`
	Incomplete         bool     `json:"incomplete"`
	NeedsClarification bool     `json:"needsClarification,omitempty"`
	Stage              string   `json:"stage"`
	StageLabel         string   `json:"stageLabel"`
	TargetID           string   `json:"targetId"`
	TargetLabel        string   `json:"targetLabel,omitempty"`
	RuleID             string   `json:"ruleId,omitempty"`
	RuleName           string   `json:"ruleName,omitempty"`
	RuleVersion        string   `json:"ruleVersion,omitempty"`
	Status             string   `json:"status"`
	RiskOrigin         string   `json:"riskOrigin,omitempty"`
	Answer             string   `json:"answer"`
	Conditions         string   `json:"conditions"`
	Evidence           []string `json:"evidence,omitempty"`
	Warnings           []string `json:"warnings,omitempty"`
}

type VerifyLinkBasisRequest struct {
	EdgeID       string        `json:"edgeId,omitempty"`
	ContractID   string        `json:"contractId,omitempty"`
	AnchorID     string        `json:"anchorId,omitempty"`
	PeerID       string        `json:"peerId,omitempty"`
	TargetID     string        `json:"targetId,omitempty"`
	Stage        string        `json:"stage,omitempty"`
	AsOf         string        `json:"as_of,omitempty"`
	ScopeNodeIDs []string      `json:"scopeNodeIds,omitempty"`
	Scenario     *QueryRequest `json:"scenario,omitempty"`
}

const (
	LinkBasisIncluded             = "included"
	LinkBasisDeduplicated         = "deduplicated"
	LinkBasisExcludedByAssumption = "excluded_by_assumption"
	LinkBasisIneligible           = "ineligible"
	LinkBasisUnverifiable         = "unverifiable_incomplete"
)

type LinkBasisExplanation struct {
	Simulated          bool     `json:"simulated"`
	Incomplete         bool     `json:"incomplete"`
	NeedsClarification bool     `json:"needsClarification,omitempty"`
	Stage              string   `json:"stage"`
	Category           string   `json:"category,omitempty"`
	EdgeID             string   `json:"edgeId,omitempty"`
	ContractID         string   `json:"contractId,omitempty"`
	Candidates         []string `json:"candidates,omitempty"`
	Answer             string   `json:"answer"`
	Conditions         string   `json:"conditions"`
	Evidence           []string `json:"evidence,omitempty"`
	Warnings           []string `json:"warnings,omitempty"`
}

var ratioThresholdRE = regexp.MustCompile(`>\s*(\d{3,6})\b`)

func formatExactMoneyFen(fen int64) string {
	neg := ""
	u := uint64(fen)
	if fen < 0 {
		neg = "-"
		u = uint64(-(fen + 1)) + 1
	}
	whole := u / 1_000_000
	rem := u % 1_000_000
	if rem%10_000 == 0 {
		return fmt.Sprintf("%s%d.%02d 万元", neg, whole, rem/10_000)
	}
	frac := strings.TrimRight(fmt.Sprintf("%06d", rem), "0")
	return fmt.Sprintf("%s%d.%s 万元（%s%d 分）", neg, whole, frac, neg, u)
}

func formatExactBps(bps int64) string {
	neg := ""
	u := uint64(bps)
	if bps < 0 {
		neg = "-"
		u = uint64(-(bps + 1)) + 1
	}
	return fmt.Sprintf("%s%d.%02d%%", neg, u/100, u%100)
}

func formatTypedExact(typ, text string) string {
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		if typ == "boolean" {
			if text == "true" {
				return "命中（true）"
			}
			if text == "false" {
				return "未命中（false）"
			}
		}
		return text
	}
	switch typ {
	case "money_fen":
		return formatExactMoneyFen(n)
	case "rate_bps":
		return formatExactBps(n)
	default:
		return text
	}
}

func basisScopeConditions(scopeNodes []string, asOf, stageLabel string, simulated bool) string {
	parts := []string{"全库"}
	if len(scopeNodes) > 0 {
		parts[0] = fmt.Sprintf("仅画布对象（%d）", len(scopeNodes))
	}
	if stageLabel != "" {
		parts = append(parts, stageLabel)
	}
	if simulated {
		parts = append(parts, "仅试算")
	}
	if asOf != "" {
		parts = append(parts, "截至 "+asOf)
	}
	return strings.Join(parts, " · ")
}

// ExplainRule evaluates or re-verifies rule derivation server-side under the
// caller's authorization. Client-supplied derivation records are never accepted.
func (svc *Service) ExplainRule(ctx context.Context, scope Scope, in ExplainRuleRequest) (*RuleExplanation, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	targets, err := cleanIDs([]string{in.TargetID}, 1)
	if err != nil {
		return nil, query.ErrInvalid
	}
	targetID := targets[0]
	var scopeNodes []string
	if in.ScopeNodeIDs != nil {
		scopeNodes, err = cleanIDs(in.ScopeNodeIDs, maxSeeds)
		if err != nil {
			return nil, query.ErrInvalid
		}
		if !slices.Contains(scopeNodes, targetID) {
			return &RuleExplanation{
				NeedsClarification: true,
				Stage:              "formal",
				TargetID:           targetID,
				Status:             "clarify",
				Answer:             "指定的对象不在当前画布范围内，请在画布内选择对象或切换到全库后再查证。",
				Conditions:         basisScopeConditions(scopeNodes, in.AsOf, "当前事实", false),
			}, nil
		}
	}
	if in.Scenario != nil {
		return svc.explainScenarioRule(ctx, scope, targetID, strings.TrimSpace(in.RuleID), strings.TrimSpace(in.Stage), scopeNodes, in.AsOf, *in.Scenario)
	}
	return svc.explainFormalRule(ctx, scope, targetID, strings.TrimSpace(in.RuleID), scopeNodes, in.AsOf)
}

func (svc *Service) explainScenarioRule(
	ctx context.Context,
	scope Scope,
	targetID, ruleID, stageName string,
	scopeNodes []string,
	asOf string,
	simReq QueryRequest,
) (*RuleExplanation, error) {
	if simReq.Mode != "simulate" {
		return nil, query.ErrInvalid
	}
	if simReq.AsOf == "" {
		if asOf != "" {
			simReq.AsOf = asOf
		} else {
			simReq.AsOf = time.Now().UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano)
		}
	}
	if simReq.ScopeNodeIDs == nil && len(scopeNodes) > 0 {
		simReq.ScopeNodeIDs = scopeNodes
	}
	if stageName == "" {
		if simReq.ActionSimulation != nil {
			stageName = scenario.Remediated
		} else {
			stageName = scenario.Shocked
		}
	}
	if stageName != scenario.Baseline && stageName != scenario.Shocked && stageName != scenario.Remediated {
		return nil, query.ErrInvalid
	}
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	resp, err := svc.Query(ctx, scope, simReq)
	if err != nil {
		return nil, err
	}
	if resp.Simulation == nil || len(resp.Simulation.Stages) != 3 {
		return nil, query.ErrInvalid
	}
	stageIdx := map[string]int{scenario.Baseline: 0, scenario.Shocked: 1, scenario.Remediated: 2}[stageName]
	note := ""
	if stageIdx == 2 && !resp.Simulation.Stages[2].Applied {
		stageIdx = 1
		stageName = scenario.Shocked
		note = "（本次试算未叠加拟行动，按假设冲击后阶段解释）"
	}
	stg := resp.Simulation.Stages[stageIdx]
	simulated := stageName != scenario.Baseline
	headerPrefix := "【情景现状基线 · 只读】"
	if simulated {
		headerPrefix = "【试算假设阶段 · 未写入正式账本】"
	}
	cond := basisScopeConditions(simReq.ScopeNodeIDs, resp.AsOf, stg.Label, simulated)
	if resp.DependencyIncomplete || resp.Simulation.State == unevaluated || stg.State == unevaluated {
		return &RuleExplanation{
			Simulated:  simulated,
			Incomplete: true,
			Stage:      stageName,
			StageLabel: stg.Label,
			TargetID:   targetID,
			RuleID:     ruleID,
			Status:     unevaluated,
			Conditions: cond,
			Warnings:   resp.Warnings,
			Answer:     headerPrefix + note + "\n当前范围无法查全该规则所需的押品、顺位或关联依赖，系统停止判定（unevaluated），未以 0 值或新规则代答。",
		}, nil
	}

	var targetLabel string
	for _, n := range resp.Graph.Nodes {
		if n.ID == targetID {
			targetLabel = n.Label
			break
		}
	}
	for _, imp := range resp.Simulation.ImpactedNodes {
		if imp.NodeID == targetID && targetLabel == "" {
			targetLabel = imp.Label
			break
		}
	}
	rec := stg.Derivation
	var ruleStep *d.DerivationStep
	var fnStep *d.DerivationStep
	if rec != nil {
		for i := range rec.Steps {
			s := &rec.Steps[i]
			if s.Key.TargetID != targetID {
				continue
			}
			if s.Key.Site == "rule" && (ruleID == "" || s.Key.OperatorID == ruleID) {
				ruleStep = s
			}
			if s.Key.Site == "function" {
				fnStep = s
			}
		}
	}
	// Fall back to RuleTransitions / enriched graph nodes for rules outside finance.RatioRule.
	var nodeVerdict *NodeRuleVerdict
	for _, n := range resp.Graph.Nodes {
		if n.ID != targetID {
			continue
		}
		for i := range n.RuleVerdicts {
			v := &n.RuleVerdicts[i]
			if v.State == "inactive_draft" || (ruleID != "" && v.RuleID != ruleID) {
				continue
			}
			if nodeVerdict == nil || v.State == "violation" {
				nodeVerdict = v
			}
		}
	}
	if ruleStep == nil && nodeVerdict == nil {
		inScope := slices.ContainsFunc(resp.Simulation.ImpactedNodes, func(n ContagionNodeImpact) bool { return n.NodeID == targetID })
		if !inScope {
			return &RuleExplanation{
				Simulated:          simulated,
				NeedsClarification: true,
				Stage:              stageName,
				StageLabel:         stg.Label,
				TargetID:           targetID,
				Status:             "clarify",
				Conditions:         cond,
				Answer:             headerPrefix + "\n对象 " + targetID + " 不在本次情景推演的波及范围内，请选择受影响的授信或主体后再查证。",
			}, nil
		}
		return &RuleExplanation{
			Simulated:   simulated,
			Stage:       stageName,
			StageLabel:  stg.Label,
			TargetID:    targetID,
			TargetLabel: targetLabel,
			Status:      "none",
			Conditions:  cond,
			Answer:      headerPrefix + "\n对象 " + cmp.Or(targetLabel, targetID) + "（" + targetID + "）在当前阶段没有匹配的已激活规则判定。",
		}, nil
	}

	var evidence []string
	addEv := func(ids ...string) {
		for _, id := range ids {
			if id != "" && len(evidence) < 24 && !slices.Contains(evidence, id) {
				evidence = append(evidence, id)
			}
		}
	}

	// Determine risk origin across stages.
	var baseMatched, shockMatched, curMatched *bool
	findMatched := func(idx int, rID string) *bool {
		sr := resp.Simulation.Stages[idx].Derivation
		if sr != nil {
			for _, s := range sr.Steps {
				if s.Key.Site == "rule" && s.Key.TargetID == targetID && s.Key.OperatorID == rID && s.Status == d.Evaluated {
					v := s.Outputs["matched"].Text == "true"
					return &v
				}
			}
		}
		for _, tr := range resp.Simulation.RuleTransitions {
			if tr.NodeID == targetID && tr.RuleID == rID {
				st := [3]string{tr.BeforeState, tr.ShockedState, tr.AfterState}[idx]
				if st == "violation" || st == "pass" {
					v := st == "violation"
					return &v
				}
			}
		}
		return nil
	}

	resolvedRuleID := ruleID
	if ruleStep != nil {
		resolvedRuleID = ruleStep.Key.OperatorID
	} else if nodeVerdict != nil {
		resolvedRuleID = nodeVerdict.RuleID
	}
	baseMatched = findMatched(0, resolvedRuleID)
	shockMatched = findMatched(1, resolvedRuleID)
	curMatched = findMatched(stageIdx, resolvedRuleID)

	bundle, _ := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
	var ruleMeta SkeletonRuleMeta
	if bundle != nil {
		for _, r := range bundle.Rules {
			if r.Meta.ID == resolvedRuleID {
				ruleMeta = r.Meta
				break
			}
		}
	}
	ruleName := cmp.Or(ruleMeta.Name, resolvedRuleID)
	ruleVer := ruleMeta.Version
	if ruleStep != nil && ruleStep.Version != "" {
		ruleVer = ruleStep.Version
	} else if nodeVerdict != nil && nodeVerdict.Version != "" {
		ruleVer = nodeVerdict.Version
	}

	if ruleStep != nil && ruleStep.Status != d.Evaluated {
		return &RuleExplanation{
			Simulated:   simulated,
			Incomplete:  ruleStep.Status == d.Unevaluated,
			Stage:       stageName,
			StageLabel:  stg.Label,
			TargetID:    targetID,
			TargetLabel: targetLabel,
			RuleID:      resolvedRuleID,
			RuleName:    ruleName,
			RuleVersion: ruleVer,
			Status:      ruleStep.Status,
			Conditions:  cond,
			Answer:      fmt.Sprintf("%s%s\n对象：%s（%s）\n规则：%s（%s · v%s）\n状态：%s（%s）", headerPrefix, note, cmp.Or(targetLabel, targetID), targetID, ruleName, resolvedRuleID, cmp.Or(ruleVer, "1"), ruleStep.Status, cmp.Or(ruleStep.Reason, "缺少必需输入")),
		}, nil
	}

	var riskOrigin, originText string
	if curMatched != nil {
		switch {
		case *curMatched && baseMatched != nil && *baseMatched:
			riskOrigin = "original_violation"
			originText = "原有风险（基线已命中违规，非本次假设新增）"
		case *curMatched && baseMatched != nil && !*baseMatched:
			riskOrigin = "new_violation"
			originText = "本次假设新增风险（基线通过 → 当前阶段命中违规）"
		case !*curMatched && stageIdx == 2 && shockMatched != nil && *shockMatched:
			riskOrigin = "resolved_by_action"
			originText = "经拟行动消除阻断（冲击后违规 → 叠加行动后恢复通过）"
		case *curMatched:
			riskOrigin = "violation"
			originText = "当前阶段命中违规"
		default:
			riskOrigin = "pass"
			originText = "当前阶段核验通过"
		}
	}

	lines := []string{
		headerPrefix + note,
		fmt.Sprintf("对象：%s（%s） · 阶段：%s", cmp.Or(targetLabel, targetID), targetID, stg.Label),
		fmt.Sprintf("规则：%s（%s · 版本 %s） · 结论：%s", ruleName, resolvedRuleID, cmp.Or(ruleVer, "1"), originText),
	}

	if ruleStep != nil {
		addEv(ruleStep.Key.RelationIDs...)
		addEv(ruleStep.Key.ContractIDs...)
		addEv(ruleStep.EvidenceIDs...)
		stepByID := map[string]d.DerivationStep{}
		for _, s := range rec.Steps {
			stepByID[s.ID] = s
		}
		for _, port := range slices.Sorted(maps.Keys(ruleStep.Inputs)) {
			inVal := ruleStep.Inputs[port]
			detail := formatTypedExact(inVal.Type, inVal.Text)
			if inVal.From != nil {
				if up, ok := stepByID[inVal.From.StepID]; ok {
					switch up.Key.Site {
					case "rule.inputs", "function.inputs":
						var parts []string
						for _, mID := range slices.Sorted(maps.Keys(up.Inputs)) {
							mv := up.Inputs[mID]
							srcTag := ""
							if mv.From != nil {
								if ed, ok := stepByID[mv.From.StepID]; ok {
									if ed.Key.Site == "assumption" {
										srcTag = "，来自本次冲击假设"
									} else if ed.Key.Site == "action_preview" {
										srcTag = "，来自拟行动预演"
									}
								}
							}
							parts = append(parts, fmt.Sprintf("%s=%s%s", mID, formatTypedExact(mv.Type, mv.Text), srcTag))
						}
						detail += fmt.Sprintf("（由 %s 聚合：%s）", up.Key.OperatorID, strings.Join(parts, "；"))
					case "assumption":
						detail += "（来自本次冲击假设）"
					case "action_preview":
						detail += "（来自拟行动预演）"
					}
				}
			}
			lines = append(lines, fmt.Sprintf("输入 %s：%s", port, detail))
		}
	} else if nodeVerdict != nil {
		addEv(slices.Sorted(maps.Keys(nodeVerdict.basis.relations))...)
		addEv(slices.Sorted(maps.Keys(nodeVerdict.basis.contracts))...)
		addEv(slices.Sorted(maps.Keys(nodeVerdict.basis.evidence))...)
		for _, k := range slices.Sorted(maps.Keys(nodeVerdict.Inputs)) {
			if n, ok := toInt64(nodeVerdict.Inputs[k]); ok {
				lines = append(lines, fmt.Sprintf("输入 %s：%s", k, formatInputByKey(k, n)))
			} else {
				lines = append(lines, fmt.Sprintf("输入 %s：%v", k, nodeVerdict.Inputs[k]))
			}
		}
	}

	if fnStep != nil && fnStep.Status == d.Evaluated {
		for _, port := range slices.Sorted(maps.Keys(fnStep.Outputs)) {
			out := fnStep.Outputs[port]
			line := fmt.Sprintf("计算指标 %s：%s", port, formatTypedExact(out.Type, out.Text))
			if out.Type == "rate_bps" {
				if actualBps, err := strconv.ParseInt(out.Text, 10, 64); err == nil {
					if thr := extractThresholdBps(ruleMeta.Expression); thr > 0 {
						diff := actualBps - thr
						if diff > 0 {
							line += fmt.Sprintf("（规则阈值 %s，超出 %s / %d bps）", formatExactBps(thr), formatExactBps(diff), diff)
						} else {
							line += fmt.Sprintf("（规则阈值 %s，距上限 %s / %d bps）", formatExactBps(thr), formatExactBps(-diff), -diff)
						}
					}
				}
			}
			lines = append(lines, line)
		}
	}
	if len(evidence) > 0 {
		lines = append(lines, "关联与证据引用："+strings.Join(evidence, "、"))
	}
	status := "pass"
	if curMatched != nil && *curMatched {
		status = "violation"
	}
	return &RuleExplanation{
		Simulated:   simulated,
		Stage:       stageName,
		StageLabel:  stg.Label,
		TargetID:    targetID,
		TargetLabel: targetLabel,
		RuleID:      resolvedRuleID,
		RuleName:    ruleName,
		RuleVersion: ruleVer,
		Status:      status,
		RiskOrigin:  riskOrigin,
		Answer:      strings.Join(lines, "\n"),
		Conditions:  cond,
		Evidence:    evidence,
		Warnings:    resp.Warnings,
	}, nil
}

func (svc *Service) explainFormalRule(ctx context.Context, scope Scope, targetID, ruleID string, scopeNodes []string, asOf string) (*RuleExplanation, error) {
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	at, err := BusinessTime(asOf)
	if err != nil {
		return nil, err
	}
	if at.IsZero() {
		at = time.Now().UTC().Truncate(time.Microsecond)
	}
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var data *graph
	var boundary overlay.State
	if len(scopeNodes) > 0 {
		data, _, _, err = readGraph(ctx, tx, scope.DataTenant, model, graphRead{required: scopeNodes, canvas: scopeNodes, at: at})
		if err == nil && !data.truncated {
			err = captureBoundary(ctx, tx, scope.DataTenant, model, scopeNodes, at, &boundary)
		}
	} else {
		data, err = readClosure(ctx, tx, scope.DataTenant, model, []string{targetID}, []string{targetID}, QueryRequest{Mode: "expand", MaxHops: 1, Direction: "both"}, at)
	}
	tx.Rollback()
	if err != nil {
		return nil, err
	}
	cond := basisScopeConditions(scopeNodes, at.UTC().Format(time.RFC3339Nano), "当前生效事实", false)
	rawNode, exists := data.node(targetID)
	if !exists {
		return nil, sql.ErrNoRows
	}
	if data.truncated {
		return &RuleExplanation{
			Incomplete:  true,
			Stage:       "formal",
			StageLabel:  "当前生效事实",
			TargetID:    targetID,
			TargetLabel: rawNode.Label,
			Status:      unevaluated,
			Conditions:  cond,
			Answer:      "当前查询触发扫描上限，无法核全该对象的全部关联输入，系统停止规则判定（unevaluated）。",
		}, nil
	}
	if len(scopeNodes) > 0 {
		for _, anchors := range boundary.Boundary {
			if slices.Contains(anchors, targetID) {
				return &RuleExplanation{
					Incomplete:  true,
					Stage:       "formal",
					StageLabel:  "当前生效事实",
					TargetID:    targetID,
					TargetLabel: rawNode.Label,
					Status:      unevaluated,
					Conditions:  cond,
					Answer:      fmt.Sprintf("对象 %s（%s）在当前画布外仍有关联押品或缓释关系，仅画布范围无法完整判定规则，请切换全库或将关联对象并入画布。", rawNode.Label, targetID),
				}, nil
			}
		}
	}
	bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
	if err != nil {
		return nil, err
	}
	node := svc.enrichNodeWithAdj(ctx, scope, model, bundle, data, data.adjacency(nil, "both"), rawNode)

	var chosen *NodeRuleVerdict
	for i := range node.RuleVerdicts {
		v := &node.RuleVerdicts[i]
		if v.State == "inactive_draft" || (ruleID != "" && v.RuleID != ruleID) {
			continue
		}
		if chosen == nil || (chosen.State == "pass" && v.State != "pass") || (chosen.State == "missing_evidence" && v.State == "violation") {
			chosen = v
		}
	}
	if chosen == nil {
		return &RuleExplanation{
			Stage:       "formal",
			StageLabel:  "当前生效事实",
			TargetID:    targetID,
			TargetLabel: node.Label,
			Status:      "none",
			Conditions:  cond,
			Answer:      fmt.Sprintf("对象 %s（%s · %s）当前没有匹配的已激活规则判定。", node.Label, targetID, node.EntityType),
		}, nil
	}

	var evidence []string
	for _, group := range [][]string{
		slices.Sorted(maps.Keys(chosen.basis.relations)),
		slices.Sorted(maps.Keys(chosen.basis.contracts)),
		slices.Sorted(maps.Keys(chosen.basis.evidence)),
	} {
		for _, id := range group {
			if id != "" && len(evidence) < 24 && !slices.Contains(evidence, id) {
				evidence = append(evidence, id)
			}
		}
	}

	if chosen.State == "missing_evidence" {
		var declared []string
		if bundle != nil {
			for _, r := range bundle.Rules {
				if r.Meta.ID == chosen.RuleID {
					for _, key := range r.Meta.Inputs {
						if _, ok := chosen.Inputs[key]; !ok {
							declared = append(declared, key)
						}
					}
				}
			}
		}
		missingNote := chosen.Summary
		if len(declared) > 0 {
			missingNote += "（缺失输入：" + strings.Join(declared, "、") + "）"
		}
		return &RuleExplanation{
			Stage:       "formal",
			StageLabel:  "当前生效事实",
			TargetID:    targetID,
			TargetLabel: node.Label,
			RuleID:      chosen.RuleID,
			RuleName:    chosen.Name,
			RuleVersion: chosen.Version,
			Status:      d.MissingInput,
			Conditions:  cond,
			Evidence:    evidence,
			Answer:      fmt.Sprintf("对象：%s（%s）\n规则：%s（%s · 版本 %s）\n结论：未评估（missing_input）——%s", node.Label, targetID, chosen.Name, chosen.RuleID, cmp.Or(chosen.Version, "1"), missingNote),
		}, nil
	}

	verdictText := "核验通过"
	if chosen.State == "violation" {
		verdictText = "命中违规（" + cmp.Or(chosen.Severity, "violation") + "）"
	}
	lines := []string{
		fmt.Sprintf("对象：%s（%s） · 当前生效事实", node.Label, targetID),
		fmt.Sprintf("规则：%s（%s · 版本 %s） · 结论：%s", chosen.Name, chosen.RuleID, cmp.Or(chosen.Version, "1"), verdictText),
	}
	for _, k := range slices.Sorted(maps.Keys(chosen.Inputs)) {
		if n, ok := toInt64(chosen.Inputs[k]); ok {
			line := fmt.Sprintf("输入 %s：%s", k, formatInputByKey(k, n))
			if members := chosen.basis.members[k]; len(members) > 0 {
				var parts []string
				for _, m := range members {
					parts = append(parts, fmt.Sprintf("%s=%s", m.id, formatInputByKey(k, m.value)))
				}
				line += "（来源明细：" + strings.Join(parts, "；") + "）"
			}
			lines = append(lines, line)
		} else {
			lines = append(lines, fmt.Sprintf("输入 %s：%v", k, chosen.Inputs[k]))
		}
	}
	for _, m := range node.FunctionMetrics {
		if m.State != "computed" {
			continue
		}
		if bps, ok := toInt64(m.Value); ok && strings.HasSuffix(m.OutputKey, "_bps") {
			line := fmt.Sprintf("计算指标 %s：%s", cmp.Or(m.Name, m.FunctionID), formatExactBps(bps))
			if thr := extractThresholdBps(chosen.Expression); thr > 0 {
				diff := bps - thr
				if diff > 0 {
					line += fmt.Sprintf("（规则阈值 %s，超出 %s / %d bps）", formatExactBps(thr), formatExactBps(diff), diff)
				} else {
					line += fmt.Sprintf("（规则阈值 %s，距上限 %s / %d bps）", formatExactBps(thr), formatExactBps(-diff), -diff)
				}
			}
			lines = append(lines, line)
		}
	}
	if len(evidence) > 0 {
		lines = append(lines, "关联与证据引用："+strings.Join(evidence, "、"))
	}
	return &RuleExplanation{
		Stage:       "formal",
		StageLabel:  "当前生效事实",
		TargetID:    targetID,
		TargetLabel: node.Label,
		RuleID:      chosen.RuleID,
		RuleName:    chosen.Name,
		RuleVersion: chosen.Version,
		Status:      chosen.State,
		RiskOrigin:  chosen.State,
		Answer:      strings.Join(lines, "\n"),
		Conditions:  cond,
		Evidence:    evidence,
	}, nil
}

func formatInputByKey(key string, v int64) string {
	switch {
	case strings.HasSuffix(key, "_fen"):
		return formatExactMoneyFen(v)
	case strings.HasSuffix(key, "_bps"):
		return formatExactBps(v)
	default:
		return strconv.FormatInt(v, 10)
	}
}

func extractThresholdBps(expr string) int64 {
	m := ratioThresholdRE.FindStringSubmatch(expr)
	if len(m) != 2 {
		return 0
	}
	v, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || v <= 0 {
		return 0
	}
	return v
}

type rawRelationRecord struct {
	id, relType, fromID, toID, reviewState, lifecycleState string
	fromLife, toLife, fromType, toType                     string
	effectiveFrom, effectiveTo                             string
	rawProps                                               string
}

func parseFoldedEdgeID(id string) (relType, fromID, toID string, ok bool) {
	rest := ""
	switch {
	case strings.HasPrefix(id, "rel_backed:"):
		rest = strings.TrimPrefix(id, "rel_backed:")
	case strings.HasPrefix(id, "backed:"):
		rest = strings.TrimPrefix(id, "backed:")
	default:
		return "", "", "", false
	}
	parts := strings.SplitN(rest, ":", 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", false
	}
	return parts[0], parts[1], parts[2], true
}

// VerifyLinkBasis classifies a direct relation or backing contract into one of
// five deterministic states under the caller's authorization and business clock.
func (svc *Service) VerifyLinkBasis(ctx context.Context, scope Scope, in VerifyLinkBasisRequest) (*LinkBasisExplanation, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	var scopeNodes []string
	if in.ScopeNodeIDs != nil {
		scopeNodes, err = cleanIDs(in.ScopeNodeIDs, maxSeeds)
		if err != nil {
			return nil, query.ErrInvalid
		}
	}
	asOf := strings.TrimSpace(in.AsOf)
	if in.Scenario != nil && in.Scenario.AsOf != "" && asOf == "" {
		asOf = in.Scenario.AsOf
	}
	at, err := BusinessTime(asOf)
	if err != nil {
		return nil, err
	}
	if at.IsZero() {
		at = time.Now().UTC().Truncate(time.Microsecond)
	}
	stageName := strings.TrimSpace(in.Stage)
	simulated := false
	stageLabel := "当前生效事实"
	if in.Scenario != nil {
		if in.Scenario.Mode != "simulate" {
			return nil, query.ErrInvalid
		}
		if stageName == "" {
			if in.Scenario.ActionSimulation != nil {
				stageName = scenario.Remediated
			} else {
				stageName = scenario.Shocked
			}
		}
		if stageName != scenario.Baseline && stageName != scenario.Shocked && stageName != scenario.Remediated {
			return nil, query.ErrInvalid
		}
		simulated = stageName != scenario.Baseline
		stageLabel = map[string]string{scenario.Baseline: "情景现状基线", scenario.Shocked: "假设冲击后", scenario.Remediated: "叠加拟行动后"}[stageName]
		if in.Scenario.ScopeNodeIDs != nil && len(scopeNodes) == 0 {
			scopeNodes = in.Scenario.ScopeNodeIDs
		}
	} else {
		stageName = "formal"
	}
	cond := basisScopeConditions(scopeNodes, at.UTC().Format(time.RFC3339Nano), stageLabel, simulated)
	prefix := ""
	if in.Scenario != nil {
		if simulated {
			prefix = "【试算假设阶段 · 未写入正式账本】\n"
		} else {
			prefix = "【情景现状基线 · 只读】\n"
		}
	}

	edgeID := strings.TrimSpace(in.EdgeID)
	contractID := strings.TrimSpace(in.ContractID)
	anchorID := strings.TrimSpace(in.AnchorID)
	peerID := strings.TrimSpace(in.PeerID)
	if edgeID == "" && contractID == "" && anchorID == "" {
		return nil, query.ErrInvalid
	}

	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Allow single-token identifier inputs in anchorID to match a contract or direct relation ID.
	if edgeID == "" && contractID == "" && anchorID != "" && peerID == "" {
		if _, _, _, ok := parseFoldedEdgeID(anchorID); ok {
			edgeID, anchorID = anchorID, ""
		} else {
			var relExists string
			if tx.QueryRowContext(ctx, `SELECT relation_id FROM entity_relation WHERE tenant_id=? AND relation_id=?`, scope.DataTenant, anchorID).Scan(&relExists) == nil {
				edgeID, anchorID = anchorID, ""
			}
		}
	}

	// Check if edgeID or single anchorID is actually a bridge contract entity ID.
	for _, candidate := range []string{edgeID, anchorID} {
		_, _, _, isFolded := parseFoldedEdgeID(candidate)
		if contractID != "" || candidate == "" || peerID != "" || isFolded {
			continue
		}
		var entType string
		if tx.QueryRowContext(ctx, `SELECT entity_type FROM entity WHERE tenant_id=? AND id=?`, scope.DataTenant, candidate).Scan(&entType) == nil && backingEntity(model, entType) {
			contractID = candidate
			if candidate == edgeID {
				edgeID = ""
			} else {
				anchorID = ""
			}
		}
	}

	if contractID != "" {
		return svc.verifyBackingContract(ctx, tx, scope, model, contractID, stageName, cond, prefix, simulated, scopeNodes, at, in.Scenario)
	}

	// Check folded backing edge identifier: "rel_backed:<relType>:<from>:<to>".
	if relType, fromID, toID, ok := parseFoldedEdgeID(edgeID); ok {
		return svc.verifyFoldedPair(ctx, tx, scope, model, relType, fromID, toID, stageName, cond, prefix, simulated, scopeNodes, at, in.Scenario)
	}

	// Direct relation lookup by EdgeID or by AnchorID/(PeerID).
	if edgeID == "" {
		return svc.verifyByEndpoints(ctx, tx, scope, model, anchorID, peerID, stageName, cond, prefix, simulated, scopeNodes, at, in.Scenario)
	}

	rec, found, err := readRawRelation(ctx, tx, scope.DataTenant, edgeID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	// Reject internal pointer legs of backing_object relations as direct facts.
	if isHiddenBackingLeg(model, rec.relType) {
		return nil, sql.ErrNoRows
	}
	return svc.evaluateDirectRelationBasis(ctx, tx, scope, model, rec, stageName, cond, prefix, simulated, scopeNodes, at, in.Scenario)
}

func isHiddenBackingLeg(model *schema.OntologyModel, relType string) bool {
	return slices.ContainsFunc(model.Relations, func(r schema.RelationDef) bool {
		return r.Mapping != nil && r.Mapping.Mode == "backing_object" &&
			(r.Mapping.SourceLink == relType || r.Mapping.TargetLink == relType)
	})
}

func readRawRelation(ctx context.Context, tx *sqlutil.Tx, tenant, id string) (rawRelationRecord, bool, error) {
	var r rawRelationRecord
	err := tx.QueryRowContext(ctx, `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,
 COALESCE(rel.review_state,''),COALESCE(rel.lifecycle_state,''),
 COALESCE(CAST(rel.effective_from AS TEXT),''),COALESCE(CAST(rel.effective_to AS TEXT),''),
 COALESCE(CAST(rel.properties AS TEXT),'{}'),
 COALESCE(src.lifecycle_state,''),COALESCE(dst.lifecycle_state,''),
 COALESCE(src.entity_type,''),COALESCE(dst.entity_type,'')
 FROM entity_relation rel
 LEFT JOIN entity src ON src.tenant_id=rel.tenant_id AND src.id=rel.from_entity_id
 LEFT JOIN entity dst ON dst.tenant_id=rel.tenant_id AND dst.id=rel.to_entity_id
 WHERE rel.tenant_id=? AND rel.relation_id=?`, tenant, id).Scan(
		&r.id, &r.relType, &r.fromID, &r.toID, &r.reviewState, &r.lifecycleState,
		&r.effectiveFrom, &r.effectiveTo, &r.rawProps,
		&r.fromLife, &r.toLife, &r.fromType, &r.toType,
	)
	if err == sql.ErrNoRows {
		return r, false, nil
	}
	return r, err == nil, err
}

func checkRawRelationEligibility(r rawRelationRecord, at time.Time) (bool, string) {
	if r.fromLife != "active" || r.toLife != "active" {
		return false, fmt.Sprintf("关联端点（%s → %s）存在非在用主体，不进入业务计算", r.fromID, r.toID)
	}
	if r.lifecycleState != "active" {
		return false, fmt.Sprintf("关系生命周期状态为 %s（非 active），未计入", cmp.Or(r.lifecycleState, "unknown"))
	}
	if r.reviewState != "approved" {
		return false, fmt.Sprintf("关系审核状态为 %s（需经复核为 approved 后才计入业务计算）", cmp.Or(r.reviewState, "pending"))
	}
	start := operational.ParseStoredTimestamp(r.effectiveFrom)
	if start.IsZero() {
		return false, "关系缺少有效的生效起始时间（effective_from），未计入"
	}
	if at.Before(start) {
		return false, fmt.Sprintf("关系生效时间为 %s，晚于本次业务时点 %s，当前未生效", start.UTC().Format(time.RFC3339), at.UTC().Format(time.RFC3339))
	}
	if r.effectiveTo != "" {
		end := operational.ParseStoredTimestamp(r.effectiveTo)
		if end.IsZero() || !end.After(start) {
			return false, "关系有效区间异常，未计入"
		}
		if !at.Before(end) {
			return false, fmt.Sprintf("关系已于 %s 到期或受控解除（满足左闭右开区间截止），在时点 %s 不再计入", end.UTC().Format(time.RFC3339), at.UTC().Format(time.RFC3339))
		}
	}
	return true, ""
}

func (svc *Service) evaluateDirectRelationBasis(
	ctx context.Context,
	tx *sqlutil.Tx,
	scope Scope,
	model *schema.OntologyModel,
	rec rawRelationRecord,
	stageName, cond, prefix string,
	simulated bool,
	scopeNodes []string,
	at time.Time,
	simReq *QueryRequest,
) (*LinkBasisExplanation, error) {
	if ok, reason := checkRawRelationEligibility(rec, at); !ok {
		tx.Rollback()
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Stage:      stageName,
			Category:   LinkBasisIneligible,
			EdgeID:     rec.id,
			Conditions: cond,
			Answer:     fmt.Sprintf("%s关系 %s（%s：%s → %s）结论：未计入（ineligible）。\n原因：%s。", prefix, rec.id, relationLabel(model, rec.relType), rec.fromID, rec.toID, reason),
		}, nil
	}

	// Fetch visible evidence references via OAG authorized reader.
	var evidence []string
	evidence = append(evidence, rec.id)
	rows, err := query.ReadRelations(ctx, tx, query.RelationPlan{
		Tenant:    scope.DataTenant,
		Catalog:   oag.GraphCatalog(model, scope.DataTenant, nil),
		Limit:     1,
		Evidence:  true,
		Selection: query.RelationSelection{At: at, Direction: "both", RelationIDs: []string{rec.id}},
	})
	if err == nil && len(rows) == 1 {
		for _, ev := range rows[0].Evidence {
			evRef := strconv.FormatInt(ev.ID, 10)
			if !slices.Contains(evidence, evRef) {
				evidence = append(evidence, evRef)
			}
		}
	}

	// Check parallel direct relations between the same pair at `at`.
	var candidateIDs []string
	pRows, err := tx.QueryContext(ctx, `SELECT relation_id FROM entity_relation rel
 WHERE rel.tenant_id=? AND rel.relation_type=? AND rel.from_entity_id=? AND rel.to_entity_id=?
 AND rel.lifecycle_state='active' AND rel.review_state='approved' ORDER BY rel.relation_id`, scope.DataTenant, rec.relType, rec.fromID, rec.toID)
	if err != nil {
		return nil, err
	}
	for pRows.Next() {
		var pid string
		if err := pRows.Scan(&pid); err != nil {
			pRows.Close()
			return nil, err
		}
		candidateIDs = append(candidateIDs, pid)
	}
	if err := pRows.Err(); err != nil {
		pRows.Close()
		return nil, err
	}
	pRows.Close()
	var parallelIDs []string
	for _, pid := range candidateIDs {
		if pRec, ok, _ := readRawRelation(ctx, tx, scope.DataTenant, pid); ok {
			if elig, _ := checkRawRelationEligibility(pRec, at); elig {
				parallelIDs = append(parallelIDs, pid)
			}
		}
	}
	tx.Rollback()

	if len(scopeNodes) > 0 && (!slices.Contains(scopeNodes, rec.fromID) || !slices.Contains(scopeNodes, rec.toID)) {
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Incomplete: true,
			Stage:      stageName,
			Category:   LinkBasisUnverifiable,
			EdgeID:     rec.id,
			Conditions: cond,
			Evidence:   evidence,
			Answer:     fmt.Sprintf("%s关系 %s（%s → %s）存在不在当前画布内的端点，仅画布范围无法查证其完整计算贡献（unverifiable_incomplete）。", prefix, rec.id, rec.fromID, rec.toID),
		}, nil
	}

	if simReq != nil {
		reqCopy := *simReq
		if reqCopy.AsOf == "" {
			reqCopy.AsOf = at.UTC().Format(time.RFC3339Nano)
		}
		if reqCopy.ScopeNodeIDs == nil && len(scopeNodes) > 0 {
			reqCopy.ScopeNodeIDs = scopeNodes
		}
		resp, err := svc.Query(ctx, scope, reqCopy)
		if err != nil {
			return nil, err
		}
		if simulated && slices.Contains(reqCopy.DisabledEdgeIDs, rec.id) {
			return &LinkBasisExplanation{
				Simulated:  true,
				Stage:      stageName,
				Category:   LinkBasisExcludedByAssumption,
				EdgeID:     rec.id,
				Conditions: cond,
				Evidence:   evidence,
				Warnings:   resp.Warnings,
				Answer:     fmt.Sprintf("%s关系 %s（%s：%s → %s）结论：因本次试算假设被移出（excluded_by_assumption）。\n说明：该直接关系已在情景假设中排除，不参与当前阶段的环路与规则计算；权威账本中该关系仍保持有效。", prefix, rec.id, relationLabel(model, rec.relType), rec.fromID, rec.toID),
			}, nil
		}
		if resp.DependencyIncomplete || resp.Simulation == nil || resp.Simulation.State == unevaluated {
			return &LinkBasisExplanation{
				Simulated:  simulated,
				Incomplete: true,
				Stage:      stageName,
				Category:   LinkBasisUnverifiable,
				EdgeID:     rec.id,
				Conditions: cond,
				Evidence:   evidence,
				Warnings:   resp.Warnings,
				Answer:     fmt.Sprintf("%s本次推演范围依赖未读全或发生截断，无法查证关系 %s 的完整计算贡献（unverifiable_incomplete）。", prefix, rec.id),
			}, nil
		}
	}

	// Neighbor-property aggregation deduplicates multiple parallel direct edges between the same endpoints.
	isMitigation := model.GraphReasoning != nil && slices.ContainsFunc(model.GraphReasoning.Presets, func(p schema.GraphReasoningPreset) bool {
		return p.Finance != nil && p.Finance.MitigationRelation == rec.relType
	})
	if isMitigation && len(parallelIDs) > 1 && parallelIDs[0] != rec.id {
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Stage:      stageName,
			Category:   LinkBasisDeduplicated,
			EdgeID:     rec.id,
			Conditions: cond,
			Evidence:   evidence,
			Answer:     fmt.Sprintf("%s关系 %s（%s：%s → %s）结论：同主体聚合去重（deduplicated）。\n说明：同一对主体下已由平行关系 %s 代表押品/主体属性计入一次，对象级属性不重复累加；本关系及证据引用仍完整保留在推导溯源集合中。", prefix, rec.id, relationLabel(model, rec.relType), rec.fromID, rec.toID, parallelIDs[0]),
		}, nil
	}

	amountNote := extractRawAmountNote(rec.rawProps)
	return &LinkBasisExplanation{
		Simulated:  simulated,
		Stage:      stageName,
		Category:   LinkBasisIncluded,
		EdgeID:     rec.id,
		Conditions: cond,
		Evidence:   evidence,
		Answer:     fmt.Sprintf("%s关系 %s（%s：%s → %s%s）结论：已核准有效并计入（included）。\n依据引用：%s（原件查阅需在授权页面打开）。", prefix, rec.id, relationLabel(model, rec.relType), rec.fromID, rec.toID, amountNote, strings.Join(evidence, "、")),
	}, nil
}

func (svc *Service) verifyBackingContract(
	ctx context.Context,
	tx *sqlutil.Tx,
	scope Scope,
	model *schema.OntologyModel,
	contractID, stageName, cond, prefix string,
	simulated bool,
	scopeNodes []string,
	at time.Time,
	simReq *QueryRequest,
) (*LinkBasisExplanation, error) {
	var entType, life, bizState, expires string
	var rawProps []byte
	err := tx.QueryRowContext(ctx, `SELECT entity_type,COALESCE(lifecycle_state,''),props,COALESCE(business_state,''),COALESCE(CAST(expires_at AS TEXT),'')
 FROM entity WHERE tenant_id=? AND id=?`, scope.DataTenant, contractID).Scan(&entType, &life, &rawProps, &bizState, &expires)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	var relDef *schema.RelationDef
	for i := range model.Relations {
		r := &model.Relations[i]
		if r.Mapping != nil && r.Mapping.Mode == "backing_object" && r.Mapping.BridgeEntity == entType {
			relDef = r
			break
		}
	}
	if relDef == nil {
		return nil, sql.ErrNoRows
	}
	if life != "active" {
		tx.Rollback()
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Stage:      stageName,
			Category:   LinkBasisIneligible,
			ContractID: contractID,
			Conditions: cond,
			Answer:     fmt.Sprintf("%s承载合同 %s 生命周期状态为 %s（非 active），结论：未计入（ineligible）。", prefix, contractID, cmp.Or(life, "inactive")),
		}, nil
	}
	def := model.EntityTypes[entType]
	props, err := backingProperties(def, rawProps, bizState, expires)
	if err != nil {
		return nil, err
	}
	active, err := backingActive(def, props, at)
	if err != nil {
		return nil, err
	}
	if !active {
		tx.Rollback()
		st, _ := props["business_state"].(string)
		exp, _ := props["effective_to"].(string)
		if exp == "" {
			exp, _ = props["expires_at"].(string)
		}
		reason := fmt.Sprintf("合同业务状态为 %s 或在时点 %s 已不在有效期内", cmp.Or(st, "已失效"), at.UTC().Format(time.RFC3339))
		if exp != "" {
			reason = fmt.Sprintf("合同已于 %s 截止/解除（状态 %s），在时点 %s 不再计入", exp, cmp.Or(st, "terminated"), at.UTC().Format(time.RFC3339))
		}
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Stage:      stageName,
			Category:   LinkBasisIneligible,
			ContractID: contractID,
			Conditions: cond,
			Answer:     fmt.Sprintf("%s承载合同 %s 结论：未计入（ineligible）。\n原因：%s。", prefix, contractID, reason),
		}, nil
	}

	// Read pointer legs from contractID.
	var srcLegID, dstLegID string
	_ = tx.QueryRowContext(ctx, `SELECT relation_id FROM entity_relation WHERE tenant_id=? AND from_entity_id=? AND relation_type=? ORDER BY relation_id LIMIT 1`, scope.DataTenant, contractID, relDef.Mapping.SourceLink).Scan(&srcLegID)
	_ = tx.QueryRowContext(ctx, `SELECT relation_id FROM entity_relation WHERE tenant_id=? AND from_entity_id=? AND relation_type=? ORDER BY relation_id LIMIT 1`, scope.DataTenant, contractID, relDef.Mapping.TargetLink).Scan(&dstLegID)
	if srcLegID == "" || dstLegID == "" {
		tx.Rollback()
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Stage:      stageName,
			Category:   LinkBasisIneligible,
			ContractID: contractID,
			Conditions: cond,
			Answer:     fmt.Sprintf("%s承载合同 %s 缺少完整的两端关联记录，结论：未计入（ineligible）。", prefix, contractID),
		}, nil
	}
	srcRec, _, err := readRawRelation(ctx, tx, scope.DataTenant, srcLegID)
	if err != nil {
		return nil, err
	}
	dstRec, _, err := readRawRelation(ctx, tx, scope.DataTenant, dstLegID)
	if err != nil {
		return nil, err
	}
	for _, leg := range []rawRelationRecord{srcRec, dstRec} {
		if ok, reason := checkRawRelationEligibility(leg, at); !ok {
			tx.Rollback()
			return &LinkBasisExplanation{
				Simulated:  simulated,
				Stage:      stageName,
				Category:   LinkBasisIneligible,
				ContractID: contractID,
				Conditions: cond,
				Answer:     fmt.Sprintf("%s承载合同 %s 结论：未计入（ineligible）。\n原因：连接关系 %s %s。", prefix, contractID, leg.id, reason),
			}, nil
		}
	}
	fromID, toID := srcRec.toID, dstRec.toID
	state, _, err := loadBacking(ctx, tx, scope.DataTenant, model, []string{fromID, toID}, false, at)
	tx.Rollback()
	if err != nil {
		return nil, err
	}
	folded, err := foldBacking(state, model, at)
	if err != nil {
		return nil, err
	}

	evidence := []string{contractID, srcLegID, dstLegID}
	for _, lid := range []string{srcLegID, dstLegID} {
		for _, ev := range state.LinkEvidence[lid] {
			evStr := strconv.FormatInt(ev, 10)
			if !slices.Contains(evidence, evStr) {
				evidence = append(evidence, evStr)
			}
		}
	}

	if len(scopeNodes) > 0 && (!slices.Contains(scopeNodes, fromID) || !slices.Contains(scopeNodes, toID)) {
		return &LinkBasisExplanation{
			Simulated:  simulated,
			Incomplete: true,
			Stage:      stageName,
			Category:   LinkBasisUnverifiable,
			ContractID: contractID,
			Conditions: cond,
			Evidence:   evidence,
			Answer:     fmt.Sprintf("%s承载合同 %s（%s → %s）存在不在当前画布内的端点，仅画布范围无法查证其完整计算贡献（unverifiable_incomplete）。", prefix, contractID, fromID, toID),
		}, nil
	}

	if simReq != nil {
		reqCopy := *simReq
		if reqCopy.AsOf == "" {
			reqCopy.AsOf = at.UTC().Format(time.RFC3339Nano)
		}
		if reqCopy.ScopeNodeIDs == nil && len(scopeNodes) > 0 {
			reqCopy.ScopeNodeIDs = scopeNodes
		}
		resp, err := svc.Query(ctx, scope, reqCopy)
		if err != nil {
			return nil, err
		}
		if simulated && slices.Contains(reqCopy.ExcludedBackingIDs, contractID) {
			remNote := "它是该对主体的最后一份有效合同，排除后对应逻辑关系在本次试算中已移除。"
			for _, e := range resp.Graph.Edges {
				if e.RelationType == relDef.Type && e.From == fromID && e.To == toID && len(e.BackingSources) > 0 {
					var remIDs []string
					for _, s := range e.BackingSources {
						remIDs = append(remIDs, s.ContractID)
					}
					remNote = fmt.Sprintf("同对主体下其余 %d 份平行合同（%s）继续生效%s。", len(remIDs), strings.Join(remIDs, "、"), formatFoldedEdgeAmount(e.Properties))
					break
				}
			}
			return &LinkBasisExplanation{
				Simulated:  true,
				Stage:      stageName,
				Category:   LinkBasisExcludedByAssumption,
				ContractID: contractID,
				Conditions: cond,
				Evidence:   evidence,
				Warnings:   resp.Warnings,
				Answer:     fmt.Sprintf("%s承载合同 %s（%s：%s → %s）结论：因本次试算假设被排除（excluded_by_assumption）。\n说明：%s", prefix, contractID, relationLabel(model, relDef.Type), fromID, toID, remNote),
			}, nil
		}
		if resp.DependencyIncomplete || resp.Simulation == nil || resp.Simulation.State == unevaluated {
			return &LinkBasisExplanation{
				Simulated:  simulated,
				Incomplete: true,
				Stage:      stageName,
				Category:   LinkBasisUnverifiable,
				ContractID: contractID,
				Conditions: cond,
				Evidence:   evidence,
				Warnings:   resp.Warnings,
				Answer:     fmt.Sprintf("%s本次推演范围依赖未读全或发生截断，无法查证承载合同 %s 的完整计算贡献（unverifiable_incomplete）。", prefix, contractID),
			}, nil
		}
	}

	var edgeSummary string
	var foldedEdgeID string
	for _, e := range folded {
		if e.RelationType == relDef.Type && e.From == fromID && e.To == toID {
			foldedEdgeID = e.ID
			edgeSummary = fmt.Sprintf("，归入逻辑边 %s（共 %d 份有效合同%s）", e.ID, len(e.BackingSources), formatFoldedEdgeAmount(e.Properties))
			break
		}
	}
	contractAmt := formatFoldedEdgeAmount(props)
	return &LinkBasisExplanation{
		Simulated:  simulated,
		Stage:      stageName,
		Category:   LinkBasisIncluded,
		EdgeID:     foldedEdgeID,
		ContractID: contractID,
		Conditions: cond,
		Evidence:   evidence,
		Answer:     fmt.Sprintf("%s承载合同 %s（%s：%s → %s%s）结论：已计入（included）%s。\n依据引用：%s。", prefix, contractID, relationLabel(model, relDef.Type), fromID, toID, contractAmt, edgeSummary, strings.Join(evidence, "、")),
	}, nil
}

func (svc *Service) verifyFoldedPair(
	ctx context.Context,
	tx *sqlutil.Tx,
	scope Scope,
	model *schema.OntologyModel,
	relType, fromID, toID, stageName, cond, prefix string,
	simulated bool,
	scopeNodes []string,
	at time.Time,
	simReq *QueryRequest,
) (*LinkBasisExplanation, error) {
	state, _, err := loadBacking(ctx, tx, scope.DataTenant, model, []string{fromID, toID}, false, at)
	if err != nil {
		return nil, err
	}
	folded, err := foldBacking(state, model, at)
	if err != nil {
		return nil, err
	}
	for _, e := range folded {
		if e.RelationType == relType && e.From == fromID && e.To == toID {
			if len(e.BackingSources) > 1 {
				tx.Rollback()
				var cids []string
				for _, s := range e.BackingSources {
					cids = append(cids, s.ContractID)
				}
				return &LinkBasisExplanation{
					Simulated:          simulated,
					NeedsClarification: true,
					Stage:              stageName,
					EdgeID:             e.ID,
					Candidates:         cids,
					Conditions:         cond,
					Answer:             fmt.Sprintf("%s%s → %s 的「%s」由 %d 份有效承载合同组成（%s），请指明要核查的具体合同编号。", prefix, fromID, toID, relationLabel(model, relType), len(cids), strings.Join(cids, "、")),
				}, nil
			}
			if len(e.BackingSources) == 1 {
				return svc.verifyBackingContract(ctx, tx, scope, model, e.BackingSources[0].ContractID, stageName, cond, prefix, simulated, scopeNodes, at, simReq)
			}
		}
	}
	return nil, sql.ErrNoRows
}

func (svc *Service) verifyByEndpoints(
	ctx context.Context,
	tx *sqlutil.Tx,
	scope Scope,
	model *schema.OntologyModel,
	anchorID, peerID, stageName, cond, prefix string,
	simulated bool,
	scopeNodes []string,
	at time.Time,
	simReq *QueryRequest,
) (*LinkBasisExplanation, error) {
	// Check folded backing links touching anchorID/(peerID) first.
	ids := []string{anchorID}
	incident := true
	if peerID != "" {
		ids = []string{anchorID, peerID}
		incident = false
	}
	state, hide, err := loadBacking(ctx, tx, scope.DataTenant, model, ids, incident, at)
	if err != nil {
		return nil, err
	}
	folded, err := foldBacking(state, model, at)
	if err != nil {
		return nil, err
	}
	var contractCandidates []string
	for _, e := range folded {
		if peerID != "" && !((e.From == anchorID && e.To == peerID) || (e.From == peerID && e.To == anchorID)) {
			continue
		}
		for _, s := range e.BackingSources {
			if !slices.Contains(contractCandidates, s.ContractID) {
				contractCandidates = append(contractCandidates, s.ContractID)
			}
		}
	}

	// Also check direct relations (including pending/expired so ineligible edges can be explained!).
	var rows *sql.Rows
	if peerID != "" {
		rows, err = tx.QueryContext(ctx, `SELECT relation_id,relation_type FROM entity_relation
 WHERE tenant_id=? AND ((from_entity_id=? AND to_entity_id=?) OR (from_entity_id=? AND to_entity_id=?))
 ORDER BY relation_id LIMIT 20`, scope.DataTenant, anchorID, peerID, peerID, anchorID)
	} else {
		rows, err = tx.QueryContext(ctx, `SELECT relation_id,relation_type FROM entity_relation
 WHERE tenant_id=? AND (from_entity_id=? OR to_entity_id=?)
 ORDER BY relation_id LIMIT 20`, scope.DataTenant, anchorID, anchorID)
	}
	if err != nil {
		return nil, err
	}
	var directCandidates []string
	for rows.Next() {
		var rid, rtype string
		if err := rows.Scan(&rid, &rtype); err != nil {
			rows.Close()
			return nil, err
		}
		if !slices.Contains(hide, rtype) && !isHiddenBackingLeg(model, rtype) {
			directCandidates = append(directCandidates, rid)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	total := len(contractCandidates) + len(directCandidates)
	if total == 0 {
		return nil, sql.ErrNoRows
	}
	if total > 1 {
		tx.Rollback()
		all := append(slices.Clone(contractCandidates), directCandidates...)
		return &LinkBasisExplanation{
			Simulated:          simulated,
			NeedsClarification: true,
			Stage:              stageName,
			Candidates:         all,
			Conditions:         cond,
			Answer:             fmt.Sprintf("%s匹配到 %d 条关联记录或承载合同（%s），请指明要核查的具体关系或合同编号。", prefix, len(all), strings.Join(all[:min(len(all), 6)], "、")),
		}, nil
	}
	if len(contractCandidates) == 1 {
		return svc.verifyBackingContract(ctx, tx, scope, model, contractCandidates[0], stageName, cond, prefix, simulated, scopeNodes, at, simReq)
	}
	rec, found, err := readRawRelation(ctx, tx, scope.DataTenant, directCandidates[0])
	if err != nil || !found {
		return nil, sql.ErrNoRows
	}
	return svc.evaluateDirectRelationBasis(ctx, tx, scope, model, rec, stageName, cond, prefix, simulated, scopeNodes, at, simReq)
}

func relationLabel(model *schema.OntologyModel, relType string) string {
	for _, r := range model.Relations {
		if r.Type == relType {
			return cmp.Or(r.Alias, r.Type)
		}
	}
	return relType
}

func extractRawAmountNote(rawProps string) string {
	props, err := scalars(sql.NullString{Valid: true, String: rawProps})
	if err != nil {
		return ""
	}
	return formatFoldedEdgeAmount(props)
}

func formatFoldedEdgeAmount(props map[string]any) string {
	for _, key := range slices.Sorted(maps.Keys(props)) {
		if strings.HasSuffix(key, "_fen") {
			if n, ok := toInt64(props[key]); ok {
				return " · 金额 " + formatExactMoneyFen(n)
			}
		}
	}
	return ""
}
