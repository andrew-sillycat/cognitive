package projection

import (
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestOAGQueryViewUsesDeclaredFields(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {
				Properties: map[string]schema.PropertyDef{
					"name": {
						DisplayLabel: "Company Name",
						Searchable:   true,
						Filterable:   true,
						Sortable:     true,
					},
					"risk_summary": {
						Searchable:  true,
						Vectorized:  true,
						VectorIndex: "company_risk_summary_v1",
					},
					"internal_note": {},
				},
			},
		},
	}

	view := NewProjector(model).QueryView("Company")
	if view == nil {
		t.Fatal("expected query view")
	}
	if len(view.SearchableFields) != 2 {
		t.Fatalf("expected 2 searchable fields, got %#v", view.SearchableFields)
	}
	if len(view.FilterableFields) != 1 || view.FilterableFields[0].Name != "name" {
		t.Fatalf("expected filterable field name, got %#v", view.FilterableFields)
	}
	if len(view.SortableFields) != 1 || view.SortableFields[0] != "name" {
		t.Fatalf("expected sortable field name, got %#v", view.SortableFields)
	}
	if len(view.VectorizedFields) != 1 || view.VectorizedFields[0].Name != "risk_summary" {
		t.Fatalf("expected vectorized risk_summary, got %#v", view.VectorizedFields)
	}
}

func TestOAGRelationViewsIncludeDerivedAndExplicitRelations(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {},
			"Product": {},
		},
		Relations: []schema.RelationDef{
			{
				Type:         "owns",
				SourceEntity: "Company",
				TargetEntity: "Product",
				Derivation: schema.RelationDerivationDef{
					Mode:           "property_ref",
					SourceProperty: "props.product_ids",
					TargetProperty: "id",
				},
			},
			{
				Type:         "supplier_of",
				SourceEntity: "Company",
				TargetEntity: "Company",
				Derivation: schema.RelationDerivationDef{
					Mode: "explicit",
				},
			},
		},
	}

	views := NewProjector(model).RelationViews("Company")
	if len(views) != 2 {
		t.Fatalf("expected 2 relation views, got %#v", views)
	}
	if views[0].DiscoveryMode == "" || views[1].DiscoveryMode == "" {
		t.Fatalf("expected derivation modes, got %#v", views)
	}
}

func TestOAGSchemaDocListsQueryAndRelationViews(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Company": {
				Properties: map[string]schema.PropertyDef{
					"name":         {Searchable: true, Filterable: true},
					"risk_summary": {Vectorized: true, VectorIndex: "company_risk_summary_v1"},
				},
			},
		},
		Relations: []schema.RelationDef{{Type: "supplier_of", SourceEntity: "Company", TargetEntity: "Company", Derivation: schema.RelationDerivationDef{Mode: "explicit"}}},
	}

	doc := NewProjector(model).OAGSchemaDoc()
	for _, want := range []string{"# ONTOLOGY_SCHEMA", "Company", "object_search", "supplier_of", "name", "risk_summary", "company_risk_summary_v1"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("expected schema doc to contain %q, got:\n%s", want, doc)
		}
	}
}

func TestKnowledgeReportTruncatesAndRecordsOmittedCounts(t *testing.T) {
	objects := []KnowledgeReportObject{
		{ObjectID: "company:1", ObjectType: "Company", Summary: "BYD"},
		{ObjectID: "company:2", ObjectType: "Company", Summary: "CATL"},
		{ObjectID: "company:3", ObjectType: "Company", Summary: "Geely"},
	}

	report := KnowledgeReport(objects, KnowledgeReportOptions{MaxObjects: 2, MaxChars: 160})
	if strings.Contains(report, "company:3") {
		t.Fatalf("expected third object omitted, got:\n%s", report)
	}
	if !strings.Contains(report, "omitted_objects: 1") {
		t.Fatalf("expected omitted count, got:\n%s", report)
	}
	if strings.Contains(report, "raw_evidence") {
		t.Fatalf("knowledge report must not embed raw evidence, got:\n%s", report)
	}
}
