package modelcheck

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func checkFederatedFeatures(entityName string, entity *schema.EntityTypeDef, report *ModelValidationReport) {
	for featureName, feature := range entity.Properties {
		feature.NormalizeSemanticRole()
		feature.NormalizeFederatedFeature()
		location := fmt.Sprintf("entity.%s.feature.%s", entityName, featureName)
		if feature.Type == "" {
			report.add(SeverityError, "feature.type_missing", location, "feature type is required")
		}
		if !validModality(feature.Modality) {
			report.add(SeverityError, "feature.modality_invalid", location, "modality %q is invalid", feature.Modality)
		}
		if !validCardinality(feature.Cardinality) {
			report.add(SeverityError, "feature.cardinality_invalid", location, "cardinality %q is invalid", feature.Cardinality)
		}
		if feature.Required && feature.Cardinality == schema.CardinalityOptional {
			report.add(SeverityError, "feature.cardinality_required_mismatch", location, "required feature cannot have optional cardinality")
		}
		if !validCarrier(feature.Carrier) {
			report.add(SeverityError, "feature.carrier_invalid", location, "carrier %q is invalid", feature.Carrier)
		}
		if !validTemporality(feature.Temporality.Mode) {
			report.add(SeverityError, "feature.temporality_invalid", location, "temporality.mode %q is invalid", feature.Temporality.Mode)
		}
		if feature.Temporality.Mode == schema.TemporalBitemporal && (feature.Temporality.ValidTimeField == "" || feature.Temporality.RecordedAtField == "") {
			report.add(SeverityError, "feature.bitemporal_fields_missing", location, "bitemporal feature requires valid_time_field and recorded_at_field")
		}
		if (feature.Carrier == schema.CarrierRef || feature.Carrier == schema.CarrierQuery) && feature.BindingRef == "" && feature.Supply.Kind != schema.SupplyRelational {
			report.add(SeverityWarning, "feature.binding_missing", location, "external feature has no binding_ref; it can be described but not federated at query time")
		}
		if feature.BindingRef != "" && feature.Carrier == schema.CarrierInline {
			report.add(SeverityError, "feature.binding_inline_mismatch", location, "binding_ref is only valid for ref/query carriers")
		}
		checkProjectionList(location+".projections", feature.Projections, nil, report)
	}

	for _, identity := range entity.IdentityFields {
		feature, ok := entity.Properties[identity]
		if !ok {
			continue
		}
		explicitCardinality := feature.Cardinality
		feature.NormalizeFederatedFeature()
		location := fmt.Sprintf("entity.%s.identity.%s", entityName, identity)
		if feature.Carrier != schema.CarrierInline {
			report.add(SeverityError, "entity.identity_external", location, "identity feature must be inline")
		}
		if explicitCardinality != "" && feature.Cardinality != schema.CardinalityOne {
			report.add(SeverityError, "entity.identity_cardinality", location, "identity feature must have cardinality one")
		}
	}
}

func checkObjectViewsAndProjections(entityName string, entity *schema.EntityTypeDef, report *ModelValidationReport) {
	viewNames := make(map[string]struct{}, len(entity.ObjectViews))
	for index, view := range entity.ObjectViews {
		location := fmt.Sprintf("entity.%s.object_views[%d]", entityName, index)
		if view.Name == "" {
			report.add(SeverityError, "object_view.name_missing", location, "object view name is required")
		} else if _, duplicate := viewNames[view.Name]; duplicate {
			report.add(SeverityError, "object_view.name_duplicate", location, "object view name %q is duplicated", view.Name)
		}
		viewNames[view.Name] = struct{}{}
		if len(view.Features) == 0 {
			report.add(SeverityError, "object_view.features_missing", location, "object view must select at least one feature")
		}
		for _, feature := range view.Features {
			if _, ok := entity.Properties[feature]; !ok {
				report.add(SeverityError, "object_view.feature_dangling", location, "feature %q is not declared", feature)
			}
		}
	}
	checkProjectionList("entity."+entityName+".projections", entity.Projections, entity.Properties, report)
}

