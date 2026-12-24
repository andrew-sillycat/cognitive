package reasoning

import (
	"context"
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

type RuleEvaluator interface {
	Evaluate(ctx context.Context, ruleID string, inputs map[string]*oag.OAGQueryResult) (RuleEvaluation, error)
}

type DeterministicRuleEvaluator struct{}

func (e DeterministicRuleEvaluator) Evaluate(_ context.Context, ruleID string, inputs map[string]*oag.OAGQueryResult) (RuleEvaluation, error) {
	switch ruleID {
	case "auto_retail.subsidy_eligibility":
		return e.evaluateSubsidyEligibility(ruleID, inputs), nil
	default:
		return RuleEvaluation{RuleID: ruleID, Status: RuleStatusSkipped, Reason: "unsupported rule"}, nil
	}
}

func (e DeterministicRuleEvaluator) evaluateSubsidyEligibility(ruleID string, inputs map[string]*oag.OAGQueryResult) RuleEvaluation {
	vehicle := firstObject(inputs["locate_vehicle"])
	policy := firstObject(inputs["find_policy"])
	if vehicle == nil || policy == nil {
		return RuleEvaluation{RuleID: ruleID, Status: RuleStatusNeedsEvidence, Reason: "missing vehicle or policy", InputRefs: objectRefs(inputs)}
	}
	energy := strings.TrimSpace(toString(vehicle.PrimaryProps["energy_type"]))
	policyStatus := strings.TrimSpace(toString(policy.PrimaryProps["status"]))
	if (energy == "纯电" || energy == "插混") && policyStatus == "effective" {
		return RuleEvaluation{RuleID: ruleID, Status: RuleStatusMatched, Confidence: 0.9, InputRefs: []string{vehicle.ObjectID, policy.ObjectID}, Output: map[string]any{"eligible": true, "amount": policy.PrimaryProps["amount"], "policy_basis": policy.PrimaryProps["policy_basis"]}}
	}
	return RuleEvaluation{RuleID: ruleID, Status: RuleStatusMatched, Confidence: 0.7, InputRefs: []string{vehicle.ObjectID, policy.ObjectID}, Output: map[string]any{"eligible": false, "policy_basis": policy.PrimaryProps["policy_basis"]}}
}

func firstObject(result *oag.OAGQueryResult) *oag.BusinessObjectView {
	if result == nil || len(result.Objects) == 0 {
		return nil
	}
	return &result.Objects[0]
}

func objectRefs(inputs map[string]*oag.OAGQueryResult) []string {
	var refs []string
	for _, result := range inputs {
		for _, object := range result.Objects {
			refs = append(refs, object.ObjectID)
		}
	}
	return refs
}

func toString(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
