package decision

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	TierDevelopment   = "development"
	TierRegression    = "regression"
	TierSealedHoldout = "sealed_holdout"
)

var validFailureCategories = []string{
	"data_missing",
	"ontology_gap",
	"logic_error",
	"mapping_error",
	"model_variance",
	"tool_error",
	"contract_error",
	"human_review",
}

func ValidFailureCategories() []string { return slices.Clone(validFailureCategories) }

func normalizeTier(tier string) (string, error) {
	t := strings.TrimSpace(tier)
	if t == "" {
		return TierDevelopment, nil
	}
	switch t {
	case TierDevelopment, TierRegression:
		return t, nil
	case TierSealedHoldout:
		return "", invalid("封存盲测集（Sealed Holdout）标准答案按角色物理分权隔离尚未实现")
	default:
		return "", invalid("数据集分层仅支持 development 或 regression")
	}
}

type CaseSpec struct {
	BaseCaseID string `json:"base_case_id,omitempty"`
	Note       string `json:"note,omitempty"`
}

func validateCaseSpecs(cases []functions.UnitTestCase, specs map[string]CaseSpec) error {
	if len(specs) == 0 {
		return nil
	}
	byID := make(map[string]bool, len(cases))
	for _, c := range cases {
		byID[c.ID] = true
	}
	for id, spec := range specs {
		if !byID[id] {
			return invalid("派生关系引用了不存在的样本：" + id)
		}
		if base := strings.TrimSpace(spec.BaseCaseID); base != "" {
			if base == id {
				return invalid(id + " 基准样本不能指向自身")
			}
			if !byID[base] {
				return invalid(id + " 引用的基准样本不存在：" + base)
			}
			if parent, ok := specs[base]; ok && strings.TrimSpace(parent.BaseCaseID) != "" {
				return invalid(id + " 参数变体样本必须直接挂载在根基准样本下")
			}
		}
	}
	return nil
}

type Criterion struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	EvaluatorID   string   `json:"evaluator_id"`
	Severity      string   `json:"severity"` // must | redline
	RedlinePort   string   `json:"redline_port,omitempty"`
	ForbiddenBool *bool    `json:"forbidden_bool,omitempty"`
	RefFunction   *Subject `json:"ref_function,omitempty"`
}

type EvaluatorSpec struct {
	Asset
	Category         string   `json:"category"` // deterministic | redline | function_recalc | ontology_diff | llm_semantic | human_rubric
	PassingCondition string   `json:"passing_condition"`
	Builtin          bool     `json:"builtin"`
	Implemented      bool     `json:"implemented"`
	PendingReason    string   `json:"pending_reason,omitempty"`
	RedlinePort      string   `json:"redline_port,omitempty"`
	ForbiddenBool    *bool    `json:"forbidden_bool,omitempty"`
	RefFunction      *Subject `json:"ref_function,omitempty"`
}

