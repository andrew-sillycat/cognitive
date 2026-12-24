package pipeline

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestValidatePipelineReferenceClosure_ResolvesBatchAndPersistedEntities(t *testing.T) {
	ctx := context.Background()
	model := &schema.OntologyModel{Domain: "test-domain", Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{
		"Parent": {
			IdentityFields: []string{"code"},
			Properties:     map[string]schema.PropertyDef{"code": {Type: "string", Required: true}},
		},
		"Child": {
			IdentityFields: []string{"code"},
			Properties: map[string]schema.PropertyDef{
				"code":       {Type: "string", Required: true},
				"parent_id":  {Type: "ref:Parent", Required: true},
				"parent_ids": {Type: "list:ref:Parent", Required: true},
			},
		},
		"Other": {
			IdentityFields: []string{"code"},
			Properties:     map[string]schema.PropertyDef{"code": {Type: "string", Required: true}},
		},
	}}
	snapshot := foundrysnapshot.NewLive(model)
	parentID := foundrygateway.GenerateEntityID("Parent", map[string]any{"code": "P-1"})
	request := RuntimeNodeRequest{
		TenantID: "tenant-a",
		Target:   OntologyTarget{Kind: schema.TargetKindEntity, Ref: "Child", Domain: model.Domain, ModelVersion: model.Version},
		Targets: []OntologyTarget{
			{Kind: schema.TargetKindEntity, Ref: "Parent", Domain: model.Domain, ModelVersion: model.Version},
			{Kind: schema.TargetKindEntity, Ref: "Child", Domain: model.Domain, ModelVersion: model.Version},
		},
		Node: DefinitionNode{Config: map[string]any{"policy_ref": "policy://reference-closure@1"}},
	}
	parentRow := Row{"_candidate_kind": "entity", "_target_ref": "Parent", "code": "P-1"}
	childRow := Row{
		"_candidate_kind": "entity", "_target_ref": "Child", "code": "C-1",
		"parent_id": parentID, "parent_ids": []any{parentID},
	}

	t.Run("same atomic batch", func(t *testing.T) {
		gateway := foundrygateway.NewObjectGateway(snapshot, newPipelineRuntimeGatewayStore())
		accepted, issues, err := validatePipelineReferenceClosure(ctx, gateway, snapshot, request, []Row{parentRow, childRow})
		if err != nil || len(accepted) != 2 || len(issues) != 0 {
			t.Fatalf("same-batch reference must close: accepted=%#v issues=%#v err=%v", accepted, issues, err)
		}
	})

	t.Run("missing dependency", func(t *testing.T) {
		gateway := foundrygateway.NewObjectGateway(snapshot, newPipelineRuntimeGatewayStore())
		accepted, issues, err := validatePipelineReferenceClosure(ctx, gateway, snapshot, request, []Row{childRow})
		if err != nil || len(accepted) != 0 || len(issues) != 1 || !strings.Contains(fmt.Sprint(issues[0]["_quality_issue"]), "does not resolve to Parent") {
			t.Fatalf("missing reference must be quarantined: accepted=%#v issues=%#v err=%v", accepted, issues, err)
		}
	})

	t.Run("existing same-tenant object", func(t *testing.T) {
		store := newPipelineRuntimeGatewayStore()
		if err := store.UpsertEntity(ctx, &registry.Entity{ID: parentID, EntityType: "Parent", TenantID: "tenant-a"}); err != nil {
			t.Fatal(err)
		}
		accepted, issues, err := validatePipelineReferenceClosure(ctx, foundrygateway.NewObjectGateway(snapshot, store), snapshot, request, []Row{childRow})
		if err != nil || len(accepted) != 1 || len(issues) != 0 {
			t.Fatalf("persisted same-tenant reference must close: accepted=%#v issues=%#v err=%v", accepted, issues, err)
		}
	})

	for _, test := range []struct {
		name       string
		entityType string
		tenantID   string
		wantIssue  string
	}{
		{name: "wrong type", entityType: "Other", tenantID: "tenant-a", wantIssue: "expected Parent"},
		{name: "cross tenant", entityType: "Parent", tenantID: "tenant-b", wantIssue: "crosses tenant boundary"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newPipelineRuntimeGatewayStore()
			if err := store.UpsertEntity(ctx, &registry.Entity{ID: parentID, EntityType: test.entityType, TenantID: test.tenantID}); err != nil {
				t.Fatal(err)
			}
			accepted, issues, err := validatePipelineReferenceClosure(ctx, foundrygateway.NewObjectGateway(snapshot, store), snapshot, request, []Row{childRow})
			if err != nil || len(accepted) != 0 || len(issues) != 1 || !strings.Contains(fmt.Sprint(issues[0]["_quality_issue"]), test.wantIssue) {
				t.Fatalf("invalid persisted reference must be quarantined: accepted=%#v issues=%#v err=%v", accepted, issues, err)
			}
		})
	}

	t.Run("graph sink preflights reviewed subset before writes", func(t *testing.T) {
		artifactStore, err := NewFilePipelineRowArtifactStore(filepath.Join(t.TempDir(), "artifacts"))
		if err != nil {
			t.Fatal(err)
		}
		store := newPipelineRuntimeGatewayStore()
		gateway := foundrygateway.NewObjectGateway(snapshot, store)
		graphRequest := request
		graphRequest.RunID = "run-reference-closure"
		graphRequest.VersionDigest = "sha256:version"
		graphRequest.Node = DefinitionNode{ID: "upsert", Config: map[string]any{"write_mode": "upsert"}}
		graphRequest.Descriptor = OperatorDescriptor{Outputs: []PortDef{{Name: "receipt", Type: "write_receipt"}}}

		missingArtifact, err := artifactStore.PutRows(ctx, graphRequest.RunID, "review", "accepted", "accepted_candidate", []Row{childRow})
		if err != nil {
			t.Fatal(err)
		}
		graphRequest.Inputs = map[string][]ArtifactRef{"accepted": {missingArtifact}}
		graphRequest.WriteGrant = &WriteGrant{Approved: true, VersionDigest: graphRequest.VersionDigest, SelectionDigest: missingArtifact.Digest}
		if _, err := executePipelineGraphUpsert(ctx, artifactStore, snapshot, gateway, graphRequest); err == nil || !strings.Contains(err.Error(), "reviewed selection is not reference-closed") {
			t.Fatalf("graph sink must reject a reviewed dangling ref, got %v", err)
		}
		if store.entityCount() != 0 {
			t.Fatalf("reference preflight must happen before the first write, count=%d", store.entityCount())
		}

		closedArtifact, err := artifactStore.PutRows(ctx, graphRequest.RunID, "review-closed", "accepted", "accepted_candidate", []Row{parentRow, childRow})
		if err != nil {
			t.Fatal(err)
		}
		graphRequest.Inputs = map[string][]ArtifactRef{"accepted": {closedArtifact}}
		graphRequest.WriteGrant = &WriteGrant{Approved: true, VersionDigest: graphRequest.VersionDigest, SelectionDigest: closedArtifact.Digest}
		outputs, err := executePipelineGraphUpsert(ctx, artifactStore, snapshot, gateway, graphRequest)
		if err != nil || store.entityCount() != 2 || len(outputs["receipt"]) != 1 || outputs["receipt"][0].Count != 2 {
			t.Fatalf("closed reviewed subset must write atomically: outputs=%#v count=%d err=%v", outputs, store.entityCount(), err)
		}
	})
}
