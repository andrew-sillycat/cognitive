package projection

import (
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type IntentRouterView struct {
	OperationKeys    map[string]string
	ConstraintPats   []string
	Intents          []schema.IntentDef
	MinConfidence    float64
	EntityVisibility map[string]string
}

type IntentRouteRequest struct {
	Text       string
	EntryPoint string
}

type IntentRouteResult struct {
	Intent              string
	EntityTypes         []string
	Operations          []string
	Confidence          float64
	RouteStage          string
	OperationalSignal   string
	CapabilityGap       string
	Reason              string
	NeedsSemanticRouter bool
}

func (p *Projector) IntentRouterView() *IntentRouterView {
	hints := p.ontology.IntentHints
	entityVisibility := make(map[string]string, len(p.ontology.EntityTypes))
	for name, entityType := range p.ontology.EntityTypes {
		entityVisibility[name] = normalizeIntentVisibility(entityType.IntentVisibility)
	}
	if hints == nil {
		return &IntentRouterView{MinConfidence: 0.6, EntityVisibility: entityVisibility}
	}
	minConfidence := hints.MinConfidence
	if minConfidence == 0 {
		minConfidence = 0.6
	}
	return &IntentRouterView{
		OperationKeys:    hints.OperationKeys,
		ConstraintPats:   hints.ConstraintPats,
		Intents:          hints.Intents,
		MinConfidence:    minConfidence,
		EntityVisibility: entityVisibility,
	}
}

func (v *IntentRouterView) Route(req IntentRouteRequest) IntentRouteResult {
	text := strings.ToLower(req.Text)
	entryPoint := normalizeEntryPoint(req.EntryPoint)
	best := IntentRouteResult{RouteStage: "rule", OperationalSignal: "unknown_intent", CapabilityGap: "ReasoningGap", Reason: "no intent matched", NeedsSemanticRouter: true}

	for _, intent := range v.Intents {
		entityTypes := v.visibleEntityTypes(intent.EntityTypes, entryPoint)
		if len(intent.EntityTypes) > 0 && len(entityTypes) == 0 {
			continue
		}
		score := 0.0
		for _, keyword := range intent.Keywords {
			if keyword != "" && strings.Contains(text, strings.ToLower(keyword)) {
				score += 0.35
			}
		}
		for _, entityType := range entityTypes {
			if entityType != "" && strings.Contains(text, strings.ToLower(entityType)) {
				score += 0.25
			}
		}
		for _, operation := range intent.Operations {
			if key, ok := v.OperationKeys[operation]; ok && key != "" && strings.Contains(text, strings.ToLower(key)) {
				score += 0.25
			}
		}
		if score > 1 {
			score = 1
		}
		if score > best.Confidence {
			best = IntentRouteResult{
				Intent:            intent.Name,
				EntityTypes:       entityTypes,
				Operations:        intent.Operations,
				Confidence:        score,
				RouteStage:        "rule",
				OperationalSignal: intent.SignalOnFailure,
				CapabilityGap:     intent.GapOnFailure,
			}
		}
	}

	if best.Confidence >= v.MinConfidence {
		best.OperationalSignal = ""
		best.CapabilityGap = ""
		best.Reason = "matched by ontology intent hints"
		return best
	}

	if best.Intent != "" {
		best.OperationalSignal = firstNonEmpty(best.OperationalSignal, "low_confidence_intent")
		best.CapabilityGap = firstNonEmpty(best.CapabilityGap, "ReasoningGap")
		best.Reason = "rule confidence below threshold"
	} else {
		best.Reason = "no rule matched"
	}
	best.NeedsSemanticRouter = true
	return best
}

func (v *IntentRouterView) visibleEntityTypes(entityTypes []string, entryPoint string) []string {
	if len(entityTypes) == 0 {
		return nil
	}
	visible := make([]string, 0, len(entityTypes))
	for _, entityType := range entityTypes {
		visibility := schema.IntentVisibilityPrimary
		if configured, ok := v.EntityVisibility[entityType]; ok {
			visibility = configured
		}
		if isIntentVisible(entryPoint, visibility) {
			visible = append(visible, entityType)
		}
	}
	return visible
}

func normalizeEntryPoint(entryPoint string) string {
	switch strings.ToLower(strings.TrimSpace(entryPoint)) {
	case "operator":
		return "operator"
	case "governance", "diagnostic":
		return "governance"
	default:
		return "business"
	}
}

func normalizeIntentVisibility(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case schema.IntentVisibilityOperator:
		return schema.IntentVisibilityOperator
	case schema.IntentVisibilitySupporting:
		return schema.IntentVisibilitySupporting
	case schema.IntentVisibilityInternal:
		return schema.IntentVisibilityInternal
	default:
		return schema.IntentVisibilityPrimary
	}
}

func isIntentVisible(entryPoint string, visibility string) bool {
	switch entryPoint {
	case "operator":
		return visibility == schema.IntentVisibilityPrimary || visibility == schema.IntentVisibilityOperator
	case "governance":
		return true
	default:
		return visibility == schema.IntentVisibilityPrimary
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
