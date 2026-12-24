// Package graphwalk enumerates paths over an already authorized, time-filtered
// graph. It does not open a store or decide which facts a caller may use.
package graphwalk

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
)

// ErrLimit means the caller must mark the result incomplete or discard it.
var ErrLimit = errors.New("cycle search limit exceeded")

type Options struct {
	MaxHops int
	// Starts restricts the first node only. Nil allows every node, an empty
	// map allows none. Other nodes may still be traversed in either case.
	Starts map[string]bool
	// Contains optionally requires a node anywhere on the cycle.
	Contains string
	// ByNodes visits one path per vertex sequence. For parallel edges the
	// first input edge represents the hop. Aggregate amounts independently.
	ByNodes bool
	// Zero means unlimited. Steps count attempted hops, including revisits.
	MaxSteps, MaxResults int
}

// Cycles visits simple directed cycles of length 2..MaxHops. Rotations are
// emitted once from the smallest eligible start. Reverse paths are distinct.
// Nodes include the repeated start. The caller owns both returned slices.
// Edges to the same destination retain their original relative order.
func Cycles[T any](ctx context.Context, adj map[string][]T, next func(T) string, opt Options, visit func([]string, []T)) error {
	if opt.MaxHops < 1 || opt.MaxSteps < 0 || opt.MaxResults < 0 {
		return errors.New("invalid cycle search limits")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if opt.MaxHops == 1 || opt.Starts != nil && len(opt.Starts) == 0 {
		return nil
	}
	eligible := func(id string) bool { return opt.Starts == nil || opt.Starts[id] }
	ordered := make(map[string][]T, len(adj))
	for from, links := range adj {
		if err := ctx.Err(); err != nil {
			return err
		}
		arcs := slices.Clone(links)
		slices.SortStableFunc(arcs, func(a, b T) int { return cmp.Compare(next(a), next(b)) })
		if opt.ByNodes {
			arcs = slices.CompactFunc(arcs, func(a, b T) bool { return next(a) == next(b) })
		}
		ordered[from] = arcs
	}
	var steps, results int
	var walk func([]string, []T) error
	walk = func(path []string, route []T) error {
		start := path[0]
		for _, link := range ordered[path[len(path)-1]] {
			if err := ctx.Err(); err != nil {
				return err
			}
			if opt.MaxSteps > 0 && steps >= opt.MaxSteps {
				return ErrLimit
			}
			steps++
			to := next(link)
			if to == start {
				if len(route) == 0 || opt.Contains != "" && !slices.Contains(path, opt.Contains) {
					continue
				}
				if opt.MaxResults > 0 && results >= opt.MaxResults {
					return ErrLimit
				}
				results++
				visit(slices.Clone(append(path, start)), slices.Clone(append(route, link)))
				continue
			}
			// A smaller eligible start owns this rotation. An external node
			// with a smaller ID does not disqualify a group-anchored cycle.
			if len(path) >= opt.MaxHops || to < start && eligible(to) || slices.Contains(path, to) {
				continue
			}
			if err := walk(append(path, to), append(route, link)); err != nil {
				return err
			}
		}
		return nil
	}
	for _, start := range slices.Sorted(maps.Keys(ordered)) {
		if eligible(start) {
			if err := walk([]string{start}, nil); err != nil {
				return err
			}
		}
	}
	return ctx.Err()
}
