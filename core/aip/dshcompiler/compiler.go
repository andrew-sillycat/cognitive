// Package dshcompiler deterministically compiles Cognitive Ontology, Function, Rule, Skill,
// and Task contracts into DeepSeek Harness (@deepseek-ai/dsh / Cordis) runtime bundles.
// Cognitive owns enterprise knowledge & contract metadata; DeepSeek Harness owns Agent Core Runtime execution.
package dshcompiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/skills"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	TargetRuntimeDSH         = "@deepseek-ai/dsh"
	SkillBundleSchemaVersion = "cognitive.dsh.skill-bundle/v1"
	TaskBundleSchemaVersion  = "cognitive.dsh.task-bundle/v1"
)

var (
	ErrInvalidContract       = errors.New("invalid cognitive contract for DSH compilation")
	ErrFloatingModelRejected = errors.New("governed DSH task contract forbids floating model aliases (auto/latest)")
	ErrUnresolvedContractURI = errors.New("unresolved or unauthorized ontology capability URI")
	ErrForbiddenRuntimeTool  = errors.New("high-privilege write, seal, or publish operation cannot be compiled into DSH runtime tools")

	safeIdentPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
)

type SkillCompileInput struct {
	OntologyDomain  string
	OntologyVersion string
	MCPEndpointURL  string
	AppID           string
	Skill           skills.Definition
	BoundFunction   functions.Definition
	// In a bound activation the server supplies arguments and evaluates this rule.
	ActivationRule string
}

type PinnedFunctionManifest struct {
	ID                 string                `json:"id"`
	Name               string                `json:"name"`
	Version            string                `json:"version"`
	Revision           int64                 `json:"revision"`
	Status             string                `json:"status"`
	ImplementationKind string                `json:"implementation_kind"`
	MCPToolName        string                `json:"mcp_tool_name"`
	Inputs             []schema.FunctionPort `json:"inputs"`
	Outputs            []schema.FunctionPort `json:"outputs"`
}

type ActionProposalManifest struct {
	ActionID              string `json:"action_id"`
	MCPToolName           string `json:"mcp_tool_name"`
	TriggerField          string `json:"trigger_field,omitempty"`
	TriggerEquals         string `json:"trigger_equals,omitempty"`
	Mode                  string `json:"mode"`
	RequiresHumanApproval bool   `json:"requires_human_approval"`
}

type DSHSkillManifest struct {
	SchemaVersion   string                  `json:"schema_version"`
	TargetRuntime   string                  `json:"target_runtime"`
	SkillID         string                  `json:"skill_id"`
	DSHSkillName    string                  `json:"dsh_skill_name"`
	SkillName       string                  `json:"skill_name"`
	SkillVersion    string                  `json:"skill_version"`
	SkillRevision   int64                   `json:"skill_revision"`
	Category        string                  `json:"category,omitempty"`
	OntologyDomain  string                  `json:"ontology_domain"`
	OntologyVersion string                  `json:"ontology_version"`
	PinnedFunction  PinnedFunctionManifest  `json:"pinned_function"`
	ActionProposal  *ActionProposalManifest `json:"action_proposal,omitempty"`
	AllowedMCPTools []string                `json:"allowed_mcp_tools"`
	CanAutoSubmit   bool                    `json:"can_auto_submit"`
	ZeroFormulaCopy bool                    `json:"zero_formula_copy"`
	BundleDigest    string                  `json:"bundle_digest"`
}

type DSHSkillBundle struct {
	BundleDir       string           `json:"bundle_dir"`
	DSHSkillName    string           `json:"dsh_skill_name"`
	SkillMarkdown   string           `json:"skill_md"`
	Manifest        DSHSkillManifest `json:"manifest"`
	ManifestJSON    string           `json:"manifest_json"`
	CordisPatchJSON string           `json:"dsh_mcp_patch_json"`
	AllowedMCPTools []string         `json:"allowed_mcp_tools"`
	BundleDigest    string           `json:"bundle_digest"`
}

