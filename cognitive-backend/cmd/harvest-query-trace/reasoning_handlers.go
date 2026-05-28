package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
)

func (a *app) seedReasoningDemoData(ctx context.Context, now time.Time) {
	vehicleProps := map[string]any{"brand": "比亚迪", "model_series": "汉", "series": "汉", "trim_name": "EV 旗舰版", "energy_type": "纯电", "guide_price": 269800}
	vehicleID := registry.ComputeEntityID("VehicleTrim", map[string]any{"brand": "比亚迪", "model_series": "汉", "trim_name": "EV 旗舰版"})
	a.store.Put(ctx, &registry.Entity{ID: vehicleID, EntityType: "VehicleTrim", TenantID: "default", SourceID: "demo-auto-retail", IdentityFields: map[string]any{"brand": "比亚迪", "model_series": "汉", "trim_name": "EV 旗舰版"}, Props: vehicleProps, ContentHash: registry.ComputeContentHash(vehicleProps), QualityState: registry.QualityVerified, SyncState: registry.SyncPending, SchemaVersion: "1.0", CreatedAt: now, UpdatedAt: now})
	a.prov.Record(ctx, &provenance.Provenance{EntityID: vehicleID, Origin: provenance.Origin{SourceID: "demo-auto-retail", RawItemID: "raw-byd-han-ev", EvidenceLocator: "demo://vehicle/byd-han-ev", CollectedAt: now.Add(-24 * time.Hour)}, Derivation: provenance.Derivation{Pipeline: "reasoning-demo-seed", ExtractorVersion: "v1.0", Confidence: 0.98, DerivedAt: now.Add(-23 * time.Hour)}, CreatedAt: now})

	policyProps := map[string]any{"policy_id": "gd-nev-2026", "region": "广东", "status": "effective", "amount": 10000, "policy_basis": "广东新能源补贴政策：纯电与插混车型符合基础申领条件"}
	policyID := registry.ComputeEntityID("SubsidyPolicy", map[string]any{"region": "广东", "policy_id": "gd-nev-2026"})
	a.store.Put(ctx, &registry.Entity{ID: policyID, EntityType: "SubsidyPolicy", TenantID: "default", SourceID: "demo-policy", IdentityFields: map[string]any{"region": "广东", "policy_id": "gd-nev-2026"}, Props: policyProps, ContentHash: registry.ComputeContentHash(policyProps), QualityState: registry.QualityVerified, SyncState: registry.SyncPending, SchemaVersion: "1.0", CreatedAt: now, UpdatedAt: now})
	a.prov.Record(ctx, &provenance.Provenance{EntityID: policyID, Origin: provenance.Origin{SourceID: "demo-policy", RawItemID: "raw-gd-nev-2026", EvidenceLocator: "demo://policy/gd-nev-2026#eligibility", CollectedAt: now.Add(-24 * time.Hour)}, Derivation: provenance.Derivation{Pipeline: "reasoning-demo-seed", ExtractorVersion: "v1.0", Confidence: 0.97, DerivedAt: now.Add(-23 * time.Hour)}, CreatedAt: now})
}

func (a *app) apiReasoningAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Query == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}
	result, err := a.reasoning.Ask(r.Context(), req.Query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
