package function

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"dintal.io/harvest/aip/logic"
	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

// LLMCompleter provides optional controlled LLM completion for Use LLM blocks.
// When nil, Use LLM blocks execute deterministic fallback per INV-09 (断 AI 可用).
type LLMCompleter interface {
	CompleteLogicPrompt(ctx context.Context, model, systemPrompt, userPrompt string) (string, error)
}

// BlockStepTrace records real server-side per-block execution anatomy for the Debugger.
type BlockStepTrace struct {
	BlockID        string         `json:"block_id"`
	Title          string         `json:"title"`
	Kind           string         `json:"kind"`
	OutputVar      string         `json:"output_var"`
	State          string         `json:"state"`
	DurationMS     float64        `json:"duration_ms"`
	OutputValue    any            `json:"output_value,omitempty"`
	Detail         string         `json:"detail"`
	RenderedPrompt string         `json:"rendered_prompt,omitempty"`
	EvidenceRefs   []string       `json:"evidence_refs,omitempty"`
	Variables      map[string]any `json:"variables,omitempty"`
}

// EvalScope binds tenant isolation, optional OSDK application grants, LLM router, and step limits.
type EvalScope struct {
	TenantID     string
	AllowedTypes []string
	AllowedLinks []string
	LLM          LLMCompleter
	MaxSteps     int
	CallDepth    int
}

type guaranteeFact struct {
	ID               string
	GuarantorID      string
	BeneficiaryID    string
	AmountFen        int64
	CommonControl    bool
	ContractVerified bool
	EvidenceRef      string
}

