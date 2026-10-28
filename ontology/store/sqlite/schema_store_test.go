package sqlite

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"dintal.io/ontology/schema"
)

func TestSchemaStorePersistsFederatedDefinitions(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	model := &schema.OntologyModel{
		Version: "1.0", Domain: "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Features: map[string]schema.FeatureDef{
					"id": {Type: "string", Required: true},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries, Carrier: schema.CarrierQuery,
						Cardinality: schema.CardinalityMany, BindingRef: "sensor-temperature",
						Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream},
						Projections: []schema.ProjectionDef{{Target: schema.ProjectionTimeSeries, Mode: schema.ProjectionFullFact}},
					},
				},
				ObjectViews: []schema.ObjectViewDef{{Name: "monitoring", Features: []string{"id", "temperature"}}},
				Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionIdentity}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Locator: map[string]string{"measurement": "temperature"},
			Freshness: "5m", Consistency: schema.ConsistencySnapshot, Capabilities: []string{"range"},
		}},
		Relations: []schema.RelationDef{{
			Type: "CONNECTED_TO", SourceEntity: "Sensor", TargetEntity: "Sensor", Cardinality: "N:M",
			Discovery:   schema.RelationDiscovery{Mode: "explicit"},
			Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionIdentityAndRelation}},
		}},
	}
	if err := SyncModelToDB(ctx, db, model); err != nil {
		t.Fatal(err)
	}

	store := NewSchemaStore(db)
	entities, err := store.ListEntityTypes(ctx)
	if err != nil || len(entities) != 1 {
		t.Fatalf("entity definitions: %#v, %v", entities, err)
	}
	if !bytes.Contains(entities[0].ObjectViews, []byte("monitoring")) || !bytes.Contains(entities[0].Projections, []byte("graph")) {
		t.Fatalf("object views/projections were not persisted: %#v", entities[0])
	}
	properties, err := store.ListProperties(ctx, "Sensor")
	if err != nil || len(properties) != 2 {
		t.Fatalf("feature definitions: %#v, %v", properties, err)
	}
	var temperature *PropertyDefRow
	for _, property := range properties {
		if property.Name == "temperature" {
			temperature = property
		}
	}
	if temperature == nil || temperature.Modality != schema.ModalityTimeSeries || temperature.BindingRef != "sensor-temperature" || !bytes.Contains(temperature.Temporality, []byte(schema.TemporalEventStream)) {
		t.Fatalf("temperature definition = %#v", temperature)
	}
	bindings, err := store.ListStorageBindings(ctx, "Sensor")
	if err != nil || len(bindings) != 1 || bindings[0].Locator["measurement"] != "temperature" || bindings[0].Capabilities[0] != "range" {
		t.Fatalf("storage bindings: %#v, %v", bindings, err)
	}
	relations, err := store.ListRelationTypes(ctx)
	if err != nil || len(relations) != 1 || !bytes.Contains(relations[0].Projections, []byte("graph")) {
		t.Fatalf("relation definitions: %#v, %v", relations, err)
	}
}

func TestSchemaStorePersistsLogicGovernanceFields(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:"+filepath.Join(t.TempDir(), "logic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Version: "1.0", Domain: "sales", Logic: []schema.LogicDef{{
		ID: "sales.review", Name: "销售复核", Intent: "需复核", LogicType: schema.LogicTypeConstraint,
		Governs: []string{"submit-contract"}, EffectiveFrom: "2026-01-01", EffectiveUntil: "2026-12-31", ApproverRole: "finance_reviewer",
	}}}
	if err := SyncModelToDB(ctx, db, model); err != nil {
		t.Fatal(err)
	}
	rows, err := NewSchemaStore(db).ListLogic(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("logic rows: %#v, %v", rows, err)
	}
	got := rows[0]
	if got.EffectiveFrom != "2026-01-01" || got.EffectiveUntil != "2026-12-31" || got.ApproverRole != "finance_reviewer" || len(got.Governs) != 1 || got.Governs[0] != "submit-contract" {
		t.Fatalf("logic governance fields = %#v", got)
	}
}
