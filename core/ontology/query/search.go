package query

import (
	"context"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// SearchPlan contains the scope and predicate already resolved by OAG.
type SearchPlan struct {
	TenantID    string
	EntityTypes []string
	States      []registry.LifecycleState
	Match       func(*registry.Entity) bool
	Limit       int
	ScanBudget  int
}

type SearchResult struct {
	Entities  []*registry.Entity
	Truncated bool
}

// Search shares one scan budget across all type/state partitions. A lookahead
// row distinguishes an exact budget fit from an incomplete search.
func Search(ctx context.Context, store registry.RegistryStore, plan SearchPlan) (SearchResult, error) {
	if plan.Limit <= 0 || plan.ScanBudget <= 0 || plan.Match == nil {
		return SearchResult{}, fmt.Errorf("invalid object search plan")
	}
	var result SearchResult
	remaining := plan.ScanBudget
	for _, typ := range plan.EntityTypes {
		for _, state := range plan.States {
			filter := registry.EntityFilter{TenantID: plan.TenantID, EntityType: typ, LifecycleState: &state}
			for {
				if err := ctx.Err(); err != nil {
					return SearchResult{}, err
				}
				size := min(100, remaining)
				filter.Limit = size
				if size == remaining {
					filter.Limit++
				}
				rows, err := store.Query(ctx, filter)
				if err != nil {
					return SearchResult{}, err
				}
				for _, row := range rows {
					if remaining == 0 {
						result.Truncated = true
						return result, nil
					}
					remaining--
					if plan.Match(row) {
						result.Entities = append(result.Entities, row)
						if len(result.Entities) == plan.Limit {
							return result, nil
						}
					}
				}
				if len(rows) < filter.Limit {
					break
				}
				last := rows[len(rows)-1].ID
				if filter.AfterID != nil && *filter.AfterID == last {
					return SearchResult{}, fmt.Errorf("registry cursor did not advance")
				}
				filter.AfterID = &last
			}
		}
	}
	return result, nil
}
