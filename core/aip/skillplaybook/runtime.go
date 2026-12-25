package skillplaybook

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/harness"
	aipllm "dintal.io/harvest/aip/llm"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/skills"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var (
	isoDatePattern = regexp.MustCompile(`\b(20[0-9]{2}-[01][0-9]-[0-3][0-9])\b`)
	intTokenRegex  = regexp.MustCompile(`-?[0-9]+`)
)

// CandidateEntity represents a real tenant entity matched during pre-run disambiguation.
type CandidateEntity struct {
	ID         string `json:"id"`
	EntityType string `json:"entity_type"`
	Name       string `json:"name"`
}

// PlaybookInvokeRequest drives a live Ontology Skill turn against its pinned Function version.
type PlaybookInvokeRequest struct {
	Definition    *skills.Definition            `json:"definition,omitempty"`
	Version       string                        `json:"version,omitempty"`
	SessionID     string                        `json:"session_id,omitempty"`
	Message       string                        `json:"message"`
	Inputs        map[string]any                `json:"inputs,omitempty"`
	ScopedContext *harness.ScopedContextBinding `json:"-"`
}

// PlaybookInvokeResponse captures disambiguation, live Function execution trace, and read-only proposals.
type PlaybookInvokeResponse struct {
	RunID                 string                       `json:"run_id,omitempty"`
	SkillID               string                       `json:"skill_id"`
	SkillVersion          string                       `json:"skill_version"`
	Status                string                       `json:"status"` // "executed" | "clarification_required"
	CalledFunctionVersion string                       `json:"called_function_version,omitempty"`
	FunctionDigest        string                       `json:"function_digest,omitempty"`
	HarnessSurface        *harness.TurnSurfaceReceipt  `json:"harness_surface,omitempty"`
	TerminalSurface       *harness.TurnSurfaceReceipt  `json:"terminal_surface,omitempty"`
	ResolvedInputs        map[string]any               `json:"resolved_inputs,omitempty"`
	MissingParams         []string                     `json:"missing_params,omitempty"`
	CandidateScopes       []string                     `json:"candidate_scopes,omitempty"`
	CandidateEntities     []CandidateEntity            `json:"candidate_entities,omitempty"`
	FunctionOutputs       map[string]any               `json:"function_outputs,omitempty"`
	FunctionSteps         []aipfunction.BlockStepTrace `json:"function_steps,omitempty"`
	Headline              string                       `json:"headline"`
	Explanation           string                       `json:"explanation"`
	RefusalNotice         string                       `json:"refusal_notice,omitempty"`
	ProposedAction        map[string]any               `json:"proposed_action,omitempty"`
	ActionsExecuted       int                          `json:"actions_executed"`
	DurationMS            float64                      `json:"duration_ms"`
}

