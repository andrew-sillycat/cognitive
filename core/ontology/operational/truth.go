package operational

import (
	"encoding/json"
	"fmt"

	"dintal.io/ontology/propjson"
	"dintal.io/ontology/schema"
)

// CompositeEvidence stores all observed values, indexed by source. Decision
// is derived by the server and rechecked against the active model on approval.
type CompositeEvidence struct {
	Candidates propjson.Values      `json:"candidates"`
	Decision   schema.TruthDecision `json:"decision"`
}

func (p *ChangeProposal) resolveTruth(m *schema.OntologyModel, approval bool) error {
	if p.TargetKind != ProposalTargetEntity {
		if len(p.Truth) > 0 {
			return validationErr("truth candidates require an entity property")
		}
		return nil
	}
	et := m.EntityTypes[p.TargetType]
	for k := range p.PatchProps {
		d := et.Properties[k]
		if schema.IsStructTypeRef(d.Type) && d.TruthPolicy != nil && d.TruthPolicy.ResolutionStrategy != "" {
			if _, ok := p.Truth[k]; !ok {
				return validationErr("%s: truth candidates required", k)
			}
		}
	}
	for key, evidence := range p.Truth {
		decision, err := m.ResolveCompositeTruth(et, key, evidence.Candidates)
		if err != nil {
			return validationErr("%v", err)
		}
		selected := evidence.Candidates[decision.Source]
		if approval && evidence.Decision.Source != decision.Source {
			return fmt.Errorf("%w: selected source changed", ErrProposalStateConflict)
		}
		if supplied, exists := p.PatchProps[key]; exists || approval {
			raw, e := json.Marshal(supplied)
			want, err := json.Marshal(selected)
			if e != nil || err != nil || string(raw) != string(want) {
				return validationErr("%s: patch must match entire selected source %s", key, decision.Source)
			}
		}
		if p.PatchProps == nil {
			p.PatchProps = map[string]any{}
		}
		p.PatchProps[key] = schema.ClonePropertyValues(map[string]any{key: selected})[key]
		evidence.Decision = decision
		p.Truth[key] = evidence
	}
	return nil
}
