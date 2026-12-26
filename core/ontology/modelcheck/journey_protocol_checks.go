package modelcheck

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var journeyConcurrencyField = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,127}$`)

// ValidateJourneyAssets completes modelcheck at release time, when the
// publishing tenant and its versioned AIP catalogs are known.
func ValidateJourneyAssets(m *schema.OntologyModel, published func(schema.JourneyRefParts) bool) error {
	for _, d := range m.Journeys {
		for _, binding := range d.ContextBindings {
			ref, err := schema.ParseJourneyRef(binding.BlockType, binding.Ref)
			if err != nil {
				return err
			}
			switch ref.BlockType {
			case schema.ContextBlockPolicy, schema.ContextBlockSkill, schema.ContextBlockResponse, schema.ContextBlockTool:
				if strings.HasPrefix(binding.Ref, "action://") {
					continue
				}
				if published == nil || !published(ref) {
					return fmt.Errorf("journey %s: unavailable binding %s", d.ID, binding.Ref)
				}
			}
		}
	}
	return nil
}

func checkJourneyProtocol(
	m *schema.OntologyModel,
	journey schema.JourneyDef,
	tracked string,
	loc string,
	stageIDs map[string]struct{},
	timeoutIDs map[string]struct{},
	actionIDs map[string]struct{},
	eventIDs map[string]struct{},
	r *ModelValidationReport,
) {
	if len(journey.GoalStages) > 0 || journey.Outcome != nil || len(journey.ContextBindings) > 0 || journey.InitialStage != "" || journey.SchemaVersion == schema.JourneyDefinitionSchemaVersion {
		if journey.ID == "" || journey.Version == "" || strings.TrimSpace(journey.Objective) == "" || len(journey.ConcurrencyKey) == 0 || len(journey.GoalStages) == 0 || journey.Outcome == nil || journey.Outcome.Success == nil {
			r.add(SeverityError, "journey.protocol_incomplete", loc, "id, version, objective, concurrency_key, goal_stages and outcome.success are required")
		}
		for _, field := range journey.ConcurrencyKey {
			_, exists := m.EntityTypes[tracked].Properties[field]
			if tracked == schema.OperationalTypeDDCase {
				exists = field == "case_id" || field == "collateral_asset_id" || field == "subject_entity_id" || field == "id"
			}
			if !exists {
				r.add(SeverityError, "journey.concurrency_key_invalid", loc, "unresolved identity field %q", field)
			}
		}
	}
	checkJourneyConcurrencyKey(journey, loc, r)
	checkJourneyGoalStages(m, journey, tracked, loc, timeoutIDs, eventIDs, stageIDs, actionIDs, r)
	checkJourneyOutcome(m, journey, tracked, loc, eventIDs, stageIDs, r)
	checkJourneyContextBindings(m, journey, tracked, loc, stageIDs, actionIDs, r)
}

func checkJourneyConcurrencyKey(journey schema.JourneyDef, loc string, r *ModelValidationReport) {
	seen := map[string]bool{}
	for i, field := range journey.ConcurrencyKey {
		field = strings.TrimSpace(field)
		fieldLoc := fmt.Sprintf("%s.concurrency_key[%d]", loc, i)
		if !journeyConcurrencyField.MatchString(field) {
			r.add(SeverityError, "journey.concurrency_key_invalid", fieldLoc, "concurrency key field %q is not a valid identifier", field)
			continue
		}
		if seen[field] {
			r.add(SeverityError, "journey.concurrency_key_duplicate", fieldLoc, "concurrency key field %q is duplicated", field)
		}
		seen[field] = true
	}
	if journey.Cardinality != "" && journey.Cardinality != "one_active_per_key" {
		r.add(SeverityError, "journey.cardinality_invalid", loc+".cardinality", "cardinality %q is unsupported; use one_active_per_key", journey.Cardinality)
	}
}

func checkJourneyGoalStages(
	m *schema.OntologyModel,
	journey schema.JourneyDef,
	tracked string,
	loc string,
	timeoutIDs map[string]struct{},
	eventIDs map[string]struct{},
	stageIDs map[string]struct{},
	actionIDs map[string]struct{},
	r *ModelValidationReport,
) {
	if len(journey.GoalStages) == 0 {
		return
	}
	goalIDs := map[string]struct{}{}
	for _, legacy := range journey.Stages {
		goalIDs[legacy.ID] = struct{}{}
	}
	for i, stage := range journey.GoalStages {
		stageLoc := fmt.Sprintf("%s.goal_stages[%d]", loc, i)
		if strings.TrimSpace(stage.ID) == "" {
			r.add(SeverityError, "journey.goal_stage_id_missing", stageLoc, "goal stage id is required")
			continue
		}
		if _, exists := goalIDs[stage.ID]; exists {
			r.add(SeverityError, "journey.goal_stage_duplicate", stageLoc, "goal stage id %q is duplicated", stage.ID)
		}
		goalIDs[stage.ID] = struct{}{}
		if stage.WaitFor != nil {
			waitLoc := stageLoc + ".wait_for"
			switch stage.WaitFor.WaitType {
			case schema.WaitTypeEvent, schema.WaitTypeHumanDecision, schema.WaitTypeExternalSystem:
			case "":
				r.add(SeverityError, "journey.wait_type_missing", waitLoc, "wait_type is required")
			default:
				r.add(SeverityError, "journey.wait_type_invalid", waitLoc, "wait_type %q is invalid", stage.WaitFor.WaitType)
			}
			if stage.WaitFor.EventType != "" {
				if _, ok := eventIDs[stage.WaitFor.EventType]; !ok {
					r.add(SeverityError, "journey.wait_event_dangling", waitLoc, "wait event %q is not declared", stage.WaitFor.EventType)
				}
			}
			if stage.WaitFor.TimeoutRef != "" {
				if _, ok := timeoutIDs[stage.WaitFor.TimeoutRef]; !ok {
					r.add(SeverityError, "journey.wait_timeout_dangling", waitLoc, "wait timeout %q is not declared", stage.WaitFor.TimeoutRef)
				}
			}
		}
		if stage.AdvanceWhen != nil {
			checkJourneyCondition(m, *stage.AdvanceWhen, tracked, journey.SubjectType, fmt.Sprintf("%s.advance_when", stageLoc), stageIDs, actionIDs, r)
		}
		if len(stage.NextStages) > 1 || len(stage.NextStages) == 1 && stage.AdvanceWhen == nil {
			r.add(SeverityError, "journey.advance_ambiguous", stageLoc, "one deterministic successor requires advance_when")
		}
		if stage.Terminal && len(stage.NextStages) > 0 {
			r.add(SeverityError, "journey.terminal_stage_has_next", stageLoc+".next_stages", "terminal stage cannot declare next_stages")
		}
	}
	for _, legacy := range journey.Stages {
		delete(goalIDs, legacy.ID)
	}
	if strings.TrimSpace(journey.InitialStage) == "" {
		r.add(SeverityError, "journey.initial_stage_missing", loc+".initial_stage", "initial_stage is required when goal_stages are declared")
	} else if _, ok := goalIDs[journey.InitialStage]; !ok {
		r.add(SeverityError, "journey.initial_stage_dangling", loc+".initial_stage", "initial stage %q is not declared in goal_stages", journey.InitialStage)
	}
	for i, stage := range journey.GoalStages {
		stageLoc := fmt.Sprintf("%s.goal_stages[%d]", loc, i)
		for j, next := range stage.NextStages {
			if next == stage.ID {
				r.add(SeverityError, "journey.goal_stage_self_loop", fmt.Sprintf("%s.next_stages[%d]", stageLoc, j), "goal stage %q cannot point to itself", stage.ID)
			}
			if _, ok := goalIDs[next]; !ok {
				r.add(SeverityError, "journey.goal_next_stage_dangling", fmt.Sprintf("%s.next_stages[%d]", stageLoc, j), "next stage %q is not declared in goal_stages", next)
			}
		}
	}
	seen := map[string]bool{}
	for stage := journey.InitialStage; stage != ""; {
		if seen[stage] {
			r.add(SeverityError, "journey.goal_cycle", loc, "cycle at goal stage %q", stage)
			break
		}
		seen[stage] = true
		next := ""
		for _, st := range journey.GoalStages {
			if st.ID == stage && len(st.NextStages) == 1 {
				next = st.NextStages[0]
				break
			}
		}
		stage = next
	}
	for _, st := range journey.GoalStages {
		if !seen[st.ID] {
			r.add(SeverityError, "journey.goal_unreachable", loc, "unreachable goal stage %q", st.ID)
		}
	}
}

func checkJourneyOutcome(
	m *schema.OntologyModel,
	journey schema.JourneyDef,
	tracked string,
	loc string,
	eventIDs map[string]struct{},
	stageIDs map[string]struct{},
	r *ModelValidationReport,
) {
	if journey.Outcome == nil {
		return
	}
	outcome := journey.Outcome
	actionIDs := actionIDsFromModel(m)
	for name, expr := range map[string]*schema.ConditionExpr{
		"success":      outcome.Success,
		"failure":      outcome.Failure,
		"escalation":   outcome.Escalation,
		"cancellation": outcome.Cancellation,
	} {
		if expr != nil {
			checkJourneyCondition(m, *expr, tracked, journey.SubjectType, loc+".outcome."+name, stageIDs, actionIDs, r)
		}
	}
	materials := materialCodeSet(m)
	for i, code := range outcome.RequiredEvidence {
		if _, ok := materials[strings.TrimSpace(code)]; !ok {
			r.add(SeverityError, "journey.outcome_material_dangling", fmt.Sprintf("%s.outcome.required_evidence[%d]", loc, i), "required evidence %q is not declared in material_catalog", code)
		}
	}
	for i, event := range outcome.OutcomeEvents {
		if _, ok := eventIDs[event]; !ok {
			r.add(SeverityError, "journey.outcome_event_dangling", fmt.Sprintf("%s.outcome.outcome_events[%d]", loc, i), "outcome event %q is not declared", event)
		}
	}
	if policy := strings.TrimSpace(outcome.UnknownPolicy); policy != "" && !strings.EqualFold(policy, "block") {
		r.add(SeverityError, "journey.outcome_unknown_policy_invalid", loc+".outcome.unknown_policy", "unknown_policy must be block; condition evaluation always fails closed")
	}
}

func checkJourneyContextBindings(
	m *schema.OntologyModel,
	journey schema.JourneyDef,
	tracked string,
	loc string,
	stageIDs map[string]struct{},
	actionIDs map[string]struct{},
	r *ModelValidationReport,
) {
	for i, binding := range journey.ContextBindings {
		bindingLoc := fmt.Sprintf("%s.context_bindings[%d]", loc, i)
		parts, err := schema.ParseJourneyRef(binding.BlockType, binding.Ref)
		if err != nil {
			r.add(SeverityError, "journey.context_binding_invalid", bindingLoc, "%v", err)
			continue
		}
		if binding.When.IsZero() {
			r.add(SeverityError, "journey.context_binding_when_missing", bindingLoc+".when", "context binding must declare a conditional When expression")
		} else {
			checkJourneyCondition(m, binding.When, tracked, journey.SubjectType, bindingLoc+".when", stageIDs, actionIDs, r)
		}
		switch parts.BlockType {
		case schema.ContextBlockTool:
			if strings.HasPrefix(strings.TrimSpace(binding.Ref), "action://") {
				actionID, _ := schema.ParseActionRef(binding.Ref)
				if _, ok := actionIDs[actionID]; !ok {
					r.add(SeverityError, "journey.context_binding_action_dangling", bindingLoc+".ref", "action %q is not declared", actionID)
				}
			}
		case schema.ContextBlockPolicy:
			// Rule assets may live in the versioned logic store outside OntologyModel;
			// exact version syntax is enforced here and the runtime compiler enforces catalog closure.
		case schema.ContextBlockWorkflow:
			if !workflowDeclared(m.Workflows, parts.ID) {
				r.add(SeverityError, "journey.context_binding_workflow_dangling", bindingLoc+".ref", "workflow %q is not declared", parts.ID)
			}
		case schema.ContextBlockOAGScope:
			if binding.OAGScope != nil {
				checkJourneyOAGScope(m, *binding.OAGScope, bindingLoc+".oag_scope", r)
			} else {
				r.add(SeverityError, "journey.oag_scope_missing", bindingLoc, "oag_scope must specify a read ceiling")
			}
		}
	}
}

func checkJourneyOAGScope(m *schema.OntologyModel, scope schema.JourneyOAGScope, loc string, r *ModelValidationReport) {
	relations := map[string]bool{}
	for _, rel := range m.Relations {
		if rel.Type != "" {
			relations[rel.Type] = true
		}
		if rel.ForwardAPI != "" {
			relations[rel.ForwardAPI] = true
		}
	}
	for i, entity := range scope.EntityTypes {
		entityLoc := fmt.Sprintf("%s.entity_types[%d]", loc, i)
		def, declared := m.EntityTypes[entity.EntityType]
		if !declared && !schema.IsReservedOperationalTypeName(entity.EntityType) {
			r.add(SeverityError, "journey.oag_entity_dangling", entityLoc, "entity type %q is not declared", entity.EntityType)
			continue
		}
		if declared {
			for j, property := range entity.Properties {
				if _, ok := def.Properties[property]; !ok {
					r.add(SeverityError, "journey.oag_property_dangling", fmt.Sprintf("%s.properties[%d]", entityLoc, j), "property %q is not declared on %s", property, entity.EntityType)
				}
			}
		}
	}
	for i, relation := range scope.RelationTypes {
		if !relations[relation.RelationType] {
			r.add(SeverityError, "journey.oag_relation_dangling", fmt.Sprintf("%s.relation_types[%d]", loc, i), "relation type %q is not declared", relation.RelationType)
		}
		for j, sourceType := range relation.SourceTypes {
			if !journeyTypeDeclared(m, sourceType) {
				r.add(SeverityError, "journey.oag_relation_endpoint_dangling", fmt.Sprintf("%s.relation_types[%d].source_types[%d]", loc, i, j), "source type %q is not declared", sourceType)
			}
		}
		for j, targetType := range relation.TargetTypes {
			if !journeyTypeDeclared(m, targetType) {
				r.add(SeverityError, "journey.oag_relation_endpoint_dangling", fmt.Sprintf("%s.relation_types[%d].target_types[%d]", loc, i, j), "target type %q is not declared", targetType)
			}
		}
	}
	materials := materialCodeSet(m)
	for i, code := range scope.MaterialCodes {
		if _, ok := materials[strings.TrimSpace(code)]; !ok {
			r.add(SeverityError, "journey.oag_material_dangling", fmt.Sprintf("%s.material_codes[%d]", loc, i), "material %q is not declared in material_catalog", code)
		}
	}
	for i, excluded := range scope.ExcludedEntityTypes {
		if !journeyTypeDeclared(m, excluded) {
			r.add(SeverityError, "journey.oag_excluded_entity_dangling", fmt.Sprintf("%s.excluded_entity_types[%d]", loc, i), "entity type %q is not declared", excluded)
		}
	}
	for i, excluded := range scope.ExcludedProperties {
		owner, property, hasOwner := strings.Cut(excluded, ".")
		if !hasOwner {
			continue
		}
		def, declared := m.EntityTypes[owner]
		if !declared || def.Properties[property].Type == "" {
			r.add(SeverityError, "journey.oag_excluded_property_dangling", fmt.Sprintf("%s.excluded_properties[%d]", loc, i), "property %q is not declared", excluded)
		}
	}
}

func checkJourneyCondition(
	m *schema.OntologyModel,
	expr schema.ConditionExpr,
	tracked, subject, loc string,
	stageIDs map[string]struct{},
	actionIDs map[string]struct{},
	report *ModelValidationReport,
) {
	if err := expr.ValidateShape(); err != nil {
		report.add(SeverityError, "journey.condition_invalid", loc, "%v", err)
		return
	}
	checkJourneyConditionNode(m, expr, tracked, subject, loc, stageIDs, actionIDs, report)
}

func checkJourneyConditionNode(
	m *schema.OntologyModel,
	expr schema.ConditionExpr,
	tracked, subject, loc string,
	stageIDs map[string]struct{},
	actionIDs map[string]struct{},
	report *ModelValidationReport,
) {
	for i, child := range expr.All {
		checkJourneyCondition(m, child, tracked, subject, fmt.Sprintf("%s.all[%d]", loc, i), stageIDs, actionIDs, report)
	}
	for i, child := range expr.Any {
		checkJourneyCondition(m, child, tracked, subject, fmt.Sprintf("%s.any[%d]", loc, i), stageIDs, actionIDs, report)
	}
	if expr.Not != nil {
		checkJourneyCondition(m, *expr.Not, tracked, subject, loc+".not", stageIDs, actionIDs, report)
	}
	if expr.Fact != nil {
		checkJourneyFactReference(m, *expr.Fact, tracked, subject, loc+".fact_compare", report)
	}
	if expr.Evidence != nil {
		if _, ok := materialCodeSet(m)[strings.TrimSpace(expr.Evidence.MaterialCode)]; !ok {
			report.add(SeverityError, "journey.condition_material_dangling", loc+".evidence_present", "material %q is not declared in material_catalog", expr.Evidence.MaterialCode)
		}
	}
	for i, stage := range expr.StageIn {
		if _, ok := stageIDs[stage]; !ok {
			report.add(SeverityError, "journey.condition_stage_dangling", fmt.Sprintf("%s.stage_in[%d]", loc, i), "stage %q is not declared", stage)
		}
	}
	if expr.ReceiptOrDecision != nil && expr.ReceiptOrDecision.ActionRef != "" {
		actionID, err := schema.ParseActionRef(expr.ReceiptOrDecision.ActionRef)
		if err != nil {
			report.add(SeverityError, "journey.condition_action_ref_invalid", loc+".receipt_or_decision_state", "%v", err)
		} else if _, ok := actionIDs[actionID]; !ok {
			report.add(SeverityError, "journey.condition_action_dangling", loc+".receipt_or_decision_state", "action %q is not declared", actionID)
		}
	}
}

func checkJourneyFactReference(
	m *schema.OntologyModel,
	predicate schema.FactComparePredicate,
	tracked, subject, loc string,
	report *ModelValidationReport,
) {
	objectRef := strings.TrimSpace(predicate.ObjectRef)
	propertyRef := strings.TrimSpace(predicate.PropertyRef)
	targetType := ""
	propertyName := propertyRef

	if owner, prop, ok := strings.Cut(propertyRef, "."); ok {
		targetType, propertyName = owner, prop
		if targetType != "" && targetType != tracked && targetType != subject && !journeyTypeDeclared(m, targetType) {
			report.add(SeverityError, "journey.condition_object_dangling", loc, "object type %q is not declared", targetType)
			return
		}
	}
	switch objectRef {
	case "", "tracked", "$tracked_object":
		if targetType == "" {
			targetType = tracked
		}
	case "subject", "$subject":
		if targetType == "" {
			targetType = subject
		}
		if targetType == "" {
			report.add(SeverityError, "journey.condition_subject_missing", loc, "$subject requires a journey subject_type")
			return
		}
	default:
		if owner, _, ok := strings.Cut(objectRef, ":"); ok {
			targetType = owner
		} else {
			targetType = objectRef
		}
		if !journeyTypeDeclared(m, targetType) {
			report.add(SeverityError, "journey.condition_object_dangling", loc, "object ref %q is not declared", objectRef)
			return
		}
	}
	if targetType == "" {
		return
	}
	if schema.IsReservedOperationalTypeName(targetType) {
		if targetType == schema.OperationalTypeDDCase && !validDDCaseFactProperty(propertyName) {
			report.add(SeverityError, "journey.condition_property_dangling", loc, "property %q is not available on DDCase", propertyName)
		}
		return
	}
	def, ok := m.EntityTypes[targetType]
	if !ok {
		return
	}
	if _, exists := def.Properties[propertyName]; !exists {
		report.add(SeverityError, "journey.condition_property_dangling", loc, "property %q is not declared on %s", propertyName, targetType)
	}
}

func validDDCaseFactProperty(name string) bool {
	switch name {
	case "id", "case_id", "status", "subject_entity_id", "owner_actor_id", "reviewer_actor_id", "collateral_asset_id":
		return true
	default:
		return false
	}
}

func journeyTypeDeclared(m *schema.OntologyModel, name string) bool {
	if schema.IsReservedOperationalTypeName(name) {
		return true
	}
	_, ok := m.EntityTypes[name]
	return ok
}

func materialCodeSet(m *schema.OntologyModel) map[string]struct{} {
	out := make(map[string]struct{}, len(m.MaterialCatalog))
	for _, item := range m.MaterialCatalog {
		out[item.Code] = struct{}{}
	}
	return out
}

func workflowDeclared(items []schema.WorkflowDefinition, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func actionIDsFromModel(m *schema.OntologyModel) map[string]struct{} {
	out := make(map[string]struct{}, len(m.Actions))
	for _, action := range m.Actions {
		out[action.ID] = struct{}{}
	}
	return out
}
