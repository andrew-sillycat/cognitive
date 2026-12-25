package dshcompiler

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

// ScopedCoverage distinguishes complete loading, budget truncation, and verified empty results
// when DeepSeek Harness callbacks pull authorized context from Cognitive.
type ScopedCoverage string

const (
	CoverageComplete      ScopedCoverage = "complete"
	CoverageTruncated     ScopedCoverage = "truncated"
	CoverageEmptyVerified ScopedCoverage = "empty_verified"
)

var (
	ErrScopedContextRevoked = errors.New("scoped context unavailable or revoked: restart with current authorization")
	ErrScopedBudgetInvalid  = errors.New("scoped context binding requires non-empty binding ID, positive maxBytes, load, and check")
)

type ScopedLoadFunc func(ctx context.Context, sessionID, model string) (revision string, fragments []string, err error)
type ScopedCheckFunc func(ctx context.Context, sessionID, model, revision, toolURI string) error
type ScopedObserveFunc func(revision string, selectedIndexes []int)

type ScopedMaterialEnvelope struct {
	BindingID       string         `json:"binding_id"`
	Revision        string         `json:"revision"`
	Fragments       []string       `json:"fragments"`
	SelectedIndexes []int          `json:"selected_indexes"`
	OmittedCount    int            `json:"omitted_count"`
	UsedBytes       int            `json:"used_bytes"`
	MaxBytes        int            `json:"max_bytes"`
	Coverage        ScopedCoverage `json:"coverage"`
}

// ScopedContextBinding enforces per-callback live authorization when an external
// DeepSeek Harness session invokes Cognitive MCP / Function endpoints.
type ScopedContextBinding struct {
	bindingID string
	maxBytes  int
	load      ScopedLoadFunc
	check     ScopedCheckFunc
	observe   ScopedObserveFunc
	revision  string
}

func NewScopedContextBinding(
	bindingID string,
	maxBytes int,
	load ScopedLoadFunc,
	check ScopedCheckFunc,
) (*ScopedContextBinding, error) {
	b := &ScopedContextBinding{
		bindingID: strings.TrimSpace(bindingID),
		maxBytes:  maxBytes,
		load:      load,
		check:     check,
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *ScopedContextBinding) WithObserver(obs ScopedObserveFunc) *ScopedContextBinding {
	if b == nil {
		return nil
	}
	cp := *b
	cp.observe = obs
	return &cp
}

func (b *ScopedContextBinding) Validate() error {
	if b == nil || b.bindingID == "" || b.maxBytes <= 0 || b.load == nil || b.check == nil {
		return ErrScopedBudgetInvalid
	}
	return nil
}

func (b *ScopedContextBinding) VerifyStep(ctx context.Context, sessionID, model, toolURI string) error {
	if b == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.Validate(); err != nil {
		return ErrScopedContextRevoked
	}
	if err := b.check(ctx, sessionID, model, b.revision, toolURI); err != nil {
		return ErrScopedContextRevoked
	}
	return ctx.Err()
}

func (b *ScopedContextBinding) AssembleWithinBudget(
	ctx context.Context,
	sessionID string,
	model string,
) (*ScopedMaterialEnvelope, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rev, rawFragments, err := b.load(ctx, sessionID, model)
	if err != nil {
		return nil, ErrScopedContextRevoked
	}
	b.revision = rev
	if err := b.VerifyStep(ctx, sessionID, model, ""); err != nil {
		return nil, err
	}

	env := &ScopedMaterialEnvelope{
		BindingID: b.bindingID,
		Revision:  rev,
		MaxBytes:  b.maxBytes,
	}

	seen := make(map[string]bool, len(rawFragments))
	for idx, frag := range rawFragments {
		frag = strings.TrimSpace(frag)
		if frag == "" || seen[frag] {
			continue
		}
		if !utf8.ValidString(frag) {
			return nil, ErrScopedContextRevoked
		}
		seen[frag] = true
		cost := len(frag)
		if len(env.Fragments) > 0 {
			cost++
		}
		if env.UsedBytes+cost > b.maxBytes {
			env.OmittedCount++
			continue
		}
		env.Fragments = append(env.Fragments, frag)
		env.SelectedIndexes = append(env.SelectedIndexes, idx)
		env.UsedBytes += cost
	}

	switch {
	case env.OmittedCount > 0:
		env.Coverage = CoverageTruncated
	case len(env.Fragments) == 0:
		env.Coverage = CoverageEmptyVerified
	default:
		env.Coverage = CoverageComplete
	}

	if b.observe != nil {
		cp := make([]int, len(env.SelectedIndexes))
		copy(cp, env.SelectedIndexes)
		b.observe(rev, cp)
	}
	return env, nil
}

// MCPToolRuleMatches matches an exact MCP tool name or a safe trailing-* server prefix.
// A lone "*" matches nothing, and "mcp__<server>__*" enforces the double-underscore server boundary.
func MCPToolRuleMatches(rule, toolName string) bool {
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
	if strings.HasPrefix(prefix, "mcp__") {
		if !strings.HasSuffix(prefix, "__") {
			return false
		}
		if strings.HasPrefix(rest, "_") || strings.Contains(rest, "__") {
			return false
		}
	}
	return true
}

// IsForbiddenAdminOrWriteTool enforces the hard architectural boundary: direct ledger writes,
// named adoption, rule exemptions, case sealing, and asset publication are NEVER compiled
// into DeepSeek Harness MCP toolsets.
func IsForbiddenAdminOrWriteTool(toolName string) bool {
	clean := strings.ToLower(strings.TrimSpace(toolName))
	if clean == "" {
		return true
	}
	forbiddenPrefixes := []string{
		"submit_",
		"execute_action_",
		"commit_",
		"seal_",
		"publish_",
		"approve_",
		"adopt_",
		"exempt_",
		"delete_",
		"drop_",
	}
	for _, p := range forbiddenPrefixes {
		if strings.HasPrefix(clean, p) || strings.Contains(clean, "__"+p) {
			return true
		}
	}
	return false
}
