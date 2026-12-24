package sceneview

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type CheckEvaluator interface {
	Evaluate(ctx context.Context, namespace, actor string, option CheckOption, inputs map[string]any, persist bool) (Evaluation, error)
}
type Evaluation struct {
	Matched bool
	RunID   string
	Value   any
}
type CheckResult struct {
	ID             string         `json:"id"`
	Label          string         `json:"label"`
	Kind           string         `json:"kind"`
	Ref            string         `json:"ref"`
	State          string         `json:"state"`
	Badge          string         `json:"badge"`
	FormulaDisplay string         `json:"formula_display"`
	Summary        string         `json:"summary"`
	InputsSnapshot map[string]any `json:"inputs_snapshot"`
}

func (scope Scope) Namespace() string {
	tenant, org := scope.Tenant, scope.Org
	if scope.DemoTenant != "" && strings.HasPrefix(tenant, "local-demo:") {
		tenant, org = "", ""
	}
	data, _ := json.Marshal([]string{tenant, org, "enterprise", ""})
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (s *Service) addChecks(ctx context.Context, scope Scope, catalog *Catalog) error {
	options := []CheckOption{
		{Kind: "builtin", Ref: "lease_waiver", Label: "破租承诺函核查", Inputs: []string{"lease_info.is_leased", "lease_info.has_waiver_letter"}, Formula: "!lease_info.is_leased || lease_info.has_waiver_letter"},
		{Kind: "builtin", Ref: "lien_rank", Label: "抵押顺位核查", Inputs: []string{"lien_rank"}, Formula: "lien_rank == 1"},
		{Kind: "builtin", Ref: "collateral_ltv", Label: "敞口抵质押率", Inputs: []string{"exposure_amount_fen", "appraised_value_fen"}, Formula: "exposure_amount_fen * 10000 / appraised_value_fen"},
	}
	namespace := scope.Namespace()
	if s.functions != nil {
		defs, err := s.functions.List(ctx, namespace)
		if err != nil {
			return err
		}
		for _, def := range defs {
			if def.BindingStatus != "ready" || !def.Spec.Deterministic || def.Spec.Mode != "calculation" || def.Implementation.Kind != "expression" || len(def.Spec.Outputs) != 1 {
				continue
			}
			option := CheckOption{Kind: "function", Ref: def.Spec.ID, Label: def.Spec.Name, Version: def.Spec.Version, Formula: def.Implementation.Source, Inputs: []string{}}
			for _, port := range def.Spec.Inputs {
				option.Inputs = append(option.Inputs, port.Name)
			}
			options = append(options, option)
		}
	}
	if s.rules != nil {
		drafts, err := s.rules.ListDrafts(ctx, namespace)
		if err != nil {
			return err
		}
		for _, draft := range drafts {
			active, err := s.rules.GetActive(ctx, namespace, draft.ID)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			version, err := s.rules.GetVersion(ctx, namespace, draft.ID, active.Version)
			if err != nil {
				return err
			}
			if version.Implementation.Kind != "rule" {
				continue
			}
			var contract struct {
				Inputs []schema.LogicPortDef `json:"inputs"`
			}
			var config struct {
				Rule struct {
					Host   string   `json:"hostObject"`
					Joined []string `json:"joinedRelations"`
				} `json:"ruleLogic"`
				Editor struct {
					Expression string `json:"expression"`
				} `json:"editor"`
			}
			if err = json.Unmarshal(version.Contract, &contract); err != nil {
				return err
			}
			if err = json.Unmarshal(version.Implementation.Config, &config); err != nil {
				return err
			}
			option := CheckOption{Kind: "rule", Ref: version.ID, Label: version.Name, Version: version.Version, Host: config.Rule.Host, Joined: config.Rule.Joined, Formula: config.Editor.Expression, Inputs: []string{}}
			for _, port := range contract.Inputs {
				option.Inputs = append(option.Inputs, port.Name)
			}
			options = append(options, option)
		}
	}
	for index := range catalog.Entities {
		entity := &catalog.Entities[index]
		for _, option := range options {
			if option.applicable(catalog, *entity) {
				entity.AvailableChecks = append(entity.AvailableChecks, option)
			}
		}
	}
	return nil
}

func (option CheckOption) permits(entity, relation, target string) bool {
	return (option.Host == "" || option.Host == entity || option.Host == target) && (len(option.Joined) == 0 || slices.Contains(option.Joined, relation))
}
func (option CheckOption) applicable(catalog *Catalog, entity Entity) bool {
	local := false
	for _, path := range option.Inputs {
		if entity.field(path).Path != "" {
			local = true
			continue
		}
		if !slices.ContainsFunc(entity.Relations, func(link EntityRelationOption) bool {
			return option.permits(entity.Key, link.Relation, link.TargetEntity) && catalog.entity(link.TargetEntity).field(path).Path != ""
		}) {
			return false
		}
	}
	return local && (option.Host == "" || option.Host == entity.Key || slices.ContainsFunc(entity.Relations, func(link EntityRelationOption) bool {
		return link.TargetEntity == option.Host && option.permits(entity.Key, link.Relation, link.TargetEntity)
	}))
}
func (entity Entity) check(kind, ref string) (CheckOption, bool) {
	for _, option := range entity.AvailableChecks {
		if option.Kind == kind && option.Ref == ref {
			return option, true
		}
	}
	return CheckOption{}, false
}
func (check CheckSpec) bindings(option CheckOption) map[string]string {
	if len(check.Inputs) > 0 {
		return check.Inputs
	}
	defaults := map[string]string{}
	for _, name := range option.Inputs {
		defaults[name] = "$primary." + name
	}
	return defaults
}
func (check CheckSpec) visible(view View, option CheckOption) bool {
	for _, ref := range check.bindings(option) {
		if !view.includes(ref) {
			return false
		}
	}
	return option.Ref != ""
}
func (detail Detail) inputs(bindings map[string]string) (map[string]any, bool) {
	snapshot := map[string]any{}
	complete := len(bindings) > 0
	for name, ref := range bindings {
		record := detail.Record
		path, primary := strings.CutPrefix(ref, "$primary.")
		if !primary {
			id, field, _ := strings.Cut(strings.TrimPrefix(ref, "$link."), ".")
			section := detail.Linked[id]
			if section.Truncated || len(section.Records) != 1 {
				complete = false
				snapshot[name] = nil
				continue
			}
			record, path = section.Records[0], field
		}
		value := record.Values[path]
		snapshot[name] = value
		anchor := record.EvidenceAnchors[path]
		evidence := record.Evidence[path] + anchor.Title + anchor.Locator + anchor.Quote
		if value == nil || value == "" || strings.Contains(evidence, "未收齐") || strings.Contains(evidence, "缺证") {
			complete = false
		}
		if name == "appraised_value_fen" {
			if amount, ok := number(value); !ok || amount <= 0 {
				complete = false
			}
		}
	}
	return snapshot, complete
}

func number(value any) (float64, bool) {
	switch typed := value.(type) {
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case float64:
		return typed, true
	}
	return 0, false
}
func (detail Detail) evaluate(ctx context.Context, scope Scope, check CheckSpec, option CheckOption) CheckResult {
	inputs, complete := detail.inputs(check.bindings(option))
	result := CheckResult{ID: check.ID, Label: check.Label, Kind: check.Kind, Ref: check.Ref, Badge: "FORMULA", State: "blocked_missing_evidence", FormulaDisplay: option.Formula, InputsSnapshot: inputs, Summary: "缺证停算：请核对输入材料和唯一关联记录。"}
	if result.FormulaDisplay == "" {
		result.FormulaDisplay = check.Ref
	}
	if !complete || option.Ref == "" {
		return result
	}
	var evaluation Evaluation
	if check.Kind != "builtin" {
		if scope.Evaluator == nil {
			return result
		}
		var err error
		evaluation, err = scope.Evaluator.Evaluate(ctx, scope.Namespace(), "user:"+scope.User, option, inputs, false)
		if err != nil {
			result.Summary = "无法核验当前体检定义或输入，已停算。"
			return result
		}
	}
	warn := evaluation.Matched
	summary := ""
	switch check.Ref {
	case "lease_waiver":
		leased, ok := inputs["lease_info.is_leased"].(bool)
		waiver, known := inputs["lease_info.has_waiver_letter"].(bool)
		if !ok || !known {
			return result
		}
		warn = leased && !waiver
	case "lien_rank":
		rank, ok := number(inputs["lien_rank"])
		if !ok {
			return result
		}
		warn = rank != 1
	case "collateral_ltv", "calc_collateral_ltv_bps", "RULE_FACILITY_COLLATERAL_LTV":
		exposure, ok := number(inputs["exposure_amount_fen"])
		appraisal, known := number(inputs["appraised_value_fen"])
		if !ok || !known || appraisal <= 0 {
			return result
		}
		ratio := exposure * 10000 / appraisal
		if check.Kind == "function" {
			ratio, ok = number(evaluation.Value)
			if !ok {
				return result
			}
		}
		threshold := int64(7000)
		if check.ThresholdBps != nil {
			threshold = *check.ThresholdBps
		}
		if check.Kind != "rule" {
			warn = ratio > float64(threshold)
			result.FormulaDisplay = fmt.Sprintf("exposure_amount_fen * 10000 / appraised_value_fen <= %d bps", threshold)
		}
		summary = fmt.Sprintf("抵质押率 %.0f bps / %.2f%%。", ratio, ratio/100)
	default:
		if check.Kind == "function" {
			summary = fmt.Sprintf("计算结果：%v。", evaluation.Value)
			if check.ThresholdBps != nil {
				value, ok := number(evaluation.Value)
				if !ok {
					return result
				}
				warn = value > float64(*check.ThresholdBps)
			}
		}
	}
	if warn {
		result.State = "warn"
		result.Summary = summary + check.Label + "提示风险，请复核。"
	} else {
		result.State = "pass"
		result.Summary = summary + check.Label + "通过。"
	}
	return result
}
