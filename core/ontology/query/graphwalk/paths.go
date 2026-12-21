package graphwalk

import (
	"context"
	"errors"
	"slices"
)

// Arc points to the next node in traversal order. ID is the original directed
// relation, even for an incoming traversal. One arc per contract.
type Arc struct{ ID, Next string }
type Path struct {
	Nodes, RelationIDs []string
	Steps              []int
}
type Step struct{ Existence, Negate bool }
type Stat struct {
	Input, Output int
	Truncated     bool
}
type Expand func(context.Context, int, string) ([]Arc, bool, error)

// Paths applies a finite plan to authorized arcs. An edge cannot prove its own
// return path. Two distinct guarantees may, however, lead back to the seed.
func Paths(ctx context.Context, seeds []string, steps []Step, limit, fanOut int, expand Expand) ([]Path, []Stat, bool, error) {
	if limit < 1 || fanOut < 1 || len(steps) == 0 || len(steps) > 6 {
		return nil, nil, false, errors.New("invalid traversal bounds")
	}
	paths := make([]Path, 0, min(len(seeds), limit))
	truncated := len(seeds) > limit
	for _, s := range seeds[:min(limit, len(seeds))] {
		paths = append(paths, Path{Nodes: []string{s}})
	}
	var stats []Stat
	for i, step := range steps {
		stat := Stat{Input: len(paths)}
		var next []Path
		type batch struct {
			links []Arc
			more  bool
		}
		cache := map[string]batch{}
	pathsLoop:
		for _, p := range paths {
			if err := ctx.Err(); err != nil {
				return nil, nil, false, err
			}
			from := p.Nodes[len(p.Nodes)-1]
			b, ok := cache[from]
			if !ok {
				arcs, more, err := expand(ctx, i, from)
				if err != nil {
					return nil, nil, false, err
				}
				b = batch{arcs, more}
				cache[from] = b
			}
			if step.Existence {
				if len(b.links) == 0 && b.more {
					stat.Truncated = true
					continue
				}
				if (len(b.links) > 0) != step.Negate {
					next = append(next, p)
				}
				continue
			}
			if b.more {
				stat.Truncated = true
			}
			count := 0
			for _, a := range b.links {
				if slices.Contains(p.RelationIDs, a.ID) {
					continue
				}
				if count == fanOut {
					stat.Truncated = true
					break
				}
				if len(next) == limit {
					stat.Truncated = true
					break pathsLoop
				}
				next = append(next, Path{Nodes: append(slices.Clone(p.Nodes), a.Next), RelationIDs: append(slices.Clone(p.RelationIDs), a.ID), Steps: append(slices.Clone(p.Steps), i)})
				count++
			}
		}
		stat.Output = len(next)
		truncated = truncated || stat.Truncated
		stats = append(stats, stat)
		paths = next
	}
	return paths, stats, truncated, nil
}