func evaluateAIPLogic(
	ctx context.Context,
	contracts *functions.Service,
	namespace string,
	definition functions.Definition,
	inputs map[string]any,
	evalScope EvalScope,
) (*RunResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if evalScope.CallDepth > 8 {
		return nil, fmt.Errorf("%w: 子函数调用深度超过上限 8 层", functions.ErrInvalid)
	}
	g := definition.Implementation.LogicGraph
	if g == nil || len(g.Blocks) == 0 {
		return nil, ErrImplementationPending
	}
	f := definition.Spec
	if err := contracts.ValidateValues(ctx, namespace, f.Inputs, inputs); err != nil {
		return nil, err
	}

	inputNames := map[string]bool{}
	for _, p := range f.Inputs {
		inputNames[p.Name] = true
	}

	env := map[string]any{}
	maps.Copy(env, inputs)
	collections := map[string][]map[string]any{}
	steps := make([]BlockStepTrace, 0, len(g.Blocks))

	var (
		guarantees     []guaranteeFact
		evidenceRefs   []string
		truncated      bool
		schemaRejected bool
	)

	for idx, block := range g.Blocks {
		title := cmp.OrTitle(block.Title, block.ID)
		if evalScope.MaxSteps > 0 && idx >= evalScope.MaxSteps {
			steps = append(steps, BlockStepTrace{
				BlockID:   block.ID,
				Title:     title,
				Kind:      block.Kind,
				OutputVar: block.OutputVar,
				State:     "等待",
				Detail:    "断点前暂停，尚未执行",
			})
			continue
		}

		started := time.Now()
		stepTrace := BlockStepTrace{
			BlockID:   block.ID,
			Title:     title,
			Kind:      block.Kind,
			OutputVar: block.OutputVar,
			State:     "完成",
		}

		switch block.Kind {
		case "object_query":
			rows, outVal, isTrunc, detail, err := runObjectSetQueryBlock(ctx, contracts, f, block, env, inputNames, evalScope)
			if err != nil {
				return nil, err
			}
			collections[block.OutputVar] = rows
			env[block.OutputVar] = outVal
			env[block.OutputVar+"_count"] = int64(len(rows))
			env[block.OutputVar+"_truncated"] = isTrunc
			if isTrunc {
				truncated = true
				stepTrace.State = "缺证"
			}
			stepTrace.OutputValue = outVal
			stepTrace.Detail = detail

		case "ontology_query":
			facts, refs, isTruncated, err := runOntologyQueryBlock(ctx, contracts, f, block, env, evalScope)
			if err != nil {
				return nil, err
			}
			guarantees = facts
			evidenceRefs = refs
			if isTruncated {
				truncated = true
				stepTrace.State = "缺证"
			}
			rows := make([]map[string]any, 0, len(facts))
			for _, gf := range facts {
				rows = append(rows, map[string]any{
					"id":                gf.ID,
					"guarantor_id":      gf.GuarantorID,
					"beneficiary_id":    gf.BeneficiaryID,
					"amount_fen":        gf.AmountFen,
					"common_control":    gf.CommonControl,
					"contract_verified": gf.ContractVerified,
					"evidence_ref":      gf.EvidenceRef,
				})
			}
			collections[block.OutputVar] = rows
			env[block.OutputVar] = int64(len(facts))
			env[block.OutputVar+"_count"] = int64(len(facts))
			stepTrace.OutputValue = int64(len(facts))
			stepTrace.EvidenceRefs = refs
			if isTruncated {
				stepTrace.Detail = fmt.Sprintf("查询触及返回上限 %d 条发生截断 (INV-06)", block.ReturnLimit)
			} else {
				stepTrace.Detail = fmt.Sprintf("读取 %d 条授权关系记录，证据锚点 %d 项", len(facts), len(refs))
			}

		case "call_function":
			childDef, err := contracts.Get(ctx, namespace, block.FunctionRef, block.FunctionVersion)
			if err != nil {
				return nil, fmt.Errorf("%w: 子函数 %s@%s 不存在", functions.ErrInvalid, block.FunctionRef, block.FunctionVersion)
			}
			childArgs := map[string]any{}
			for paramName, exprText := range block.ArgBindings {
				val, evalErr := evalDynamicValue(exprText, env)
				if evalErr != nil {
					return nil, fmt.Errorf("%w: 子函数参数 %s 绑定求值失败: %v", functions.ErrInvalid, paramName, evalErr)
				}
				childArgs[paramName] = val
			}
			childScope := evalScope
			childScope.MaxSteps = 0
			childScope.CallDepth = evalScope.CallDepth + 1
			childRes, err := EvaluateDefinitionWithScope(ctx, contracts, namespace, *childDef, childArgs, childScope)
			if err != nil {
				return nil, fmt.Errorf("%w: 调用子函数 %s@%s 失败: %v", functions.ErrInvalid, block.FunctionRef, block.FunctionVersion, err)
			}
			var primaryOut any
			for _, p := range childDef.Spec.Outputs {
				val := childRes.Outputs[p.Name]
				if primaryOut == nil {
					primaryOut = val
				}
				env[block.OutputVar+"_"+p.Name] = val
				if !inputNames[p.Name] {
					env[p.Name] = val
				}
			}
			env[block.OutputVar] = primaryOut
			stepTrace.OutputValue = primaryOut
			stepTrace.Detail = fmt.Sprintf("调用 %s@%s 完成 → %v", block.FunctionRef, block.FunctionVersion, primaryOut)

		case "expression":
			val, err := evalDynamicValue(block.Expression, env)
			if err != nil {
				return nil, fmt.Errorf("%w: 逻辑块 %s 公式求值失败: %v", functions.ErrInvalid, block.ID, err)
			}
			env[block.OutputVar] = val
			stepTrace.OutputValue = val
			stepTrace.Detail = fmt.Sprintf("%s = %v", block.OutputVar, val)

		case "conditional":
			condRaw, err := evalDynamicValue(block.ConditionExpr, env)
			if err != nil {
				return nil, fmt.Errorf("%w: 条件块 %s 判断式求值失败: %v", functions.ErrInvalid, block.ID, err)
			}
			condBool, ok := condRaw.(bool)
			if !ok {
				return nil, fmt.Errorf("%w: 条件块 %s 判断式必须返回布尔值", functions.ErrInvalid, block.ID)
			}
			chosenExpr := block.ElseExpr
			branchLabel := "Else"
			if condBool {
				chosenExpr = block.ThenExpr
				branchLabel = "Then"
			}
			val, err := evalDynamicValue(chosenExpr, env)
			if err != nil {
				return nil, fmt.Errorf("%w: 条件块 %s (%s) 求值失败: %v", functions.ErrInvalid, block.ID, branchLabel, err)
			}
			env[block.OutputVar] = val
			stepTrace.OutputValue = val
			stepTrace.Detail = fmt.Sprintf("条件 (%s) 为 %v → 命中 %s 分支: %v", block.ConditionExpr, condBool, branchLabel, val)

		case "loop":
			rows, ok := collections[block.OverVar]
			if !ok {
				return nil, fmt.Errorf("%w: 循环块 %s 引用的集合变量 %s 不存在", functions.ErrInvalid, block.ID, block.OverVar)
			}
			if len(rows) > 2000 {
				return nil, fmt.Errorf("%w: 循环块 %s 迭代元素超过预算上限 2000", functions.ErrInvalid, block.ID)
			}
			val, matchedCount, err := evaluateLoopBlock(block, rows, env)
			if err != nil {
				return nil, err
			}
			env[block.OutputVar] = val
			stepTrace.OutputValue = val
			stepTrace.Detail = fmt.Sprintf("遍历 %s (%d 项，命中过滤 %d 项) · %s = %v", block.OverVar, len(rows), matchedCount, block.ReduceOp, val)

		case "use_llm":
			if truncated {
				env[block.OutputVar] = "skipped_on_truncation"
				stepTrace.State = "跳过"
				stepTrace.Detail = "上游查询发生截断，已跳过模型推理防止以偏概全 (INV-06)"
				break
			}
			renderedPrompt := buildRenderedPrompt(block, env, collections)
			stepTrace.RenderedPrompt = renderedPrompt
			if block.EnforceSetIDs {
				if rawCand, ok := env["candidate_contract_id"].(string); ok && strings.TrimSpace(rawCand) != "" {
					valid := slices.ContainsFunc(guarantees, func(item guaranteeFact) bool { return item.ID == rawCand })
					if !valid {
						schemaRejected = true
						stepTrace.State = "拦截"
						stepTrace.Detail = fmt.Sprintf("拦截输入集合外幻觉标识 %s", rawCand)
						env[block.OutputVar] = "schema_rejected"
						break
					}
				}
			}
			if evalScope.LLM != nil {
				reply, llmErr := evalScope.LLM.CompleteLogicPrompt(ctx, block.PinnedModel, block.SystemPrompt, renderedPrompt)
				if llmErr != nil {
					return nil, fmt.Errorf("%w: Use LLM 块调用模型失败: %v", functions.ErrInvalid, llmErr)
				}
				parsedVal, badID := parseStructuredLLMReply(reply, block.EnforceSetIDs, guarantees, env, inputNames)
				if badID != "" {
					schemaRejected = true
					stepTrace.State = "拦截"
					stepTrace.Detail = fmt.Sprintf("模型输出越界标识 %s，已被集合守卫拦截", badID)
					env[block.OutputVar] = "schema_rejected"
					break
				}
				env[block.OutputVar] = parsedVal
				stepTrace.OutputValue = parsedVal
				stepTrace.Detail = fmt.Sprintf("模型 (%s) 结构化推理完成", cmp.OrTitle(block.PinnedModel, "default"))
			} else {
				fallbackVal := any("verified_clauses")
				if strings.TrimSpace(block.FallbackExpr) != "" {
					v, fbErr := evalDynamicValue(block.FallbackExpr, env)
					if fbErr != nil {
						return nil, fmt.Errorf("%w: Use LLM 离线兜底表达式求值失败: %v", functions.ErrInvalid, fbErr)
					}
					fallbackVal = v
				}
				env[block.OutputVar] = fallbackVal
				stepTrace.OutputValue = fallbackVal
				stepTrace.Detail = "模型未连接，已按已核实结构化事实确定性执行 (INV-09 断 AI 可用)"
			}

		case "decision_rule":
			var (
				totalFen    int64
				reviewCount int64
				clearCount  int64
				gapCount    int64
				code        string
				label       string
				coverage    string
			)
			if schemaRejected {
				code = "schema_rejected"
				label = "结构拦截"
				coverage = "none"
				gapCount = int64(len(guarantees))
				stepTrace.State = "拦截"
			} else if truncated {
				code = "needs_evidence"
				label = "待补证"
				coverage = "partial"
				gapCount = int64(len(guarantees))
				stepTrace.State = "缺证"
			} else {
				for _, item := range guarantees {
					if !item.ContractVerified {
						gapCount++
						continue
					}
					totalFen += item.AmountFen
					hit := item.AmountFen > block.ThresholdFen
					if block.Inclusive {
						hit = item.AmountFen >= block.ThresholdFen
					}
					if item.CommonControl && hit {
						reviewCount++
					} else {
						clearCount++
					}
				}
				if int(reviewCount+clearCount+gapCount) != len(guarantees) {
					return nil, fmt.Errorf("%w: 担保集合完整性对账不一致", functions.ErrInvalid)
				}
				if gapCount > 0 {
					code = "needs_evidence"
					label = "待补证"
					coverage = "partial"
					stepTrace.State = "缺证"
				} else if reviewCount > 0 {
					code = "review"
					label = "需复核"
					coverage = "complete"
				} else {
					code = "clear_in_scope"
					label = "未命中"
					coverage = "complete"
				}
			}

			summary := strings.Join(evidenceRefs, ",")
			if summary == "" {
				summary = "none"
			}
			env["decision_code"] = code
			env["decision_label"] = label
			env["decision"] = label
			env["coverage"] = coverage
			env["total_guarantee_fen"] = totalFen
			env["review_hit_count"] = reviewCount
			env["clear_count"] = clearCount
			env["gap_count"] = gapCount
			env["evidence_summary"] = summary
			env[block.OutputVar] = code
			stepTrace.OutputValue = label
			stepTrace.EvidenceRefs = evidenceRefs
			stepTrace.Detail = fmt.Sprintf("结论: %s (%s) · 命中复核 %d 笔 · 缺口 %d 笔", label, code, reviewCount, gapCount)
		}

		stepTrace.DurationMS = float64(time.Since(started).Microseconds()) / 1000
		steps = append(steps, stepTrace)
	}

	if evalScope.MaxSteps > 0 && evalScope.MaxSteps < len(g.Blocks) {
		return &RunResponse{
			FunctionID:        f.ID,
			Outputs:           map[string]any{},
			ImplementationRef: f.ImplementationRef,
			Deterministic:     f.Deterministic,
			Steps:             steps,
			Paused:            true,
		}, nil
	}

	outputs := map[string]any{}
	for _, outPort := range f.Outputs {
		if bindExpr, hasBind := g.OutputBindings[outPort.Name]; hasBind && strings.TrimSpace(bindExpr) != "" {
			val, err := evalDynamicValue(bindExpr, env)
			if err != nil {
				return nil, fmt.Errorf("%w: 返回值 %s 绑定表达式求值失败: %v", functions.ErrInvalid, outPort.Name, err)
			}
			outputs[outPort.Name] = val
			continue
		}
		val, ok := env[outPort.Name]
		if !ok && len(f.Outputs) == 1 {
			lastVar := g.Blocks[len(g.Blocks)-1].OutputVar
			val, ok = env[lastVar]
		}
		if !ok {
			return nil, fmt.Errorf("%w: AIP Logic 未产生声明的返回值 %s", functions.ErrInvalid, outPort.Name)
		}
		outputs[outPort.Name] = val
	}

	if err := contracts.ValidateValues(ctx, namespace, f.Outputs, outputs); err != nil {
		return nil, err
	}
	return &RunResponse{
		FunctionID:        f.ID,
		Outputs:           outputs,
		ImplementationRef: f.ImplementationRef,
		Deterministic:     f.Deterministic,
		Steps:             steps,
	}, nil
}

