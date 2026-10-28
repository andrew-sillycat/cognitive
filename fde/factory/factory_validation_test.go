package factory

import (
	"context"
	"strings"
	"testing"

	aiplogic "dintal.io/harvest/aip/logic"
	datasupplydomain "dintal.io/harvest/foundry/datasupply/domain"
	datasupplyinfra "dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

func TestFactoryValidationAllowsManualProjectWithoutDataset(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"合同评审","revision":"rev-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).Validate(context.Background(), workspaceID, FactoryValidationRequest{Mode: "eval"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "warning" || result.CandidateCount != 1 {
		t.Fatalf("expected a usable manual validation with warning, got %+v", result)
	}
	if result.Checks[1].State != "passed" || result.Checks[5].State != "warning" {
		t.Fatalf("unexpected checks: %+v", result.Checks)
	}
	latest, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", "validation:latest")
	if err != nil || len(latest) != 1 || !strings.Contains(latest[0].Value, "workspace_id") {
		t.Fatalf("validation record was not persisted: rows=%+v err=%v", latest, err)
	}
}

func TestFactoryValidationRejectsRelationWithoutEndpoints(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"关系校验","candidates":[{"id":"r","title":"属于","kind":"relation","source":"制度.md","state":"accepted","payload":{}}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).Validate(context.Background(), workspaceID, FactoryValidationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "failed" || result.Checks[3].State != "failed" || !strings.Contains(result.Checks[3].Detail, "source_ref") {
		t.Fatalf("expected relation endpoint failure, got %+v", result)
	}
}

func TestFactoryValidationRejectsRelationWithUnknownEndpoint(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"关系闭包","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"},{"id":"contract_supplier","title":"合同属于供应商","kind":"relation","source":"制度.md","state":"accepted","payload":{"source_ref":"contract","target_ref":"supplier"}}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).WithSnapshot(snapshot.Static{Model: &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"customer": {}}}}).Validate(context.Background(), workspaceID, FactoryValidationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "failed" || result.Checks[3].State != "failed" || !strings.Contains(result.Checks[3].Detail, "target_ref=supplier") {
		t.Fatalf("expected unknown relation endpoint failure, got %+v", result)
	}
}

func TestFactoryValidationAllowsRelationToActiveEnterpriseObject(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"关系闭包","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"},{"id":"contract_supplier","title":"合同属于供应商","kind":"relation","source":"制度.md","state":"accepted","payload":{"source_ref":"contract","target_ref":"supplier"}}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).WithSnapshot(snapshot.Static{Model: &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"supplier": {}}}}).Validate(context.Background(), workspaceID, FactoryValidationRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checks[3].State != "passed" {
		t.Fatalf("active enterprise endpoint should resolve, got %+v", result.Checks[3])
	}
}

func TestFactoryValidationSimulationBuildsReadOnlyPlan(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"模拟合同评审","candidates":[{"id":"review_action","title":"提交人工复核","kind":"action","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).Validate(context.Background(), workspaceID, FactoryValidationRequest{Mode: "simulation"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.ReadOnly || len(result.Steps) != 1 || result.Steps[0].ExternalWrite {
		t.Fatalf("simulation must produce a read-only plan: %+v", result)
	}
	if !strings.Contains(result.Steps[0].Detail, "不会调用外部 Action") {
		t.Fatalf("simulation step is not explicit about side effects: %+v", result.Steps[0])
	}
}

func TestFactoryValidationLocksDatasetVersion(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"数据集验证","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).Validate(context.Background(), workspaceID, FactoryValidationRequest{
		Mode: "eval", DatasetID: "ds-contract", DatasetRevision: "batch-2026-09", DatasetDigest: "sha256:abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checks[5].State != "passed" || result.DatasetRevision != "batch-2026-09" {
		t.Fatalf("dataset version was not locked: %+v", result)
	}
	latest, err := workspaces.GetCognitions(context.Background(), workspaceID, "solution", "validation:latest")
	if err != nil || len(latest) != 1 || !strings.Contains(latest[0].Value, "batch-2026-09") {
		t.Fatalf("locked dataset reference was not persisted: rows=%+v err=%v", latest, err)
	}
}