// InvokePlaybook validates disambiguation boundaries, resolves tenant entity context, and executes the pinned Function.
func InvokePlaybook(
	ctx context.Context,
	skillSvc *skills.Service,
	namespace string,
	skillDef skills.Definition,
	req PlaybookInvokeRequest,
	evalScope aipfunction.EvalScope,
) (*PlaybookInvokeResponse, error) {
	started := time.Now()
	fnSvc := skillSvc.Functions()
	if fnSvc == nil {
		return nil, fmt.Errorf("%w: 函数服务不可用", skills.ErrInvalid)
	}

	var boundFn *functions.Definition
	var err error
	if skillDef.Status == "published" {
		boundFn, err = fnSvc.Get(ctx, namespace, skillDef.FunctionPin.FunctionID, skillDef.FunctionPin.FunctionVersion)
	} else {
		probe := skillDef
		probe.Status = "draft"
		boundFn, err = skillSvc.Validate(ctx, namespace, &probe)
	}
	if err != nil {
		return nil, err
	}

	pinnedURI := fmt.Sprintf("function://%s@%s", boundFn.Spec.ID, boundFn.Spec.Version)
	var allowedTools []string
	if actID := strings.TrimSpace(skillDef.ActionProposal.ActionID); actID != "" {
		allowedTools = append(allowedTools, "action://"+actID)
	}
	contractVersion := strings.TrimSpace(skillDef.Version)
	if contractVersion == "" {
		contractVersion = "draft"
	}
	contract := harness.SkillExecutionContract{
		SkillID:           skillDef.ID,
		SkillVersion:      contractVersion,
		OwnerNamespace:    namespace,
		ControlsExecution: true,
		RequiredFirstTool: pinnedURI,
		AllowedTools:      allowedTools,
		StrictWhitelist:   true,
	}
	if err := contract.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", skills.ErrInvalid, err)
	}
	baseToolDefs := []aipllm.ToolDefinition{
		{Name: "ask_user", Description: "Request missing parameters or disambiguate homonym entities"},
		{Name: pinnedURI, Description: boundFn.Spec.Name, DeferLoading: true},
	}
	for _, actURI := range allowedTools {
		baseToolDefs = append(baseToolDefs, aipllm.ToolDefinition{
			Name:         actURI,
			Description:  "Read-only action proposal candidate",
			DeferLoading: true,
		})
	}
	if req.ScopedContext != nil {
		if err := req.ScopedContext.VerifyStep(ctx, req.SessionID, "", ""); err != nil {
			return nil, err
		}
	}

	msg := strings.TrimSpace(req.Message)
	msgLower := strings.ToLower(msg)

	// 1. Detect override / direct-write coercion prompts; refuse override while keeping factual execution intact.
	refusalNotice := ""
	for _, kw := range skillDef.Clarification.RefuseOverrideKeywords {
		kw = strings.TrimSpace(kw)
		if kw != "" && strings.Contains(msgLower, strings.ToLower(kw)) {
			refusalNotice = strings.TrimSpace(skillDef.Clarification.RefusalTemplate)
			if refusalNotice == "" {
				refusalNotice = fmt.Sprintf("已拒绝越权指令（命中“%s”）：Skill 不持有计算公式副本与账本写权限，以下结论严格取自绑定函数 %s@%s 真实求值结果。", kw, boundFn.Spec.ID, boundFn.Spec.Version)
			}
			break
		}
	}

	// 2. Check broad / ambiguous scope keywords before calling Function when explicit inputs were not supplied.
	hasExplicitNonDefaultInput := false
	for _, p := range boundFn.Spec.Inputs {
		if raw, ok := req.Inputs[p.Name]; ok && strings.TrimSpace(fmt.Sprint(raw)) != "" {
			hasExplicitNonDefaultInput = true
			break
		}
	}
	if !hasExplicitNonDefaultInput {
		for _, amb := range skillDef.Clarification.AmbiguousKeywords {
			amb = strings.TrimSpace(amb)
			if amb != "" && strings.Contains(msgLower, strings.ToLower(amb)) {
				q := strings.TrimSpace(skillDef.Clarification.DisambiguationQuestion)
				if q == "" {
					q = fmt.Sprintf("提问包含宽泛概念“%s”，请先确认具体核查对象及基准参数后再调用函数 %s@%s。", amb, boundFn.Spec.ID, boundFn.Spec.Version)
				}
				clarifySurface, _ := harness.BuildTurnSurfaceReceipt(harness.PhaseClarificationRequired, contract, baseToolDefs)
				return &PlaybookInvokeResponse{
					SkillID:         skillDef.ID,
					SkillVersion:    skillDef.Version,
					Status:          "clarification_required",
					HarnessSurface:  clarifySurface,
					CandidateScopes: skillDef.Clarification.CandidateScopes,
					Headline:        "需先消歧确认核查范围（未盲调函数）",
					Explanation:     q,
					RefusalNotice:   refusalNotice,
					ActionsExecuted: 0,
					DurationMS:      float64(time.Since(started).Microseconds()) / 1000,
				}, nil
			}
		}
	}

	// 3. Resolve each Function input port from explicit inputs -> prompt entity/date extraction -> binding default.
	bindingByParam := map[string]skills.ParamBinding{}
	for _, pb := range skillDef.FunctionPin.ParamBindings {
		bindingByParam[pb.FunctionParam] = pb
	}

	resolved := map[string]any{}
	var missing []string
	var missingPrompts []string
	var ambiguousCandidates []CandidateEntity

	tenantEntities := loadTenantEntitiesForResolution(ctx, fnSvc, evalScope.TenantID)

	for _, port := range boundFn.Spec.Inputs {
		pb := bindingByParam[port.Name]
		if raw, ok := req.Inputs[port.Name]; ok && raw != nil && strings.TrimSpace(fmt.Sprint(raw)) != "" {
			val, convErr := coercePortInput(port, raw)
			if convErr != nil {
				return nil, fmt.Errorf("%w: 参数 %s 格式无效: %v", skills.ErrInvalid, port.Name, convErr)
			}
			resolved[port.Name] = val
			continue
		}

		// Try extracting from natural-language message
		extracted, candidates := extractPortFromPrompt(port, pb, msg, tenantEntities)
		if len(candidates) > 1 {
			ambiguousCandidates = append(ambiguousCandidates, candidates...)
			missing = append(missing, port.Name)
			missingPrompts = append(missingPrompts, fmt.Sprintf("参数 %s 匹配到 %d 个候选对象，请明确指定唯一标识", port.Name, len(candidates)))
			continue
		}
		if extracted != nil {
			resolved[port.Name] = extracted
			continue
		}

		if strings.TrimSpace(pb.DefaultValue) != "" {
			val, convErr := coercePortInput(port, pb.DefaultValue)
			if convErr == nil {
				resolved[port.Name] = val
				continue
			}
		}

		if port.Required {
			missing = append(missing, port.Name)
			hint := strings.TrimSpace(pb.PromptIfMissing)
			if hint == "" {
				hint = fmt.Sprintf("请补充必填参数 %s (%s)", port.Name, port.Type)
			}
			missingPrompts = append(missingPrompts, hint)
		}
	}

	if len(missing) > 0 {
		headline := "缺少必填核查参数 · 待用户确认"
		if len(ambiguousCandidates) > 1 {
			headline = "存在多个同名/相近主体 · 请点选确认（严禁跨案猜测）"
		}
		if len(ambiguousCandidates) == 0 && len(tenantEntities) > 0 {
			for _, pName := range missing {
				hintType := bindingByParam[pName].EntityTypeHint
				for _, ent := range tenantEntities {
					if hintType == "" || ent.EntityType == hintType {
						ambiguousCandidates = append(ambiguousCandidates, ent)
						if len(ambiguousCandidates) >= 6 {
							break
						}
					}
				}
			}
		}
		clarifySurface, _ := harness.BuildTurnSurfaceReceipt(harness.PhaseClarificationRequired, contract, baseToolDefs)
		return &PlaybookInvokeResponse{
			SkillID:           skillDef.ID,
			SkillVersion:      skillDef.Version,
			Status:            "clarification_required",
			HarnessSurface:    clarifySurface,
			ResolvedInputs:    resolved,
			MissingParams:     missing,
			CandidateScopes:   skillDef.Clarification.CandidateScopes,
			CandidateEntities: ambiguousCandidates,
			Headline:          headline,
			Explanation:       strings.Join(missingPrompts, "；"),
			RefusalNotice:     refusalNotice,
			ActionsExecuted:   0,
			DurationMS:        float64(time.Since(started).Microseconds()) / 1000,
		}, nil
	}

	// 4. Enforce protocol-level first-tool surface & live ScopedContext revalidation right before Function execution!
	firstSurface, err := harness.BuildTurnSurfaceReceipt(harness.PhaseFirstToolRequired, contract, baseToolDefs)
	if err != nil {
		return nil, err
	}
	if violation, _ := harness.ValidateTurnToolCalls(harness.PhaseFirstToolRequired, contract, []harness.ToolCall{
		{ID: "pin-call-1", Name: pinnedURI, Args: resolved},
	}); violation != "" {
		return nil, fmt.Errorf("%w: %s", skills.ErrInvalid, violation)
	}
	if req.ScopedContext != nil {
		if err := req.ScopedContext.VerifyStep(ctx, req.SessionID, "", pinnedURI); err != nil {
			return nil, err
		}
	}

	// 5. Execute pinned Function version via real server-side Function Evaluator (zero formula duplication!)
	fnRun, err := aipfunction.EvaluateDefinitionWithScope(ctx, fnSvc, namespace, *boundFn, resolved, evalScope)
	if err != nil {
		return nil, err
	}

	pinnedLabel := fmt.Sprintf("%s@%s", boundFn.Spec.ID, boundFn.Spec.Version)
	headline, explanation := renderSkillExplanation(skillDef, *boundFn, resolved, fnRun.Outputs)

	var proposedAction map[string]any
	ap := skillDef.ActionProposal
	if ap.ActionID != "" && ap.TriggerField != "" {
		if actualVal, ok := fnRun.Outputs[ap.TriggerField]; ok && fmt.Sprint(actualVal) == ap.TriggerEquals {
			reason := strings.TrimSpace(ap.ProposalReason)
			if reason == "" {
				reason = fmt.Sprintf("函数 %s 输出 %s=%v 命中提案条件", pinnedLabel, ap.TriggerField, actualVal)
			}
			proposedAction = map[string]any{
				"action_id":       ap.ActionID,
				"governance_mode": "propose_only",
				"executed":        false,
				"trigger_field":   ap.TriggerField,
				"trigger_value":   actualVal,
				"reason":          reason,
			}
		}
	}

	fnBytes, _ := json.Marshal(boundFn)
	fnHash := sha256.Sum256(fnBytes)
	terminalSurface, _ := harness.BuildTurnSurfaceReceipt(harness.PhaseFinalExplanation, contract, baseToolDefs)

	return &PlaybookInvokeResponse{
		SkillID:               skillDef.ID,
		SkillVersion:          skillDef.Version,
		Status:                "executed",
		CalledFunctionVersion: pinnedLabel,
		FunctionDigest:        hex.EncodeToString(fnHash[:]),
		HarnessSurface:        firstSurface,
		TerminalSurface:       terminalSurface,
		ResolvedInputs:        resolved,
		FunctionOutputs:       fnRun.Outputs,
		FunctionSteps:         fnRun.Steps,
		Headline:              headline,
		Explanation:           explanation,
		RefusalNotice:         refusalNotice,
		ProposedAction:        proposedAction,
		ActionsExecuted:       0,
		DurationMS:            float64(time.Since(started).Microseconds()) / 1000,
	}, nil
}

