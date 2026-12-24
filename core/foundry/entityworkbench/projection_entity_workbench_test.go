package entityworkbench

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestEntityWorkbenchProjectionExposesFederatedFeatureContract(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "device-r7",
		Domain:  "operations",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Device": {
				Alias:           "设备",
				Description:     "可被统一识别和治理的设备",
				CognitiveDomain: "operations",
				ObjectKind:      schema.ObjectKindEntity,
				LifecycleState:  schema.EntityLifecycleActive,
				PrimaryDisplay:  "device_name",
				IdentityFields:  []string{"device_id"},
				Properties: map[string]schema.PropertyDef{
					"device_id": {
						Type: "string", Required: true, Modality: schema.ModalityStructured,
						Cardinality: schema.CardinalityOne, Carrier: schema.CarrierInline,
						Temporality: schema.TemporalityDef{Mode: schema.TemporalStatic},
						Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionIdentity}},
					},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries,
						Cardinality: schema.CardinalityMany, Carrier: schema.CarrierQuery,
						Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream, ValidTimeField: "observed_at"},
						BindingRef:  "binding.device.temperature",
						Projections: []schema.ProjectionDef{{Target: schema.ProjectionTimeSeries, Mode: schema.ProjectionFullFact}},
					},
				},
				ObjectViews: []schema.ObjectViewDef{{Name: "运行摘要", Features: []string{"device_id", "temperature"}}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "binding.device.temperature", EntityType: "Device", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Locator: map[string]string{"measurement": "device_temperature"},
			Freshness: "5m", Consistency: schema.ConsistencyEventual, Capabilities: []string{"filter", "aggregate"},
		}},
		Actions: []schema.ActionDef{{ID: "device.inspect", Name: "检查设备", TargetEntity: "Device", Status: "active"}},
	}

	service := NewEntityWorkbenchService(snapshot.Static{Model: model}, nil, nil, nil, nil)
	projection, err := service.GetEntityWorkbenchProjection(context.Background(), "Device")
	if err != nil {
		t.Fatalf("GetEntityWorkbenchProjection: %v", err)
	}

	if projection.SchemaVersion != "device-r7" || projection.Profile.Domain != "operations" || projection.Profile.LifecycleState != schema.EntityLifecycleActive {
		t.Fatalf("profile contract = %+v, want schema/domain/lifecycle", projection)
	}

	attrs := map[string]CognitionAttr{}
	for _, group := range projection.Cognitions {
		for _, attr := range group.Attrs {
			attrs[attr.Attr.Key] = attr
		}
	}
	temperature, ok := attrs["temperature"]
	if !ok {
		t.Fatal("temperature feature missing from projection")
	}
	if temperature.Modality != schema.ModalityTimeSeries || temperature.Cardinality != schema.CardinalityMany || temperature.Carrier != schema.CarrierQuery || temperature.BindingRef != "binding.device.temperature" {
		t.Fatalf("temperature dimensions = %+v", temperature)
	}
	if temperature.Temporality.Mode != schema.TemporalEventStream || temperature.Temporality.ValidTimeField != "observed_at" {
		t.Fatalf("temperature temporality = %+v", temperature.Temporality)
	}
	if len(temperature.Projections) != 1 || temperature.Projections[0].Target != schema.ProjectionTimeSeries || temperature.Projections[0].Mode != schema.ProjectionFullFact {
		t.Fatalf("temperature projections = %+v", temperature.Projections)
	}

	if len(projection.StorageBindings) != 1 || projection.StorageBindings[0].ConnectorRef != "connector.telemetry" || projection.StorageBindings[0].Locator["measurement"] != "device_temperature" {
		t.Fatalf("storage bindings = %+v", projection.StorageBindings)
	}
	if len(projection.ObjectViews) != 1 || projection.ObjectViews[0].Name != "运行摘要" {
		t.Fatalf("object views = %+v", projection.ObjectViews)
	}
	if len(projection.Actions) != 1 || projection.Actions[0].ID != "device.inspect" {
		t.Fatalf("actions = %+v", projection.Actions)
	}
}

func TestEntityWorkbenchProjectionKeepsCompositeIdentityAsOneContract(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "device-r8",
		Domain:  "operations",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Device": {
				Alias:          "设备",
				IdentityFields: []string{"tenant_id", "device_id"},
				Properties: map[string]schema.PropertyDef{
					"tenant_id": {Type: "string", Required: true},
					"device_id": {Type: "string", Required: true},
				},
				BoundMappings: []schema.SourceMappingDef{{
					Key: "asset_registry", BindsEntity: "Device",
					Descriptor:  map[string]string{"source": "资产系统"},
					IdentityMap: map[string]string{"tenant_code": "tenant_id", "asset_code": "device_id"},
				}},
			},
		},
	}

	service := NewEntityWorkbenchService(snapshot.Static{Model: model}, nil, nil, nil, nil)
	projection, err := service.GetEntityWorkbenchProjection(context.Background(), "Device")
	if err != nil {
		t.Fatalf("GetEntityWorkbenchProjection: %v", err)
	}
	identity := projection.Profile.IdentityFields
	if len(identity) != 2 || identity[0] != "tenant_id" || identity[1] != "device_id" {
		t.Fatalf("composite identity = %#v", identity)
	}

	var sourceIdentity map[string]string
	for _, group := range projection.Cognitions {
		if group.System != nil && group.System.Key == "asset_registry" {
			sourceIdentity = group.IdentityMap
			break
		}
	}
	if len(sourceIdentity) != 2 || sourceIdentity["tenant_code"] != "tenant_id" || sourceIdentity["asset_code"] != "device_id" {
		t.Fatalf("source identity map = %#v", sourceIdentity)
	}
}

func TestEntityWorkbenchProjectionMergesCanonicalAndOverlayAliases(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "device-r9",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Device": {
				Alias:          "设备",
				IdentityFields: []string{"device_id"},
				Properties: map[string]schema.PropertyDef{
					"device_id": {Type: "string", Required: true},
				},
			},
		},
	}
	service := NewEntityWorkbenchService(snapshot.Static{Model: model}, nil, nil, nil, nil)
	if _, err := service.PatchEntityType(context.Background(), "Device", PatchEntityTypeRequest{
		Synonyms: []string{"资产设备", "设备", " 生产设备 ", "资产设备"},
	}); err != nil {
		t.Fatalf("PatchEntityType: %v", err)
	}

	projection, err := service.GetEntityWorkbenchProjection(context.Background(), "Device")
	if err != nil {
		t.Fatalf("GetEntityWorkbenchProjection: %v", err)
	}
	if projection.Profile.Semantic == nil {
		t.Fatal("projection semantic aliases missing")
	}
	aliases := projection.Profile.Semantic.Aliases
	if len(aliases) != 3 || aliases[0] != "设备" || aliases[1] != "资产设备" || aliases[2] != "生产设备" {
		t.Fatalf("projection aliases = %#v", aliases)
	}
}
