package cognitive

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func TestStructuredPipelineRuntime_RealCSVArtifactsQualityGrantAndOntologyWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	content := "org_code,name,employees\nA01,甲单位,12\n,缺少编码单位,4\nA02,乙单位,8\n"
	if err := os.WriteFile(sourcePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code":      {Type: "string", Required: true},
					"name":      {Type: "string", Required: true},
					"employees": {Type: "integer"},
				},
			},
		},
	}
	snapshot := NewLiveSnapshot(model)
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-real-runtime", TenantID: "tenant-a", Name: "组织正式入图", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, err := NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	gatewayStore := newPipelineRuntimeGatewayStore()
	gateway := NewObjectGateway(snapshot, gatewayStore)
	provenanceStore := &pipelineRuntimeProvenanceStore{}
	gateway.SetProvenanceRecorder(provenanceStore)
	runtimeAdapters, err := NewStructuredPipelineRuntimeAdapters(artifactStore, tasks, snapshot, gateway, 100)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(snapshot, tasks, nil, "").WithPipelineRuntimeAdapters(runtimeAdapters)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\nname -> name\nemployees -> employees"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save executable definition: result=%#v err=%v", saved, err)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 2, 10)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("run real sample: response=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish executable definition: result=%#v err=%v", published, err)
	}

	started, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 2}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	blocked := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	if len(blocked.Result.Checkpoint.CompletedNodes) != 4 {
		t.Fatalf("source, mapping, quality and quarantine must checkpoint before write grant: %#v", blocked.Result.Checkpoint.CompletedNodes)
	}
	acceptedRef := blocked.Result.Checkpoint.Outputs["quality:accepted"]
	issueRef := blocked.Result.Checkpoint.Outputs["quality:issues"]
	if len(acceptedRef) != 1 || acceptedRef[0].Count != 2 || len(issueRef) != 1 || issueRef[0].Count != 1 {
		t.Fatalf("quality split is not persisted: accepted=%#v issues=%#v", acceptedRef, issueRef)
	}
	issueRows, err := artifactStore.GetRows(ctx, issueRef[0])
	if err != nil || !strings.Contains(issueRows[0]["_quality_issue"].(string), "identity field code") {
		t.Fatalf("quarantine evidence is unavailable: rows=%#v err=%v", issueRows, err)
	}
	if gatewayStore.entityCount() != 0 {
		t.Fatal("graph must remain unchanged before write grant")
	}

	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if len(completed.Result.Checkpoint.CompletedNodes) != 5 || gatewayStore.entityCount() != 2 {
		t.Fatalf("write grant did not resume exactly at graph sink: run=%#v entities=%d", completed, gatewayStore.entityCount())
	}
	entity := gatewayStore.entityByIdentity("Organization", map[string]any{"code": "A01"})
	if entity == nil || entity.TenantID != "tenant-a" || entity.Props["employees"] != int64(12) || !strings.HasPrefix(entity.SourceID, "pipeline:candidate-") {
		t.Fatalf("ontology write lost tenant, typed property or provenance: %#v", entity)
	}
	if items := provenanceStore.all(); len(items) != 2 || items[0].Derivation.Pipeline != completed.ID || !strings.Contains(items[0].Origin.EvidenceLocator, "organizations.csv#row=") {
		t.Fatalf("pipeline entity provenance mismatch: %#v", items)
	}

	second, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 2, ApproveWrite: true}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, second.ID, pipeline.ProductionRunSucceeded)
	if gatewayStore.entityCount() != 2 {
		t.Fatalf("idempotent rerun created duplicate objects: %d", gatewayStore.entityCount())
	}
}

func TestStructuredPipelineRuntime_MultiTargetCandidatesWriteByOwnSchema(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organization-departments.csv")
	content := "org_code,org_name,dept_code,dept_name\nO01,甲单位,D01,综合部\nO02,乙单位,D02,业务部\n"
	if err := os.WriteFile(sourcePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Domain: "enterprise", Version: "0.3.0", EntityTypes: map[string]schema.EntityTypeDef{
		"Organization": {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string", Required: true}}},
		"Department":   {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string", Required: true}}},
	}}
	snapshot := NewLiveSnapshot(model)
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-multi-runtime", TenantID: "tenant-a", Name: "组织部门入图", SourcePath: sourcePath, TargetTypes: []string{"Organization", "Department"}, OntologyDomain: model.Domain, OntologyVersion: model.Version}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, err := NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	gatewayStore := newPipelineRuntimeGatewayStore()
	runtimeAdapters, err := NewStructuredPipelineRuntimeAdapters(artifactStore, tasks, snapshot, NewObjectGateway(snapshot, gatewayStore), 100)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(snapshot, tasks, nil, "").WithPipelineRuntimeAdapters(runtimeAdapters)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		switch definition.Spec.Nodes[index].Config["target_schema_ref"] {
		case "entity://Organization":
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\norg_name -> name"
		case "entity://Department":
			definition.Spec.Nodes[index].Config["field_map"] = "dept_code -> code\ndept_name -> name"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save multi-target definition: result=%#v err=%v", saved, err)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 2, 10)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("multi-target sample failed: response=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish multi-target definition: result=%#v err=%v", published, err)
	}
	started, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 2, ApproveWrite: true}, "fde", task.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if gatewayStore.entityCount() != 4 {
		t.Fatalf("multi-target write count=%d want 4; run=%#v", gatewayStore.entityCount(), completed)
	}
	receiptRefs := completed.Result.Checkpoint.Outputs["upsert:receipt"]
	if len(receiptRefs) != 1 || receiptRefs[0].Count != 4 {
		t.Fatalf("multi-target receipts missing: %#v", receiptRefs)
	}
	receipts, err := artifactStore.GetRows(ctx, receiptRefs[0])
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]int{}
	for _, receipt := range receipts {
		targets[fmt.Sprint(receipt["target_ref"])]++
	}
	if targets["Organization"] != 2 || targets["Department"] != 2 {
		t.Fatalf("receipts lost per-candidate targets: %#v", targets)
	}
}

