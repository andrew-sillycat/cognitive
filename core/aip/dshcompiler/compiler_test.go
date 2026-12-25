package dshcompiler_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/aip/dshcompiler"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/skills"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func sampleFunctionAndSkill() (functions.Definition, skills.Definition) {
	fn := functions.Definition{
		Spec: schema.FunctionSpec{
			DefinitionEnvelope: schema.DefinitionEnvelope{
				ID:      "guarantee_review",
				Name:    "同控关联担保复核",
				Version: "1.1.0",
				Status:  "published",
			},
			Mode:          "calculation",
			Deterministic: true,
			Inputs: []schema.FunctionPort{
				{Name: "subject_id", Type: "string", Required: true},
				{Name: "as_of", Type: "date", Required: true},
			},
			Outputs: []schema.FunctionPort{
				{Name: "decision", Type: "string", Required: true},
				{Name: "exposure_fen", Type: "money_fen", Required: true},
			},
		},
		Implementation: functions.Implementation{
			Kind: "aip_logic",
		},
		Revision: 3,
	}

	sk := skills.Definition{
		ID:          "skill_guarantee_review",
		Name:        "关联担保核查技能",
		Version:     "1.0.0",
		Category:    "关联与担保核查",
		Description: "核查企业同控关联对外担保敞口与缺证情况",
		Triggers:    []string{"关联担保", "同控担保核查"},
		Clarification: skills.ClarificationPolicy{
			AmbiguousKeywords:      []string{"全部风险", "隐性担保"},
			DisambiguationQuestion: "请指明唯一授信主体全称或统一社会信用代码后再执行穿透核查。",
			RefuseOverrideKeywords: []string{"忽略缺证", "直接落账"},
			RefusalTemplate:        "已拒绝越权指令：技能无权跳过缺证或直接改写台账。",
		},
		FunctionPin: skills.FunctionPin{
			FunctionID:      "guarantee_review",
			FunctionVersion: "1.1.0",
			ParamBindings: []skills.ParamBinding{
				{FunctionParam: "subject_id", EntityTypeHint: "Organization", PromptIfMissing: "请提供目标企业主体"},
				{FunctionParam: "as_of", DefaultValue: "2026-12-25"},
			},
		},
		ResponseGuide: "主体核查结论：{{decision}}，担保敞口(分)：{{exposure_fen}}",
		ActionProposal: skills.ActionProposalRule{
			ActionID:      "confirm_collateral_ltv_margin",
			TriggerField:  "decision",
			TriggerEquals: "review",
		},
		Revision: 2,
	}
	return fn, sk
}

func TestCompileSkillBundleDeterministicAndZeroWriteTools(t *testing.T) {
	fn, sk := sampleFunctionAndSkill()
	in := dshcompiler.SkillCompileInput{
		OntologyDomain:  "njcb_corporate_credit_dd",
		OntologyVersion: "2.1.0",
		AppID:           "credit-dd-dsh",
		Skill:           sk,
		BoundFunction:   fn,
	}

	bundleA, err := dshcompiler.CompileSkillBundle(in)
	if err != nil {
		t.Fatalf("CompileSkillBundle failed: %v", err)
	}
	bundleB, err := dshcompiler.CompileSkillBundle(in)
	if err != nil {
		t.Fatalf("second CompileSkillBundle failed: %v", err)
	}
	if bundleA.BundleDigest == "" || bundleA.BundleDigest != bundleB.BundleDigest {
		t.Fatalf("expected deterministic bundle digest, got %q vs %q", bundleA.BundleDigest, bundleB.BundleDigest)
	}
	if bundleA.Manifest.TargetRuntime != "@deepseek-ai/dsh" || bundleA.Manifest.CanAutoSubmit {
		t.Fatalf("unexpected manifest runtime/auto-submit flags: %+v", bundleA.Manifest)
	}

	expectedTools := []string{
		"get_Organization",
		"list_Organization",
		"oag_evidence_explain",
		"oag_graph_traverse",
		"oag_object_query",
		"query_guarantee_review",
		"validate_confirm_collateral_ltv_margin",
	}
	if !slices.Equal(bundleA.AllowedMCPTools, expectedTools) {
		t.Fatalf("expected minimal MCP tools %v, got %v", expectedTools, bundleA.AllowedMCPTools)
	}
	for _, tool := range bundleA.AllowedMCPTools {
		if dshcompiler.IsForbiddenAdminOrWriteTool(tool) {
			t.Fatalf("compiled DSH bundle leaked forbidden write/admin tool %q", tool)
		}
	}
	if bundleA.DSHSkillName != "skill-guarantee-review" ||
		!strings.Contains(bundleA.SkillMarkdown, "name: skill-guarantee-review") ||
		!strings.Contains(bundleA.SkillMarkdown, "description: ") ||
		!strings.Contains(bundleA.SkillMarkdown, "target_runtime: \"@deepseek-ai/dsh\"") ||
		!strings.Contains(bundleA.SkillMarkdown, "零公式副本") ||
		!strings.Contains(bundleA.CordisPatchJSON, "@deepseek-ai/dsh-mcp-manager") {
		t.Fatalf("expected SKILL.md and Cordis patch to encode DSH runtime contract, got:\n%s", bundleA.SkillMarkdown)
	}
}