var cmp = struct {
	OrTitle func(a, b string) string
}{
	OrTitle: func(a, b string) string {
		if strings.TrimSpace(a) != "" {
			return strings.TrimSpace(a)
		}
		return b
	},
}

func runObjectSetQueryBlock(
	ctx context.Context,
	contracts *functions.Service,
	spec schema.FunctionSpec,
	block functions.LogicBlock,
	env map[string]any,
	inputNames map[string]bool,
	evalScope EvalScope,
) ([]map[string]any, any, bool, string, error) {
	tenant := strings.TrimSpace(evalScope.TenantID)
	if tenant == "" || contracts == nil || contracts.RawDB() == nil || contracts.CurrentModel() == nil {
		return nil, nil, false, "", ErrImplementationPending
	}
	model := contracts.CurrentModel()
	entityType := strings.TrimSpace(block.EntityType)
	if len(evalScope.AllowedTypes) > 0 && !slices.Contains(evalScope.AllowedTypes, entityType) {
		return nil, nil, false, "", fmt.Errorf("%w: 应用未获授对象类型 %s", functions.ErrInvalid, entityType)
	}

	var readScope *schema.FunctionReadScope
	for i := range spec.AllowedReads {
		if spec.AllowedReads[i].ObjectType == entityType {
			readScope = &spec.AllowedReads[i]
			break
		}
	}
	if readScope == nil {
		return nil, nil, false, "", fmt.Errorf("%w: 对象类型 %s 未在 allowed_reads 声明", functions.ErrInvalid, entityType)
	}

	executor := oag.ObjectSets(sqlutil.Wrap(contracts.RawDB()), tenant, model)
	// Restrict executor catalog to Function's AllowedReads ∩ OSDK App grants
	allowedCat := query.Catalog{}
	for _, rs := range spec.AllowedReads {
		if len(evalScope.AllowedTypes) > 0 && !slices.Contains(evalScope.AllowedTypes, rs.ObjectType) {
			continue
		}
		t, ok := executor.Catalog[rs.ObjectType]
		if !ok {
			continue
		}
		if len(rs.Properties) > 0 {
			for k := range t.Fields {
				if !slices.Contains(rs.Properties, k) {
					delete(t.Fields, k)
				}
			}
		}
		t.Links = slices.DeleteFunc(t.Links, func(tr query.Traversal) bool {
			if len(rs.Links) > 0 && !slices.Contains(rs.Links, tr.RelationType) {
				return true
			}
			if len(evalScope.AllowedLinks) > 0 && !slices.Contains(evalScope.AllowedLinks, tr.RelationType) {
				return true
			}
			return false
		})
		allowedCat[rs.ObjectType] = t
	}
	executor.Catalog = allowedCat

	limit := block.ReturnLimit
	if limit <= 0 {
		limit = 100
	}
	pageSize := min(limit, 100)

	osReq := &query.ObjectSet{
		EntityType: entityType,
		Limit:      pageSize,
	}
	if idParam := strings.TrimSpace(block.IDFromInput); idParam != "" {
		rawID, ok := env[idParam]
		if !ok || strings.TrimSpace(fmt.Sprint(rawID)) == "" {
			return nil, nil, false, "", fmt.Errorf("%w: 对象查询块 %s 缺少主键入参 %s", functions.ErrInvalid, block.ID, idParam)
		}
		osReq.IDs = []string{strings.TrimSpace(fmt.Sprint(rawID))}
	}
	for _, flt := range block.Filters {
		val := flt.Value
		if s, ok := val.(string); ok && strings.HasPrefix(s, "$") {
			refName := strings.TrimPrefix(s, "$")
			bound, exists := env[refName]
			if !exists {
				return nil, nil, false, "", fmt.Errorf("%w: 过滤条件引用的变量 %s 不存在", functions.ErrInvalid, refName)
			}
			val = bound
		}
		op := flt.Operator
		if op == "" {
			op = "eq"
		}
		osReq.Filters = append(osReq.Filters, query.Filter{
			Property: flt.Property,
			Operator: op,
			Value:    val,
		})
	}
	for _, tr := range block.Traversals {
		dir := tr.Direction
		if dir == "" {
			dir = "outgoing"
		}
		osReq.Traversals = append(osReq.Traversals, query.Traversal{
			RelationType: tr.RelationType,
			Direction:    dir,
			TargetType:   tr.TargetType,
		})
	}

	res, err := executor.Execute(ctx, osReq)
	if err != nil {
		return nil, nil, false, "", fmt.Errorf("%w: 对象集查询执行失败: %v", functions.ErrInvalid, err)
	}
	if len(osReq.IDs) == 1 && len(res.Entities) == 0 {
		return nil, nil, false, "", fmt.Errorf("%w: 目标对象 %s (%s) 不存在或不在授权范围内", functions.ErrInvalid, entityType, osReq.IDs[0])
	}

	rows := res.Entities
	for len(rows) < limit && len(rows) < res.Total {
		nextReq := *osReq
		nextReq.Offset = len(rows)
		nextReq.Limit = min(100, limit-len(rows))
		nextPage, pageErr := executor.Execute(ctx, &nextReq)
		if pageErr != nil || len(nextPage.Entities) == 0 {
			break
		}
		rows = append(rows, nextPage.Entities...)
	}
	isTrunc := res.Total > limit
	if len(rows) > limit {
		rows = rows[:limit]
	}

	// Normalize numeric fields on returned entities & project declared ExtractFields into env
	normalized := make([]map[string]any, 0, len(rows))
	for _, entityMap := range rows {
		flat := normalizeEntityRow(entityMap)
		normalized = append(normalized, flat)
	}

	if len(normalized) > 0 {
		first := normalized[0]
		fieldsToBind := block.ExtractFields
		if len(fieldsToBind) == 0 {
			for k := range first {
				fieldsToBind = append(fieldsToBind, k)
			}
			sort.Strings(fieldsToBind)
		}
		for _, field := range fieldsToBind {
			if v, exists := first[field]; exists {
				env[block.OutputVar+"_"+field] = v
				if !inputNames[field] {
					if _, already := env[field]; !already {
						env[field] = v
					}
				}
			}
		}
	}

	outVal, err := computeObjectAggregate(block, normalized)
	if err != nil {
		return nil, nil, false, "", err
	}
	detail := fmt.Sprintf("查询 %s 命中 %d 条记录 → %s = %v", entityType, len(normalized), block.OutputVar, outVal)
	if isTrunc {
		detail = fmt.Sprintf("查询 %s 触及上限 %d 条发生截断 (INV-06)", entityType, limit)
	}
	return normalized, outVal, isTrunc, detail, nil
}

