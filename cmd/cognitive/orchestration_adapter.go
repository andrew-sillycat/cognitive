package main

import (
	"context"

	"dintal.io/harvest/aip/action"
	"dintal.io/harvest/foundry/entityworkbench"
)

// orchestrationProposalAdapter 把 action 编排提案落到实体工作台审批存储（原 cognitive 兼容包装的内联适配，Task 3 直引新包后随装配迁来）。
type orchestrationProposalAdapter struct {
	store entityworkbench.CognitionProposalStore
}

func (a orchestrationProposalAdapter) Create(ctx context.Context, target string, p *action.Proposal) (string, error) {
	if a.store == nil {
		return "", nil
	}
	return a.store.Create(ctx, target, &entityworkbench.CognitionProposal{Key: p.Key, Label: p.Label, Type: p.Type, Description: p.Description})
}