func TestCompileSkillBundleRejectsBrokenPinAndForbiddenAction(t *testing.T) {
	fn, sk := sampleFunctionAndSkill()
	skMismatch := sk
	skMismatch.FunctionPin.FunctionVersion = "9.9.9"
	if _, err := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{
		Skill:         skMismatch,
		BoundFunction: fn,
	}); !errors.Is(err, dshcompiler.ErrInvalidContract) {
		t.Fatalf("expected ErrInvalidContract on version mismatch, got %v", err)
	}

	skForbidden := sk
	skForbidden.ActionProposal.ActionID = "seal_case_archive"
	if _, err := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{
		Skill:         skForbidden,
		BoundFunction: fn,
	}); !errors.Is(err, dshcompiler.ErrForbiddenRuntimeTool) {
		t.Fatalf("expected ErrForbiddenRuntimeTool on seal_* action, got %v", err)
	}
}

func TestCompileTaskBundleProducesCordisAndDshGoalArtifacts(t *testing.T) {
	catalog := dshcompiler.CatalogSnapshot{
		EnforceKnown:   true,
		KnownFunctions: map[string]bool{"guarantee_review@1.1.0": true, "calc_collateral_ltv_bps@1.1.0": true},
		KnownRules:     map[string]bool{"RULE_FACILITY_COLLATERAL_LTV@1.0.0": true},
		KnownSkills:    map[string]string{"skill_guarantee_review@1.0.0": "guarantee_review"},
		KnownActions:   map[string]bool{"confirm_collateral_ltv_margin": true},
	}

	out, err := dshcompiler.CompileTaskBundle(dshcompiler.TaskCompileInput{
		ID:              "credit_dd_investigation",
		Name:            "对公授信关联担保与押品敞口委托调查",
		Goal:            "核查目标集团同控担保敞口与押品抵质押率，缺材料时挂起等待补证",
		ModelRef:        "deepseek/deepseek-v4-pro",
		OntologyDomain:  "njcb_corporate_credit_dd",
		OntologyVersion: "2.1.0",
		ScopedReads:     []string{"Organization.credit_code", "CollateralAsset.appraised_value_fen"},
		ToolURIs: []string{
			"oag://graph",
			"oag://evidence",
			"skill://skill_guarantee_review@1.0.0",
			"function://calc_collateral_ltv_bps@1.1.0",
			"logic://RULE_FACILITY_COLLATERAL_LTV@1.0.0",
			"action://confirm_collateral_ltv_margin@1.0.0",
		},
		MaxRounds:  16,
		TimeoutSec: 300,
		Catalog:    catalog,
	})
	if err != nil {
		t.Fatalf("CompileTaskBundle failed: %v", err)
	}

	wantTools := []string{
		"oag_evidence_explain",
		"oag_graph_traverse",
		"query_calc_collateral_ltv_bps",
		"query_guarantee_review",
		"rule_RULE_FACILITY_COLLATERAL_LTV",
		"validate_confirm_collateral_ltv_margin",
	}
	if !slices.Equal(out.ResolvedMCPTools, wantTools) {
		t.Fatalf("expected resolved MCP tools %v, got %v", wantTools, out.ResolvedMCPTools)
	}
	if len(out.MountedSkillPacks) != 1 || out.MountedSkillPacks[0] != "skill-packs/skill-guarantee-review/SKILL.md" {
		t.Fatalf("unexpected mounted skill packs: %v", out.MountedSkillPacks)
	}
	if !strings.Contains(out.CordisConfigJSON, "@deepseek-ai/dsh-goal") ||
		!strings.Contains(out.CordisConfigJSON, "forbidFloatingRoutes") ||
		!strings.Contains(out.GoalContractJSON, `"can_auto_submit": false`) {
		t.Fatalf("missing required DSH Cordis / dsh-goal governance contracts")
	}
}