func checkStorageBindings(model *schema.OntologyModel, report *ModelValidationReport) {
	byRef := make(map[string]schema.StorageBindingDef, len(model.StorageBindings))
	byTarget := make(map[string]string, len(model.StorageBindings))
	for index, binding := range model.StorageBindings {
		location := fmt.Sprintf("storage_bindings[%d]", index)
		if binding.Ref == "" {
			report.add(SeverityError, "storage_binding.ref_missing", location, "binding ref is required")
			continue
		}
		location = "storage_binding." + binding.Ref
		if _, duplicate := byRef[binding.Ref]; duplicate {
			report.add(SeverityError, "storage_binding.ref_duplicate", location, "binding ref %q is duplicated", binding.Ref)
		}
		byRef[binding.Ref] = binding
		if binding.ConnectorRef == "" {
			report.add(SeverityError, "storage_binding.connector_missing", location, "connector_ref is required")
		}
		if err := binding.ValidateDeploymentNeutral(); err != nil {
			report.add(SeverityError, "storage_binding.runtime_detail_forbidden", location, "%v", err)
		}
		if !validConsistency(binding.Consistency) {
			report.add(SeverityError, "storage_binding.consistency_invalid", location, "consistency %q is invalid", binding.Consistency)
		}
		entity, ok := model.EntityTypes[binding.EntityType]
		if !ok {
			report.add(SeverityError, "storage_binding.entity_dangling", location, "entity_type %q is not declared", binding.EntityType)
			continue
		}
		if err := entity.NormalizeObjectFeatures(); err != nil {
			report.add(SeverityError, "entity.feature_vocabulary_conflict", "entity."+binding.EntityType, "%v", err)
		}
		feature, ok := entity.Properties[binding.Feature]
		if !ok {
			report.add(SeverityError, "storage_binding.feature_dangling", location, "feature %q is not declared on %s", binding.Feature, binding.EntityType)
			continue
		}
		feature.NormalizeFederatedFeature()
		if feature.Carrier == schema.CarrierInline {
			report.add(SeverityError, "storage_binding.target_inline", location, "feature %s.%s is inline and cannot use a federated binding", binding.EntityType, binding.Feature)
		}
		if feature.BindingRef != binding.Ref {
			report.add(SeverityError, "storage_binding.target_unreferenced", location, "feature %s.%s declares binding_ref %q instead of %q", binding.EntityType, binding.Feature, feature.BindingRef, binding.Ref)
		}
		target := binding.EntityType + "." + binding.Feature
		if previous, duplicate := byTarget[target]; duplicate {
			report.add(SeverityError, "storage_binding.target_duplicate", location, "feature %s is also bound by %q", target, previous)
		} else {
			byTarget[target] = binding.Ref
		}
	}

	for entityName, source := range model.EntityTypes {
		entity := source
		_ = entity.NormalizeObjectFeatures()
		for featureName, feature := range entity.Properties {
			if feature.BindingRef == "" {
				continue
			}
			location := fmt.Sprintf("entity.%s.feature.%s.binding_ref", entityName, featureName)
			binding, ok := byRef[feature.BindingRef]
			if !ok {
				report.add(SeverityError, "feature.binding_dangling", location, "binding_ref %q is not declared", feature.BindingRef)
				continue
			}
			if binding.EntityType != entityName || binding.Feature != featureName {
				report.add(SeverityError, "feature.binding_target_mismatch", location, "binding %q targets %s.%s", binding.Ref, binding.EntityType, binding.Feature)
			}
		}
	}

	for index, relation := range model.Relations {
		location := fmt.Sprintf("relations[%d].projections", index)
		if relation.Type != "" {
			location = "relation." + relation.Type + ".projections"
		}
		checkProjectionList(location, relation.Projections, nil, report)
	}
}

func checkProjectionList(location string, projections []schema.ProjectionDef, entityFeatures map[string]schema.PropertyDef, report *ModelValidationReport) {
	seen := make(map[string]struct{}, len(projections))
	for index, projection := range projections {
		itemLocation := fmt.Sprintf("%s[%d]", location, index)
		if !validProjectionTarget(projection.Target) {
			report.add(SeverityError, "projection.target_invalid", itemLocation, "projection target %q is invalid", projection.Target)
		}
		if _, duplicate := seen[projection.Target]; duplicate {
			report.add(SeverityError, "projection.target_duplicate", itemLocation, "projection target %q is duplicated", projection.Target)
		}
		seen[projection.Target] = struct{}{}
		if !validProjectionMode(projection.Mode) {
			report.add(SeverityError, "projection.mode_invalid", itemLocation, "projection mode %q is invalid", projection.Mode)
		}
		if projection.Mode == schema.ProjectionNone && len(projection.Fields) > 0 {
			report.add(SeverityError, "projection.none_has_fields", itemLocation, "projection mode none cannot select fields")
		}
		if entityFeatures != nil {
			for _, feature := range projection.Fields {
				definition, ok := entityFeatures[feature]
				if !ok {
					report.add(SeverityError, "projection.feature_dangling", itemLocation, "projection field %q is not a declared feature", feature)
					continue
				}
				definition.NormalizeFederatedFeature()
				if projection.Target == schema.ProjectionGraph && definition.Carrier != schema.CarrierInline {
					report.add(SeverityWarning, "projection.graph_external_feature", itemLocation, "graph projection field %q is external; project an inline derived summary or materialize it before graph sync", feature)
				}
			}
		}
	}
}

func validModality(value string) bool {
	switch value {
	case schema.ModalityStructured, schema.ModalityText, schema.ModalityImage, schema.ModalityAudio, schema.ModalityVideo, schema.ModalityTimeSeries, schema.ModalityVector:
		return true
	default:
		return false
	}
}

func validCardinality(value string) bool {
	switch value {
	case schema.CardinalityOne, schema.CardinalityOptional, schema.CardinalityMany:
		return true
	default:
		return false
	}
}

func validCarrier(value string) bool {
	switch value {
	case schema.CarrierInline, schema.CarrierRef, schema.CarrierQuery:
		return true
	default:
		return false
	}
}

func validTemporality(value string) bool {
	switch value {
	case schema.TemporalStatic, schema.TemporalCurrent, schema.TemporalValidTime, schema.TemporalBitemporal, schema.TemporalEventStream:
		return true
	default:
		return false
	}
}

func validConsistency(value string) bool {
	switch value {
	case "", schema.ConsistencyStrong, schema.ConsistencySnapshot, schema.ConsistencyEventual:
		return true
	default:
		return false
	}
}

func validProjectionTarget(value string) bool {
	switch value {
	case schema.ProjectionGraph, schema.ProjectionSearch, schema.ProjectionTimeSeries, schema.ProjectionObject, schema.ProjectionVector:
		return true
	default:
		return false
	}
}

func validProjectionMode(value string) bool {
	switch value {
	case "", schema.ProjectionNone, schema.ProjectionIdentity, schema.ProjectionIdentityAndRelation, schema.ProjectionSummary, schema.ProjectionFullFact:
		return true
	default:
		return false
	}
}
