package graphreasoning

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	d "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Collect provenance at the join, before summation or max(rank) destroys
// the individual inputs. Parallel edges remain traceable but a neighbor
// contributes only once to a property aggregate.
type inputBasis struct {
	complete                       bool
	relations, contracts, evidence map[string]bool
	members                        map[string][]propertyInput
}
type propertyInput struct {
	id    string
	value int64
}

func (b *inputBasis) add(name string, edge *Edge, n Node, first bool) {
	if b.relations == nil {
		b.relations = map[string]bool{}
		b.contracts = map[string]bool{}
		b.evidence = map[string]bool{}
		b.members = map[string][]propertyInput{}
	}
	b.relations[edge.ID] = true
	for _, src := range edge.BackingSources {
		b.contracts[src.ContractID] = true
		b.relations[src.SourceRelationID] = true
		b.relations[src.TargetRelationID] = true
	}
	for _, ev := range edge.Evidence {
		if ev.EvidenceID != "" {
			b.evidence[ev.EvidenceID] = true
		}
	}
	if first {
		if v, ok := toInt64(n.Properties[name]); ok {
			b.members[name] = append(b.members[name], propertyInput{n.ID, v})
		}
	}
}

func exactValue(field string, v int64) d.Value {
	kind := "integer"
	switch {
	case strings.HasSuffix(field, "_fen"):
		kind = "money_fen"
	case strings.HasSuffix(field, "_bps"):
		kind = "rate_bps"
	}
	return d.Value{Type: kind, Text: strconv.FormatInt(v, 10)}
}

type stageTrace struct {
	*d.DerivationRecord
	changed map[[2]string]d.OutputRef
}

func (t stageTrace) property(id, name string, value int64) d.Input {
	v := exactValue(name, value)
	if ref, ok := t.changed[[2]string{id, name}]; ok {
		return d.Input{Value: v, From: &ref}
	}
	return d.Input{Value: v, Source: id + "." + name}
}

func (t stageTrace) appendStep(s d.DerivationStep) string {
	s.ID = strconv.Itoa(len(t.Steps) + 1)
	t.Steps = append(t.Steps, s)
	return s.ID
}

func (t stageTrace) edits(view *graph, req QueryRequest, act *schema.ActionDef) {
	for _, id := range slices.Sorted(maps.Keys(view.delta.changed)) {
		n := view.delta.changed[id]
		parent, _ := view.delta.parent.node(id)
		for _, name := range slices.Sorted(maps.Keys(n.Properties)) {
			after, ok := toInt64(n.Properties[name])
			if !ok {
				continue
			}
			before, exists := toInt64(parent.Properties[name])
			inputs := map[string]d.Input{}
			if exists {
				inputs["before"] = t.property(id, name, before)
			}
			key := d.AlignmentKey{OperatorID: "shock", Site: "assumption", TargetID: id, Item: name}
			version := "1"
			if act == nil {
				if req.Shock == nil || id != strings.TrimSpace(req.Shock.EntityID) || strings.TrimSpace(req.Shock.Property) != name {
					continue
				}
				if req.Shock.OverrideValue != nil {
					inputs["override"] = d.Input{Value: exactValue(name, *req.Shock.OverrideValue), Source: "assumption"}
				} else {
					inputs["delta_bps"] = d.Input{Value: exactValue("delta_bps", req.Shock.DeltaPctBps), Source: "assumption"}
				}
			} else {
				key.OperatorID = act.ID
				key.Site = "action_preview"
				version = cmp.Or(act.Version, t.ModelVersion)
				param := ""
				for _, ef := range act.Effects {
					if ef.EffectType == "update_property" && strings.HasSuffix(ef.Target, "."+name) && strings.HasPrefix(ef.Expression, "params.") {
						param = strings.TrimPrefix(ef.Expression, "params.")
					}
				}
				if param == "" || req.ActionSimulation.Parameters[param] == nil {
					continue
				}
				inputs[param] = d.Input{Value: exactValue(name, after), Source: "assumption"}
			}
			stepID := t.appendStep(d.DerivationStep{Key: key, Status: d.Evaluated, Version: version, Inputs: inputs, Outputs: map[string]d.Value{name: exactValue(name, after)}})
			t.changed[[2]string{id, name}] = d.OutputRef{StepID: stepID, Port: name}
		}
	}
	if act != nil {
		return
	}
	for _, edgeID := range slices.Sorted(slices.Values(req.DisabledEdgeIDs)) {
		t.appendStep(d.DerivationStep{
			Key:     d.AlignmentKey{OperatorID: "exclude_relation", Site: "assumption", TargetID: edgeID},
			Version: "1",
			Status:  d.Evaluated,
			Inputs:  map[string]d.Input{"excluded": {Value: d.Value{Type: "boolean", Text: "true"}, Source: "assumption"}},
			Outputs: map[string]d.Value{"active": {Type: "boolean", Text: "false"}},
		})
	}
	for _, cid := range slices.Sorted(slices.Values(req.ExcludedBackingIDs)) {
		t.appendStep(d.DerivationStep{
			Key:     d.AlignmentKey{OperatorID: "exclude_contract", Site: "assumption", TargetID: cid},
			Version: "1",
			Status:  d.Evaluated,
			Inputs:  map[string]d.Input{"excluded": {Value: d.Value{Type: "boolean", Text: "true"}, Source: "assumption"}},
			Outputs: map[string]d.Value{"active": {Type: "boolean", Text: "false"}},
		})
	}
	if rs := req.RelationShock; rs != nil {
		target := cmp.Or(rs.ContractID, rs.EdgeID)
		inputs := map[string]d.Input{}
		if rs.OverrideValue != nil {
			inputs["override"] = d.Input{Value: exactValue(rs.Property, *rs.OverrideValue), Source: "assumption"}
		} else {
			inputs["delta_bps"] = d.Input{Value: exactValue("delta_bps", rs.DeltaPctBps), Source: "assumption"}
		}
		var after int64
		if rs.EdgeID != "" {
			if edge := view.delta.edges[rs.EdgeID]; edge != nil {
				after, _ = toInt64(edge.Properties[rs.Property])
			}
		} else if rec, ok := view.backing.Backings[rs.ContractID]; ok {
			after, _ = toInt64(rec.Properties[rs.Property])
		}
		t.appendStep(d.DerivationStep{
			Key:     d.AlignmentKey{OperatorID: "relation_shock", Site: "assumption", TargetID: target, Item: rs.Property},
			Version: "1",
			Status:  d.Evaluated,
			Inputs:  inputs,
			Outputs: map[string]d.Value{rs.Property: exactValue(rs.Property, after)},
		})
	}
}