func TestFactoryValidationEvaluatesManualCases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"规则评测","candidates":[{"id":"period-growth-delta","title":"增长差额","kind":"logic","source":"指标定义.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	dryRun := aiplogic.NewLogicDryRunService(snapshot.Static{Model: loadEconomicRuleShelfModel(t)}, nil)
	result, err := NewFactoryValidationService(workspaces, nil).WithLogicDryRun(dryRun).Validate(context.Background(), workspaceID, FactoryValidationRequest{
		Mode:  "eval",
		Cases: []FactoryValidationCase{{ID: "growth-1", Facts: map[string]string{"current_growth_rate": "10.5", "baseline_growth_rate": "7.0"}, ExpectedStatus: map[string]string{"period-growth-delta": "matched"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Evaluation == nil || result.Evaluation.Passed != 1 || result.Evaluation.Failed != 0 || result.Checks[5].State != "passed" {
		t.Fatalf("manual case evaluation mismatch: %+v", result)
	}
}

func TestFactoryValidationEvaluatesImportedContractPolicyCases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	draft := `{"goal":"合同规则评测","candidates":[{"id":"pack:policy:HS-SC-005","title":"客户被执行风险","kind":"policy","source":"industry-pack://rules.json","state":"accepted","payload":{"id":"HS-SC-005"}}]}`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", draft); err != nil {
		t.Fatal(err)
	}
	cases := `[ {"id":"case-pass","facts":{"customer.enforcement_cases":"0"},"expected_status":{"HS-SC-005":"pass"}}, {"id":"case-reserve","facts":{"customer.enforcement_cases":"2"},"expected_status":{"HS-SC-005":"reserve"}} ]`
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "test_cases", cases); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).Validate(context.Background(), workspaceID, FactoryValidationRequest{Mode: "eval"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Evaluation == nil || result.Evaluation.Total != 2 || result.Evaluation.Passed != 2 || result.Evaluation.Failed != 0 || result.Checks[5].State != "passed" {
		t.Fatalf("imported policy cases were not evaluated: %+v", result)
	}
}

func TestFactoryValidationDatasetRowsBecomeWildcardCases(t *testing.T) {
	repo := datasupplyinfra.NewMemDatasetRepo()
	dataset, err := datasupplydomain.NewDataset("ds-1", "source-1", "经营样例", datasupplydomain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.Rows = []map[string]string{{
		"case_id":         "contract-100",
		"input":           "合同金额 100 万",
		"risk_level":      "high",
		"expected_status": "matched",
	}}
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	cases, err := ValidationCasesFromDataset(context.Background(), repo, "ds-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 || cases[0].ID != "contract-100" || cases[0].Facts["risk_level"] != "high" || cases[0].Facts["case_id"] != "" || cases[0].ExpectedStatus["*"] != "matched" || cases[0].Input == "" {
		t.Fatalf("dataset row was not converted into a validation case: %+v", cases)
	}
}

func TestFactoryValidationAppendsManualCasesWithoutReplacingImportedCases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "test_cases", `[{"id":"pack-1","facts":{"amount":"10"},"expected_status":{"R-1":"pass"}}]`); err != nil {
		t.Fatal(err)
	}
	service := NewFactoryValidationService(workspaces, nil)
	cases, err := service.AppendManualCases(context.Background(), workspaceID, []FactoryValidationCase{{ID: "manual-1", Input: "合同金额 20 万", ExpectedStatus: map[string]string{"*": "pass"}}})
	if err != nil || len(cases) != 2 {
		t.Fatalf("append manual cases = %+v err=%v", cases, err)
	}
	loaded, err := service.ListManualCases(context.Background(), workspaceID)
	if err != nil || len(loaded) != 2 || loaded[1].ID != "manual-1" {
		t.Fatalf("manual cases not persisted = %+v err=%v", loaded, err)
	}
}

func TestFactoryValidationRejectsDatasetRevisionMismatch(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"数据版本校验","revision":"rev-1","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	repo := datasupplyinfra.NewMemDatasetRepo()
	dataset, err := datasupplydomain.NewDataset("ds-1", "source-1", "评测样例", datasupplydomain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.Revision = "profile-good"
	dataset.Digest = "sha256:good"
	dataset.Rows = []map[string]string{{"expected_status": "matched"}}
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).WithDatasetRepo(repo).Validate(context.Background(), workspaceID, FactoryValidationRequest{
		Mode: "eval", DatasetID: "ds-1", DatasetRevision: "profile-old", DatasetDigest: "sha256:good",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checks[5].State != "failed" || !strings.Contains(result.Checks[5].Detail, "版本不匹配") {
		t.Fatalf("expected dataset revision mismatch, got %+v", result.Checks[5])
	}
}

func TestFactoryValidationRejectsDatasetRevisionMismatchEvenWithManualCases(t *testing.T) {
	_, workspaces, workspaceID := newFactoryReleaseTestService(t)
	if err := workspaces.PutCognition(context.Background(), workspaceID, "solution", "draft", "primitive_draft", `{"goal":"数据版本校验","candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","state":"accepted"}]}`); err != nil {
		t.Fatal(err)
	}
	repo := datasupplyinfra.NewMemDatasetRepo()
	dataset, err := datasupplydomain.NewDataset("ds-manual", "source-1", "评测样例", datasupplydomain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.Revision, dataset.Digest = "profile-good", "sha256:good"
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	result, err := NewFactoryValidationService(workspaces, nil).WithDatasetRepo(repo).Validate(context.Background(), workspaceID, FactoryValidationRequest{
		Mode: "eval", DatasetID: "ds-manual", DatasetRevision: "profile-old", DatasetDigest: "sha256:good",
		Cases: []FactoryValidationCase{{ID: "manual", ExpectedStatus: map[string]string{"*": "pass"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checks[5].State != "failed" || !strings.Contains(result.Checks[5].Detail, "版本不匹配") {
		t.Fatalf("manual cases must not bypass dataset binding: %+v", result.Checks[5])
	}
}
