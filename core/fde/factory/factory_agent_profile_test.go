package factory_test

import (
	"context"
	"testing"

	"dintal.io/harvest/fde/factory"
)

func TestFactoryAgentProfileUpsertListAndGet(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	service := factory.NewFactoryAgentProfileService(workspaces)
	profile, err := service.Upsert(context.Background(), workspaceID, factory.FactoryAgentProfileRequest{
		Name: "合同评审 Agent", Status: "active", JourneyRefs: []string{"contract-review", "contract-review"},
		AllowedActionIDs: []string{"review-action"}, RiskCeiling: "high", Model: "test-model",
	})
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID == "" || profile.Status != "active" || len(profile.JourneyRefs) != 1 || profile.Revision == "" {
		t.Fatalf("profile = %+v", profile)
	}
	loaded, err := service.Get(context.Background(), workspaceID, profile.ID)
	if err != nil || loaded.ID != profile.ID {
		t.Fatalf("loaded = %+v err=%v", loaded, err)
	}
	items, err := service.List(context.Background(), workspaceID)
	if err != nil || len(items) != 1 {
		t.Fatalf("list = %+v err=%v", items, err)
	}
}