// Functions and rules bind their own actual inputs. Neither is implicitly
// linked to a similarly named or numerically equal result of another step.
func (t stageTrace) computation(site, id, target, version string, b inputBasis, inputs map[string]any, outputs map[string]d.Value, incomplete bool) {
	key := d.AlignmentKey{Site: site, OperatorID: id, TargetID: target, RelationIDs: slices.Sorted(maps.Keys(b.relations)), ContractIDs: slices.Sorted(maps.Keys(b.contracts))}
	s := d.DerivationStep{Key: key, Version: version, EvidenceIDs: slices.Sorted(maps.Keys(b.evidence))}
	switch {
	case version == "":
		s.Status = d.Unevaluated
		s.Reason = "未取得已发布的计算版本或依赖未读全"
	case !b.complete:
		s.Status = d.MissingInput
		s.Reason = "缺少有效属性或关联输入"
	case incomplete || len(outputs) == 0:
		s.Status = d.Unevaluated
		s.Reason = "未取得完整的三阶段判定"
	default:
		s.Status = d.Evaluated
		s.Outputs = outputs
		s.Inputs = map[string]d.Input{}
		for _, name := range slices.Sorted(maps.Keys(inputs)) {
			v, ok := toInt64(inputs[name])
			if !ok {
				continue
			}
			members := b.members[name]
			if len(members) == 0 {
				s.Inputs[name] = t.property(target, name, v)
				continue
			}
			args := map[string]d.Input{}
			for _, member := range members {
				args[member.id] = t.property(member.id, name, member.value)
			}
			agg := key
			agg.Site = site + ".inputs"
			agg.Item = name
			agg.OperatorID = "distinct_neighbor_sum"
			if name == "lien_rank" {
				agg.OperatorID = "max_rank"
			} else if !strings.HasSuffix(name, "_fen") {
				agg.OperatorID = "consistent_value"
			}
			value := exactValue(name, v)
			ref := t.appendStep(d.DerivationStep{Key: agg, Version: "1", Status: d.Evaluated, Inputs: args, Outputs: map[string]d.Value{name: value}, EvidenceIDs: s.EvidenceIDs})
			s.Inputs[name] = d.Input{Value: value, From: &d.OutputRef{StepID: ref, Port: name}}
		}
	}
	t.appendStep(s)
}