func normalizeEntityRow(entityMap map[string]any) map[string]any {
	flat := map[string]any{}
	if pk, ok := entityMap["primaryKey"]; ok {
		flat["primaryKey"] = pk
	}
	if props, ok := entityMap["properties"].(map[string]any); ok {
		for k, v := range props {
			if iv, isInt := toInt64(v); isInt {
				flat[k] = iv
			} else {
				flat[k] = v
			}
		}
	}
	for k, v := range entityMap {
		if k == "properties" {
			continue
		}
		if iv, isInt := toInt64(v); isInt {
			flat[k] = iv
		} else {
			flat[k] = v
		}
	}
	return flat
}

func computeObjectAggregate(block functions.LogicBlock, rows []map[string]any) (any, error) {
	agg := block.Aggregate
	metric := strings.TrimSpace(block.MetricField)
	switch agg {
	case "count":
		return int64(len(rows)), nil
	case "sum", "max", "min":
		if metric == "" {
			return nil, fmt.Errorf("%w: 聚合查询 %s 需要指定 metric_field", functions.ErrInvalid, agg)
		}
		if len(rows) == 0 {
			return int64(0), nil
		}
		var acc int64
		for i, r := range rows {
			n, ok := toInt64(r[metric])
			if !ok {
				return nil, fmt.Errorf("%w: 字段 %s 不是精确整数，无法执行 %s 聚合", functions.ErrInvalid, metric, agg)
			}
			if i == 0 {
				acc = n
				continue
			}
			switch agg {
			case "sum":
				acc += n
			case "max":
				if n > acc {
					acc = n
				}
			case "min":
				if n < acc {
					acc = n
				}
			}
		}
		return acc, nil
	default:
		if len(rows) == 0 {
			return int64(0), nil
		}
		if metric != "" {
			if v, ok := rows[0][metric]; ok {
				return v, nil
			}
		}
		if pk, ok := rows[0]["primaryKey"]; ok {
			return pk, nil
		}
		return int64(len(rows)), nil
	}
}

