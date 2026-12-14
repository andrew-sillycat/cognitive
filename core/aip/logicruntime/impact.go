package logicruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"dintal.io/harvest/foundry/logicassets"
)

type ImpactItem struct {
	ID      string                   `json:"id"`
	Name    string                   `json:"name"`
	Version string                   `json:"version"`
	Path    []logicassets.Dependency `json:"path"`
}
type ImpactResult struct {
	Items    []ImpactItem `json:"items"`
	Warnings []string     `json:"warnings"`
}

// Impact reports references from drafts and historical snapshots, including
// configurations that cannot currently activate. It does not imply live usage.
func (r *Runtime) Impact(ctx context.Context, space, id, version string) (*ImpactResult, error) {
	return r.impact(ctx, space, "logic", id, version)
}
func (r *Runtime) ObjectSetImpact(ctx context.Context, space, id string) (*ImpactResult, error) {
	return r.impact(ctx, space, "object_set", id, "")
}
func (r *Runtime) impact(ctx context.Context, space, kind, id, version string) (*ImpactResult, error) {
	result := &ImpactResult{Items: []ImpactItem{}, Warnings: []string{}}
	drafts, err := r.Store.ListDrafts(ctx, space)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		definition logicassets.Definition
		version    string
		references []logicassets.Dependency
	}
	candidates := []candidate{}
	appendCandidate := func(d logicassets.Definition, version string) {
		var config struct {
			Editor struct {
				BlockGraph *blockGraph `json:"blockGraph"`
			} `json:"editor"`
		}
		if err := json.Unmarshal(d.Implementation.Config, &config); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s@%s: graph cannot be decoded", d.ID, version))
			return
		}
		refs := []logicassets.Dependency{}
		var walk func([]block)
		walk = func(blocks []block) {
			for _, b := range blocks {
				if b.Kind == "object_set_count" {
					refs = append(refs, logicassets.Dependency{Kind: "object_set", ID: b.SetID, Version: fmt.Sprint(b.SetRevision)})
				}
				if b.Kind == "logic" {
					refs = append(refs, logicassets.Dependency{Kind: "logic", ID: b.LogicRef, Version: b.Version})
				}
				walk(b.ThenBlocks)
				walk(b.ElseBlocks)
				walk(b.BodyBlocks)
			}
		}
		if config.Editor.BlockGraph != nil {
			walk(config.Editor.BlockGraph.Blocks)
		}
		candidates = append(candidates, candidate{d, version, refs})
	}
	// ponytail: scan the catalog until an indexed dependency table is justified by size.
	for _, draft := range drafts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		appendCandidate(draft.Definition, "draft")
		versions, err := r.Store.ListVersions(ctx, space, draft.ID)
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			appendCandidate(v.Definition, v.Version)
		}
	}
	queue := [][]logicassets.Dependency{{{Kind: kind, ID: id, Version: version}}}
	seen := map[string]bool{}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		target := path[len(path)-1]
		for _, c := range candidates {
			key := c.definition.ID + "@" + c.version
			if seen[key] || kind == "logic" && c.definition.ID == id && (version == "" || c.version == version) {
				continue
			}
			for _, dep := range c.references {
				if dep.Kind != target.Kind || dep.ID != target.ID || target.Version != "" && dep.Version != target.Version {
					continue
				}
				seen[key] = true
				next := append(append([]logicassets.Dependency{}, path...), logicassets.Dependency{Kind: "logic", ID: c.definition.ID, Version: c.version})
				result.Items = append(result.Items, ImpactItem{ID: c.definition.ID, Name: c.definition.Name, Version: c.version, Path: next})
				queue = append(queue, next)
				break
			}
		}
	}
	sort.Slice(result.Items, func(i, j int) bool {
		a, b := result.Items[i], result.Items[j]
		if len(a.Path) != len(b.Path) {
			return len(a.Path) < len(b.Path)
		}
		return a.ID+"@"+a.Version < b.ID+"@"+b.Version
	})
	return result, nil
}
