package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestIngestPipelineHTTP_EditSaveValidate(t *testing.T) {
	ctx := context.Background()
	tasks := factingestion.NewMemIngestTaskStore()
	sourcePath := filepath.Join(t.TempDir(), "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("org_code,name\nA01,甲单位\nA02,乙单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	task := &factingestion.IngestTask{ID: "ingest-http-1", TenantID: "org-runtime", Name: "组织清单", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	snap := snapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}
	ingest := factingestion.NewIngestService(snap, tasks, "").WithPipelineRuntimeAdapters(transportRuntimeAdapters())
	handler := NewHandler(Deps{Ingest: ingest})

	registryResp := httptest.NewRecorder()
	handler.ServeHTTP(registryResp, httptest.NewRequest(http.MethodGet, "/api/ingest/operator-registry", nil))
	if registryResp.Code != http.StatusOK {
		t.Fatalf("registry status=%d body=%s", registryResp.Code, registryResp.Body.String())
	}
	var registry struct {
		Items []pipeline.OperatorDescriptor `json:"items"`
	}
	if err := json.Unmarshal(registryResp.Body.Bytes(), &registry); err != nil || len(registry.Items) < 10 {
		t.Fatalf("invalid operator registry: err=%v body=%s", err, registryResp.Body.String())
	}
	if registry.Items[0].Category != "数据源" {
		t.Fatalf("operator registry must start from data sources, got %s", registry.Items[0].Category)
	}
	for _, operator := range registry.Items {
		if operator.Ref == "source.table@1" && operator.Inputs == nil {
			t.Fatal("registry must encode empty ports as [] instead of null")
		}
	}

	getResp := httptest.NewRecorder()
	getReq := httptest.NewRequest(http.MethodGet, "/api/ingest/tasks/ingest-http-1/pipeline", nil)
	getReq.Header.Set(headerOrgID, "org-runtime")
	handler.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("get pipeline status=%d body=%s", getResp.Code, getResp.Body.String())
	}
	var definition pipeline.Definition
	if err := json.Unmarshal(getResp.Body.Bytes(), &definition); err != nil {
		t.Fatal(err)
	}
	for i := range definition.Spec.Nodes {
		if definition.Spec.Nodes[i].ID == "mapping" {
			definition.Spec.Nodes[i].Config["field_map"] = "org_code -> code"
		}
	}
	body, _ := json.Marshal(map[string]any{"definition": definition, "base_revision": 1})
	putReq := httptest.NewRequest(http.MethodPut, "/api/ingest/tasks/ingest-http-1/pipeline", bytes.NewReader(body))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set(headerOrgID, "org-runtime")
	putResp := httptest.NewRecorder()
	handler.ServeHTTP(putResp, putReq)
	if putResp.Code != http.StatusOK {
		t.Fatalf("save pipeline status=%d body=%s", putResp.Code, putResp.Body.String())
	}
	var saved pipeline.PipelineSaveResult
	if err := json.Unmarshal(putResp.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Definition.Metadata.Revision != 2 || !saved.Validation.Valid {
		t.Fatalf("saved definition not valid revision 2: %#v", saved)
	}
	sampleBody, _ := json.Marshal(map[string]any{"revision": 2, "limit": 20})
	sampleReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks/ingest-http-1/pipeline/sample-runs", bytes.NewReader(sampleBody))
	sampleReq.Header.Set("Content-Type", "application/json")
	sampleReq.Header.Set(headerOrgID, "org-runtime")
	sampleResp := httptest.NewRecorder()
	handler.ServeHTTP(sampleResp, sampleReq)
	if sampleResp.Code != http.StatusOK {
		t.Fatalf("sample run status=%d body=%s", sampleResp.Code, sampleResp.Body.String())
	}
	var sample pipeline.PipelineSampleRunResponse
	if err := json.Unmarshal(sampleResp.Body.Bytes(), &sample); err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("invalid sample run: err=%v body=%s", err, sampleResp.Body.String())
	}
	publishBody, _ := json.Marshal(map[string]any{"revision": 2})
	publishReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks/ingest-http-1/pipeline/publish", bytes.NewReader(publishBody))
	publishReq.Header.Set("Content-Type", "application/json")
	publishReq.Header.Set(headerUserID, "fde-http")
	publishReq.Header.Set(headerOrgID, "org-runtime")
	publishResp := httptest.NewRecorder()
	handler.ServeHTTP(publishResp, publishReq)
	if publishResp.Code != http.StatusOK {
		t.Fatalf("publish pipeline status=%d body=%s", publishResp.Code, publishResp.Body.String())
	}
	var published pipeline.PipelinePublishResult
	if err := json.Unmarshal(publishResp.Body.Bytes(), &published); err != nil {
		t.Fatal(err)
	}
	if published.Version == nil || published.Version.PublishedBy != "fde-http" || published.Definition.Metadata.Status != "published" {
		t.Fatalf("invalid published version: %#v", published)
	}

	versionsResp := httptest.NewRecorder()
	versionsReq := httptest.NewRequest(http.MethodGet, "/api/ingest/tasks/ingest-http-1/pipeline/versions", nil)
	versionsReq.Header.Set(headerOrgID, "org-runtime")
	handler.ServeHTTP(versionsResp, versionsReq)
	if versionsResp.Code != http.StatusOK {
		t.Fatalf("list versions status=%d body=%s", versionsResp.Code, versionsResp.Body.String())
	}
	var versions struct {
		Items []pipeline.PipelineVersion `json:"items"`
		Total int                        `json:"total"`
	}
	if err := json.Unmarshal(versionsResp.Body.Bytes(), &versions); err != nil || versions.Total != 1 || versions.Items[0].Revision != 2 {
		t.Fatalf("invalid versions response: err=%v body=%s", err, versionsResp.Body.String())
	}

	startRunBody, _ := json.Marshal(map[string]any{"revision": 2, "approve_write": false})
	startRunResp := httptest.NewRecorder()
	startRunReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks/ingest-http-1/pipeline/runs", bytes.NewReader(startRunBody))
	startRunReq.Header.Set(headerOrgID, "org-runtime")
	handler.ServeHTTP(startRunResp, startRunReq)
	if startRunResp.Code != http.StatusOK {
		t.Fatalf("start production run status=%d body=%s", startRunResp.Code, startRunResp.Body.String())
	}
	var productionRun pipeline.PipelineProductionRun
	if err := json.Unmarshal(startRunResp.Body.Bytes(), &productionRun); err != nil || productionRun.ID == "" {
		t.Fatalf("invalid production run: err=%v body=%s", err, startRunResp.Body.String())
	}
	productionRun = waitForProductionRunHTTP(t, handler, task.ID, productionRun.ID, pipeline.ProductionRunAwaitingWriteGrant)
	if len(productionRun.Result.Checkpoint.CompletedNodes) != 4 {
		t.Fatalf("write gate should preserve upstream checkpoint: %#v", productionRun)
	}
	resumeBody, _ := json.Marshal(map[string]any{"approve_write": true})
	resumeReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks/ingest-http-1/pipeline/runs/"+productionRun.ID+"/resume", bytes.NewReader(resumeBody))
	resumeReq.Header.Set(headerUserID, "fde-runtime")
	resumeReq.Header.Set(headerOrgID, "org-runtime")
	resumeResp := httptest.NewRecorder()
	handler.ServeHTTP(resumeResp, resumeReq)
	if resumeResp.Code != http.StatusOK {
		t.Fatalf("resume production run status=%d body=%s", resumeResp.Code, resumeResp.Body.String())
	}
	productionRun = waitForProductionRunHTTP(t, handler, task.ID, productionRun.ID, pipeline.ProductionRunSucceeded)
	if productionRun.WriteGrant == nil || productionRun.WriteGrant.ApprovedBy != "fde-runtime" || productionRun.Attempts != 2 {
		t.Fatalf("invalid resumed production run: %#v", productionRun)
	}
}