func TestStructuredPipelineRuntime_BlocksOntologyVersionDriftAtWriteResume(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("org_code,name\nA01,甲单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entity := schema.EntityTypeDef{IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string"}}}
	snapshot := NewLiveSnapshot(&schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": entity}})
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-drift", TenantID: "tenant-a", Name: "版本漂移", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, _ := NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	gatewayStore := newPipelineRuntimeGatewayStore()
	adapters, _ := NewStructuredPipelineRuntimeAdapters(artifactStore, tasks, snapshot, NewObjectGateway(snapshot, gatewayStore), 10)
	svc := NewIngestService(snapshot, tasks, nil, "").WithPipelineRuntimeAdapters(adapters)
	definition, _ := svc.GetPipelineDefinition(ctx, task.ID)
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\nname -> name"
		}
	}
	if _, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RunPipelineSample(ctx, task.ID, 2, 10); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish: %#v %v", published, err)
	}
	started, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 2}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	snapshot.SetModel(&schema.OntologyModel{Version: "0.3.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": entity}})
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	failed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunFailed)
	if len(failed.Result.Issues) == 0 || !strings.Contains(failed.Result.Issues[0], "version drift") || gatewayStore.entityCount() != 0 {
		t.Fatalf("ontology drift must fail before writes: %#v", failed)
	}
}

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
	snapshot := NewLiveSnapshot(model)
	parentID := generateEntityID("Parent", map[string]any{"code": "P-1"})
	request := pipeline.RuntimeNodeRequest{
		TenantID: "tenant-a",
		Target:   pipeline.OntologyTarget{Kind: schema.TargetKindEntity, Ref: "Child", Domain: model.Domain, ModelVersion: model.Version},
		Targets: []pipeline.OntologyTarget{
			{Kind: schema.TargetKindEntity, Ref: "Parent", Domain: model.Domain, ModelVersion: model.Version},
			{Kind: schema.TargetKindEntity, Ref: "Child", Domain: model.Domain, ModelVersion: model.Version},
		},
		Node: pipeline.DefinitionNode{Config: map[string]any{"policy_ref": "policy://reference-closure@1"}},
	}
	parentRow := pipeline.Row{"_candidate_kind": "entity", "_target_ref": "Parent", "code": "P-1"}
	childRow := pipeline.Row{
		"_candidate_kind": "entity", "_target_ref": "Child", "code": "C-1",
		"parent_id": parentID, "parent_ids": []any{parentID},
	}

	t.Run("same atomic batch", func(t *testing.T) {
		gateway := NewObjectGateway(snapshot, newPipelineRuntimeGatewayStore())
		accepted, issues, err := pipeline.ValidatePipelineReferenceClosure(ctx, gateway, snapshot, request, []pipeline.Row{parentRow, childRow})
		if err != nil || len(accepted) != 2 || len(issues) != 0 {
			t.Fatalf("same-batch reference must close: accepted=%#v issues=%#v err=%v", accepted, issues, err)
		}
	})

	t.Run("missing dependency", func(t *testing.T) {
		gateway := NewObjectGateway(snapshot, newPipelineRuntimeGatewayStore())
		accepted, issues, err := pipeline.ValidatePipelineReferenceClosure(ctx, gateway, snapshot, request, []pipeline.Row{childRow})
		if err != nil || len(accepted) != 0 || len(issues) != 1 || !strings.Contains(fmt.Sprint(issues[0]["_quality_issue"]), "does not resolve to Parent") {
			t.Fatalf("missing reference must be quarantined: accepted=%#v issues=%#v err=%v", accepted, issues, err)
		}
	})

	t.Run("existing same-tenant object", func(t *testing.T) {
		store := newPipelineRuntimeGatewayStore()
		if err := store.UpsertEntity(ctx, &registry.Entity{ID: parentID, EntityType: "Parent", TenantID: "tenant-a"}); err != nil {
			t.Fatal(err)
		}
		accepted, issues, err := pipeline.ValidatePipelineReferenceClosure(ctx, NewObjectGateway(snapshot, store), snapshot, request, []pipeline.Row{childRow})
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
			accepted, issues, err := pipeline.ValidatePipelineReferenceClosure(ctx, NewObjectGateway(snapshot, store), snapshot, request, []pipeline.Row{childRow})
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
		gateway := NewObjectGateway(snapshot, store)
		graphRequest := request
		graphRequest.RunID = "run-reference-closure"
		graphRequest.VersionDigest = "sha256:version"
		graphRequest.Node = pipeline.DefinitionNode{ID: "upsert", Config: map[string]any{"write_mode": "upsert"}}
		graphRequest.Descriptor = pipeline.OperatorDescriptor{Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}

		missingArtifact, err := artifactStore.PutRows(ctx, graphRequest.RunID, "review", "accepted", "accepted_candidate", []pipeline.Row{childRow})
		if err != nil {
			t.Fatal(err)
		}
		graphRequest.Inputs = map[string][]pipeline.ArtifactRef{"accepted": {missingArtifact}}
		graphRequest.WriteGrant = &pipeline.WriteGrant{Approved: true, VersionDigest: graphRequest.VersionDigest, SelectionDigest: missingArtifact.Digest}
		if _, err := pipeline.ExecutePipelineGraphUpsert(ctx, artifactStore, snapshot, gateway, graphRequest); err == nil || !strings.Contains(err.Error(), "reviewed selection is not reference-closed") {
			t.Fatalf("graph sink must reject a reviewed dangling ref, got %v", err)
		}
		if store.entityCount() != 0 {
			t.Fatalf("reference preflight must happen before the first write, count=%d", store.entityCount())
		}

		closedArtifact, err := artifactStore.PutRows(ctx, graphRequest.RunID, "review-closed", "accepted", "accepted_candidate", []pipeline.Row{parentRow, childRow})
		if err != nil {
			t.Fatal(err)
		}
		graphRequest.Inputs = map[string][]pipeline.ArtifactRef{"accepted": {closedArtifact}}
		graphRequest.WriteGrant = &pipeline.WriteGrant{Approved: true, VersionDigest: graphRequest.VersionDigest, SelectionDigest: closedArtifact.Digest}
		outputs, err := pipeline.ExecutePipelineGraphUpsert(ctx, artifactStore, snapshot, gateway, graphRequest)
		if err != nil || store.entityCount() != 2 || len(outputs["receipt"]) != 1 || outputs["receipt"][0].Count != 2 {
			t.Fatalf("closed reviewed subset must write atomically: outputs=%#v count=%d err=%v", outputs, store.entityCount(), err)
		}
	})
}