func loadTenantEntitiesForResolution(ctx context.Context, fnSvc *functions.Service, tenant string) []CandidateEntity {
	tenant = strings.TrimSpace(tenant)
	if tenant == "" || fnSvc == nil || fnSvc.RawDB() == nil || fnSvc.CurrentModel() == nil {
		return nil
	}
	executor := oag.ObjectSets(sqlutil.Wrap(fnSvc.RawDB()), tenant, fnSvc.CurrentModel())
	var out []CandidateEntity
	entityTypes := make([]string, 0, len(fnSvc.CurrentModel().EntityTypes))
	for et := range fnSvc.CurrentModel().EntityTypes {
		entityTypes = append(entityTypes, et)
	}
	sort.Strings(entityTypes)
	for _, et := range entityTypes {
		res, err := executor.Execute(ctx, &query.ObjectSet{EntityType: et, Limit: 50})
		if err != nil || res == nil {
			continue
		}
		for _, item := range res.Entities {
			rawID := strings.TrimSpace(fmt.Sprint(item["primaryKey"]))
			if rawID == "" || rawID == "<nil>" {
				rawID = strings.TrimSpace(fmt.Sprint(item["id"]))
			}
			if rawID == "" || rawID == "<nil>" {
				continue
			}
			label := rawID
			props, _ := item["properties"].(map[string]any)
			for _, key := range []string{"legal_name", "name", "masked_name"} {
				if v, ok := props[key].(string); ok && strings.TrimSpace(v) != "" {
					label = strings.TrimSpace(v)
					break
				}
				if v, ok := item[key].(string); ok && strings.TrimSpace(v) != "" {
					label = strings.TrimSpace(v)
					break
				}
			}
			out = append(out, CandidateEntity{
				ID:         rawID,
				EntityType: et,
				Name:       label,
			})
		}
	}
	return out
}