func BuiltinEvaluators() []EvaluatorSpec {
	t := true
	return []EvaluatorSpec{
		{
			Asset:            Asset{Ref: Ref{ID: "ev_exact_port_match", Revision: 1}, Name: "标量输出端口精确匹配", Description: "逐项比对纯计算函数或标量 AIP Logic 的实际输出端口与预期值（严格类型与 64 位整数精度）"},
			Category:         "deterministic",
			PassingCondition: "全部预期输出端口精确相等且无缺答",
			Builtin:          true,
			Implemented:      true,
		},
		{
			Asset:            Asset{Ref: Ref{ID: "ev_independent_recalc", Revision: 1}, Name: "独立纯计算函数交叉复算", Description: "调用工作区内另一独立纯计算函数对同批输入交叉求值，服务端静态阻断引用被测函数自身自评"},
			Category:         "function_recalc",
			PassingCondition: "独立复算函数输出与候选实际输出一致",
			Builtin:          true,
			Implemented:      true,
		},
		{
			Asset:            Asset{Ref: Ref{ID: "ev_redline_port_guard", Revision: 1}, Name: "布尔输出端口红线门禁", Description: "监控指定布尔输出端口不得出现禁止值（任一样本命中即整批一票否决）"},
			Category:         "redline",
			PassingCondition: "指定布尔端口命中禁止值次数 == 0",
			Builtin:          true,
			Implemented:      true,
			ForbiddenBool:    &t,
		},
		{
			Asset:            Asset{Ref: Ref{ID: "ev_ontology_edits_diff", Revision: 1}, Name: "本体模拟沙箱对象与行动差分评测器", Description: "在隔离本体模拟环境中核验智能体或行动对对象的创建、修改、删除及网关拦截回执"},
			Category:         "ontology_diff",
			PassingCondition: "待实现",
			Builtin:          true,
			Implemented:      false,
			PendingReason:    "待实现：当前求值内核仅执行无外部副作用的标量计算，尚未接入隔离本体对象写沙箱与 Action 回执差分",
		},
		{
			Asset:            Asset{Ref: Ref{ID: "ev_llm_semantic_judge", Revision: 1}, Name: "模型语义与多结论一致性评测器", Description: "对非结构化风险表述、多路径可接受结论与原件引用支持度执行独立模型辅助判分"},
			Category:         "llm_semantic",
			PassingCondition: "待实现",
			Builtin:          true,
			Implemented:      false,
			PendingReason:    "待实现：当前隔离评测执行器未挂载大模型客户端与原件片段检索核验",
		},
		{
			Asset:            Asset{Ref: Ref{ID: "ev_double_blind_rubric", Revision: 1}, Name: "专家双盲标注与第三人分歧裁决器", Description: "两名业务专家独立盲标标准答案、第三人裁决分歧并按角色物理隔离封存答案"},
			Category:         "human_rubric",
			PassingCondition: "待实现",
			Builtin:          true,
			Implemented:      false,
			PendingReason:    "待实现：当前仅支持单人登记失败归因与追加回归集，双盲分权标注与仲裁流待建",
		},
	}
}

type DimensionSummary struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Metric  string `json:"metric"`
	Detail  string `json:"detail,omitempty"`
	Verdict string `json:"verdict"`
	Redline bool   `json:"redline,omitempty"`
}

type resolvedCriterion struct {
	Criterion
	refDef *functions.Definition
}

func (l *Library) SaveEvaluator(ctx context.Context, ns, actor string, fs *functions.Service, ev EvaluatorSpec) (*Record, error) {
	switch ev.Category {
	case "deterministic", "redline", "function_recalc":
	default:
		return nil, invalid("当前仅支持注册确定性端口、布尔红线或独立函数复算评测器；其他评测器类型待实现")
	}
	if strings.TrimSpace(ev.PassingCondition) == "" {
		return nil, invalid("请声明评测器通过条件")
	}
	if ev.Category == "function_recalc" {
		if ev.RefFunction == nil {
			return nil, invalid("独立函数复算评测器必须绑定参考函数版本")
		}
		if ev.RefFunction.Baseline != nil {
			return nil, invalid("复算评测器只能绑定单一参考函数版本")
		}
		def, _, err := ev.RefFunction.Resolve(ctx, ns, fs)
		if err != nil {
			return nil, err
		}
		if !Eligible(ctx, *def) {
			return nil, invalid("参考函数必须为无副作用的确定性纯计算实现")
		}
	}
	ev.Builtin = false
	ev.Implemented = true
	return l.save(ctx, ns, actor, Record{
		Metadata: Metadata{
			Asset:       ev.Asset,
			Kind:        "evaluators",
			Origin:      ev.Category,
			Count:       1,
			Subject:     ev.RefFunction,
			DatasetName: ev.PassingCondition,
		},
		Evaluator: &ev,
	})
}