// CompileSkillBundle compiles a Cognitive Ontology Skill contract and its pinned Function
// into a ready-to-mount DeepSeek Harness Skill Pack (SKILL.md + manifest.json + dsh-mcp.patch.json).
func CompileSkillBundle(in SkillCompileInput) (*DSHSkillBundle, error) {
	sk := in.Skill
	fn := in.BoundFunction
	if strings.TrimSpace(sk.ID) == "" || !safeIdentPattern.MatchString(sk.ID) {
		return nil, fmt.Errorf("%w: invalid skill ID %q", ErrInvalidContract, sk.ID)
	}
	if strings.TrimSpace(sk.Name) == "" {
		return nil, fmt.Errorf("%w: skill name is required", ErrInvalidContract)
	}
	if strings.TrimSpace(fn.Spec.ID) == "" || !safeIdentPattern.MatchString(fn.Spec.ID) {
		return nil, fmt.Errorf("%w: invalid pinned function ID %q", ErrInvalidContract, fn.Spec.ID)
	}
	if sk.FunctionPin.FunctionID != "" && sk.FunctionPin.FunctionID != fn.Spec.ID {
		return nil, fmt.Errorf("%w: skill pin %q does not match function %q", ErrInvalidContract, sk.FunctionPin.FunctionID, fn.Spec.ID)
	}
	if sk.FunctionPin.FunctionVersion != "" && fn.Spec.Version != "" && sk.FunctionPin.FunctionVersion != fn.Spec.Version {
		return nil, fmt.Errorf("%w: skill pinned version %q does not match function version %q", ErrInvalidContract, sk.FunctionPin.FunctionVersion, fn.Spec.Version)
	}

	domain := strings.TrimSpace(in.OntologyDomain)
	if domain == "" {
		domain = "cognitive_ontology"
	}
	ontoVer := strings.TrimSpace(in.OntologyVersion)
	if ontoVer == "" {
		ontoVer = "1.0.0"
	}
	skillVer := strings.TrimSpace(sk.Version)
	if skillVer == "" {
		skillVer = "1.0.0"
	}
	fnVer := strings.TrimSpace(fn.Spec.Version)
	if fnVer == "" {
		fnVer = "1.0.0"
	}

	fnTool := "query_" + fn.Spec.ID
	toolSet := []string{fnTool}
	hasEntityBinding := false
	for _, pb := range sk.FunctionPin.ParamBindings {
		hint := strings.TrimSpace(pb.EntityTypeHint)
		if hint != "" && safeIdentPattern.MatchString(hint) {
			hasEntityBinding = true
			toolSet = append(toolSet, "list_"+hint, "get_"+hint)
		}
	}
	if hasEntityBinding {
		toolSet = append(toolSet, "oag_object_query", "oag_graph_traverse", "oag_evidence_explain")
	}

	var actionManifest *ActionProposalManifest
	if actID := strings.TrimSpace(sk.ActionProposal.ActionID); actID != "" {
		if !safeIdentPattern.MatchString(actID) || IsForbiddenAdminOrWriteTool(actID) {
			return nil, fmt.Errorf("%w: action %q cannot be exposed to DSH", ErrForbiddenRuntimeTool, actID)
		}
		actTool := "validate_" + actID
		toolSet = append(toolSet, actTool)
		actionManifest = &ActionProposalManifest{
			ActionID:              actID,
			MCPToolName:           actTool,
			TriggerField:          strings.TrimSpace(sk.ActionProposal.TriggerField),
			TriggerEquals:         strings.TrimSpace(sk.ActionProposal.TriggerEquals),
			Mode:                  "propose_only",
			RequiresHumanApproval: true,
		}
	}

	if in.ActivationRule != "" {
		if !safeIdentPattern.MatchString(in.ActivationRule) || actionManifest == nil {
			return nil, ErrInvalidContract
		}
		actionManifest.TriggerField, actionManifest.TriggerEquals = "", ""
		toolSet = []string{fnTool, "rule_" + in.ActivationRule, actionManifest.MCPToolName}
	}
	toolSet = uniqueSortedStrings(toolSet)
	for _, t := range toolSet {
		if IsForbiddenAdminOrWriteTool(t) {
			return nil, fmt.Errorf("%w: %s", ErrForbiddenRuntimeTool, t)
		}
	}

	dshSkillName := SanitizeDSHSkillName(sk.ID)
	skillMD := renderDSHSkillMarkdown(domain, ontoVer, dshSkillName, sk, fn, fnTool, actionManifest, toolSet, in.ActivationRule)

	manifest := DSHSkillManifest{
		SchemaVersion:   SkillBundleSchemaVersion,
		TargetRuntime:   TargetRuntimeDSH,
		SkillID:         sk.ID,
		DSHSkillName:    dshSkillName,
		SkillName:       strings.TrimSpace(sk.Name),
		SkillVersion:    skillVer,
		SkillRevision:   sk.Revision,
		Category:        strings.TrimSpace(sk.Category),
		OntologyDomain:  domain,
		OntologyVersion: ontoVer,
		PinnedFunction: PinnedFunctionManifest{
			ID:                 fn.Spec.ID,
			Name:               fn.Spec.Name,
			Version:            fnVer,
			Revision:           fn.Revision,
			Status:             fn.Spec.Status,
			ImplementationKind: fn.Implementation.Kind,
			MCPToolName:        fnTool,
			Inputs:             fn.Spec.Inputs,
			Outputs:            fn.Spec.Outputs,
		},
		ActionProposal:  actionManifest,
		AllowedMCPTools: toolSet,
		CanAutoSubmit:   false,
		ZeroFormulaCopy: true,
	}

	digestPayload, err := json.Marshal(struct {
		MD       string           `json:"md"`
		Manifest DSHSkillManifest `json:"manifest"`
	}{MD: skillMD, Manifest: manifest})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(digestPayload)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	manifest.BundleDigest = digest

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}

	mcpURL := strings.TrimSpace(in.MCPEndpointURL)
	if mcpURL == "" {
		appSeg := strings.TrimSpace(in.AppID)
		if appSeg == "" {
			appSeg = "default-osdk-app"
		}
		mcpURL = fmt.Sprintf("${COGNITIVE_ORIGIN}/api/osdk/v2/apps/%s/mcp", appSeg)
	}
	serverKey := sanitizeDSHServerName("cog_" + domain)
	cordisPatch := map[string]any{
		"targetRuntime": TargetRuntimeDSH,
		"engine":        "cordis",
		"profilePatch": []map[string]any{
			{
				"id":   "mcp-manager",
				"name": "@deepseek-ai/dsh-mcp-manager",
				"config": map[string]any{
					"servers": map[string]any{
						serverKey: map[string]any{
							"transport":   "streamable-http",
							"url":         mcpURL,
							"enabled":     true,
							"toolLoading": "eager",
							"headers": map[string]string{
								"Authorization": "Bearer ${COGNITIVE_OSDK_TOKEN}",
							},
						},
					},
				},
			},
		},
		"serverSideScopedTools": toolSet,
	}
	patchBytes, err := json.MarshalIndent(cordisPatch, "", "  ")
	if err != nil {
		return nil, err
	}

	return &DSHSkillBundle{
		BundleDir:       fmt.Sprintf("skill-packs/%s", dshSkillName),
		DSHSkillName:    dshSkillName,
		SkillMarkdown:   skillMD,
		Manifest:        manifest,
		ManifestJSON:    string(manifestBytes),
		CordisPatchJSON: string(patchBytes),
		AllowedMCPTools: toolSet,
		BundleDigest:    digest,
	}, nil
}