func evaluateLoopBlock(block functions.LogicBlock, rows []map[string]any, baseEnv map[string]any) (any, int, error) {
	matched := 0
	var (
		sumAcc int64
		extAcc int64
		anyHit bool
		allHit = true
	)
	for _, item := range rows {
		local := map[string]any{}
		maps.Copy(local, baseEnv)
		for k, v := range item {
			local[block.ItemVar+"_"+k] = v
			if _, exists := local[k]; !exists {
				local[k] = v
			}
		}
		if strings.TrimSpace(block.FilterExpr) != "" {
			keepRaw, err := evalDynamicValue(block.FilterExpr, local)
			if err != nil {
				return nil, 0, fmt.Errorf("%w: 循环过滤表达式求值失败: %v", functions.ErrInvalid, err)
			}
			keep, ok := keepRaw.(bool)
			if !ok {
				return nil, 0, fmt.Errorf("%w: 循环过滤表达式须返回布尔值", functions.ErrInvalid)
			}
			if !keep {
				allHit = false
				continue
			}
		}
		anyHit = true
		matched++

		switch block.ReduceOp {
		case "count", "any", "all":
			continue
		case "sum", "max", "min":
			if strings.TrimSpace(block.MapExpr) == "" {
				return nil, 0, fmt.Errorf("%w: 循环 %s 聚合须配置 map_expr", functions.ErrInvalid, block.ReduceOp)
			}
			v, err := evalDynamicValue(block.MapExpr, local)
			if err != nil {
				return nil, 0, fmt.Errorf("%w: 循环映射表达式求值失败: %v", functions.ErrInvalid, err)
			}
			n, ok := toInt64(v)
			if !ok {
				return nil, 0, fmt.Errorf("%w: 循环映射结果不是精确整数", functions.ErrInvalid)
			}
			if matched == 1 {
				sumAcc = n
				extAcc = n
			} else {
				sumAcc += n
				if block.ReduceOp == "max" && n > extAcc {
					extAcc = n
				}
				if block.ReduceOp == "min" && n < extAcc {
					extAcc = n
				}
			}
		}
	}

	switch block.ReduceOp {
	case "count":
		return int64(matched), matched, nil
	case "sum":
		return sumAcc, matched, nil
	case "max", "min":
		if matched == 0 {
			return int64(0), 0, nil
		}
		return extAcc, matched, nil
	case "any":
		return anyHit, matched, nil
	case "all":
		return len(rows) > 0 && allHit, matched, nil
	default:
		return int64(matched), matched, nil
	}
}

