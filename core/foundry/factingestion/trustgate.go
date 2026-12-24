package factingestion

import "github.com/andrew-sillycat/cognitive/core/ontology/registry"

type TrustPolicy struct {
	SourceTrust         map[string]float64
	AutoVerifyThreshold float64
	RejectThreshold     float64
}

type TrustGate struct {
	policy TrustPolicy
}

type TrustGateInput struct {
	SourceID             string
	ExtractionConfidence float64
	EvidenceScore        float64
}

type TrustGateResult struct {
	Decision       TrustGateDecision
	LifecycleState registry.LifecycleState
	TrustScore     float64
	Reason         string
}

func NewTrustGate(policy TrustPolicy) *TrustGate {
	if policy.AutoVerifyThreshold == 0 {
		policy.AutoVerifyThreshold = 0.85
	}
	if policy.RejectThreshold == 0 {
		policy.RejectThreshold = 0.30
	}
	return &TrustGate{policy: policy}
}

func (g *TrustGate) Decide(input TrustGateInput) TrustGateResult {
	sourceTrust := g.policy.SourceTrust[input.SourceID]
	trustScore := sourceTrust * input.ExtractionConfidence * input.EvidenceScore
	if trustScore >= g.policy.AutoVerifyThreshold {
		return TrustGateResult{Decision: TrustGateDecisionAccepted, LifecycleState: registry.LifecycleActive, TrustScore: trustScore, Reason: "trust_score meets auto verify threshold"}
	}
	if trustScore < g.policy.RejectThreshold {
		return TrustGateResult{Decision: TrustGateDecisionRejected, TrustScore: trustScore, Reason: "trust_score below reject threshold"}
	}
	return TrustGateResult{Decision: TrustGateDecisionNeedsReview, LifecycleState: registry.LifecycleExperimental, TrustScore: trustScore, Reason: "trust_score requires review"}
}
