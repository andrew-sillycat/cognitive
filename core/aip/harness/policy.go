package harness

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// PermissionMode governs how a Harness Run handles tool authorization and human interaction.
type PermissionMode string

const (
	// PermissionAlwaysAsk is the interactive default: out-of-grant or sensitive calls
	// require explicit human confirmation, and ask_user disambiguation is enabled.
	PermissionAlwaysAsk PermissionMode = "always_ask"
	// PermissionDontAsk is unattended execution: ask_user is hidden from the visible
	// surface, calls matching PermissionAllowRules execute, and all other calls fail
	// closed for that call alone as policy_denied without parking for a human.
	PermissionDontAsk PermissionMode = "dont_ask"
	// PermissionAutoApprove is reserved and explicitly rejected fail-closed.
	PermissionAutoApprove PermissionMode = "auto_approve"
)

var (
	ErrUnsupportedPermissionMode = errors.New("unsupported permission mode: auto_approve is reserved and rejected")
	ErrBudgetInvalid             = errors.New("invalid execution budget")
)

// PolicyDeniedError represents a rule-based or unattended scope refusal (counts
// toward the repeated-failure loop guard, distinct from interactive user_denied).
type PolicyDeniedError struct {
	ToolName string
	Reason   string
}

func (e *PolicyDeniedError) Error() string {
	return fmt.Sprintf("policy_denied [%s]: %s", e.ToolName, e.Reason)
}

// IsPolicyDenied reports whether err is a typed PolicyDeniedError.
func IsPolicyDenied(err error) bool {
	var target *PolicyDeniedError
	return errors.As(err, &target)
}

// ExecutionBudget bounds a single Harness Run's iteration count, wall-clock duration, and token usage.
type ExecutionBudget struct {
	MaxSteps      int           `json:"max_steps"`
	MaxTokenTotal int           `json:"max_token_total,omitempty"`
	Timeout       time.Duration `json:"timeout"`
}

// Normalize applies safe defaults (12 steps, 120s timeout) and rejects out-of-range caps.
func (b ExecutionBudget) Normalize() (ExecutionBudget, error) {
	out := b
	if out.MaxSteps == 0 {
		out.MaxSteps = 12
	}
	if out.Timeout == 0 {
		out.Timeout = 120 * time.Second
	}
	if out.MaxSteps < 1 || out.MaxSteps > 100 {
		return ExecutionBudget{}, fmt.Errorf("%w: max_steps %d must be in [1, 100]", ErrBudgetInvalid, out.MaxSteps)
	}
	if out.Timeout < time.Second || out.Timeout > time.Hour {
		return ExecutionBudget{}, fmt.Errorf("%w: timeout %s must be in [1s, 1h]", ErrBudgetInvalid, out.Timeout)
	}
	if out.MaxTokenTotal < 0 {
		return ExecutionBudget{}, fmt.Errorf("%w: max_token_total cannot be negative", ErrBudgetInvalid)
	}
	return out, nil
}

// RunPolicy defines the frozen security, tool-visibility, budget, and loop-guard envelope for one Run.
type RunPolicy struct {
	PermissionMode       PermissionMode        `json:"permission_mode"`
	PermissionAllowRules []string              `json:"permission_allow_rules,omitempty"`
	AllowedTools         []string              `json:"allowed_tools,omitempty"`
	DeniedTools          []string              `json:"denied_tools,omitempty"`
	Budget               ExecutionBudget       `json:"budget"`
	LoopGuard            ToolLoopGuardPolicy   `json:"loop_guard"`
	ScopedContext        *ScopedContextBinding `json:"-"`
}

// Validate normalizes empty mode to always_ask and rejects reserved/invalid modes or budgets.
func (p RunPolicy) Validate() (RunPolicy, error) {
	out := p
	if out.PermissionMode == "" {
		out.PermissionMode = PermissionAlwaysAsk
	}
	if out.PermissionMode == PermissionAutoApprove {
		return RunPolicy{}, ErrUnsupportedPermissionMode
	}
	if out.PermissionMode != PermissionAlwaysAsk && out.PermissionMode != PermissionDontAsk {
		return RunPolicy{}, fmt.Errorf("unknown permission mode %q", out.PermissionMode)
	}
	budget, err := out.Budget.Normalize()
	if err != nil {
		return RunPolicy{}, err
	}
	out.Budget = budget
	if out.ScopedContext != nil {
		if err := out.ScopedContext.Validate(); err != nil {
			return RunPolicy{}, err
		}
	}
	return out, nil
}

