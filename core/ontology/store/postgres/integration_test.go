package postgres_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"dintal.io/ontology/operational"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/postgres"
	"dintal.io/ontology/store/sqlutil"
)

func TestDetectDialect_ZeroQueryDriverInspection(t *testing.T) {
	// sql.Open("pgx", ...) does not open a network socket until queried.
	// DetectDialect must identify DialectPostgres via driver type reflection without sending any SQL query.
	db, err := sql.Open(postgres.DriverName, "postgres://nouser:nopass@127.0.0.1:1/nodb?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got := sqlutil.DetectDialect(db); got != sqlutil.DialectPostgres {
		t.Fatalf("expected DialectPostgres without network probe, got %q", got)
	}
}

func TestPostgresLiveIntegration_WhenDSNProvided(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("HARVEST_TEST_POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("HARVEST_TEST_POSTGRES_DSN not set; skipping live PostgreSQL integration suite")
	}
	ctx := context.Background()
	db, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	defer db.Close()

	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "pg_credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields:   []string{"credit_code"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
				},
			},
		},
		Relations: []schema.RelationDef{{
			Type: "pg_parent", Alias: "母公司", SourceEntity: "Organization", TargetEntity: "Organization",
			Cardinality: "1:1", Direction: "directed", ForwardLabel: "母公司为", ReverseLabel: "子公司为",
		}},
	}
	if err := postgres.SyncModelToDB(ctx, db, model); err != nil {
		t.Fatalf("SyncModelToDB: %v", err)
	}
	schemaStore := postgres.NewSchemaStore(db)
	rel := &model.Relations[0]
	rel.Cardinality, rel.Direction, rel.ForwardLabel, rel.ReverseLabel = "N:1", "bidirectional", "隶属", "下辖"
	if err := postgres.SyncModelToDB(ctx, db, model); err != nil {
		t.Fatal(err)
	}
	rows, err := schemaStore.ListRelationTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row.Type == rel.Type {
			found = true
			if row.Direction != rel.Direction || row.Cardinality != rel.Cardinality || row.ForwardLabel != rel.ForwardLabel || row.ReverseLabel != rel.ReverseLabel {
				t.Fatalf("relation update did not round-trip: %+v", row)
			}
		}
	}
	if !found {
		t.Fatal("missing relation")
	}
	if opRow, err := schemaStore.GetOperationalSpec(ctx, "pg_credit_dd"); err != nil || opRow == nil || !opRow.Spec.ProposalPolicy.EnforceProposalWriteGate {
		t.Fatalf("GetOperationalSpec failed: %+v, err=%v", opRow, err)
	}

	regStore := postgres.NewRegistryStore(db)
	if err := regStore.Put(ctx, &registry.Entity{
		ID:             "pg-org-1",
		EntityType:     "Organization",
		TenantID:       "pg-t1",
		IdentityFields: map[string]any{"credit_code": "91440300PG"},
		Props:          map[string]any{"credit_code": "91440300PG"},
		LifecycleState: registry.LifecycleActive,
		SchemaVersion:  "1.0.0",
	}); err != nil {
		t.Fatalf("RegistryStore.Put: %v", err)
	}

	opStore := operational.NewSQLStore(db)
	caseID := "pg-case-" + time.Now().UTC().Format("20060102150405.000000")
	if err := opStore.InsertCase(ctx, &operational.DDCase{
		ID:                 caseID,
		TenantID:           "pg-t1",
		BranchOrgID:        "branch-pg",
		SubjectEntityID:    "pg-org-1",
		OwnerActorID:       "rm-1",
		ReviewerActorID:    "rev-2",
		ReviewerAssignedBy: "mgr-0",
		Status:             schema.CaseStatusDraft,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}); err != nil {
		t.Fatalf("opStore.InsertCase: %v", err)
	}
	gotCase, err := opStore.GetCase(ctx, "pg-t1", caseID)
	if err != nil || gotCase == nil || gotCase.CreatedAt.IsZero() {
		t.Fatalf("opStore.GetCase timestamp round-trip failed: %+v, err=%v", gotCase, err)
	}

	// MA-1: Live PostgreSQL concurrent SealCase vs OpenIssue / SubmitProposal race stress test (FOR UPDATE vs FOR SHARE)
	coord := operational.NewCoordinator(operational.StaticModelProvider{Model: model}, opStore, nil)
	for round := range 50 {
		rcID := fmt.Sprintf("pg-race-%d-%d", time.Now().UnixNano(), round)
		if _, err := coord.CreateCase(ctx, &operational.DDCase{
			ID:                 rcID,
			TenantID:           "pg-t1",
			BranchOrgID:        "branch-pg",
			SubjectEntityID:    "pg-org-1",
			OwnerActorID:       "rm-1",
			ReviewerActorID:    "rev-2",
			ReviewerAssignedBy: "mgr-0",
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := coord.AdvanceCaseStatus(ctx, "pg-t1", rcID, schema.CaseStatusInReview); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		wg.Add(3)
		go func() {
			defer wg.Done()
			_, _ = coord.SealCase(ctx, "pg-t1", rcID, "rev-2")
		}()
		go func() {
			defer wg.Done()
			_, _ = coord.OpenIssue(ctx, &operational.IssueAlert{
				ID:          "iss-" + rcID,
				TenantID:    "pg-t1",
				CaseID:      rcID,
				GapKind:     schema.GapKindConflictGap,
				Severity:    operational.SeverityHigh,
				Description: "pg concurrent blocker",
			})
		}()
		go func() {
			defer wg.Done()
			_, _ = coord.SubmitProposal(ctx, &operational.ChangeProposal{
				ID:             "prop-" + rcID,
				TenantID:       "pg-t1",
				CaseID:         rcID,
				TargetKind:     operational.ProposalTargetEntity,
				TargetType:     "Organization",
				PatchProps:     map[string]any{"credit_code": "91440300PG"},
				ProposedByKind: schema.ActorKindPipeline,
				ProposedByID:   "ocr",
			})
		}()
		wg.Wait()

		finalCase, err := coord.GetCaseForBranch(ctx, "pg-t1", "branch-pg", rcID)
		if err != nil {
			t.Fatal(err)
		}
		if finalCase.Status == schema.CaseStatusSealed {
			issues, _ := opStore.ListCaseIssues(ctx, "pg-t1", rcID)
			props, _ := opStore.ListCaseProposals(ctx, "pg-t1", rcID)
			if len(issues) > 0 || len(props) > 0 {
				t.Fatalf("MA-1 PG race violation round %d: Sealed case has issues=%d proposals=%d", round, len(issues), len(props))
			}
		}
	}
}