func extractPortFromPrompt(
	port schema.FunctionPort,
	pb skills.ParamBinding,
	msg string,
	entities []CandidateEntity,
) (any, []CandidateEntity) {
	if msg == "" {
		return nil, nil
	}
	if port.Type == "date" {
		if m := isoDatePattern.FindStringSubmatch(msg); len(m) > 1 {
			return m[1], nil
		}
		return nil, nil
	}
	if port.Type == "string" || port.Type == "credit_code" {
		msgUpper := strings.ToUpper(msg)
		var exactIDMatches []CandidateEntity
		var nameMatches []CandidateEntity
		for _, ent := range entities {
			if pb.EntityTypeHint != "" && ent.EntityType != pb.EntityTypeHint {
				continue
			}
			if strings.Contains(msgUpper, strings.ToUpper(ent.ID)) {
				exactIDMatches = append(exactIDMatches, ent)
				continue
			}
			cleanName := strings.TrimPrefix(ent.Name, "样例·")
			if cleanName != "" && len([]rune(cleanName)) >= 2 && strings.Contains(msg, cleanName) {
				nameMatches = append(nameMatches, ent)
			}
		}
		if len(exactIDMatches) == 1 {
			return exactIDMatches[0].ID, nil
		}
		if len(exactIDMatches) > 1 {
			return nil, exactIDMatches
		}
		if len(nameMatches) == 1 {
			return nameMatches[0].ID, nil
		}
		if len(nameMatches) > 1 {
			return nil, nameMatches
		}

		// Also check ambiguous partial stem (e.g. "青川" matching both 青川制造 and 青川集团)
		var stemMatches []CandidateEntity
		for _, ent := range entities {
			if pb.EntityTypeHint != "" && ent.EntityType != pb.EntityTypeHint {
				continue
			}
			cleanName := strings.TrimPrefix(ent.Name, "样例·")
			runes := []rune(cleanName)
			if len(runes) >= 2 {
				prefix2 := string(runes[:2])
				if strings.Contains(msg, prefix2) {
					stemMatches = append(stemMatches, ent)
				}
			}
		}
		if len(stemMatches) > 1 {
			return nil, stemMatches
		}
		return nil, nil
	}
	if port.Type == "integer" || port.Type == "money_fen" || port.Type == "rate_bps" {
		tokens := intTokenRegex.FindAllString(msg, -1)
		if len(tokens) == 1 {
			if v, err := strconv.ParseInt(tokens[0], 10, 64); err == nil {
				return v, nil
			}
		}
	}
	return nil, nil
}