func evalDynamicValue(expr string, env map[string]any) (any, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return "", nil
	}
	if v, direct := env[trimmed]; direct {
		return v, nil
	}
	if len(trimmed) >= 2 && ((strings.HasPrefix(trimmed, "'") && strings.HasSuffix(trimmed, "'")) || (strings.HasPrefix(trimmed, "\"") && strings.HasSuffix(trimmed, "\""))) {
		if !strings.Contains(trimmed[1:len(trimmed)-1], trimmed[:1]) {
			return trimmed[1 : len(trimmed)-1], nil
		}
	}
	if trimmed == "true" {
		return true, nil
	}
	if trimmed == "false" {
		return false, nil
	}
	if exactVal, exactErr := logic.EvalExactExpression(trimmed, env); exactErr == nil {
		return exactVal, nil
	}
	genVal, genErr := logic.EvalExpression(trimmed, env)
	if genErr != nil {
		return nil, genErr
	}
	if f, isFloat := genVal.(float64); isFloat && float64(int64(f)) == f {
		return int64(f), nil
	}
	return genVal, nil
}

func buildRenderedPrompt(block functions.LogicBlock, env map[string]any, collections map[string][]map[string]any) string {
	parts := make([]string, 0, len(block.PromptVars)+1)
	for _, key := range block.PromptVars {
		clean := strings.TrimSpace(key)
		if rows, isCol := collections[clean]; isCol {
			raw, _ := json.Marshal(rows)
			parts = append(parts, fmt.Sprintf("%s=%s", clean, string(raw)))
			continue
		}
		if v, ok := env[clean]; ok {
			parts = append(parts, fmt.Sprintf("%s=%v", clean, v))
		}
	}
	if len(parts) == 0 {
		return block.SystemPrompt
	}
	return strings.Join(parts, " | ")
}

