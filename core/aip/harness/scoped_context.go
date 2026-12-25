package harness

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

// ScopedCoverage distinguishes complete loading, budget truncation, and verified empty results.
// Budget truncation must NEVER be reported to the model or caller as "no relevant records".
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

// ScopedLoadFunc returns the current authorization/fact revision and prioritized
// reference fragments authorized for (sessionID, model).
type ScopedLoadFunc func(ctx context.Context, sessionID, model string) (revision string, fragments []string, err error)

// ScopedCheckFunc revalidates that the grant and revision remain valid right before
// an outbound model call or a specific toolURI execution.
type ScopedCheckFunc func(ctx context.Context, sessionID, model, revision, toolURI string) error

// ScopedObserveFunc records which fragment indexes were packed into a request.
// Selection does not prove the model adopted those fragments.
type ScopedObserveFunc func(revision string, selectedIndexes []int)

// ScopedMaterialEnvelope represents the freshly assembled, non-persisted reference
// context for a single turn.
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

// ScopedContextBinding binds a Run to revocable, per-request OAG/case authorization.
// No fragment or callback is ever persisted into resumable history or global caches.
type ScopedContextBinding struct {
	bindingID string
	maxBytes  int
	load      ScopedLoadFunc
	check     ScopedCheckFunc
	observe   ScopedObserveFunc
	revision  string
}

// NewScopedContextBinding constructs and validates an isolated per-request context binding.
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

// WithObserver returns a shallow copy with an observation callback attached.
func (b *ScopedContextBinding) WithObserver(obs ScopedObserveFunc) *ScopedContextBinding {
	if b == nil {
		return nil
	}
	cp := *b
	cp.observe = obs
	return &cp
}

// Validate checks structural completeness of the binding.
func (b *ScopedContextBinding) Validate() error {
	if b == nil || b.bindingID == "" || b.maxBytes <= 0 || b.load == nil || b.check == nil {
		return ErrScopedBudgetInvalid
	}
	return nil
}

// VerifyStep revalidates the grant before a model request or tool invocation.
// Any cancellation, invalid binding, or failed check fails closed with ErrScopedContextRevoked.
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

// AssembleWithinBudget fetches fresh authorized fragments, revalidates the grant,
// deduplicates identical entries, and packs only whole UTF-8-valid fragments within maxBytes.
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
			cost++ // newline separator accounting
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
		b.observe(rev, slicesCloneInts(env.SelectedIndexes))
	}
	return env, nil
}

func slicesCloneInts(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	out := make([]int, len(in))
	copy(out, in)
	return out
}
