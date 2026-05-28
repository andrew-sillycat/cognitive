package lineage

import (
	"context"
	"testing"
)

func TestMemoryStoreIndexesTraceEdgeAuditByRef(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	entityRef := ObjectRef{RefType: RefEntity, RefID: "entity:1"}
	evidenceRef := ObjectRef{RefType: RefRawEvidence, RefID: "raw:1"}

	if err := store.AppendTrace(ctx, TraceRecord{TraceID: "trace_1", TenantID: "tenant-1", EventType: EventEntityUpserted, Subject: entityRef, InputRefs: []ObjectRef{evidenceRef}, OutputRefs: []ObjectRef{entityRef}, Status: TraceStatusSuccess}); err != nil {
		t.Fatalf("append trace: %v", err)
	}
	if err := store.AppendEdge(ctx, LineageEdge{EdgeID: "edge_1", TenantID: "tenant-1", FromRef: evidenceRef, ToRef: entityRef, RelationType: RelationDerivedFrom, TraceID: "trace_1"}); err != nil {
		t.Fatalf("append edge: %v", err)
	}
	if err := store.AppendAudit(ctx, AuditLog{AuditID: "audit_1", TenantID: "tenant-1", Action: "entity.upsert", TargetRef: entityRef, TraceID: "trace_1"}); err != nil {
		t.Fatalf("append audit: %v", err)
	}

	traces, _ := store.ListTracesByRef(ctx, entityRef)
	edges, _ := store.ListEdgesByRef(ctx, entityRef)
	audits, _ := store.ListAuditsByRef(ctx, entityRef)
	if len(traces) != 1 || traces[0].TraceID != "trace_1" {
		t.Fatalf("traces = %#v", traces)
	}
	if len(edges) != 1 || edges[0].EdgeID != "edge_1" {
		t.Fatalf("edges = %#v", edges)
	}
	if len(audits) != 1 || audits[0].AuditID != "audit_1" {
		t.Fatalf("audits = %#v", audits)
	}
}

func TestMemoryStoreUpsertsAndFiltersFindings(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	finding := LineageHealthFinding{FindingID: "finding_1", TenantID: "tenant-1", FindingType: FindingMissingFactProvenance, Severity: SeverityCritical, TargetRef: ObjectRef{RefType: RefEntity, RefID: "entity:1"}, Status: FindingOpen}
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding: %v", err)
	}
	finding.Status = FindingAcknowledged
	if err := store.UpsertFinding(ctx, finding); err != nil {
		t.Fatalf("upsert finding again: %v", err)
	}

	got, err := store.GetFinding(ctx, "finding_1")
	if err != nil {
		t.Fatalf("get finding: %v", err)
	}
	if got.Status != FindingAcknowledged {
		t.Fatalf("status = %s", got.Status)
	}
	findings, err := store.ListFindings(ctx, FindingFilter{TenantID: "tenant-1", FindingType: FindingMissingFactProvenance, Status: FindingAcknowledged})
	if err != nil {
		t.Fatalf("list findings: %v", err)
	}
	if len(findings) != 1 || findings[0].FindingID != "finding_1" {
		t.Fatalf("findings = %#v", findings)
	}
}