func TestIngestPipelineHTTP_CreateTaskFromInboxAndOpenEditableDefinition(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("org_code,name\nA01,甲单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks := factingestion.NewMemIngestTaskStore()
	snap := snapshot.Static{Model: &schema.OntologyModel{Domain: "enterprise-knowledge", Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {Alias: "组织"}}}}
	handler := NewHandler(Deps{Ingest: factingestion.NewIngestService(snap, tasks, dir), Snapshot: snap})

	typesResp := httptest.NewRecorder()
	handler.ServeHTTP(typesResp, httptest.NewRequest(http.MethodGet, "/api/ontology/model-pack/active/types", nil))
	if typesResp.Code != http.StatusOK || !bytes.Contains(typesResp.Body.Bytes(), []byte(`"domain":"enterprise-knowledge"`)) || !bytes.Contains(typesResp.Body.Bytes(), []byte(`"version":"0.2.0"`)) {
		t.Fatalf("ontology target catalog must expose snapshot identity: status=%d body=%s", typesResp.Code, typesResp.Body.String())
	}

	inboxResp := httptest.NewRecorder()
	handler.ServeHTTP(inboxResp, httptest.NewRequest(http.MethodGet, "/api/ingest/inbox-files", nil))
	if inboxResp.Code != http.StatusOK || !bytes.Contains(inboxResp.Body.Bytes(), []byte("organizations.csv")) {
		t.Fatalf("inbox status=%d body=%s", inboxResp.Code, inboxResp.Body.String())
	}

	createBody, _ := json.Marshal(map[string]any{
		"name": "组织数据管线", "source_path": sourcePath, "mode": "simple", "target_types": []string{"Organization"}, "design_only": true,
		"ontology_domain": "enterprise-knowledge", "ontology_version": "0.2.0",
	})
	createResp := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks", bytes.NewReader(createBody))
	createReq.Header.Set(headerOrgID, "org-http")
	createReq.Header.Set(headerUserID, "fde-http")
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", createResp.Code, createResp.Body.String())
	}
	var task factingestion.IngestTask
	if err := json.Unmarshal(createResp.Body.Bytes(), &task); err != nil || task.ID == "" || task.TenantID != "org-http" || task.Status != factingestion.IngestStatusDraft || task.OntologyDomain != "enterprise-knowledge" || task.OntologyVersion != "0.2.0" {
		t.Fatalf("invalid created task: err=%v body=%s", err, createResp.Body.String())
	}

	definitionResp := httptest.NewRecorder()
	definitionReq := httptest.NewRequest(http.MethodGet, "/api/ingest/tasks/"+task.ID+"/pipeline", nil)
	definitionReq.Header.Set(headerOrgID, "org-http")
	handler.ServeHTTP(definitionResp, definitionReq)
	if definitionResp.Code != http.StatusOK {
		t.Fatalf("definition status=%d body=%s", definitionResp.Code, definitionResp.Body.String())
	}
	var definition pipeline.Definition
	if err := json.Unmarshal(definitionResp.Body.Bytes(), &definition); err != nil || definition.Spec.Target.Ref != "Organization" || definition.Spec.Target.Domain != "enterprise-knowledge" || definition.Spec.Target.ModelVersion != "0.2.0" || definition.Metadata.Status != "draft" {
		t.Fatalf("invalid editable definition: err=%v definition=%#v", err, definition)
	}

	crossTenantResp := httptest.NewRecorder()
	crossTenantReq := httptest.NewRequest(http.MethodGet, "/api/ingest/tasks/"+task.ID+"/pipeline", nil)
	crossTenantReq.Header.Set(headerOrgID, "org-other")
	handler.ServeHTTP(crossTenantResp, crossTenantReq)
	if crossTenantResp.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant task access status=%d want 404 body=%s", crossTenantResp.Code, crossTenantResp.Body.String())
	}

	badBody, _ := json.Marshal(map[string]any{"source_path": sourcePath, "mode": "simple", "target_types": []string{"Unknown"}})
	badResp := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPost, "/api/ingest/tasks", bytes.NewReader(badBody))
	badReq.Header.Set(headerOrgID, "org-http")
	handler.ServeHTTP(badResp, badReq)
	if badResp.Code != http.StatusBadRequest {
		t.Fatalf("unknown ontology target status=%d want 400 body=%s", badResp.Code, badResp.Body.String())
	}
}