type pipelineRuntimeGatewayStore struct {
	mu        sync.RWMutex
	entities  map[string]*registry.Entity
	relations map[string]*registry.RelationInstance
}

type pipelineRuntimeProvenanceStore struct {
	mu    sync.Mutex
	items []*provenance.Provenance
}

func (s *pipelineRuntimeProvenanceStore) Record(_ context.Context, item *provenance.Provenance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copyOfItem := *item
	copyOfItem.ID = int64(len(s.items) + 1)
	item.ID = copyOfItem.ID
	s.items = append(s.items, &copyOfItem)
	return nil
}

func (s *pipelineRuntimeProvenanceStore) all() []*provenance.Provenance {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*provenance.Provenance{}, s.items...)
}

func newPipelineRuntimeGatewayStore() *pipelineRuntimeGatewayStore {
	return &pipelineRuntimeGatewayStore{entities: map[string]*registry.Entity{}, relations: map[string]*registry.RelationInstance{}}
}

func (s *pipelineRuntimeGatewayStore) GetEntity(_ context.Context, id string) (*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entity := s.entities[id]
	if entity == nil {
		return nil, nil
	}
	clone := *entity
	clone.IdentityFields = cloneAnyMap(entity.IdentityFields)
	clone.Props = cloneAnyMap(entity.Props)
	return &clone, nil
}

func (s *pipelineRuntimeGatewayStore) UpsertEntity(_ context.Context, entity *registry.Entity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *entity
	clone.IdentityFields = cloneAnyMap(entity.IdentityFields)
	clone.Props = cloneAnyMap(entity.Props)
	s.entities[entity.ID] = &clone
	return nil
}

func (s *pipelineRuntimeGatewayStore) DeleteEntity(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, id)
	return nil
}

func (s *pipelineRuntimeGatewayStore) UpsertRelation(_ context.Context, relation *registry.RelationInstance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *relation
	clone.Props = cloneAnyMap(relation.Props)
	s.relations[relation.ID] = &clone
	return nil
}

func (s *pipelineRuntimeGatewayStore) entityCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entities)
}

func (s *pipelineRuntimeGatewayStore) entityByIdentity(entityType string, identity map[string]any) *registry.Entity {
	id := generateEntityID(entityType, identity)
	entity, _ := s.GetEntity(context.Background(), id)
	return entity
}

func cloneAnyMap(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}