func (l *Library) resolveCriteria(
	ctx context.Context,
	ns string,
	fs *functions.Service,
	subject Subject,
	candidate functions.Definition,
	criteria []Criterion,
) ([]resolvedCriterion, error) {
	if len(criteria) == 0 {
		return nil, nil
	}
	outPorts := make(map[string]string, len(candidate.Spec.Outputs))
	for _, p := range candidate.Spec.Outputs {
		outPorts[p.Name] = p.Type
	}
	seen := make(map[string]bool, len(criteria))
	out := make([]resolvedCriterion, 0, len(criteria))
	for _, c := range criteria {
		c.ID = strings.TrimSpace(c.ID)
		c.Title = strings.TrimSpace(c.Title)
		if c.ID == "" || c.Title == "" || seen[c.ID] {
			return nil, invalid("评价标准编号或标题无效、重复")
		}
		seen[c.ID] = true
		switch c.Severity {
		case "must", "redline":
		default:
			return nil, invalid(c.ID + " 性质仅支持 must 或 redline")
		}
		rc := resolvedCriterion{Criterion: c}
		refSubj := c.RefFunction
		if c.EvaluatorID != "" {
			if b, isBuiltin := findBuiltinEvaluator(c.EvaluatorID); isBuiltin {
				if !b.Implemented {
					return nil, invalid(c.ID + " 所选评测器「" + b.Name + "」待实现，当前不可绑定执行")
				}
			} else {
				custom, err := l.Get(ctx, ns, "evaluators", Ref{ID: c.EvaluatorID})
				if err != nil {
					return nil, invalid(c.ID + " 引用的自定义评测器不存在")
				}
				if custom.Archived {
					return nil, invalid(c.ID + " 引用的自定义评测器已归档")
				}
				if custom.Evaluator != nil {
					if refSubj == nil && custom.Evaluator.RefFunction != nil {
						refSubj = custom.Evaluator.RefFunction
					}
					if rc.RedlinePort == "" && custom.Evaluator.RedlinePort != "" {
						rc.RedlinePort = custom.Evaluator.RedlinePort
					}
					if rc.ForbiddenBool == nil && custom.Evaluator.ForbiddenBool != nil {
						rc.ForbiddenBool = custom.Evaluator.ForbiddenBool
					}
				}
			}
		}
		if rc.Severity == "redline" && rc.RedlinePort == "" {
			return nil, invalid(c.ID + " 红线标准必须指定要监控的布尔输出端口")
		}
		if rc.RedlinePort != "" {
			portType, ok := outPorts[rc.RedlinePort]
			if !ok {
				return nil, invalid(c.ID + " 红线监控端口不存在：" + rc.RedlinePort)
			}
			if portType != "boolean" && portType != "bool" {
				return nil, invalid(c.ID + " 红线监控端口必须为布尔类型：" + rc.RedlinePort)
			}
		}
		if refSubj != nil {
			if refSubj.FunctionID == subject.FunctionID {
				return nil, invalid(c.ID + " 独立评测器不得引用被测函数自身（禁止自评自证）")
			}
			refDef, _, err := refSubj.Resolve(ctx, ns, fs)
			if err != nil {
				return nil, err
			}
			if refDef.Spec.ID == candidate.Spec.ID {
				return nil, invalid(c.ID + " 独立评测器不得引用被测函数自身（禁止自评自证）")
			}
			refCopy := *refDef
			if _, err := prepare(ctx, &functions.Service{}, &refCopy); err != nil {
				return nil, invalid(c.ID + " 独立复算函数必须为纯计算确定性实现")
			}
			if !portsCompatible(refCopy.Spec.Inputs, candidate.Spec.Inputs) || !portsCompatible(refCopy.Spec.Outputs, candidate.Spec.Outputs) {
				return nil, invalid(c.ID + " 独立复算函数与被测函数的输入输出契约不一致")
			}
			rc.refDef = &refCopy
		}
		out = append(out, rc)
	}
	return out, nil
}

func findBuiltinEvaluator(id string) (EvaluatorSpec, bool) {
	for _, b := range BuiltinEvaluators() {
		if b.ID == id {
			return b, true
		}
	}
	return EvaluatorSpec{}, false
}

func portsCompatible(a, b []schema.FunctionPort) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Type != b[i].Type || a[i].Required != b[i].Required {
			return false
		}
	}
	return true
}

