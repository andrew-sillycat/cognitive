package graphreasoning

import "encoding/json"

const unevaluated = "unevaluated"

// An incomplete calculation is not a zero exposure, a clean bill of health
// or a successful remediation. Preserve only identity and scope information.
func (out *QueryResponse) withholdSimulation() {
	out.DependencyIncomplete = true
	for i := range out.Graph.Nodes {
		n := &out.Graph.Nodes[i]
		n.FunctionMetrics = []NodeFunctionMetric{}
		n.RuleVerdicts = []NodeRuleVerdict{}
		n.CandidateActions = []NodeActionCandidate{}
		n.PrimaryBadge = ""
		n.RiskStatus = "missing_evidence"
	}
	report := out.Simulation
	report.State = unevaluated
	report.TotalAtRiskExposureFen = 0
	report.CycleAmplified = false
	report.RuleTransitions = []RuleTransition{}
	report.ActionProposals = []ActionProposal{}
	report.ImpactedNodes = []ContagionNodeImpact{}
	report.ImpactedByType = map[string][]string{}
	report.ImpactedCount = 0
	for i, st := range report.Stages {
		report.Stages[i] = SimulationStageSnapshot{Derivation: st.Derivation, Stage: st.Stage, Label: st.Label, Applied: st.Applied, State: unevaluated}
	}
	for i, f := range report.FacilityImpacts {
		report.FacilityImpacts[i] = FacilityImpact{FacilityID: f.FacilityID, FacilityLabel: f.FacilityLabel, BeforeState: unevaluated, ShockedState: unevaluated, AfterState: unevaluated}
	}
	out.Warnings = append(out.Warnings, "推演依据不完整或规则未能求值，三阶段均无法判定。")
}

// Keep the existing numeric contract for evaluated responses, including
// legitimate zeros. Unknown numeric fields must be absent on the wire.
func (f FacilityImpact) MarshalJSON() ([]byte, error) {
	type full FacilityImpact
	if f.AfterState != unevaluated {
		return json.Marshal(full(f))
	}
	return json.Marshal(map[string]string{"facilityId": f.FacilityID, "facilityLabel": f.FacilityLabel, "beforeState": unevaluated, "shockedState": unevaluated, "afterState": unevaluated})
}
func (s SimulationStageSnapshot) MarshalJSON() ([]byte, error) {
	type full SimulationStageSnapshot
	if s.State != unevaluated {
		return json.Marshal(full(s))
	}
	return json.Marshal(struct {
		Stage      string `json:"stage"`
		Label      string `json:"label"`
		Applied    bool   `json:"applied"`
		State      string `json:"state"`
		Derivation any    `json:"derivation,omitempty"`
	}{s.Stage, s.Label, s.Applied, s.State, s.Derivation})
}
func (r SimulationReport) MarshalJSON() ([]byte, error) {
	type full SimulationReport
	if r.State != unevaluated {
		return json.Marshal(full(r))
	}
	return json.Marshal(struct {
		full
		Total *int64 `json:"totalAtRiskExposureFen,omitempty"`
		Count *int   `json:"impactedCount,omitempty"`
		Cycle *bool  `json:"cycleAmplified,omitempty"`
	}{full: full(r)})
}

// Page only the presentation. Prefer seeds and nearer objects, and never
// leave an edge pointing at a hidden node.
func (out *QueryResponse) limitSimulationPreview(visits []visit) {
	v := &out.Graph
	if len(v.Nodes) <= maxSeeds && len(v.Edges) <= maxPreviewEdges {
		return
	}
	out.DisplayTruncated = true
	shown := map[string]bool{}
	for _, entry := range visits[:min(len(visits), maxSeeds)] {
		shown[entry.id] = true
	}
	nodes := v.Nodes[:0]
	for _, n := range v.Nodes {
		if shown[n.ID] {
			nodes = append(nodes, n)
		}
	}
	edges := v.Edges[:0]
	for _, e := range v.Edges {
		if shown[e.From] && shown[e.To] {
			edges = append(edges, e)
			if len(edges) == maxPreviewEdges {
				break
			}
		}
	}
	clear(v.Nodes[len(nodes):])
	clear(v.Edges[len(edges):])
	v.Nodes, v.Edges = nodes, edges
}
