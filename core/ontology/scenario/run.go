// Package scenario runs a read-only comparison on one already authorized
// baseline. Hosts supply isolated views and their existing business evaluators.
package scenario

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
)

const (
	Baseline   = "baseline"
	Shocked    = "shocked"
	Remediated = "remediated"
)

var ErrInvalid = errors.New("scenario: invalid plan or change")

// Adjust applies one non-negative override or a relative change in basis
// points. Only the final amount is rounded (toward zero). Domain limits
// and the choice of editable properties remain the host's responsibility.
func Adjust(before int64, override *int64, deltaBps int64) (int64, error) {
	if before < 0 || deltaBps < -10000 {
		return 0, ErrInvalid
	}
	if override != nil {
		if *override < 0 || deltaBps != 0 {
			return 0, ErrInvalid
		}
		return *override, nil
	}
	factor, err := exact.Add(10000, deltaBps)
	if err != nil {
		return 0, err
	}
	return exact.MulDiv(before, factor, 10000)
}

// Inputs describes the edit for the cumulative change digest. Apply only
// receives the child view. Neither callback should write to an external store.
type Edit[S any] struct {
	Inputs any
	Apply  func(S) error
}

type Plan[S, R any] struct {
	Base   S
	Basis  string    // host's validated baseline digest, not a permission
	Fork   func(S) S // isolate mutable inputs, sharing immutable data
	Shock  Edit[S]
	Action *Edit[S]
	// Evaluate sees the same comparison scope for every stage. The host may
	// reuse a freshly verified formal result when evaluating the baseline.
	Evaluate func(context.Context, string, S) (R, error)
}

type Stage[S, R any] struct {
	Name   string
	View   S
	Result R
	digest string
}

type Sequence[S, R any] []Stage[S, R]

// Run builds both branches before evaluating: removing a link can change
// which targets must be compared, even in the baseline. An action always
// inherits the shock. A failed or canceled run exposes no partial results.
func Run[S, R any](ctx context.Context, p Plan[S, R]) (Sequence[S, R], error) {
	if p.Fork == nil || p.Shock.Apply == nil || p.Evaluate == nil || p.Action != nil && p.Action.Apply == nil {
		return nil, ErrInvalid
	}
	stages := Sequence[S, R]{{Name: Baseline, View: p.Base, digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(p.Basis)))}}
	for i, edit := range []*Edit[S]{&p.Shock, p.Action} {
		if edit == nil {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := [2]string{Shocked, Remediated}[i]
		parent := stages[i]
		data, err := json.Marshal([]any{parent.digest, name, edit.Inputs})
		if err != nil {
			return nil, err
		}
		child := p.Fork(parent.View)
		if err := edit.Apply(child); err != nil {
			return nil, err
		}
		stages = append(stages, Stage[S, R]{Name: name, View: child, digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data))})
	}
	for i := range stages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s := &stages[i]
		result, err := p.Evaluate(ctx, s.Name, s.View)
		if err != nil {
			return nil, err
		}
		s.Result = result
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return stages, nil
}

type Trace struct {
	Record  *derivation.DerivationRecord
	Changes []Change
}

// Trace stamps all stages from a single trusted identity. In particular, a
// reused formal worksheet never lends its original run ID to the trial.
func (seq Sequence[S, R]) Trace(header derivation.DerivationRecord, steps func(Stage[S, R]) []derivation.DerivationStep) ([]Trace, error) {
	if steps == nil || len(seq) < 2 || len(seq) > 3 {
		return nil, ErrInvalid
	}
	header.Schema, header.RunID, header.ExecutedAt = 1, rand.Text(), time.Now().UTC()
	traces := make([]Trace, len(seq))
	for i, stage := range seq {
		if stage.Name != [3]string{Baseline, Shocked, Remediated}[i] {
			return nil, ErrInvalid
		}
		r := header
		r.Stage, r.ChangeDigest, r.Steps = stage.Name, stage.digest, steps(stage)
		if err := r.Validate(); err != nil {
			return nil, err
		}
		traces[i].Record = &r
		if i > 0 {
			changes, err := compare(traces[i-1].Record.Steps, r.Steps)
			if err != nil {
				return nil, err
			}
			traces[i].Changes = changes
		}
	}
	return traces, nil
}