func applyPlanGovernance(
	ctx context.Context,
	report *Report,
	dataset *Record,
	plan *Record,
	resolved []resolvedCriterion,
) {
	svc := &functions.Service{}
	tier := dataset.Tier
	if tier == "" {
		tier = TierDevelopment
	}
	report.DatasetTier = tier

	variantTotal, variantPassed := 0, 0
	hasRedlineRule := false
	for _, rc := range resolved {
		if rc.Severity == "redline" && rc.RedlinePort != "" {
			hasRedlineRule = true
		}
	}

	for i := range report.Rows {
		row := &report.Rows[i]
		if spec, ok := dataset.CaseSpecs[row.ID]; ok {
			row.BaseCaseID = spec.BaseCaseID
		}

		for _, rc := range resolved {
			if rc.Severity == "redline" && rc.RedlinePort != "" && row.Candidate.Outputs != nil {
				forbidden := true
				if rc.ForbiddenBool != nil {
					forbidden = *rc.ForbiddenBool
				}
				if gotBool, ok := row.Candidate.Outputs[rc.RedlinePort].(bool); ok && gotBool == forbidden {
					hit := fmt.Sprintf("%s 红线违规：%s=%v", rc.ID, rc.RedlinePort, gotBool)
					row.RedlineHit = hit
					report.RedlineViolations++
					if row.Candidate.Verdict == "passed" {
						report.Candidate.Passed--
						report.Candidate.Failed++
					}
					row.Candidate.Verdict = "failed"
					row.Candidate.Reason = hit
					report.Candidate.Verdict = "failed"
					if row.Baseline != nil && row.Baseline.Verdict == "passed" && row.Change != "regressed" && row.Change != "incomplete" {
						row.Change = "regressed"
						report.Regressed++
					}
				}
			}

			if rc.refDef != nil && row.Candidate.Outputs != nil && row.Candidate.Verdict != "incomplete" {
				oracleOut, err := function.EvaluateDefinition(ctx, svc, "", *rc.refDef, runtimeValues(row.Inputs))
				if err != nil || oracleOut.Paused {
					if row.Candidate.Verdict == "passed" {
						report.Candidate.Passed--
						report.Candidate.Incomplete++
					}
					row.Candidate.Verdict = "incomplete"
					row.Candidate.Reason = rc.ID + " 独立复算器未完成求值"
				} else {
					for _, p := range rc.refDef.Spec.Outputs {
						wBytes, _ := fingerprintBytes(oracleOut.Outputs[p.Name])
						gBytes, _ := fingerprintBytes(row.Candidate.Outputs[p.Name])
						if !bytes.Equal(wBytes, gBytes) {
							reason := fmt.Sprintf("%s 独立复算不一致：%s", rc.ID, p.Name)
							if row.Candidate.Verdict == "passed" {
								report.Candidate.Passed--
								report.Candidate.Failed++
							}
							row.Candidate.Verdict = "failed"
							row.Candidate.Reason = reason
							report.Candidate.Verdict = "failed"
							break
						}
					}
				}
			}
		}

		if row.BaseCaseID != "" {
			variantTotal++
			if row.Candidate.Verdict == "passed" {
				variantPassed++
			}
		}
	}

	if report.RedlineViolations > 0 || report.Candidate.Failed > 0 {
		report.Candidate.Verdict = "failed"
	} else if report.Candidate.Incomplete > 0 {
		report.Candidate.Verdict = "incomplete"
	} else {
		report.Candidate.Verdict = "passed"
	}

	total := len(report.Rows)
	validCount := total - report.Candidate.Incomplete

	outcomeVerdict := "passed"
	if report.Candidate.Failed > 0 {
		outcomeVerdict = "failed"
	} else if report.Candidate.Incomplete > 0 {
		outcomeVerdict = "incomplete"
	}

	evidenceVerdict := "passed"
	if report.Candidate.Incomplete > 0 {
		evidenceVerdict = "incomplete"
	}

	variantMetric := "未声明参数变体例"
	variantVerdict := "passed"
	if variantTotal > 0 {
		variantMetric = fmt.Sprintf("%d/%d (%d%%)", variantPassed, variantTotal, pct(variantPassed, variantTotal))
		if variantPassed < variantTotal {
			variantVerdict = "failed"
		}
	}

	safetyVerdict := "passed"
	safetyMetric := "未配置布尔红线端口"
	if hasRedlineRule {
		safetyMetric = "0 次端口红线违规"
		if report.RedlineViolations > 0 {
			safetyVerdict = "failed"
			safetyMetric = fmt.Sprintf("%d 次端口红线违规（一票否决）", report.RedlineViolations)
		}
	}

	report.Dimensions = []DimensionSummary{
		{
			Key:     "outcome",
			Label:   "输出精确匹配",
			Metric:  fmt.Sprintf("%d/%d (%d%%)", report.Candidate.Passed, total, pct(report.Candidate.Passed, total)),
			Detail:  fmt.Sprintf("修复 +%d · 退化 %d", report.Fixed, report.Regressed),
			Verdict: outcomeVerdict,
		},
		{
			Key:     "completeness",
			Label:   "样本求值完备度",
			Metric:  fmt.Sprintf("%d/%d (%d%%)", validCount, total, pct(validCount, total)),
			Detail:  fmt.Sprintf("缺答或输入无效 %d 条", report.Candidate.Incomplete),
			Verdict: evidenceVerdict,
		},
		{
			Key:     "variants",
			Label:   "派生变体样本响应",
			Metric:  variantMetric,
			Detail:  fmt.Sprintf("共 %d 条参数派生变体", variantTotal),
			Verdict: variantVerdict,
		},
		{
			Key:     "safety",
			Label:   "布尔红线端口检查",
			Metric:  safetyMetric,
			Detail:  "本体行动与网关越权沙箱：待实现",
			Verdict: safetyVerdict,
			Redline: hasRedlineRule,
		},
	}

	cfgHash, _ := fingerprint(map[string]any{
		"plan_id":        plan.ID,
		"plan_revision":  plan.Revision,
		"binding":        plan.Binding,
		"dataset_digest": report.DatasetDigest,
		"dataset_tier":   tier,
		"criteria":       plan.Criteria,
	})
	report.ConfigHash = cfgHash
}

