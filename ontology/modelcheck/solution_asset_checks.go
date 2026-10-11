package modelcheck

import (
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

func checkSolutionAssets(m *schema.OntologyModel, r *ModelValidationReport) {
	if len(m.LegacyScenarioPolicies) > 0 {
		r.add(SeverityWarning, "legacy.capability_compat", "capabilities", "%d 个 LegacyScenarioPolicyDef 仅按旧模型兼容读取，迁移目标是 Journey/Action/Logic/Workflow", len(m.LegacyScenarioPolicies))
	}
	if len(m.Orchestrations) > 0 {
		r.add(SeverityWarning, "legacy.orchestration_compat", "orchestrations", "%d 个 OrchestrationDef 仅按旧模型兼容读取，迁移目标是 Journey 或有真实消费者的 Workflow", len(m.Orchestrations))
	}
	metricIDs := make(map[string]struct{}, len(m.MetricSpecs))
	methodIDs := make(map[string]struct{}, len(m.AnalysisMethods))
	analysisIDs := make(map[string]struct{}, len(m.AnalysisSpecs))
	sectionIDs := make(map[string]struct{}, len(m.ReportSections))
	templateIDs := make(map[string]struct{}, len(m.ReportTemplates))
	resourceIDs := make(map[string]struct{}, len(m.ResourceBindings))
	harnessIDs := make(map[string]struct{}, len(m.HarnessBindings))
	deliveryIDs := make(map[string]struct{}, len(m.DeliveryManifests))
	actionIDs := make(map[string]struct{}, len(m.Actions))
	functionIDs := make(map[string]struct{}, len(m.Functions))
	workflowIDs := make(map[string]struct{}, len(m.Workflows))
	for i, fn := range m.Functions {
		registerSolutionID(functionIDs, fn.ID, fmt.Sprintf("functions[%d]", i), "function", r)
	}
	for _, action := range m.Actions {
		actionIDs[action.ID] = struct{}{}
	}
	for i, item := range m.MetricSpecs {
		registerSolutionID(metricIDs, item.ID, fmt.Sprintf("metric_specs[%d]", i), "metric", r)
	}
	for i, item := range m.AnalysisMethods {
		registerSolutionID(methodIDs, item.ID, fmt.Sprintf("analysis_methods[%d]", i), "analysis method", r)
	}
	for i, item := range m.AnalysisSpecs {
		registerSolutionID(analysisIDs, item.ID, fmt.Sprintf("analysis_specs[%d]", i), "analysis spec", r)
	}
	for i, item := range m.ReportSections {
		registerSolutionID(sectionIDs, item.ID, fmt.Sprintf("report_sections[%d]", i), "report section", r)
	}
	for i, item := range m.ReportTemplates {
		registerSolutionID(templateIDs, item.ID, fmt.Sprintf("report_templates[%d]", i), "report template", r)
	}
	for i, item := range m.Workflows {
		registerSolutionID(workflowIDs, item.ID, fmt.Sprintf("workflows[%d]", i), "workflow", r)
	}
	for i, item := range m.ResourceBindings {
		registerSolutionID(resourceIDs, item.ID, fmt.Sprintf("resource_bindings[%d]", i), "resource binding", r)
	}
	for i, item := range m.HarnessBindings {
		registerSolutionID(harnessIDs, item.ID, fmt.Sprintf("harness_bindings[%d]", i), "harness binding", r)
	}
	for i, item := range m.DeliveryManifests {
		registerSolutionID(deliveryIDs, item.ID, fmt.Sprintf("delivery_manifests[%d]", i), "delivery manifest", r)
	}

	for _, item := range m.AnalysisSpecs {
		loc := "analysis_spec." + item.ID
		checkRefs(metricIDs, item.MetricRefs, loc+".metric_refs", "metric", r)
		checkRefs(methodIDs, item.MethodRefs, loc+".method_refs", "analysis method", r)
		checkRefs(sectionIDs, item.SectionRefs, loc+".section_refs", "report section", r)
		checkRefsMap(m.Logic, item.LogicRefs, loc+".logic_refs", "logic", r)
		checkRefs(functionIDs, item.FunctionRefs, loc+".function_refs", "function", r)
	}
	for _, item := range m.ReportSections {
		loc := "report_section." + item.ID
		checkRefs(metricIDs, item.MetricRefs, loc+".metric_refs", "metric", r)
		checkRefs(methodIDs, item.MethodRefs, loc+".method_refs", "analysis method", r)
		checkRefs(analysisIDs, item.AnalysisRefs, loc+".analysis_refs", "analysis spec", r)
	}
	for _, item := range m.ReportTemplates {
		loc := "report_template." + item.ID
		checkRefs(sectionIDs, item.SectionOrder, loc+".section_order", "report section", r)
	}
	for _, item := range m.AnalysisMethods {
		loc := "analysis_method." + item.ID
		if item.FunctionRef != "" {
			checkRefs(functionIDs, []string{item.FunctionRef}, loc+".function_ref", "function", r)
		}
		if item.LogicRef != "" {
			checkRefsMap(m.Logic, []string{item.LogicRef}, loc+".logic_ref", "logic", r)
		}
	}
	for i, item := range m.Workflows {
		loc := fmt.Sprintf("workflow[%d]", i)
		for j, step := range item.Steps {
			stepLoc := fmt.Sprintf("%s.steps[%d]", loc, j)
			refs := 0
			if step.Action != "" {
				refs++
				if _, ok := actionIDs[step.Action]; !ok {
					r.add(SeverityError, "workflow.action_dangling", stepLoc, "action %q is not declared", step.Action)
				}
			}
			if step.Analysis != "" {
				refs++
				if _, ok := analysisIDs[step.Analysis]; !ok {
					r.add(SeverityError, "workflow.analysis_dangling", stepLoc, "analysis %q is not declared", step.Analysis)
				}
			}
			if step.Function != "" {
				refs++
				if _, ok := functionIDs[step.Function]; !ok {
					r.add(SeverityError, "workflow.function_dangling", stepLoc, "function %q is not declared", step.Function)
				}
			}
			if refs != 1 {
				r.add(SeverityError, "workflow.step_target_invalid", stepLoc, "workflow step must reference exactly one action, function or analysis")
			}
		}
		checkRefs(resourceIDs, item.ResourceRefs, loc+".resource_refs", "resource binding", r)
	}
	for _, item := range m.DeliveryManifests {
		loc := "delivery_manifest." + item.ID
		checkRefs(workflowIDs, item.WorkflowRefs, loc+".workflow_refs", "workflow", r)
		checkRefs(resourceIDs, item.ResourceRefs, loc+".resource_refs", "resource binding", r)
	}
	checkJourneys(m, r)
}

func registerSolutionID(ids map[string]struct{}, id, loc, kind string, r *ModelValidationReport) {
	if strings.TrimSpace(id) == "" {
		r.add(SeverityError, kind+".id_missing", loc, "%s id is required", kind)
		return
	}
	if _, exists := ids[id]; exists {
		r.add(SeverityError, kind+".id_duplicate", loc, "duplicate %s id %q", kind, id)
	}
	ids[id] = struct{}{}
}

func checkRefs(ids map[string]struct{}, refs []string, loc, kind string, r *ModelValidationReport) {
	for _, ref := range refs {
		if _, ok := ids[ref]; !ok {
			r.add(SeverityError, kind+".dangling_ref", loc, "%s %q is not declared", kind, ref)
		}
	}
}

func checkRefsMap(items []schema.LogicDef, refs []string, loc, kind string, r *ModelValidationReport) {
	ids := make(map[string]struct{}, len(items))
	for _, item := range items {
		ids[item.ID] = struct{}{}
	}
	checkRefs(ids, refs, loc, kind, r)
}

func checkJourneys(m *schema.OntologyModel, r *ModelValidationReport) {
	actionIDs := make(map[string]struct{}, len(m.Actions))
	eventIDs := make(map[string]struct{}, len(m.EventTypes))
	for _, action := range m.Actions {
		actionIDs[action.ID] = struct{}{}
	}
	for _, event := range m.EventTypes {
		eventIDs[event.Name] = struct{}{}
	}
	for i, journey := range m.Journeys {
		loc := fmt.Sprintf("journeys[%d]", i)
		if journey.SubjectType != "" {
			if _, ok := m.EntityTypes[journey.SubjectType]; !ok {
				r.add(SeverityError, "journey.subject_type_dangling", loc, "subject_type %q is not declared", journey.SubjectType)
			}
		}
		tracked := journey.TrackedObjectType
		if tracked == "" {
			tracked = journey.BoundObjectType
		}
		if tracked == "" {
			r.add(SeverityError, "journey.tracked_object_missing", loc, "tracked_object_type or legacy bound_object_type is required")
		} else if _, ok := m.EntityTypes[tracked]; !ok {
			r.add(SeverityError, "journey.tracked_object_dangling", loc, "tracked object type %q is not declared", tracked)
		}
		stageIDs := make(map[string]struct{}, len(journey.Stages))
		for _, stage := range journey.Stages {
			stageIDs[stage.ID] = struct{}{}
		}
		timeoutIDs := make(map[string]struct{}, len(journey.Timeouts))
		for _, timeout := range journey.Timeouts {
			timeoutIDs[timeout.ID] = struct{}{}
		}
		for bi, branch := range journey.Branches {
			branchLoc := fmt.Sprintf("%s.branches[%d]", loc, bi)
			for _, stageRef := range branch.Stages {
				if _, ok := stageIDs[stageRef]; !ok {
					r.add(SeverityError, "journey.branch_stage_dangling", branchLoc, "branch stage %q is not declared", stageRef)
				}
			}
		}
		for ti, timeout := range journey.Timeouts {
			timeoutLoc := fmt.Sprintf("%s.timeouts[%d]", loc, ti)
			if _, ok := stageIDs[timeout.Stage]; !ok {
				r.add(SeverityError, "journey.timeout_stage_dangling", timeoutLoc, "timeout stage %q is not declared", timeout.Stage)
			}
		}
		if journey.MemoryContract != nil {
			for j, write := range journey.MemoryContract.Writes {
				writeLoc := fmt.Sprintf("%s.memory_contract.writes[%d]", loc, j)
				if strings.TrimSpace(write.When) == "" || strings.TrimSpace(write.Target) == "" || strings.TrimSpace(write.SchemaRef) == "" {
					r.add(SeverityError, "journey.memory_write_incomplete", writeLoc, "when, target and schema_ref are required")
				}
			}
		}
		if journey.ActivationContract != nil {
			for _, eventRef := range journey.ActivationContract.EventTriggers {
				if _, ok := eventIDs[eventRef]; !ok {
					r.add(SeverityError, "journey.activation_event_dangling", loc, "activation event %q is not declared", eventRef)
				}
			}
		}
		if journey.DecisionContract != nil {
			for _, logicRef := range journey.DecisionContract.DeterministicLogicRefs {
				if !logicDeclared(m.Logic, logicRef) {
					r.add(SeverityError, "journey.decision_logic_dangling", loc, "decision logic %q is not declared", logicRef)
				}
			}
		}
		if journey.GuardContract != nil {
			guard := journey.GuardContract
			for _, check := range guard.Checks {
				if !validGuardCheck(check) {
					r.add(SeverityError, "journey.guard_check_unknown", loc, "guard check %q is not one of %s", check, strings.Join(schema.JourneyGuardCheckNames, "/"))
				}
			}
		}
		if journey.EvaluationContract != nil {
			for _, suiteRef := range journey.EvaluationContract.SuiteRefs {
				if !suiteDeclared(m.EvaluationSuites, suiteRef) {
					r.add(SeverityError, "journey.evaluation_suite_dangling", loc, "evaluation suite %q is not declared", suiteRef)
				}
			}
		}
		if journey.ActionContract != nil {
			for _, actionRef := range journey.ActionContract.AllowedActionRefs {
				if _, ok := actionIDs[actionRef]; !ok {
					r.add(SeverityError, "journey.allowed_action_dangling", loc, "allowed action %q is not declared", actionRef)
				}
			}
			stageIDs := map[string]struct{}{}
			for _, stage := range journey.Stages {
				stageIDs[stage.ID] = struct{}{}
			}
			for j, constraint := range journey.ActionContract.StageConstraints {
				constraintLoc := fmt.Sprintf("%s.action_contract.stage_constraints[%d]", loc, j)
				if _, ok := stageIDs[constraint.Stage]; !ok {
					r.add(SeverityError, "journey.stage_constraint_stage_dangling", constraintLoc, "stage %q is not declared", constraint.Stage)
				}
				for _, actionRef := range constraint.ActionRefs {
					if _, ok := actionIDs[actionRef]; !ok {
						r.add(SeverityError, "journey.allowed_action_dangling", constraintLoc, "allowed action %q is not declared", actionRef)
					}
				}
			}
		}
		if journey.CompletionContract != nil && journey.CompletionContract.OutcomeEvent != "" {
			if _, ok := eventIDs[journey.CompletionContract.OutcomeEvent]; !ok {
				r.add(SeverityError, "journey.outcome_event_dangling", loc, "outcome event %q is not declared", journey.CompletionContract.OutcomeEvent)
			}
		}
		for si, stage := range journey.Stages {
			stageLoc := fmt.Sprintf("%s.stages[%d]", loc, si)
			for _, actionRef := range stage.ActionRefs {
				if _, ok := actionIDs[actionRef]; !ok {
					r.add(SeverityError, "journey.action_dangling", stageLoc, "action %q is not declared", actionRef)
				}
			}
			for _, eventRef := range stage.EventRefs {
				if _, ok := eventIDs[eventRef]; !ok {
					r.add(SeverityError, "journey.event_dangling", stageLoc, "event %q is not declared", eventRef)
				}
			}
			for _, nextStage := range stage.NextStages {
				if _, ok := stageIDs[nextStage]; !ok {
					r.add(SeverityError, "journey.next_stage_dangling", stageLoc, "next stage %q is not declared", nextStage)
				}
			}
			if stage.WaitFor != nil && stage.WaitFor.TimeoutRef != "" {
				if _, ok := timeoutIDs[stage.WaitFor.TimeoutRef]; !ok {
					r.add(SeverityError, "journey.wait_timeout_dangling", stageLoc, "wait timeout %q is not declared", stage.WaitFor.TimeoutRef)
				}
			}
			for ti, transition := range stage.Transitions {
				transitionLoc := fmt.Sprintf("%s.transitions[%d]", stageLoc, ti)
				if strings.TrimSpace(transition.NextStage) == "" {
					r.add(SeverityError, "journey.transition_target_missing", transitionLoc, "next_stage is required")
				} else if _, ok := stageIDs[transition.NextStage]; !ok {
					r.add(SeverityError, "journey.transition_stage_dangling", transitionLoc, "transition stage %q is not declared", transition.NextStage)
				}
				if transition.EventRef != "" {
					if _, ok := eventIDs[transition.EventRef]; !ok {
						r.add(SeverityError, "journey.transition_event_dangling", transitionLoc, "event %q is not declared", transition.EventRef)
					}
				}
			}
		}
	}
}

func logicDeclared(items []schema.LogicDef, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func suiteDeclared(items []schema.EvaluationSuite, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func validGuardCheck(check string) bool {
	for _, name := range schema.JourneyGuardCheckNames {
		if name == check {
			return true
		}
	}
	return false
}
