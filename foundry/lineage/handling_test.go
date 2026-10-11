package lineage

import (
	"context"
	"testing"
)

func TestFindingHandlerRejectsAcceptRiskWithoutReason(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	finding := LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingEvidence, Severity: SeverityHigh, TargetRef: ObjectRef{RefType: RefEntity, RefID: "entity:1"}, Status: FindingOpen}
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	handler := FindingHandler{Store: store}
	_, err := handler.Handle(ctx, FindingHandlingCommand{FindingID: "finding_1", Action: FindingActionAcceptRisk, Actor: ActorRef{ActorType: "user", ActorID: "user-1"}})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFindingHandlerRejectsIgnoringCriticalFinding(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	finding := LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingFactProvenance, Severity: SeverityCritical, TargetRef: ObjectRef{RefType: RefEntity, RefID: "entity:1"}, Status: FindingOpen}
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	handler := FindingHandler{Store: store}
	_, err := handler.Handle(ctx, FindingHandlingCommand{FindingID: "finding_1", Action: FindingActionIgnore, Actor: ActorRef{ActorType: "user", ActorID: "user-1"}, Reason: "not relevant"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFindingHandlerRejectsMarkFixedWithoutVerification(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	finding := LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingEvidence, Severity: SeverityHigh, TargetRef: ObjectRef{RefType: RefEntity, RefID: "entity:1"}, Status: FindingOpen}
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	handler := FindingHandler{Store: store}
	_, err := handler.Handle(ctx, FindingHandlingCommand{FindingID: "finding_1", Action: FindingActionMarkFixed, Actor: ActorRef{ActorType: "user", ActorID: "user-1"}, Reason: "backfilled"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFindingHandlerUpdatesFindingAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	entityRef := ObjectRef{RefType: RefEntity, RefID: "entity:1"}
	finding := LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingEvidence, Severity: SeverityHigh, TargetRef: entityRef, Status: FindingOpen}
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}

	handler := FindingHandler{Store: store}
	result, err := handler.Handle(ctx, FindingHandlingCommand{FindingID: "finding_1", Action: FindingActionAcknowledge, Actor: ActorRef{ActorType: "user", ActorID: "user-1"}, Reason: "triaged"})
	if err != nil {
		t.Fatalf("handle: %v", err)
	}
	if result.Finding.Status != FindingAcknowledged {
		t.Fatalf("status = %s", result.Finding.Status)
	}
	audits, err := store.ListAuditsByRef(ctx, entityRef)
	if err != nil {
		t.Fatalf("list audits: %v", err)
	}
	if len(audits) != 1 || audits[0].Action != "lineage.finding.acknowledge" || audits[0].Reason != "triaged" {
		t.Fatalf("audits = %#v", audits)
	}
}
