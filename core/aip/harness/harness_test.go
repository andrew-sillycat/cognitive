package harness_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"dintal.io/harvest/aip/harness"
	aipllm "dintal.io/harvest/aip/llm"
)

func TestSkillExecutionContractNarrowsSurfaceAcrossAllPhases(t *testing.T) {
	base := []aipllm.ToolDefinition{
		{Name: "ask_user", Description: "Ask user for missing inputs"},
		{Name: "function://guarantee_review@1.1.0", Description: "Pinned guarantee review", DeferLoading: true},
		{Name: "function://calc_collateral_ltv_bps@1.1.0", Description: "LTV calc", DeferLoading: true},
		{Name: "action://freeze_lgfv_redline_facility@2.1.0", Description: "Propose redline freeze", DeferLoading: true},
	}

	contract := harness.SkillExecutionContract{
		SkillID:           "skill_guarantee_review",
		SkillVersion:      "1.0.0",
		OwnerNamespace:    "project:ws-credit",
		ControlsExecution: true,
		RequiredFirstTool: "function://guarantee_review@1.1.0",
		AllowedTools:      []string{"action://freeze_lgfv_redline_facility@2.1.0"},
		StrictWhitelist:   true,
	}

	// 1. Clarification phase -> ONLY ask_user is visible; calling function is rejected.
	clarifyReceipt, err := harness.BuildTurnSurfaceReceipt(harness.PhaseClarificationRequired, contract, base)
	if err != nil {
		t.Fatalf("PhaseClarificationRequired unexpected error: %v", err)
	}
	if len(clarifyReceipt.VisibleTools) != 1 || clarifyReceipt.VisibleTools[0] != "ask_user" {
		t.Fatalf("expected only [ask_user] in clarification phase, got %v", clarifyReceipt.VisibleTools)
	}
	if violation, _ := harness.ValidateTurnToolCalls(harness.PhaseClarificationRequired, contract, []harness.ToolCall{
		{ID: "c1", Name: "function://guarantee_review@1.1.0"},
	}); violation == "" {
		t.Fatal("expected calling function during clarification phase to be rejected")
	}

	// 2. First-tool phase -> ONLY pinned function is visible, and its DeferLoading is cleared!
	firstDefs, key, err := harness.ProjectToolSurface(harness.PhaseFirstToolRequired, contract, base)
	if err != nil {
		t.Fatalf("PhaseFirstToolRequired unexpected error: %v", err)
	}
	if key != "+skill-first:function://guarantee_review@1.1.0" || len(firstDefs) != 1 {
		t.Fatalf("unexpected first-tool surface: key=%s defs=%+v", key, firstDefs)
	}
	if firstDefs[0].DeferLoading {
		t.Fatal("expected single deferred first-tool to have DeferLoading cleared for strict providers")
	}
	if violation, _ := harness.ValidateTurnToolCalls(harness.PhaseFirstToolRequired, contract, []harness.ToolCall{
		{ID: "c2", Name: "function://calc_collateral_ltv_bps@1.1.0"},
	}); violation == "" {
		t.Fatal("expected non-pinned first tool call to be rejected")
	}

	// 3. Controlled phase -> out-of-whitelist call escalates to human approval instead of running silently.
	violation, escalated := harness.ValidateTurnToolCalls(harness.PhaseControlledTools, contract, []harness.ToolCall{
		{ID: "ok-1", Name: "action://freeze_lgfv_redline_facility@2.1.0"},
		{ID: "esc-2", Name: "function://calc_collateral_ltv_bps@1.1.0"},
	})
	if violation != "" || !escalated["esc-2"] || escalated["ok-1"] {
		t.Fatalf("expected esc-2 escalated and ok-1 allowed, got violation=%q escalated=%v", violation, escalated)
	}

	// 4. Final explanation phase -> 0 tools exposed; any tool call is rejected.
	finalDefs, finalKey, err := harness.ProjectToolSurface(harness.PhaseFinalExplanation, contract, base)
	if err != nil || len(finalDefs) != 0 || finalKey != "+skill-final-text" {
		t.Fatalf("expected empty final tool surface, got defs=%v key=%s err=%v", finalDefs, finalKey, err)
	}
	if violation, _ := harness.ValidateTurnToolCalls(harness.PhaseFinalExplanation, contract, []harness.ToolCall{
		{ID: "c3", Name: "ask_user"},
	}); violation == "" {
		t.Fatal("expected tool call in final explanation phase to be rejected")
	}
}