func TestIngestBackfillHTTP_CreatesOrderedTenantScopedPeriodTasks(t *testing.T) {
	dir := t.TempDir()
	jan := filepath.Join(dir, "2025-01.txt")
	feb := filepath.Join(dir, "2025-02.txt")
	if err := os.WriteFile(jan, []byte("一月"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(feb, []byte("二月"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap := snapshot.Static{Model: &schema.OntologyModel{
		Domain: "economic", Version: "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Fact": {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}}},
		},
	}}
	handler := NewHandler(Deps{Ingest: factingestion.NewIngestService(snap, factingestion.NewMemIngestTaskStore(), ""), Snapshot: snap})
	body, _ := json.Marshal(map[string]any{
		"name": "2025 月度历史回填", "target_types": []string{"Fact"},
		"ontology_domain": "economic", "ontology_version": "1.0.0",
		"sources": []map[string]string{
			{"period_code": "2025-M02-YTD", "source_path": feb},
			{"period_code": "2025-M01-YTD", "source_path": jan},
		},
	})
	create := httptest.NewRequest(http.MethodPost, "/api/ingest/backfills", bytes.NewReader(body))
	create.Header.Set(headerOrgID, "tenant-backfill")
	create.Header.Set(headerUserID, "fde-backfill")
	create.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusOK {
		t.Fatalf("create backfill status=%d body=%s", createResponse.Code, createResponse.Body.String())
	}
	var backfill pipeline.PipelineBackfill
	if err := json.Unmarshal(createResponse.Body.Bytes(), &backfill); err != nil {
		t.Fatal(err)
	}
	if backfill.ID == "" || backfill.Status != pipeline.PipelineBackfillPipelineDesign || len(backfill.Items) != 2 || backfill.Items[0].PeriodCode != "2025-M01-YTD" {
		t.Fatalf("invalid created backfill: %#v", backfill)
	}
	reuseBody, _ := json.Marshal(map[string]any{"source_item_id": backfill.Items[0].ID})
	reuse := httptest.NewRequest(http.MethodPost, "/api/ingest/backfills/"+backfill.ID+"/items/"+backfill.Items[1].ID+"/reuse-design", bytes.NewReader(reuseBody))
	reuse.Header.Set(headerOrgID, "tenant-backfill")
	reuse.Header.Set(headerUserID, "fde-backfill")
	reuse.Header.Set("Content-Type", "application/json")
	reuseResponse := httptest.NewRecorder()
	handler.ServeHTTP(reuseResponse, reuse)
	if reuseResponse.Code != http.StatusBadRequest || !bytes.Contains(reuseResponse.Body.Bytes(), []byte("source period must have a published version")) {
		t.Fatalf("reuse route must enforce the published-design gate: status=%d body=%s", reuseResponse.Code, reuseResponse.Body.String())
	}

	advance := httptest.NewRequest(http.MethodPost, "/api/ingest/backfills/"+backfill.ID+"/advance", nil)
	advance.Header.Set(headerOrgID, "tenant-backfill")
	advance.Header.Set(headerUserID, "fde-backfill")
	advanceResponse := httptest.NewRecorder()
	handler.ServeHTTP(advanceResponse, advance)
	if advanceResponse.Code != http.StatusOK || !bytes.Contains(advanceResponse.Body.Bytes(), []byte(`"next_action":"sample_and_publish"`)) {
		t.Fatalf("unpublished backfill must stop at design gate: status=%d body=%s", advanceResponse.Code, advanceResponse.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/api/ingest/backfills", nil)
	list.Header.Set(headerOrgID, "tenant-backfill")
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, list)
	if listResponse.Code != http.StatusOK || !bytes.Contains(listResponse.Body.Bytes(), []byte(`"total":1`)) {
		t.Fatalf("backfill list mismatch: status=%d body=%s", listResponse.Code, listResponse.Body.String())
	}

	crossTenant := httptest.NewRequest(http.MethodGet, "/api/ingest/backfills/"+backfill.ID, nil)
	crossTenant.Header.Set(headerOrgID, "tenant-other")
	crossTenantResponse := httptest.NewRecorder()
	handler.ServeHTTP(crossTenantResponse, crossTenant)
	if crossTenantResponse.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant backfill access status=%d want 404 body=%s", crossTenantResponse.Code, crossTenantResponse.Body.String())
	}
}

func transportRuntimeAdapters() pipeline.RuntimeAdapterRegistry {
	adapters := map[string]pipeline.RuntimeAdapter{}
	for _, descriptor := range pipeline.BuiltinOperatorRegistry().List() {
		descriptor := descriptor
		adapters[descriptor.Implementation] = pipeline.RuntimeAdapterFunc(func(_ context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			outputs := map[string][]pipeline.ArtifactRef{}
			for _, port := range descriptor.Outputs {
				outputs[port.Name] = []pipeline.ArtifactRef{{URI: fmt.Sprintf("artifact://%s/%s/%s", request.RunID, request.Node.ID, port.Name), Type: port.Type, Digest: "sha256:" + request.Node.ID + "-" + port.Name}}
			}
			return outputs, nil
		})
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters)
}

func waitForProductionRunHTTP(t *testing.T, handler http.Handler, taskID, runID, status string) pipeline.PipelineProductionRun {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/ingest/tasks/"+taskID+"/pipeline/runs/"+runID, nil)
		request.Header.Set(headerOrgID, "org-runtime")
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("get production run status=%d body=%s", response.Code, response.Body.String())
		}
		var run pipeline.PipelineProductionRun
		if err := json.Unmarshal(response.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status == status {
			return run
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("production run %s did not reach %s", runID, status)
	return pipeline.PipelineProductionRun{}
}
