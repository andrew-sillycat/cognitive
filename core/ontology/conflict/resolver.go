package conflict

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// Candidate 冲突候选值
type Candidate struct {
	Value      any
	SourceID   string
	TrustLevel string // official > industry > ugc
	Confidence float64
}

// Resolver 冲突仲裁器 — 整合 Strategy + BeliefSet + Provenance
type Resolver struct {
	strategy    string
	provTracker provenance.Tracker
}

func NewResolver(strategy string, tracker provenance.Tracker) *Resolver {
	return &Resolver{strategy: strategy, provTracker: tracker}
}

// Resolve 多源冲突仲裁
// 返回：最终采纳值、BeliefSet、是否产生冲突
func (r *Resolver) Resolve(ctx context.Context, entityID, property string, candidates []Candidate) (winner any, bs *registry.BeliefSet, conflicted bool) {
	if len(candidates) == 0 {
		return nil, nil, false
	}
	if len(candidates) == 1 {
		c := candidates[0]
		return c.Value, registry.NewBeliefSet(c.Value, c.SourceID, c.Confidence), false
	}

	// 构建 BeliefSet
	bs = registry.NewBeliefSet(candidates[0].Value, candidates[0].SourceID, candidates[0].Confidence)
	for _, c := range candidates[1:] {
		bs.AddBelief(registry.Belief{Value: c.Value, Confidence: c.Confidence, SourceID: c.SourceID})
	}

	// 判断是否有冲突（entropy > 0 表示多源不一致）
	conflicted = bs.Entropy > 0

	// 按策略选择赢家（Fail-closed：未知策略或 human_review/conflict_gap/no_override 在冲突时拒绝自动选出赢家）
	autoOverridden := false
	switch r.strategy {
	case "highest_trust":
		winner = r.resolveByTrust(candidates)
		autoOverridden = true
	case "latest_wins":
		winner = candidates[len(candidates)-1].Value
		autoOverridden = true
	default:
		if !conflicted {
			winner = candidates[0].Value
		} else {
			winner = nil
		}
	}

	// 记录 Mutation（仅当自动覆盖策略在冲突时选出了覆盖值）
	if conflicted && autoOverridden && r.provTracker != nil {
		prov, _ := r.provTracker.GetByProperty(ctx, entityID, property)
		if prov != nil {
			r.provTracker.RecordMutation(ctx, &provenance.Mutation{
				ProvenanceID:  prov.ID,
				MutationType:  "conflict_override",
				Actor:         "system:" + r.strategy,
				PreviousValue: bs.Collapsed,
				NewValue:      winner,
				Reason:        r.strategy,
			})
		}
	}

	return winner, bs, conflicted
}

func (r *Resolver) resolveByTrust(candidates []Candidate) any {
	best := candidates[0]
	for _, c := range candidates[1:] {
		if trustRank(c.TrustLevel) > trustRank(best.TrustLevel) {
			best = c
		} else if trustRank(c.TrustLevel) == trustRank(best.TrustLevel) && c.Confidence > best.Confidence {
			best = c
		}
	}
	return best.Value
}

func trustRank(level string) int {
	switch level {
	case "official":
		return 3
	case "industry":
		return 2
	case "ugc":
		return 1
	default:
		return 0
	}
}