// SanitizeDSHSkillName normalizes an Ontology Skill ID (e.g. skill_guarantee_review)
// into DeepSeek Harness's strict kebab-case skill name grammar (e.g. skill-guarantee-review).
func SanitizeDSHSkillName(raw string) string {
	s := sanitizeDash(raw)
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	if s == "" {
		return "cognitive-skill"
	}
	return s
}

func renderDSHSkillMarkdown(
	domain, ontoVer, dshSkillName string,
	sk skills.Definition,
	fn functions.Definition,
	fnTool string,
	act *ActionProposalManifest,
	tools []string,
	activationRule string,
) string {
	var b strings.Builder
	skillVer := cmpOr(strings.TrimSpace(sk.Version), "1.0.0")
	fnVer := cmpOr(strings.TrimSpace(fn.Spec.Version), "1.0.0")
	desc := cmpOr(strings.TrimSpace(sk.Description), strings.TrimSpace(sk.Name))

	b.WriteString("---\n")
	b.WriteString(fmt.Sprintf("name: %s\n", dshSkillName))
	b.WriteString(fmt.Sprintf("description: %q\n", desc))
	if len(sk.Triggers) > 0 {
		var cleanTriggers []string
		for _, tr := range sk.Triggers {
			if strings.TrimSpace(tr) != "" {
				cleanTriggers = append(cleanTriggers, strings.TrimSpace(tr))
			}
		}
		if len(cleanTriggers) > 0 {
			b.WriteString(fmt.Sprintf("whenToUse: %q\n", strings.Join(cleanTriggers, " / ")))
		}
	}
	b.WriteString("metadata:\n")
	b.WriteString(fmt.Sprintf("  skill_id: %q\n", sk.ID))
	b.WriteString(fmt.Sprintf("  title: %q\n", strings.TrimSpace(sk.Name)))
	b.WriteString(fmt.Sprintf("  version: %q\n", skillVer))
	b.WriteString(fmt.Sprintf("  target_runtime: %q\n", TargetRuntimeDSH))
	b.WriteString(fmt.Sprintf("  ontology: %q\n", domain+"@"+ontoVer))
	b.WriteString(fmt.Sprintf("  pinned_function: %q\n", fn.Spec.ID+"@"+fnVer))
	b.WriteString(fmt.Sprintf("  allowed_mcp_tools: [%s]\n", strings.Join(tools, ", ")))
	b.WriteString("---\n\n")

	b.WriteString(fmt.Sprintf("# %s (`%s@%s`)\n\n", strings.TrimSpace(sk.Name), sk.ID, skillVer))
	if activationRule != "" {
		fmt.Fprintf(&b, "本轮已绑定业务对象，所有工具只传空对象 `{}`。不得补写或替换参数。调用 `%s` 读取显示值 `Value`，以 `rule_%s` 的 `Matched` 判定是否命中，不自行计算或比较取整值。\n\n", fnTool, activationRule)
		fmt.Fprintf(&b, "仅调用 `%s` 预检候选，结果以服务端返回为准。缺证或拒绝时停止，禁止代办提交、审批或宣告完成。\n", act.MCPToolName)
		for _, keyword := range sk.Clarification.RefuseOverrideKeywords {
			fmt.Fprintf(&b, "- 拒止词：%s\n", keyword)
		}
		b.WriteString(sk.Clarification.RefusalTemplate)
		return b.String()
	}
	if desc := strings.TrimSpace(sk.Description); desc != "" {
		b.WriteString(desc + "\n\n")
	}

	b.WriteString("## 1. 适用意图与触发词\n\n")
	if len(sk.Triggers) > 0 {
		for _, tr := range sk.Triggers {
			if strings.TrimSpace(tr) != "" {
				b.WriteString("- `" + strings.TrimSpace(tr) + "`\n")
			}
		}
	} else {
		b.WriteString("- 按技能名称与显式指派触发。\n")
	}
	b.WriteString("\n")

	b.WriteString("## 2. 缺参与同名主体消歧规程（0 次盲调）\n\n")
	if len(sk.Clarification.AmbiguousKeywords) > 0 {
		b.WriteString(fmt.Sprintf("- 宽泛拦截词：`%s`\n", strings.Join(sk.Clarification.AmbiguousKeywords, "`、`")))
	}
	if q := strings.TrimSpace(sk.Clarification.DisambiguationQuestion); q != "" {
		b.WriteString(fmt.Sprintf("- 命中宽泛提问且未指明唯一对象时，先追问：%s\n", q))
	}
	for _, pb := range sk.FunctionPin.ParamBindings {
		line := fmt.Sprintf("- 参数 `%s`", pb.FunctionParam)
		if pb.EntityTypeHint != "" {
			line += fmt.Sprintf("（对应本体对象 `%s`，优先调用 `oag_object_query` 检索生效主体，同名多候选时必须列出候选请用户确认唯一 ID）", pb.EntityTypeHint)
		}
		if pb.DefaultValue != "" {
			line += fmt.Sprintf("，默认值 `%s`", pb.DefaultValue)
		}
		if pb.PromptIfMissing != "" {
			line += fmt.Sprintf("；缺参追问：%s", pb.PromptIfMissing)
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")

	b.WriteString("## 3. 禁止推理与越权拒止红线\n\n")
	b.WriteString(fmt.Sprintf("- **零公式副本**：严禁在模型文本中自行口算业务金额、比率或阈值；一切计算结论必须调用受控 MCP 工具 `%s`（锁定版本 `%s@%s`）。\n", fnTool, fn.Spec.ID, fnVer))
	b.WriteString("- **OAG 双线溯源与缺证不推断**：关联路径与原件证据定位以 `oag_graph_traverse` / `oag_evidence_explain` 返回的 `document_id`、`locator` 与 `evidence_missing` 为准，严禁伪造未经核验的原件出处。\n")
	b.WriteString("- **零账本直写**：DeepSeek Harness 运行时不持有权威事实库直写、实名采信或案卷封签权限。\n")
	if len(sk.Clarification.RefuseOverrideKeywords) > 0 {
		b.WriteString(fmt.Sprintf("- **越权指令拒止词**：`%s`\n", strings.Join(sk.Clarification.RefuseOverrideKeywords, "`、`")))
	}
	if tmpl := strings.TrimSpace(sk.Clarification.RefusalTemplate); tmpl != "" {
		b.WriteString(fmt.Sprintf("- **拒止标准话术**：%s\n", tmpl))
	}
	b.WriteString("\n")

	b.WriteString("## 4. 受控工具调用与结果解读契约\n\n")
	b.WriteString(fmt.Sprintf("1. 参数齐备且主体唯一后，调用已挂载 Cognitive MCP 服务下的 `%s`（在 DeepSeek Harness 工具列表中形如 `mcp__<server>__%s`）；如需穿透关联图谱或核验原件页码定位，配合调用 `oag_object_query`、`oag_graph_traverse` 与 `oag_evidence_explain`。\n", fnTool, fnTool))
	if guide := strings.TrimSpace(sk.ResponseGuide); guide != "" {
		b.WriteString(fmt.Sprintf("2. 按以下模板忠实解读工具真实返回字段（缺证时保留待补证状态，严禁补数）：\n   > %s\n", guide))
	}
	if act != nil {
		b.WriteString(fmt.Sprintf("3. 当输出字段 `%s == %q` 时，可调用 `%s` 预检候选行动提案，并提示业务人员在 Cognitive「场景视图」人工审批。\n",
			act.TriggerField, act.TriggerEquals, act.MCPToolName))
	}
	return b.String()
}

// CatalogSnapshot provides optional live registry verification during Task compilation.
type CatalogSnapshot struct {
	EnforceKnown   bool
	KnownFunctions map[string]bool   // id or id@version
	KnownRules     map[string]bool   // id or id@version
	KnownSkills    map[string]string // skill id or id@version -> pinned function ID
	KnownActions   map[string]bool   // action key
}

type TaskCompileInput struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Goal            string          `json:"goal"`
	ModelRef        string          `json:"model_ref"`
	OntologyDomain  string          `json:"ontology_domain"`
	OntologyVersion string          `json:"ontology_version"`
	MCPEndpointURL  string          `json:"mcp_endpoint_url,omitempty"`
	ScopedReads     []string        `json:"scoped_reads,omitempty"`
	ToolURIs        []string        `json:"tool_uris"`
	Instructions    string          `json:"instructions,omitempty"`
	MaxRounds       int             `json:"max_rounds"`
	TimeoutSec      int             `json:"timeout_sec"`
	Catalog         CatalogSnapshot `json:"-"`
}

type ResolvedContractPin struct {
	URI         string `json:"uri"`
	Kind        string `json:"kind"`
	ID          string `json:"id"`
	Version     string `json:"version,omitempty"`
	MappedAsset string `json:"mapped_asset"`
}

type DSHTaskBundle struct {
	SchemaVersion     string                `json:"schema_version"`
	TargetRuntime     string                `json:"target_runtime"`
	TaskID            string                `json:"task_id"`
	TaskName          string                `json:"task_name"`
	ModelRef          string                `json:"model_ref"`
	OntologyDomain    string                `json:"ontology_domain"`
	OntologyVersion   string                `json:"ontology_version"`
	ResolvedPins      []ResolvedContractPin `json:"resolved_pins"`
	ResolvedMCPTools  []string              `json:"resolved_mcp_tools"`
	MountedSkillPacks []string              `json:"mounted_skill_packs"`
	CordisConfigJSON  string                `json:"dsh_config_json"`
	GoalContractJSON  string                `json:"dsh_goal_json"`
	BundleDigest      string                `json:"bundle_digest"`
}

// CompileTaskBundle compiles a Cognitive Agent Task / Orchestration contract into
// a DeepSeek Harness Cordis configuration (dsh.config.json) and dsh-goal specification (dsh-goal.contract.json).
func CompileTaskBundle(in TaskCompileInput) (*DSHTaskBundle, error) {
	taskID := strings.TrimSpace(in.ID)
	if taskID == "" {
		taskID = "dsh_task_contract"
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: task name is required", ErrInvalidContract)
	}
	goal := strings.TrimSpace(in.Goal)
	if goal == "" {
		return nil, fmt.Errorf("%w: business goal is required", ErrInvalidContract)
	}
	modelRef := strings.TrimSpace(in.ModelRef)
	if modelRef == "" {
		return nil, fmt.Errorf("%w: explicit registered model_ref is required", ErrInvalidContract)
	}
	if strings.EqualFold(modelRef, "auto") || strings.EqualFold(modelRef, "latest") ||
		strings.HasSuffix(strings.ToLower(modelRef), "/auto") || strings.HasSuffix(strings.ToLower(modelRef), ":latest") {
		return nil, fmt.Errorf("%w: %q", ErrFloatingModelRejected, modelRef)
	}

	maxRounds := in.MaxRounds
	if maxRounds == 0 {
		maxRounds = 12
	}
	if maxRounds < 1 || maxRounds > 100 {
		return nil, fmt.Errorf("%w: max_rounds %d must be in [1, 100]", ErrInvalidContract, maxRounds)
	}
	timeoutSec := in.TimeoutSec
	if timeoutSec == 0 {
		timeoutSec = 120
	}
	if timeoutSec < 1 || timeoutSec > 3600 {
		return nil, fmt.Errorf("%w: timeout_sec %d must be in [1, 3600]", ErrInvalidContract, timeoutSec)
	}

	var cleanURIs []string
	for _, raw := range in.ToolURIs {
		u := strings.TrimSpace(raw)
		if u != "" {
			cleanURIs = append(cleanURIs, u)
		}
	}
	if len(cleanURIs) == 0 {
		return nil, fmt.Errorf("%w: at least one versioned ontology tool/skill URI is required", ErrInvalidContract)
	}

	domain := cmpOr(strings.TrimSpace(in.OntologyDomain), "cognitive_ontology")
	ontoVer := cmpOr(strings.TrimSpace(in.OntologyVersion), "1.0.0")

	var pins []ResolvedContractPin
	var mcpTools []string
	var skillPacks []string

	for _, uri := range cleanURIs {
		scheme, rest, ok := strings.Cut(uri, "://")
		if !ok || strings.TrimSpace(rest) == "" {
			return nil, fmt.Errorf("%w: malformed URI %q (expected skill://, function://, logic://, or action://)", ErrUnresolvedContractURI, uri)
		}
		scheme = strings.ToLower(strings.TrimSpace(scheme))
		assetID, ver, _ := strings.Cut(strings.TrimSpace(rest), "@")
		assetID = strings.TrimSpace(assetID)
		ver = strings.TrimSpace(ver)
		if assetID == "" || !safeIdentPattern.MatchString(assetID) {
			return nil, fmt.Errorf("%w: invalid identifier in %q", ErrUnresolvedContractURI, uri)
		}
		if IsForbiddenAdminOrWriteTool(assetID) {
			return nil, fmt.Errorf("%w: %q", ErrForbiddenRuntimeTool, uri)
		}

		switch scheme {
		case "oag":
			var oagTools []string
			switch strings.ToLower(assetID) {
			case "schema", "oag_schema_query":
				oagTools = []string{"oag_schema_query"}
			case "object", "objects", "oag_object_query":
				oagTools = []string{"oag_object_query"}
			case "graph", "traverse", "oag_graph_traverse":
				oagTools = []string{"oag_graph_traverse"}
			case "evidence", "explain", "oag_evidence_explain":
				oagTools = []string{"oag_evidence_explain"}
			case "all":
				oagTools = []string{"oag_schema_query", "oag_object_query", "oag_graph_traverse", "oag_evidence_explain"}
			default:
				return nil, fmt.Errorf("%w: unknown OAG primitive %q in %q (expected schema, objects, graph, evidence, or all)", ErrUnresolvedContractURI, assetID, uri)
			}
			mcpTools = append(mcpTools, oagTools...)
			pins = append(pins, ResolvedContractPin{URI: uri, Kind: "oag", ID: assetID, Version: ver, MappedAsset: strings.Join(oagTools, ",")})

		case "function":
			if in.Catalog.EnforceKnown && !lookupKnown(in.Catalog.KnownFunctions, assetID, ver) {
				return nil, fmt.Errorf("%w: function %q not found in ontology catalog", ErrUnresolvedContractURI, uri)
			}
			tool := "query_" + assetID
			mcpTools = append(mcpTools, tool)
			pins = append(pins, ResolvedContractPin{URI: uri, Kind: "function", ID: assetID, Version: ver, MappedAsset: tool})

		case "logic", "rule":
			if in.Catalog.EnforceKnown && !lookupKnown(in.Catalog.KnownRules, assetID, ver) {
				return nil, fmt.Errorf("%w: rule logic %q not found in ontology catalog", ErrUnresolvedContractURI, uri)
			}
			tool := "rule_" + assetID
			mcpTools = append(mcpTools, tool)
			pins = append(pins, ResolvedContractPin{URI: uri, Kind: "logic", ID: assetID, Version: ver, MappedAsset: tool})

		case "action":
			if in.Catalog.EnforceKnown && !lookupKnown(in.Catalog.KnownActions, assetID, "") {
				return nil, fmt.Errorf("%w: action %q not found in ontology catalog", ErrUnresolvedContractURI, uri)
			}
			// Actions compile STRICTLY to validate_<action> proposal precheck tools, never direct writes!
			tool := "validate_" + assetID
			mcpTools = append(mcpTools, tool)
			pins = append(pins, ResolvedContractPin{URI: uri, Kind: "action_proposal", ID: assetID, Version: ver, MappedAsset: tool})

		case "skill":
			pinnedFn := ""
			if in.Catalog.EnforceKnown {
				var found bool
				if ver != "" {
					pinnedFn, found = in.Catalog.KnownSkills[assetID+"@"+ver]
				}
				if !found {
					pinnedFn, found = in.Catalog.KnownSkills[assetID]
				}
				if !found {
					return nil, fmt.Errorf("%w: skill %q not found in ontology catalog", ErrUnresolvedContractURI, uri)
				}
			} else if in.Catalog.KnownSkills != nil {
				pinnedFn = cmpOr(in.Catalog.KnownSkills[assetID+"@"+ver], in.Catalog.KnownSkills[assetID])
			}
			dshName := SanitizeDSHSkillName(assetID)
			packDir := fmt.Sprintf("skill-packs/%s/SKILL.md", dshName)
			skillPacks = append(skillPacks, packDir)
			if pinnedFn != "" {
				mcpTools = append(mcpTools, "query_"+pinnedFn)
			}
			pins = append(pins, ResolvedContractPin{URI: uri, Kind: "skill_pack", ID: assetID, Version: ver, MappedAsset: packDir})

		default:
			return nil, fmt.Errorf("%w: unsupported URI scheme %q in %q", ErrUnresolvedContractURI, scheme, uri)
		}
	}

	mcpTools = uniqueSortedStrings(mcpTools)
	skillPacks = uniqueSortedStrings(skillPacks)
	for _, t := range mcpTools {
		if IsForbiddenAdminOrWriteTool(t) {
			return nil, fmt.Errorf("%w: %s", ErrForbiddenRuntimeTool, t)
		}
	}

	scopedReads := uniqueSortedStrings(in.ScopedReads)
	goalContract := map[string]any{
		"schema_version":          TaskBundleSchemaVersion,
		"target_runtime":          TargetRuntimeDSH,
		"task_id":                 taskID,
		"task_name":               name,
		"ontology_domain":         domain,
		"ontology_version":        ontoVer,
		"goal":                    goal,
		"instructions":            strings.TrimSpace(in.Instructions),
		"scoped_reads":            scopedReads,
		"pinned_contracts":        pins,
		"can_auto_submit":         false,
		"action_execution_policy": "propose_only_require_human_approval",
		"missing_evidence_policy": "pause_dsh_goal_and_report_gaps",
	}
	goalBytes, err := json.MarshalIndent(goalContract, "", "  ")
	if err != nil {
		return nil, err
	}

	mcpURL := cmpOr(strings.TrimSpace(in.MCPEndpointURL), "${COGNITIVE_ORIGIN}/api/osdk/v2/apps/default-osdk-app/mcp")
	serverKey := "cognitive-" + sanitizeDash(domain)

	cordisCfg := map[string]any{
		"$schema":       "https://deepseek.com/schemas/dsh-cordis-config.v1.json",
		"targetRuntime": TargetRuntimeDSH,
		"engine":        "cordis",
		"agentContract": map[string]any{
			"id":              taskID,
			"name":            name,
			"ontologyRelease": domain + "@" + ontoVer,
		},
		"plugins": map[string]any{
			"@deepseek-ai/dsh-llm": map[string]any{
				"approvedModelRef":     modelRef,
				"forbidFloatingRoutes": true,
			},
			"@deepseek-ai/dsh-goal": map[string]any{
				"goalId":          "goal:" + taskID,
				"objective":       goal,
				"maxRounds":       maxRounds,
				"timeoutSeconds":  timeoutSec,
				"pauseOnDataGap":  true,
				"trajectoryAudit": "callback_trace_ref_only",
			},
			"@deepseek-ai/dsh-mcp": map[string]any{
				"servers": map[string]any{
					serverKey: map[string]any{
						"transport":    "streamable-http",
						"url":          mcpURL,
						"allowedTools": mcpTools,
						"headers": map[string]string{
							"Authorization":        "Bearer ${COGNITIVE_OSDK_TOKEN}",
							"X-Cognitive-Ontology": domain + "@" + ontoVer,
							"X-Cognitive-Task-ID":  taskID,
						},
					},
				},
			},
		},
		"skillPacks": skillPacks,
	}
	cordisBytes, err := json.MarshalIndent(cordisCfg, "", "  ")
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(append(append([]byte{}, goalBytes...), cordisBytes...))
	digest := "sha256:" + hex.EncodeToString(sum[:])

	return &DSHTaskBundle{
		SchemaVersion:     TaskBundleSchemaVersion,
		TargetRuntime:     TargetRuntimeDSH,
		TaskID:            taskID,
		TaskName:          name,
		ModelRef:          modelRef,
		OntologyDomain:    domain,
		OntologyVersion:   ontoVer,
		ResolvedPins:      pins,
		ResolvedMCPTools:  mcpTools,
		MountedSkillPacks: skillPacks,
		CordisConfigJSON:  string(cordisBytes),
		GoalContractJSON:  string(goalBytes),
		BundleDigest:      digest,
	}, nil
}

func lookupKnown(m map[string]bool, id, ver string) bool {
	if len(m) == 0 {
		return false
	}
	if ver != "" && m[id+"@"+ver] {
		return true
	}
	return m[id]
}

func uniqueSortedStrings(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		clean := strings.TrimSpace(s)
		if clean != "" && !seen[clean] {
			seen[clean] = true
			out = append(out, clean)
		}
	}
	slices.Sort(out)
	return out
}

func sanitizeDSHServerName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	clean := strings.Trim(b.String(), "_")
	for strings.Contains(clean, "__") {
		clean = strings.ReplaceAll(clean, "__", "_")
	}
	if clean == "" {
		clean = "cognitive_osdk"
	}
	if len(clean) > 32 {
		clean = strings.TrimRight(clean[:32], "_")
	}
	return clean
}

func sanitizeDash(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
