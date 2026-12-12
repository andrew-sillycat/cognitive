package schema

import "strings"

// ChangeReferences reports explicit declarations that target this object.
// A read, argument type or textual mention is not a mutation declaration.
func (a ActionDef) ChangeReferences(object string) []string {
	refs := []string{}
	matches := func(ref string) bool { return ref == object || strings.HasPrefix(ref, object+".") }
	if a.TargetEntity == object {
		refs = append(refs, "target_entity")
	}
	for _, ref := range a.SkillRef.Writes {
		if matches(ref) {
			refs = append(refs, "skill_ref.writes: "+ref)
		}
	}
	for _, effect := range a.Effects {
		if matches(effect.Target) {
			refs = append(refs, "effects.target: "+effect.Target)
		}
	}
	for _, t := range a.StateTransitions {
		if t.ObjectType == object && t.Property != "" && t.From != "" && t.To != "" {
			refs = append(refs, "state_transitions")
		}
	}
	return refs
}
