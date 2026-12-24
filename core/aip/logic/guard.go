package logic

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// LogicGuard evaluates governance Logic that explicitly governs an Action or
// Journey. It is deliberately separate from LogicEngine: the latter executes
// a capability rule set, while this service decides whether an Action may run.
type LogicGuard struct {
	snapshot SnapshotProvider
	dryRun   *LogicDryRunService
}

type GuardInput struct {
	ProposalRef string
	ActionID    string
	JourneyID   string
	Domain      string
	UnitRef     string
	Scenario    string
	Input       string
	Facts       map[string]string
	Now         time.Time
}

func NewLogicGuard(snapshot SnapshotProvider, dryRun *LogicDryRunService) *LogicGuard {
	return &LogicGuard{snapshot: snapshot, dryRun: dryRun}
}

func (g *LogicGuard) Evaluate(ctx context.Context, in GuardInput) (*schema.GuardDecision, error) {
	if g == nil || g.snapshot == nil {
		return nil, fmt.Errorf("logic guard not configured")
	}
	model := g.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("logic guard: ontology snapshot is nil")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	decision := &schema.GuardDecision{
		ProposalRef: in.ProposalRef,
		Checks:      []schema.GuardCheck{},
		LogicRefs:   []string{},
		DecidedAt:   now.Format(time.RFC3339),
	}

	applicable := make([]schema.LogicDef, 0)
	for _, logic := range model.Logic {
		if logic.LogicType != schema.LogicTypeConstraint || !governsTarget(logic.Governs, in.ActionID, in.JourneyID) {
			continue
		}
		if !logicScopeMatches(logic.Scope, in) {
			continue
		}
		active, err := logicActiveAt(logic, now)
		if err != nil {
			return nil, fmt.Errorf("logic %q: %w", logic.ID, err)
		}
		if active {
			applicable = append(applicable, logic)
		}
	}
	sort.SliceStable(applicable, func(i, j int) bool {
		wi, wj := strengthWeight(applicable[i].Strength), strengthWeight(applicable[j].Strength)
		if wi != wj {
			return wi > wj
		}
		if applicable[i].Priority != applicable[j].Priority {
			return applicable[i].Priority > applicable[j].Priority
		}
		return applicable[i].ID < applicable[j].ID
	})

	if len(applicable) == 0 {
		decision.Decision = "allow"
		decision.Reason = "没有命中当前 Action/Journey 的治理 Logic"
		decision.Checks = append(decision.Checks, schema.GuardCheck{Name: "logic", Passed: true, Reason: decision.Reason})
		return decision, nil
	}
	if g.dryRun == nil {
		return nil, fmt.Errorf("logic guard: dry-run service not configured")
	}

	worst := "allow"
	reasons := make([]string, 0, len(applicable))
	for _, logic := range applicable {
		decision.LogicRefs = append(decision.LogicRefs, logic.ID)
		resp, err := g.dryRun.Run(ctx, DryRunRequest{LogicID: logic.ID, Input: in.Input, Context: in.Facts})
		if err != nil {
			check := schema.GuardCheck{Name: "logic:" + logic.ID, Passed: false, Reason: err.Error()}
			decision.Checks = append(decision.Checks, check)
			decision.LogicRefs = append(decision.LogicRefs, logic.ID)
			reasons = append(reasons, logic.ID+": "+err.Error())
			if decisionRank("review") > decisionRank(worst) {
				worst = "review"
			}
			continue
		}
		check := schema.GuardCheck{Name: "logic:" + logic.ID, Passed: !resp.Matched && resp.Status != DryRunStatusReview}
		if resp.ReviewReason != "" {
			check.Reason = resp.ReviewReason
		} else {
			check.Reason = resp.Explanation
		}
		decision.Checks = append(decision.Checks, check)
		if check.Passed {
			continue
		}
		reason := logic.ID
		if check.Reason != "" {
			reason += ": " + check.Reason
		}
		reasons = append(reasons, reason)
		candidate := guardDecisionFor(logic, resp.Status == DryRunStatusReview)
		if decisionRank(candidate) > decisionRank(worst) {
			worst = candidate
		}
	}
	decision.Decision = worst
	if len(reasons) == 0 {
		decision.Reason = "治理 Logic 均通过"
	} else {
		decision.Reason = strings.Join(reasons, "; ")
	}
	return decision, nil
}

func governsTarget(refs []string, actionID, journeyID string) bool {
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		for _, target := range []string{actionID, journeyID} {
			if target == "" {
				continue
			}
			if ref == target || ref == "ActionDef:"+target || ref == "JourneyDef:"+target || ref == "action:"+target || ref == "journey:"+target {
				return true
			}
		}
	}
	return false
}

func logicScopeMatches(scope *schema.LogicScopeDef, in GuardInput) bool {
	if scope == nil {
		return true
	}
	return (scope.Domain == "" || scope.Domain == in.Domain) &&
		(scope.UnitRef == "" || scope.UnitRef == in.UnitRef) &&
		(scope.Scenario == "" || scope.Scenario == in.Scenario)
}

func logicActiveAt(logic schema.LogicDef, now time.Time) (bool, error) {
	from, err := parseOptionalTime(logic.EffectiveFrom)
	if err != nil {
		return false, fmt.Errorf("invalid effective_from %q", logic.EffectiveFrom)
	}
	until, err := parseOptionalTime(logic.EffectiveUntil)
	if err != nil {
		return false, fmt.Errorf("invalid effective_until %q", logic.EffectiveUntil)
	}
	if !from.IsZero() && now.Before(from) {
		return false, nil
	}
	if !until.IsZero() && !now.Before(until) {
		return false, nil
	}
	return true, nil
}

func parseOptionalTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", value)
}

func strengthWeight(value string) int {
	switch value {
	case schema.StrengthHard:
		return 4
	case schema.StrengthFirm:
		return 3
	case schema.StrengthSoft:
		return 2
	case schema.StrengthAdvisory:
		return 1
	default:
		return 0
	}
}

func guardDecisionFor(logic schema.LogicDef, unknown bool) string {
	if unknown {
		return "review"
	}
	switch logic.OnConflict {
	case schema.ConflictBlockOutput:
		return "deny"
	case schema.ConflictRequireHumanReview:
		return "review"
	}
	switch logic.Strength {
	case schema.StrengthHard:
		return "deny"
	case schema.StrengthFirm:
		return "review"
	default:
		return "allow"
	}
}

func decisionRank(decision string) int {
	switch decision {
	case "deny":
		return 3
	case "review":
		return 2
	default:
		return 1
	}
}