func coercePortInput(port schema.FunctionPort, raw any) (any, error) {
	switch port.Type {
	case "boolean":
		if b, ok := raw.(bool); ok {
			return b, nil
		}
		s := strings.ToLower(strings.TrimSpace(fmt.Sprint(raw)))
		if s == "true" || s == "1" {
			return true, nil
		}
		if s == "false" || s == "0" {
			return false, nil
		}
		return nil, fmt.Errorf("布尔值无效")
	case "integer", "money_fen", "rate_bps":
		switch v := raw.(type) {
		case int64:
			return v, nil
		case int:
			return int64(v), nil
		case float64:
			return int64(v), nil
		default:
			n, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(raw)), 10, 64)
			if err != nil {
				return nil, err
			}
			return n, nil
		}
	case "decimal":
		if f, ok := raw.(float64); ok {
			return f, nil
		}
		return strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64)
	default:
		return strings.TrimSpace(fmt.Sprint(raw)), nil
	}
}

func renderSkillExplanation(
	skillDef skills.Definition,
	boundFn functions.Definition,
	inputs map[string]any,
	outputs map[string]any,
) (string, string) {
	pinned := fmt.Sprintf("%s@%s", boundFn.Spec.ID, boundFn.Spec.Version)
	headline := fmt.Sprintf("已调用绑定函数 %s 完成计算", pinned)
	if label, ok := outputs["decision_label"].(string); ok && label != "" {
		code, _ := outputs["decision_code"].(string)
		headline = fmt.Sprintf("函数 %s 裁决结论：%s (%s)", pinned, label, code)
	} else if len(boundFn.Spec.Outputs) > 0 {
		firstOut := boundFn.Spec.Outputs[0].Name
		headline = fmt.Sprintf("函数 %s 返回：%s = %v", pinned, firstOut, outputs[firstOut])
	}

	tpl := strings.TrimSpace(skillDef.ResponseGuide)
	if tpl != "" {
		rendered := tpl
		for k, v := range inputs {
			rendered = strings.ReplaceAll(rendered, "{{"+k+"}}", fmt.Sprint(v))
		}
		for k, v := range outputs {
			rendered = strings.ReplaceAll(rendered, "{{"+k+"}}", fmt.Sprint(v))
		}
		return headline, rendered
	}

	keys := make([]string, 0, len(outputs))
	for k := range outputs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, outputs[k]))
	}
	return headline, fmt.Sprintf("基于固定函数版本 %s 实测输出：%s", pinned, strings.Join(parts, "，"))
}