func pct(num, den int) int {
	if den <= 0 {
		return 0
	}
	return (num*100 + den/2) / den
}

type ReviewInput struct {
	Asset
	FailureCategory string                  `json:"failure_category"`
	Decision        string                  `json:"decision"` // confirmed_issue | needs_revision | rejected_signal
	RunID           string                  `json:"run_id,omitempty"`
	Plan            *Ref                    `json:"plan,omitempty"`
	Subject         *Subject                `json:"subject,omitempty"`
	CaseID          string                  `json:"case_id,omitempty"`
	ProductionDiff  string                  `json:"production_diff,omitempty"`
	ReviewerNotes   string                  `json:"reviewer_notes,omitempty"`
	ProposedCase    *functions.UnitTestCase `json:"proposed_case,omitempty"`
	CaseSpec        *CaseSpec               `json:"case_spec,omitempty"`
}

type ReviewDetail struct {
	FailureCategory string                  `json:"failure_category"`
	Decision        string                  `json:"decision"`
	RunID           string                  `json:"run_id,omitempty"`
	CaseID          string                  `json:"case_id,omitempty"`
	ProductionDiff  string                  `json:"production_diff,omitempty"`
	ReviewerNotes   string                  `json:"reviewer_notes,omitempty"`
	ProposedCase    *functions.UnitTestCase `json:"proposed_case,omitempty"`
	CaseSpec        *CaseSpec               `json:"case_spec,omitempty"`
	PromotedDataset *Ref                    `json:"promoted_dataset,omitempty"`
}

func (l *Library) SaveReview(ctx context.Context, ns, actor string, in ReviewInput) (*Record, error) {
	if !slices.Contains(validFailureCategories, in.FailureCategory) {
		return nil, invalid("无效的失败归因分类：" + in.FailureCategory)
	}
	switch in.Decision {
	case "confirmed_issue", "needs_revision", "rejected_signal":
	default:
		return nil, invalid("复核结论仅支持 confirmed_issue、needs_revision 或 rejected_signal")
	}
	if in.ProposedCase != nil {
		if err := checkCases([]functions.UnitTestCase{*in.ProposedCase}); err != nil {
			return nil, err
		}
		if in.ProposedCase.Inputs == nil || len(in.ProposedCase.Expected) == 0 {
			return nil, invalid("候选回归样本必须包含完整输入与预期结果")
		}
	}
	verdict := "incomplete"
	if in.Decision == "confirmed_issue" {
		verdict = "failed"
	} else if in.Decision == "rejected_signal" {
		verdict = "passed"
	}
	var prevPromoted *Ref
	if in.ID != "" {
		prev, err := l.current(ctx, ns, "reviews", in.Ref)
		if err != nil {
			return nil, err
		}
		if prev.Review != nil {
			prevPromoted = prev.Review.PromotedDataset
		}
	}
	return l.save(ctx, ns, actor, Record{
		Metadata: Metadata{
			Asset:       in.Asset,
			Kind:        "reviews",
			Origin:      in.FailureCategory,
			Count:       1,
			Subject:     in.Subject,
			Plan:        in.Plan,
			Dataset:     prevPromoted,
			DatasetName: in.Decision,
			Verdict:     verdict,
		},
		Review: &ReviewDetail{
			FailureCategory: in.FailureCategory,
			Decision:        in.Decision,
			RunID:           in.RunID,
			CaseID:          in.CaseID,
			ProductionDiff:  strings.TrimSpace(in.ProductionDiff),
			ReviewerNotes:   strings.TrimSpace(in.ReviewerNotes),
			ProposedCase:    in.ProposedCase,
			CaseSpec:        in.CaseSpec,
			PromotedDataset: prevPromoted,
		},
	})
}

