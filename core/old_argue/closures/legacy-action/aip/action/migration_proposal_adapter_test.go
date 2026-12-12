package action

import (
	"context"

	"dintal.io/harvest/foundry/entityworkbench"
)

// migrationProposalAdapter preserves the proposal persistence mapping used by
// cognitive/orchestration_compat.go without importing the compatibility package.
// The migrated service tests still use the same Foundry in-memory proposal store.
type migrationProposalAdapter struct {
	store entityworkbench.CognitionProposalStore
}

func (a migrationProposalAdapter) Create(ctx context.Context, target string, p *Proposal) (string, error) {
	if a.store == nil {
		return "", nil
	}
	return a.store.Create(ctx, target, &entityworkbench.CognitionProposal{
		Key: p.Key, Label: p.Label, Type: p.Type, Description: p.Description,
	})
}