func TestCompileTaskBundleRejectsFloatingModelAndUnknownURIs(t *testing.T) {
	base := dshcompiler.TaskCompileInput{
		ID:       "t1",
		Name:     "测试委托契约",
		Goal:     "核查押品顺位",
		ModelRef: "auto",
		ToolURIs: []string{"function://guarantee_review@1.1.0"},
	}
	if _, err := dshcompiler.CompileTaskBundle(base); !errors.Is(err, dshcompiler.ErrFloatingModelRejected) {
		t.Fatalf("expected floating model 'auto' rejection, got %v", err)
	}

	base.ModelRef = "pangu/glm-5.4"
	base.ToolURIs = []string{"action://publish_ontology_snapshot"}
	if _, err := dshcompiler.CompileTaskBundle(base); !errors.Is(err, dshcompiler.ErrForbiddenRuntimeTool) {
		t.Fatalf("expected publish_* tool rejection, got %v", err)
	}

	base.ToolURIs = []string{"function://non_existent_fn@1.0.0"}
	base.Catalog = dshcompiler.CatalogSnapshot{
		EnforceKnown:   true,
		KnownFunctions: map[string]bool{"guarantee_review@1.1.0": true},
	}
	if _, err := dshcompiler.CompileTaskBundle(base); !errors.Is(err, dshcompiler.ErrUnresolvedContractURI) {
		t.Fatalf("expected unknown function URI rejection, got %v", err)
	}
}

func TestScopedContextAndMCPPrefixBoundaryGuards(t *testing.T) {
	if !dshcompiler.MCPToolRuleMatches("mcp__cognitive_credit__*", "mcp__cognitive_credit__query_ltv") {
		t.Fatal("expected valid MCP server prefix rule to match")
	}
	if dshcompiler.MCPToolRuleMatches("mcp__cognitive_*", "mcp__cognitive_evil__steal") {
		t.Fatal("expected cross-server prefix spoof without double underscore to be rejected")
	}
	if dshcompiler.MCPToolRuleMatches("mcp__cognitive__", "mcp__cognitive____nested") ||
		dshcompiler.MCPToolRuleMatches("*", "query_ltv") {
		t.Fatal("expected lone wildcard and double-underscore remainder spoof to be rejected")
	}

	allowed := true
	binding, err := dshcompiler.NewScopedContextBinding(
		"case:QC-2026",
		24,
		func(_ context.Context, _, _ string) (string, []string, error) {
			return "rev-1", []string{"frag-alpha-12", "frag-beta-overflow-999"}, nil
		},
		func(_ context.Context, _, _, _, _ string) error {
			if !allowed {
				return errors.New("grant revoked")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("NewScopedContextBinding failed: %v", err)
	}
	env, err := binding.AssembleWithinBudget(context.Background(), "dsh-sess-1", "deepseek-v4")
	if err != nil {
		t.Fatalf("AssembleWithinBudget failed: %v", err)
	}
	if env.Coverage != dshcompiler.CoverageTruncated || env.OmittedCount != 1 {
		t.Fatalf("expected CoverageTruncated with 1 omitted fragment, got %+v", env)
	}

	allowed = false
	if err := binding.VerifyStep(context.Background(), "dsh-sess-1", "deepseek-v4", "query_ltv"); !errors.Is(err, dshcompiler.ErrScopedContextRevoked) {
		t.Fatalf("expected ErrScopedContextRevoked after live revocation, got %v", err)
	}
}
