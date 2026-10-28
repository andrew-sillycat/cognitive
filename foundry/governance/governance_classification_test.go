package governance

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
	_ "modernc.org/sqlite"
)

func TestGovernanceClassificationRunUsesRealSourceObjects(t *testing.T) {
	label := "财务订单"
	model := &schema.OntologyModel{
		CognitiveDomains: []schema.CognitiveDomainDef{{Key: "finance", Label: "财务"}},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Invoice": {
				Alias: "发票", CognitiveDomain: "finance",
				BoundMappings: []schema.SourceMappingDef{{Key: "invoice_source", BindsEntity: "Invoice", Descriptor: map[string]string{"table_name": "invoices"}}},
			},
		},
	}
	data := datasupply.NewEmptyMemDataSupplyStore()
	for _, record := range []*DataSourceRecord{
		{ID: "db-1", Name: "财务库", Category: "db", Objects: []DataSourceObject{
			{Name: "invoices"}, {Name: "finance_orders", Label: &label}, {Name: "opaque_table"},
		}},
		{ID: "file-1", Name: "文件目录", Category: "file", Objects: []DataSourceObject{{Name: "incoming/*.pdf"}}},
	} {
		if err := data.Create(context.Background(), record); err != nil {
			t.Fatal(err)
		}
	}
	store := NewMemGovernanceClassificationStore()
	svc := NewGovernanceProjectionService(snapshot.NewLive(model), nil, nil).WithDataSupply(data).WithClassificationStore(store)

	run, err := svc.RunClassification(context.Background(), GovernanceClassificationRunRequest{})
	if err != nil {
		t.Fatalf("RunClassification: %v", err)
	}
	if len(run.Cards) != 4 {
		t.Fatalf("cards = %d, want 4", len(run.Cards))
	}
	byID := map[string]GovernanceClassifyCard{}
	for _, card := range run.Cards {
		byID[card.ID] = card
	}
	if got := byID["db-1:invoices"]; got.Status != "bound" || got.Method != "ontology_binding" {
		t.Fatalf("bound card = %+v", got)
	}
	if got := byID["db-1:finance_orders"]; got.Status != "auto" || got.Classification != "财务" || len(got.Evidence) == 0 {
		t.Fatalf("rule card = %+v", got)
	}
	if got := byID["db-1:opaque_table"]; got.Status != "unknown" || got.Confidence != 0 {
		t.Fatalf("unknown card = %+v", got)
	}
	if got := byID["file-1:incoming/*.pdf"]; got.Status != "content_required" || got.Classification != "" {
		t.Fatalf("file card = %+v", got)
	}

	decision, err := svc.DecideClassification(context.Background(), GovernanceClassificationDecisionRequest{
		RunID: run.ID, CardID: "db-1:finance_orders", Decision: "confirm",
	})
	if err != nil || decision.Decision != "confirm" {
		t.Fatalf("DecideClassification = %+v, %v", decision, err)
	}
	report, err := svc.ClassifyReport(context.Background())
	if err != nil {
		t.Fatalf("ClassifyReport: %v", err)
	}
	if report.RunID != run.ID || report.Stats.Total != 4 || report.Stats.Confirmed != 1 {
		t.Fatalf("report = %+v", report)
	}
}

func TestSQLGovernanceClassificationStorePersistsRunAndDecision(t *testing.T) {
	db, err := sql.Open("sqlite", "file:classification-store?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	store, err := NewSQLGovernanceClassificationStore(ctx, db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	run := &GovernanceClassificationRun{
		ID: "run-1", Algorithm: GovernanceClassificationAlgorithm, AlgorithmVersion: "1", Status: GovernanceClassificationRunCompleted,
		Cards: []GovernanceClassifyCard{{ID: "source:object", SourceID: "source", Name: "object", Status: "pending", Evidence: []string{"命中"}}},
	}
	if err := store.SaveRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDecision(ctx, &GovernanceClassificationDecision{ID: "decision-1", RunID: "run-1", CardID: "source:object", Decision: "confirm"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LatestRun(ctx)
	if err != nil || loaded == nil || len(loaded.Cards) != 1 || loaded.Cards[0].Evidence[0] != "命中" {
		t.Fatalf("latest = %+v, %v", loaded, err)
	}
	decisions, err := store.ListDecisions(ctx, "run-1")
	if err != nil || len(decisions) != 1 || decisions[0].Decision != "confirm" {
		t.Fatalf("decisions = %+v, %v", decisions, err)
	}
}

func TestClassificationReportDoesNotMixMetricGovernanceDecisions(t *testing.T) {
	ctx := context.Background()
	store := NewMemGovernanceClassificationStore()
	if err := store.SaveRun(ctx, &GovernanceClassificationRun{
		ID: "classification-run", Status: GovernanceClassificationRunCompleted,
		Cards: []GovernanceClassifyCard{{ID: "source:object", SourceID: "source", Name: "object", Status: "unknown", Evidence: []string{}}},
	}); err != nil {
		t.Fatal(err)
	}
	svc := NewGovernanceProjectionService(snapshot.NewLive(&schema.OntologyModel{}), nil, nil).WithClassificationStore(store)
	svc.metricDecisions = map[string]string{"unrelated-metric": "confirm"}

	report, err := svc.ClassifyReport(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.Stats.Confirmed != 0 || report.Stats.Rejected != 0 {
		t.Fatalf("classification stats include metric decisions: %+v", report.Stats)
	}
}