func TestSkillExecutionContractFailsClosedWhenIncomplete(t *testing.T) {
	bad := harness.SkillExecutionContract{
		SkillID:           "skill_orphan",
		SkillVersion:      "",
		ControlsExecution: true,
	}
	if _, _, err := harness.ProjectToolSurface(harness.PhaseFirstToolRequired, bad, nil); !errors.Is(err, harness.ErrMissingSkillContract) {
		t.Fatalf("expected ErrMissingSkillContract on missing version/first-tool, got %v", err)
	}
}

func TestScopedContextBindingRevokesMidRunAndFlagsTruncation(t *testing.T) {
	ctx := context.Background()
	revoked := false
	var observed []int

	binding, err := harness.NewScopedContextBinding(
		"tenant-njcb:case-dd-001",
		48,
		func(_ context.Context, _, _ string) (string, []string, error) {
			return "rev-20261225-01", []string{
				"M56: 一号厂房评估净值 6000万",
				"M56: 一号厂房评估净值 6000万", // duplicate must be deduplicated
				"M78: 承租方已签署无条件破租承诺函（原件核验通过）",
			}, nil
		},
		func(_ context.Context, _, _, rev, _ string) error {
			if revoked {
				return errors.New("case authorization revoked")
			}
			if rev != "" && rev != "rev-20261225-01" {
				return errors.New("stale revision")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("NewScopedContextBinding failed: %v", err)
	}
	binding = binding.WithObserver(func(_ string, idxs []int) {
		observed = idxs
	})

	env, err := binding.AssembleWithinBudget(ctx, "sess-1", "claude-opus-4-8")
	if err != nil {
		t.Fatalf("AssembleWithinBudget failed: %v", err)
	}
	// Fragment 0 fits (27 bytes), duplicate fragment 1 skipped, fragment 2 exceeds 48-byte budget -> CoverageTruncated!
	if env.Coverage != harness.CoverageTruncated || len(env.Fragments) != 1 || env.OmittedCount != 1 {
		t.Fatalf("expected CoverageTruncated with 1 packed and 1 omitted fragment, got %+v", env)
	}
	if len(observed) != 1 || observed[0] != 0 {
		t.Fatalf("expected observed indexes [0], got %v", observed)
	}

	// Simulate mid-run revocation before tool call: VerifyStep must fail closed immediately!
	revoked = true
	if err := binding.VerifyStep(ctx, "sess-1", "claude-opus-4-8", "function://guarantee_review@1.1.0"); !errors.Is(err, harness.ErrScopedContextRevoked) {
		t.Fatalf("expected ErrScopedContextRevoked after case revocation, got %v", err)
	}
}

func TestPermissionModesAndMCPPrefixSanitization(t *testing.T) {
	// Reserved auto_approve must fail closed
	if _, err := (harness.RunPolicy{PermissionMode: harness.PermissionAutoApprove}).Validate(); !errors.Is(err, harness.ErrUnsupportedPermissionMode) {
		t.Fatalf("expected ErrUnsupportedPermissionMode, got %v", err)
	}

	// MCP double-underscore sanitization guard: mcp__credit__* must NOT match mcp__credit__sub__leak or mcp__credit___bad
	if !harness.PermissionRuleMatches("mcp__credit__*", "mcp__credit__query_guarantee") {
		t.Fatal("expected legitimate MCP tool to match server wildcard")
	}
	if harness.PermissionRuleMatches("mcp__credit__*", "mcp__credit__other__spoof") {
		t.Fatal("expected nested double-underscore server spoof to be rejected")
	}
	if harness.PermissionRuleMatches("mcp__credit__*", "mcp__credit___leading_underscore") {
		t.Fatal("expected leading underscore ambiguity to be rejected")
	}

	// Unattended dont_ask mode hides ask_user and returns PolicyDeniedError for unallowed tools
	admitted := []string{"ask_user", "mcp__credit__query_guarantee", "action://freeze_lgfv"}
	policy, err := (harness.RunPolicy{
		PermissionMode:       harness.PermissionDontAsk,
		PermissionAllowRules: []string{"mcp__credit__*"},
	}).Validate()
	if err != nil {
		t.Fatalf("Validate dont_ask failed: %v", err)
	}
	visible := harness.DeriveVisibleToolNames(admitted, policy, nil)
	for _, v := range visible {
		if v == "ask_user" {
			t.Fatal("dont_ask must automatically hide ask_user from visible tools")
		}
	}
	if err := harness.CheckToolAdmission(admitted, policy, "mcp__credit__query_guarantee", false, false); err != nil {
		t.Fatalf("expected allowed MCP query to pass in dont_ask mode, got %v", err)
	}
	denyErr := harness.CheckToolAdmission(admitted, policy, "action://freeze_lgfv", false, true)
	if !harness.IsPolicyDenied(denyErr) {
		t.Fatalf("expected PolicyDeniedError for unallowed tool in dont_ask mode, got %v", denyErr)
	}
}

func TestToolLoopGuardBreaksOnlyOnEvidenceOfNoProgress(t *testing.T) {
	guard := harness.NewToolLoopGuard(harness.ToolLoopGuardPolicy{
		IdenticalCallLimit:  4,
		ArgParseStreakLimit: 4,
		NoProgressHintLimit: 2,
		NoProgressStopLimit: 3,
	})

	// User denials never count toward loop breaker even if repeated 5 times
	for i := 0; i < 5; i++ {
		v := guard.ObserveRound([]harness.ToolRoundObservation{{
			Name:      "action://freeze",
			Args:      map[string]any{"id": "ORG-A"},
			Content:   "denied by reviewer",
			IsError:   true,
			ErrorKind: harness.ErrKindUserDenied,
		}})
		if v.Stop {
			t.Fatalf("user_denied must never trip ToolLoopGuard (round %d)", i+1)
		}
	}

	// Parallel batch with 3 identical failing calls in ONE round counts only ONCE
	for round := 1; round <= 3; round++ {
		v := guard.ObserveRound([]harness.ToolRoundObservation{
			{Name: "query_fn", Args: map[string]any{"b": 2, "a": 1}, Content: "timeout", IsError: true, ErrorKind: harness.ErrKindExecution},
			{Name: "query_fn", Args: map[string]any{"a": 1, "b": 2}, Content: "timeout", IsError: true, ErrorKind: harness.ErrKindExecution},
		})
		if v.Stop {
			t.Fatalf("expected round %d (< 4) not to stop yet", round)
		}
	}
	// 4th round with identical canonical args & error triggers repeated_tool_failure!
	v4 := guard.ObserveRound([]harness.ToolRoundObservation{
		{Name: "query_fn", Args: map[string]any{"a": 1, "b": 2}, Content: "timeout", IsError: true, ErrorKind: harness.ErrKindExecution},
	})
	if !v4.Stop || v4.ErrorCode != "repeated_tool_failure" {
		t.Fatalf("expected 4th identical failing round to stop with repeated_tool_failure, got %+v", v4)
	}

	// Stale empty results across rounds: round 1 seen, round 2 stale #1, round 3 stale #2 (injects [NO PROGRESS]), round 4 stale #3 (stops!)
	staleGuard := harness.NewToolLoopGuard(harness.ToolLoopGuardPolicy{
		NoProgressHintLimit: 2,
		NoProgressStopLimit: 3,
	})
	emptyVariants := []string{"[]", "{}", "null", ""}
	for idx, raw := range emptyVariants {
		obs := []harness.ToolRoundObservation{{
			Name:      "search_entities",
			Args:      map[string]any{"q": "青川"},
			Content:   raw,
			RawOutput: raw,
		}}
		verdict := staleGuard.ObserveRound(obs)
		if idx == 2 && !strings.Contains(obs[0].Content, "[NO PROGRESS]") {
			t.Fatalf("expected [NO PROGRESS] hint injected on 2nd stale round, got %q", obs[0].Content)
		}
		if idx == 3 && (!verdict.Stop || verdict.ErrorCode != "tool_no_progress") {
			t.Fatalf("expected 3rd stale round to stop with tool_no_progress, got %+v", verdict)
		}
	}
}
