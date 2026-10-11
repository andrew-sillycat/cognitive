package factory

import (
	"fmt"
	"strings"

	"dintal.io/harvest/foundry/snapshot"
)

// factoryBuilderReferenceCandidate is the small part of a draft candidate
// needed by the FDE builder's reference check. Keeping this type local avoids
// making the design-time package depend on the release service's private
// manifest representation.
type factoryBuilderReferenceCandidate struct {
	ID         string
	Title      string
	Kind       string
	State      string
	Source     string
	Origin     string
	Confidence int
	Payload    map[string]any
}

var factoryBuilderPrimitiveKinds = map[string]struct{}{
	"object": {}, "property": {}, "relation": {}, "event": {}, "function": {},
	"logic": {}, "policy": {}, "action": {}, "evidence": {}, "journey": {},
	"metric": {}, "analysis_spec": {},
}

// validateFactoryBuilderCandidateReferences checks only references that can be
// resolved from the current draft or the published snapshot. It reports
// review warnings; it never promotes an AI proposal into a trusted definition.
func validateFactoryBuilderCandidateReferences(candidates []factoryBuilderReferenceCandidate, current snapshot.Provider) []string {
	known := make(map[string]struct{}, len(candidates)+32)
	for _, candidate := range candidates {
		if id := strings.TrimSpace(candidate.ID); id != "" {
			known[id] = struct{}{}
		}
	}
	if current != nil {
		if model := current.CurrentModel(); model != nil {
			for id := range model.EntityTypes {
				known[strings.TrimSpace(id)] = struct{}{}
			}
			for _, item := range model.Relations {
				known[strings.TrimSpace(item.Type)] = struct{}{}
			}
			for _, item := range model.Logic {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.PolicyPacks {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Actions {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.EventTypes {
				known[strings.TrimSpace(item.Name)] = struct{}{}
			}
			for _, item := range model.Journeys {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.LegacyScenarioPolicies {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Orchestrations {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Functions {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.AnalysisSpecs {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.MetricSpecs {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.AnalysisMethods {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.ReportSections {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.ReportTemplates {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
			for _, item := range model.Workflows {
				known[strings.TrimSpace(item.ID)] = struct{}{}
			}
		}
	}
	resolve := func(ref any) (string, bool) {
		value := strings.TrimSpace(fmt.Sprint(ref))
		if value == "" || value == "<nil>" {
			return "", false
		}
		_, ok := known[value]
		return value, ok
	}
	issues := make([]string, 0)
	appendRefIssue := func(candidateID, field string, ref any) {
		value, ok := resolve(ref)
		if ok {
			return
		}
		if strings.TrimSpace(fmt.Sprint(ref)) == "" || strings.TrimSpace(fmt.Sprint(ref)) == "<nil>" {
			issues = append(issues, fmt.Sprintf("%s 缺少 %s", candidateID, field))
			return
		}
		issues = append(issues, fmt.Sprintf("%s.%s=%s 未解析", candidateID, field, value))
	}
	appendOptionalRefIssue := func(candidateID, field string, ref any) {
		value := strings.TrimSpace(fmt.Sprint(ref))
		if value == "" || value == "<nil>" {
			return
		}
		if current == nil {
			if _, ok := known[value]; !ok {
				return
			}
		}
		appendRefIssue(candidateID, field, value)
	}
	for _, candidate := range candidates {
		id := strings.TrimSpace(candidate.ID)
		payload := candidate.Payload
		if payload == nil {
			payload = map[string]any{}
		}
		switch strings.ToLower(strings.TrimSpace(candidate.Kind)) {
		case "relation":
			appendRefIssue(id, "source_ref", payload["source_ref"])
			appendRefIssue(id, "target_ref", payload["target_ref"])
		case "action":
			for _, field := range []string{"target_entity", "target_ref", "target_object_ref"} {
				if value := strings.TrimSpace(fmt.Sprint(payload[field])); value != "" && value != "<nil>" {
					appendOptionalRefIssue(id, field, value)
				}
			}
		case "journey":
			for _, field := range []string{"bound_object_type", "object_ref", "tracked_object_ref"} {
				if value := strings.TrimSpace(fmt.Sprint(payload[field])); value != "" && value != "<nil>" {
					appendOptionalRefIssue(id, field, value)
				}
			}
			for _, field := range []string{"action_ids", "event_ids", "logic_ids", "policy_ids"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "analysis", "analysis_spec":
			for _, field := range []string{"metric_refs", "method_refs", "function_refs", "logic_refs", "section_refs"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "report_section", "report_section_spec":
			for _, field := range []string{"analysis_refs", "metric_refs", "method_refs"} {
				if values, ok := payload[field].([]any); ok {
					for _, value := range values {
						appendRefIssue(id, field, value)
					}
				}
			}
		case "report_template", "report_template_spec":
			if values, ok := payload["section_order"].([]any); ok {
				for _, value := range values {
					appendRefIssue(id, "section_order", value)
				}
			}
		}
	}
	if len(issues) > 20 {
		issues = append(issues[:20], fmt.Sprintf("另有 %d 个引用问题", len(issues)-20))
	}
	return issues
}