func (t stageTrace) cycleTopology(scopeAnchor, relation string, affectedCount int, cs stageCycleSummary, incomplete bool) {
	if relation == "" || affectedCount <= 0 {
		return
	}
	key := d.AlignmentKey{
		Site:       "topology",
		OperatorID: "cycle_detection",
		TargetID:   scopeAnchor,
		Item:       relation,
	}
	step := d.DerivationStep{
		Key:         key,
		Version:     "1",
		EvidenceIDs: cs.evidence,
	}
	if incomplete {
		step.Status = d.Unevaluated
		step.Reason = "未取得完整的环路检测范围"
		t.appendStep(step)
		return
	}
	step.Status = d.Evaluated
	inputs := map[string]d.Input{
		"scanned_nodes": {Value: d.Value{Type: "integer", Text: strconv.Itoa(affectedCount)}, Source: "scope:" + relation},
		"active_edges":  {Value: d.Value{Type: "integer", Text: strconv.Itoa(cs.activeEdges)}, Source: "scope:" + relation},
	}
	for _, relID := range cs.relations {
		inputs["cycle_edge:"+relID] = d.Input{Value: d.Value{Type: "boolean", Text: "true"}, Source: "relation:" + relID}
	}
	for _, cid := range cs.contracts {
		inputs["cycle_contract:"+cid] = d.Input{Value: d.Value{Type: "boolean", Text: "true"}, Source: "contract:" + cid}
	}
	step.Inputs = inputs
	step.Outputs = map[string]d.Value{
		"cycle_amplified": {Type: "boolean", Text: strconv.FormatBool(cs.amplified)},
		"cycle_count":     {Type: "integer", Text: strconv.Itoa(cs.count)},
	}
	t.appendStep(step)
}

func recordSimulation(
	scope Scope,
	model *schema.OntologyModel,
	req QueryRequest,
	seeds []string,
	out *QueryResponse,
	stages scenario.Sequence[*graph, graphCalculation],
	act *schema.ActionDef,
	cycleRelation string,
	affectedCount int,
	cyclesByStage [3]stageCycleSummary,
	incomplete bool,
) error {
	var f *schema.GraphReasoningFinance
	if req.Spec != nil {
		f = req.Spec.Finance
	}
	at, err := BusinessTime(out.AsOf)
	if err != nil {
		return err
	}
	scopeDigest, err := hashJSON([]any{scope, req.ScopeNodeIDs, req.ObjectSet, seeds, req.Direction, req.Relations, req.MaxHops, req.Preset})
	if err != nil {
		return err
	}
	scopeAnchor := "scope"
	for _, s := range seeds {
		s = strings.TrimSpace(s)
		if s != "" && (scopeAnchor == "scope" || s < scopeAnchor) {
			scopeAnchor = s
		}
	}
	header := d.DerivationRecord{Host: "graphreasoning", Tenant: scope.Tenant, DataTenant: scope.DataTenant, Org: scope.Org, Actor: scope.User, AsOf: at, ScopeDigest: scopeDigest, ModelVersion: model.Version}
	if out.Baseline != nil {
		header.SnapshotID = out.Baseline.SnapshotID
		header.CaseID = out.Baseline.caseID
	}
	stageIndex := map[string]int{scenario.Baseline: 0, scenario.Shocked: 1, scenario.Remediated: 2}
	traces, err := stages.Trace(header, func(stage scenario.Stage[*graph, graphCalculation]) []d.DerivationStep {
		r := header
		t := stageTrace{&r, map[[2]string]d.OutputRef{}}
		if stage.Name != scenario.Baseline && !stages[0].View.truncated {
			t.edits(stages[1].View, req, nil)
		}
		if stage.Name == scenario.Remediated && !stages[0].View.truncated {
			t.edits(stage.View, req, act)
		}
		t.cycleTopology(scopeAnchor, cycleRelation, affectedCount, cyclesByStage[stageIndex[stage.Name]], incomplete || stages[0].View.truncated)
		if f != nil && f.RatioRule != "" {
			for _, fac := range out.Simulation.FacilityImpacts {
				n := stage.Result.nodes[fac.FacilityID]
				if f.RatioFunction != "" {
					var m NodeFunctionMetric
					for _, v := range n.FunctionMetrics {
						if v.FunctionID == f.RatioFunction {
							m = v
							break
						}
					}
					var outputs map[string]d.Value
					if v, ok := toInt64(m.Value); ok && m.State == "computed" {
						outputs = map[string]d.Value{m.OutputKey: {Type: "rate_bps", Text: strconv.FormatInt(v, 10)}}
					}
					t.computation("function", f.RatioFunction, n.ID, m.version, m.basis, m.Inputs, outputs, incomplete)
				}
				var rule NodeRuleVerdict
				for _, v := range n.RuleVerdicts {
					if v.RuleID == f.RatioRule {
						rule = v
						break
					}
				}
				var outputs map[string]d.Value
				if rule.State == "pass" || rule.State == "violation" {
					outputs = map[string]d.Value{"matched": {Type: "boolean", Text: strconv.FormatBool(rule.State == "violation")}}
				}
				t.computation("rule", f.RatioRule, n.ID, rule.Version, rule.basis, rule.Inputs, outputs, incomplete)
			}
		}
		return r.Steps
	})
	if err != nil {
		return err
	}
	for i, trace := range traces {
		out.Simulation.Stages[i].Derivation = trace.Record
		if !incomplete {
			out.Simulation.Stages[i].Changes = trace.Changes
		}
	}
	return nil
}