func parseStructuredLLMReply(
	reply string,
	enforceSetIDs bool,
	guarantees []guaranteeFact,
	env map[string]any,
	inputNames map[string]bool,
) (any, string) {
	trimmed := strings.TrimSpace(reply)
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err == nil && obj != nil {
		if enforceSetIDs {
			if cid, ok := obj["contract_id"].(string); ok && cid != "" {
				if !slices.ContainsFunc(guarantees, func(g guaranteeFact) bool { return g.ID == cid }) {
					return nil, cid
				}
			}
		}
		for k, v := range obj {
			if !inputNames[k] {
				if iv, ok := toInt64(v); ok {
					env[k] = iv
				} else {
					env[k] = v
				}
			}
		}
		if val, hasVal := obj["value"]; hasVal {
			if iv, ok := toInt64(val); ok {
				return iv, ""
			}
			return fmt.Sprint(val), ""
		}
		if sum, hasSum := obj["summary"].(string); hasSum {
			return sum, ""
		}
	}
	return trimmed, ""
}

func runOntologyQueryBlock(
	ctx context.Context,
	contracts *functions.Service,
	spec schema.FunctionSpec,
	block functions.LogicBlock,
	env map[string]any,
	evalScope EvalScope,
) ([]guaranteeFact, []string, bool, error) {
	tenant := strings.TrimSpace(evalScope.TenantID)
	if tenant == "" || contracts == nil || contracts.RawDB() == nil || contracts.CurrentModel() == nil {
		return nil, nil, false, ErrImplementationPending
	}
	subjectID := extractSubjectID(env, block.IDFromInput)
	if subjectID == "" {
		return nil, nil, false, fmt.Errorf("%w: 缺少查询目标标识", functions.ErrInvalid)
	}

	primaryType := spec.AllowedReads[0].ObjectType
	if len(evalScope.AllowedTypes) > 0 && !slices.Contains(evalScope.AllowedTypes, primaryType) {
		return nil, nil, false, fmt.Errorf("%w: 应用未获授对象类型 %s", functions.ErrInvalid, primaryType)
	}

	allowedLinks := map[string]bool{}
	for _, scope := range spec.AllowedReads {
		for _, lk := range scope.Links {
			if len(evalScope.AllowedLinks) == 0 || slices.Contains(evalScope.AllowedLinks, lk) {
				allowedLinks[lk] = true
			}
		}
	}

	reg := supabase.NewRegistryStore(contracts.RawDB())
	entity, err := reg.Get(ctx, subjectID)
	if err != nil || entity == nil || entity.TenantID != tenant || entity.LifecycleState != registry.LifecycleActive || entity.EntityType != primaryType {
		return nil, nil, false, fmt.Errorf("%w: 目标对象 %s 不存在或不在授权范围内", functions.ErrInvalid, subjectID)
	}

	limit := block.ReturnLimit
	if limit <= 0 {
		limit = 500
	}

	hasSubjectControl := false
	controllers := map[string]bool{}
	evidenceSet := map[string]bool{}

	for _, ctrlType := range []string{"actual_control", "equity_ownership"} {
		if !allowedLinks[ctrlType] {
			continue
		}
		rels, relErr := queryTouchingRelations(ctx, reg, tenant, subjectID, []string{ctrlType}, limit+1)
		if relErr != nil {
			return nil, nil, false, relErr
		}
		for _, rel := range rels {
			if rel.ReviewState != registry.ReviewApproved || rel.LifecycleState != registry.LifecycleActive {
				continue
			}
			if ctrlType == "equity_ownership" {
				bps, _ := toInt64(rel.Props["share_bps"])
				if bps < 5000 && rel.ToEntityID == subjectID {
					continue
				}
			}
			if rel.ToEntityID == subjectID {
				hasSubjectControl = true
				controllers[rel.FromEntityID] = true
				evidenceSet["control:"+rel.FromEntityID] = true
			}
		}
	}

	guaranteeTypes := []string{}
	for _, cand := range []string{"external_guarantee", "guarantee"} {
		if allowedLinks[cand] {
			guaranteeTypes = append(guaranteeTypes, cand)
		}
	}
	if len(guaranteeTypes) == 0 {
		return []guaranteeFact{}, sortedKeys(evidenceSet), false, nil
	}

	activeRels, err := queryTouchingRelations(ctx, reg, tenant, subjectID, guaranteeTypes, limit+1)
	if err != nil {
		return nil, nil, false, err
	}
	sort.Slice(activeRels, func(i, j int) bool { return activeRels[i].ID < activeRels[j].ID })

	if len(activeRels) > limit {
		evidenceSet["coverage:truncated"] = true
		return make([]guaranteeFact, len(activeRels)), sortedKeys(evidenceSet), true, nil
	}

	facts := make([]guaranteeFact, 0, len(activeRels))
	for _, rel := range activeRels {
		amt, hasAmt := toInt64(rel.Props["amount_fen"])
		verified := rel.ReviewState == registry.ReviewApproved && hasAmt && amt >= 0
		if flag, explicit := rel.Props["contract_verified"].(bool); explicit && !flag {
			verified = false
		}
		peerID := rel.ToEntityID
		if peerID == subjectID {
			peerID = rel.FromEntityID
		}
		commonCtrl := hasSubjectControl || controllers[peerID]
		if !commonCtrl && allowedLinks["equity_ownership"] {
			peerRels, _ := queryTouchingRelations(ctx, reg, tenant, peerID, []string{"actual_control", "equity_ownership"}, 64)
			for _, pr := range peerRels {
				if pr.ReviewState == registry.ReviewApproved && pr.ToEntityID == peerID && controllers[pr.FromEntityID] {
					commonCtrl = true
					break
				}
			}
		}
		ev := strings.TrimSpace(rel.RunID)
		if doc, ok := rel.Props["doc_ref"].(string); ok && strings.TrimSpace(doc) != "" {
			ev = strings.TrimSpace(doc)
		}
		if verified && ev != "" {
			evidenceSet[ev] = true
		}
		facts = append(facts, guaranteeFact{
			ID:               rel.ID,
			GuarantorID:      rel.FromEntityID,
			BeneficiaryID:    rel.ToEntityID,
			AmountFen:        amt,
			CommonControl:    commonCtrl,
			ContractVerified: verified,
			EvidenceRef:      ev,
		})
	}

	return facts, sortedKeys(evidenceSet), false, nil
}

