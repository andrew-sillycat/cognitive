package dshcompiler

import (
	"slices"
	"strings"

	j "dintal.io/harvest/foundry/journeyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// CompileActivationPackage accepts a trusted ceiling, not a scope supplied by
// the runner. A missing field, relation or material grants nothing.
func CompileActivationPackage(d schema.JourneyDef, i j.Instance, f schema.ConditionEvaluationContext, ceiling schema.JourneyOAGScope, pin func(string) (string, error)) (j.Package, error) {
	var p j.Package
	if d.Status != "published" || i.Definition != d.ID || i.Release != j.Digest(d) || i.OutcomeRef != "" {
		return p, j.ErrStale
	}
	f.Stage = i.Stage
	p = j.Package{Instance: i, Goal: d.Objective, Pins: map[string]string{}, StateDigest: j.Digest(f)}
	if p.StateDigest == "" {
		return p, j.ErrStale
	}
	for _, st := range d.GoalStages {
		if st.ID == i.Stage && st.Objective != "" {
			p.Goal = st.Objective
		}
	}
	scope := ceiling
	scoped := false
	for _, b := range d.ContextBindings {
		if schema.EvaluateCondition(&b.When, f) != schema.TruthTrue {
			continue
		}
		ref, err := schema.ParseJourneyRef(b.BlockType, b.Ref)
		if err != nil {
			return p, err
		}
		if ref.BlockType == schema.ContextBlockOAGScope {
			if b.OAGScope == nil {
				return p, j.ErrDenied
			}
			scope = intersectScope(scope, *b.OAGScope)
			scoped = true
			continue
		}
		digest, err := pin(b.Ref)
		if err != nil || digest == "" {
			return p, j.ErrStale
		}
		p.Pins[b.Ref] = digest
		switch ref.BlockType {
		case schema.ContextBlockSkill, schema.ContextBlockResponse:
			p.Skills = append(p.Skills, b.Ref)
		case schema.ContextBlockPolicy:
			p.Tools = append(p.Tools, "rule_"+ref.ID)
		case schema.ContextBlockTool:
			if strings.HasPrefix(b.Ref, "function://") {
				p.Tools = append(p.Tools, "query_"+ref.ID)
				continue
			}
			if IsForbiddenAdminOrWriteTool(ref.ID) || d.ActionContract == nil || !d.ActionContract.ApprovalRequired || !slices.Contains(d.ActionContract.AllowedActionRefs, ref.ID) ||
				!slices.ContainsFunc(d.ActionContract.StageConstraints, func(c schema.StageActionConstraint) bool {
					return c.Stage == i.Stage && slices.Contains(c.ActionRefs, ref.ID)
				}) {
				return p, j.ErrDenied
			}
			if d.Outcome == nil {
				return p, j.ErrDenied
			}
			for _, code := range d.Outcome.RequiredEvidence {
				if f.Evidence[code] != schema.EvidenceValid {
					return p, j.ErrDenied
				}
			}
			p.Tools = append(p.Tools, "validate_"+ref.ID)
		}
	}
	if scoped {
		p.Scope = scope
		if len(scope.EntityTypes) > 0 {
			p.Tools = append(p.Tools, "oag_object_query")
		}
		if len(scope.MaterialCodes) > 0 {
			p.Tools = append(p.Tools, "oag_evidence_explain")
		}
	}
	p.Tools = uniqueSortedStrings(p.Tools)
	p.Skills = uniqueSortedStrings(p.Skills)
	p.ReleaseDigest = j.Digest([]any{i.Release, p.Pins})
	p.PackageDigest = j.Digest(p)
	return p, nil
}

func intersectScope(a, b schema.JourneyOAGScope) schema.JourneyOAGScope {
	var out schema.JourneyOAGScope
	for _, e := range a.EntityTypes {
		if slices.Contains(a.ExcludedEntityTypes, e.EntityType) || slices.Contains(b.ExcludedEntityTypes, e.EntityType) {
			continue
		}
		for _, right := range b.EntityTypes {
			if e.EntityType != right.EntityType {
				continue
			}
			var props []string
			for _, field := range e.Properties {
				key := e.EntityType + "." + field
				if slices.Contains(right.Properties, field) && !slices.Contains(a.ExcludedProperties, key) && !slices.Contains(b.ExcludedProperties, key) && !slices.Contains(a.ExcludedProperties, field) && !slices.Contains(b.ExcludedProperties, field) {
					props = append(props, field)
				}
			}
			if len(props) > 0 {
				out.EntityTypes = append(out.EntityTypes, schema.JourneyOAGEntityScope{EntityType: e.EntityType, Properties: uniqueSortedStrings(props)})
			}
		}
	}
	for _, r := range a.RelationTypes {
		for _, right := range b.RelationTypes {
			if r.RelationType != right.RelationType {
				continue
			}
			link := schema.JourneyOAGRelationScope{RelationType: r.RelationType}
			for _, e := range out.EntityTypes {
				if slices.Contains(r.SourceTypes, e.EntityType) && slices.Contains(right.SourceTypes, e.EntityType) {
					link.SourceTypes = append(link.SourceTypes, e.EntityType)
				}
				if slices.Contains(r.TargetTypes, e.EntityType) && slices.Contains(right.TargetTypes, e.EntityType) {
					link.TargetTypes = append(link.TargetTypes, e.EntityType)
				}
			}
			if len(link.SourceTypes) > 0 && len(link.TargetTypes) > 0 {
				out.RelationTypes = append(out.RelationTypes, link)
			}
		}
	}
	for _, c := range a.MaterialCodes {
		if slices.Contains(b.MaterialCodes, c) {
			out.MaterialCodes = append(out.MaterialCodes, c)
		}
	}
	return out
}