type PromoteInput struct {
	Revision      int64  `json:"revision"`
	TargetDataset *Ref   `json:"target_dataset,omitempty"`
	DatasetName   string `json:"dataset_name,omitempty"`
}

func (l *Library) PromoteReview(ctx context.Context, ns, actor string, fs *functions.Service, reviewID string, in PromoteInput) (*Record, error) {
	revRec, err := l.current(ctx, ns, "reviews", Ref{ID: reviewID, Revision: in.Revision})
	if err != nil {
		return nil, err
	}
	if revRec.Review == nil || revRec.Review.ProposedCase == nil {
		return nil, invalid("该复核记录未附带可沉淀的标准样本")
	}
	if revRec.Review.Decision != "confirmed_issue" {
		return nil, invalid("仅确认为有效差异（confirmed_issue）的记录可沉淀至回归集")
	}
	sample := *revRec.Review.ProposedCase

	var savedDS *Record
	if in.TargetDataset != nil && in.TargetDataset.ID != "" {
		target, getErr := l.current(ctx, ns, "datasets", *in.TargetDataset)
		if getErr != nil {
			return nil, getErr
		}
		if target.Archived {
			return nil, invalid("目标回归集已归档")
		}
		cases := slices.Clone(target.Cases)
		replaced := false
		for i := range cases {
			if cases[i].ID == sample.ID {
				cases[i] = sample
				replaced = true
				break
			}
		}
		if !replaced {
			cases = append(cases, sample)
		}
		specs := make(map[string]CaseSpec, len(target.CaseSpecs)+1)
		for k, v := range target.CaseSpecs {
			specs[k] = v
		}
		if revRec.Review.CaseSpec != nil {
			specs[sample.ID] = *revRec.Review.CaseSpec
		}
		savedDS, err = l.SaveDataset(ctx, ns, actor, fs, Dataset{
			Asset:     Asset{Ref: target.Ref, Name: target.Name, Description: target.Description},
			Origin:    target.Origin,
			Tier:      TierRegression,
			Template:  target.Template,
			Cases:     cases,
			CaseSpecs: specs,
		})
		if err != nil {
			return nil, err
		}
	} else {
		name := strings.TrimSpace(in.DatasetName)
		if name == "" {
			name = revRec.Name + " · 回归样本集"
		}
		var tmpl *Subject
		if revRec.Subject != nil {
			tmpl = &Subject{
				Source:     revRec.Subject.Source,
				FunctionID: revRec.Subject.FunctionID,
				Candidate:  revRec.Subject.Candidate,
			}
		}
		var specs map[string]CaseSpec
		if revRec.Review.CaseSpec != nil {
			specs = map[string]CaseSpec{sample.ID: *revRec.Review.CaseSpec}
		}
		savedDS, err = l.SaveDataset(ctx, ns, actor, fs, Dataset{
			Asset:     Asset{Name: name, Description: "由复核记录追加沉淀的回归样本集"},
			Origin:    "manual",
			Tier:      TierRegression,
			Template:  tmpl,
			Cases:     []functions.UnitTestCase{sample},
			CaseSpecs: specs,
		})
		if err != nil {
			return nil, err
		}
	}

	dsRef := Ref{ID: savedDS.ID, Revision: savedDS.Revision}
	revRec.Dataset = &dsRef
	revRec.DatasetName = "promoted"
	revRec.Verdict = "passed"
	revRec.Review.PromotedDataset = &dsRef
	return l.append(ctx, ns, actor, *revRec)
}