func queryTouchingRelations(
	ctx context.Context,
	reg *supabase.RegistryStore,
	tenant string,
	entityID string,
	relTypes []string,
	limit int,
) ([]*registry.RelationInstance, error) {
	active := registry.LifecycleActive
	seen := map[string]*registry.RelationInstance{}
	for _, rt := range relTypes {
		outRels, err := reg.QueryRelations(ctx, registry.RelationFilter{
			TenantID:       tenant,
			RelationType:   rt,
			FromEntityID:   entityID,
			LifecycleState: &active,
			Limit:          limit,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range outRels {
			seen[r.ID] = r
		}
		inRels, err := reg.QueryRelations(ctx, registry.RelationFilter{
			TenantID:       tenant,
			RelationType:   rt,
			ToEntityID:     entityID,
			LifecycleState: &active,
			Limit:          limit,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range inRels {
			seen[r.ID] = r
		}
	}
	res := make([]*registry.RelationInstance, 0, len(seen))
	for _, r := range seen {
		res = append(res, r)
	}
	return res, nil
}

func extractSubjectID(env map[string]any, preferred string) string {
	if preferred != "" {
		if v, ok := env[preferred].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	for _, key := range []string{"subject_id", "case_ref", "caseRef", "organization_id", "primaryKey"} {
		if v, ok := env[key].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	for _, v := range env {
		if s, ok := v.(string); ok && strings.HasPrefix(strings.TrimSpace(s), "ORG-") {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	case float64:
		return int64(n), float64(int64(n)) == n
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
