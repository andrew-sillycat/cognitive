package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"dintal.io/harvest/lineage"
	"dintal.io/ontology/registry"
)

func (a *app) seedLineageDemoData(now time.Time) {
	ctx := context.Background()
	props := map[string]any{"dealer_id": "lineage-gap-dealer", "name": "血缘缺口示例经销商", "city": "广州", "brand": "比亚迪"}
	entityID := registry.ComputeEntityID("Dealer", map[string]any{"dealer_id": "lineage-gap-dealer"})
	a.store.Put(ctx, &registry.Entity{ID: entityID, EntityType: "Dealer", TenantID: "default", SourceID: "demo-lineage", IdentityFields: map[string]any{"dealer_id": "lineage-gap-dealer"}, Props: props, ContentHash: registry.ComputeContentHash(props), QualityState: registry.QualityVerified, SyncState: registry.SyncPending, SchemaVersion: "1.0", CreatedAt: now, UpdatedAt: now})

	vehicleID := registry.ComputeEntityID("VehicleTrim", map[string]any{"brand": "比亚迪", "model_series": "汉", "trim_name": "EV 旗舰版"})
	vehicleRef := lineage.ObjectRef{RefType: lineage.RefEntity, RefID: vehicleID, SchemaVersion: "1.0"}
	evidenceRef := lineage.ObjectRef{RefType: lineage.RefRawEvidence, RefID: "raw-byd-han-ev"}
	a.lineageStore.AppendTrace(ctx, lineage.TraceRecord{TraceID: "lineage_trace_byd_han", TenantID: "default", EventType: lineage.EventEntityUpserted, EventTime: now, Subject: vehicleRef, InputRefs: []lineage.ObjectRef{evidenceRef}, OutputRefs: []lineage.ObjectRef{vehicleRef}, Status: lineage.TraceStatusSuccess})
	a.lineageStore.AppendEdge(ctx, lineage.LineageEdge{EdgeID: "lineage_edge_byd_han", TenantID: "default", FromRef: evidenceRef, ToRef: vehicleRef, RelationType: lineage.RelationDerivedFrom, TraceID: "lineage_trace_byd_han", CreatedAt: now})
	a.lineageStore.AppendAudit(ctx, lineage.AuditLog{AuditID: "lineage_audit_byd_han", TenantID: "default", Action: "entity.upsert", Actor: lineage.ActorRef{ActorType: "system", ActorID: "harvest-query-trace"}, TargetRef: vehicleRef, TraceID: "lineage_trace_byd_han", CreatedAt: now})
}

func (a *app) apiLineageHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	findings, err := a.lineageHealth.CheckVerifiedFacts(r.Context(), "default")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeLineageJSON(w, map[string]any{"findings": findings})
}

func (a *app) apiLineageFact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	result, err := a.lineageQuery.Query(r.Context(), lineage.TraceQuery{TenantID: "default", QueryType: lineage.TraceQueryFactLineage, Target: lineage.TraceQueryTarget{Ref: lineage.ObjectRef{RefType: lineage.RefEntity, RefID: id}}})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeLineageJSON(w, result)
}

func (a *app) apiLineageFindingHandle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var cmd lineage.FindingHandlingCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := a.lineageHandler.Handle(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeLineageJSON(w, result)
}

func writeLineageJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}