// PermissionRuleMatches matches an exact tool name or a safe trailing-* prefix.
// A lone "*" matches nothing. For MCP sanitized server prefixes ("mcp__<server>__*"),
// the remainder after "mcp__<server>__" must neither start with "_" nor contain "__"
// so a server ID ending in a sanitized character cannot spoof a sibling server.
func PermissionRuleMatches(rule, toolName string) bool {
	rule = strings.TrimSpace(rule)
	toolName = strings.TrimSpace(toolName)
	if rule == "" || toolName == "" || rule == "*" {
		return false
	}
	if !strings.HasSuffix(rule, "*") {
		return rule == toolName
	}
	prefix := strings.TrimSuffix(rule, "*")
	if prefix == "" || strings.Contains(prefix, "*") {
		return false
	}
	if !strings.HasPrefix(toolName, prefix) {
		return false
	}
	rest := strings.TrimPrefix(toolName, prefix)
	if rest == "" {
		return false
	}
	if strings.HasPrefix(prefix, "mcp__") && strings.HasSuffix(prefix, "__") {
		if strings.HasPrefix(rest, "_") || strings.Contains(rest, "__") {
			return false
		}
	}
	return true
}

// DeriveVisibleToolNames computes the Run-start visibility fence:
// visible = (AllowedTools empty ? admitted : AllowedTools ∩ admitted) − DeniedTools,
// plus automatic hiding of interactive tools ("ask_user") in dont_ask mode.
func DeriveVisibleToolNames(admitted []string, policy RunPolicy, interactiveTools map[string]bool) []string {
	denied := make(map[string]bool, len(policy.DeniedTools))
	for _, d := range policy.DeniedTools {
		if d != "" {
			denied[d] = true
		}
	}
	var allowFilter map[string]bool
	if len(policy.AllowedTools) > 0 {
		allowFilter = make(map[string]bool, len(policy.AllowedTools))
		for _, a := range policy.AllowedTools {
			if a != "" {
				allowFilter[a] = true
			}
		}
	}
	isDontAsk := policy.PermissionMode == PermissionDontAsk
	out := make([]string, 0, len(admitted))
	seen := make(map[string]bool, len(admitted))
	for _, name := range admitted {
		if name == "" || seen[name] || denied[name] {
			continue
		}
		if allowFilter != nil && !allowFilter[name] {
			continue
		}
		if isDontAsk && (name == "ask_user" || interactiveTools[name]) {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// CheckToolAdmission verifies whether toolName is permitted to execute under policy.
// Returns nil if allowed immediately, *PolicyDeniedError if blocked by scope or
// unattended dont_ask rules, or ErrInteractiveApprovalRequired when interactive
// confirmation is needed.
var ErrInteractiveApprovalRequired = errors.New("interactive human approval required")

func CheckToolAdmission(
	admitted []string,
	policy RunPolicy,
	toolName string,
	requiresInteraction bool,
	requiresApproval bool,
) error {
	if !slices.Contains(admitted, toolName) {
		return fmt.Errorf("unknown tool %q not in admitted catalog", toolName)
	}
	visible := DeriveVisibleToolNames(admitted, policy, map[string]bool{toolName: requiresInteraction})
	if !slices.Contains(visible, toolName) {
		return &PolicyDeniedError{
			ToolName: toolName,
			Reason:   "当前运行作用域已隐藏或禁用该工具",
		}
	}
	if policy.PermissionMode == PermissionDontAsk {
		if requiresInteraction || toolName == "ask_user" {
			return &PolicyDeniedError{
				ToolName: toolName,
				Reason:   "无人值守运行：禁止向用户发起交互式提问",
			}
		}
		for _, rule := range policy.PermissionAllowRules {
			if PermissionRuleMatches(rule, toolName) {
				return nil
			}
		}
		return &PolicyDeniedError{
			ToolName: toolName,
			Reason:   "无人值守运行：此操作不在本次放行范围内",
		}
	}
	if requiresApproval {
		return ErrInteractiveApprovalRequired
	}
	return nil
}
