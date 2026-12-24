package factory

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	fdeworkspace "dintal.io/harvest/fde/workspace"
	datasupplydomain "dintal.io/harvest/foundry/datasupply/domain"
	datasupplyinfra "dintal.io/harvest/foundry/datasupply/infrastructure"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

type factoryBuilderChat struct {
	reply string
	err   error
}

func (f factoryBuilderChat) Chat(context.Context, string) (string, error) { return f.reply, f.err }

type capturingFactoryBuilderChat struct {
	reply  string
	prompt string
}

func (f *capturingFactoryBuilderChat) Chat(_ context.Context, prompt string) (string, error) {
	f.prompt = prompt
	return f.reply, nil
}

type retryingFactoryBuilderChat struct{ calls int }

func (f *retryingFactoryBuilderChat) Chat(context.Context, string) (string, error) {
	f.calls++
	if f.calls == 1 {
		return "", context.DeadlineExceeded
	}
	return `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"goal","confidence":80}]}`, nil
}

func newFactoryBuilderTestService(t *testing.T, chat FactorySemanticBuilderChat) (*FactorySemanticBuilderService, string) {
	t.Helper()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := workspace.NewSupabaseStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "候选构建测试", "")
	if err != nil {
		t.Fatal(err)
	}
	return NewFactorySemanticBuilderService(workspaces, nil, chat), ws.ID
}

func TestFactorySemanticBuilderRejectsUntrustedSourceAndUnsupportedKind(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"candidates":[
{"id":"contract","title":"合同","kind":"object","source":"制度.md","confidence":90},
{"id":"ghost","title":"凭空定义","kind":"capability","source":"doc:brief","confidence":99},
{"id":"metric","title":"合同额","kind":"metric","source":"doc:brief","confidence":80},
{"id":"amount","title":"合同额","kind":"property","source":"doc:brief","confidence":80}
]}`})
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同评审", Materials: []string{"doc:brief"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Candidates) != 1 || result.Candidates[0].ID != "amount" {
		t.Fatalf("unexpected candidates: %+v", result.Candidates)
	}
	if len(result.Warnings) != 3 {
		t.Fatalf("expected three warnings, got %+v", result.Warnings)
	}
	if result.Candidates[0].State != "pending" || result.Candidates[0].Origin != "ai" {
		t.Fatalf("builder must return reviewable candidates: %+v", result.Candidates[0])
	}
	if result.InvocationID == "" {
		t.Fatal("builder invocation must be auditable")
	}
	audit, err := service.workspace.GetCognitions(context.Background(), workspaceID, "audit", result.InvocationID)
	if err != nil || len(audit) != 1 || audit[0].Key != "semantic_builder_invocation" {
		t.Fatalf("builder invocation audit = %+v err=%v", audit, err)
	}
}

func TestFactorySemanticBuilderUsesGoalSourceWithoutMaterials(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"candidates":[{"id":"journey","title":"合同评审","kind":"journey","source":"goal","confidence":75}]}`})
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同评审 Journey"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Candidates) != 1 || result.Candidates[0].Source != "goal" {
		t.Fatalf("goal source not preserved: %+v", result.Candidates)
	}
}

func TestFactorySemanticBuilderKeepsOnlyKnownEvidenceAnchors(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.md","evidence_refs":["doc-1","ghost"],"confidence":80}]}`})
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{
		Goal: "建立合同对象", Evidence: []FactorySemanticBuilderEvidence{{ID: "doc-1", SourceRef: "制度.md", Locator: "page:3", Excerpt: "合同应经过评审"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Candidates) != 1 || len(result.Candidates[0].EvidenceRefs) != 1 || result.Candidates[0].EvidenceRefs[0] != "doc-1" {
		t.Fatalf("evidence refs = %+v", result.Candidates)
	}
	if len(result.Warnings) == 0 {
		t.Fatal("unknown evidence ref should produce a warning")
	}
}

func TestFactorySemanticBuilderLoadsWorkspaceEvidenceWhenRequestOmitsIt(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.pdf","evidence_refs":["evidence:stored"],"confidence":80}]}`})
	if _, err := NewFactorySourceEvidenceService(service.workspace).Add(context.Background(), workspaceID, FactorySourceEvidenceRequest{ID: "evidence:stored", SourceRef: "制度.pdf", Locator: "page:2", Excerpt: "合同定义"}); err != nil {
		t.Fatal(err)
	}
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同对象", Materials: []string{"制度.pdf"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Candidates) != 1 || len(result.Candidates[0].EvidenceRefs) != 1 {
		t.Fatalf("workspace evidence was not loaded: %+v warnings=%v", result.Candidates, result.Warnings)
	}
}

func TestFactorySemanticBuilderUsesOnlySelectedMaterialEvidence(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{reply: `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"制度.pdf","evidence_refs":["evidence:selected"],"confidence":80}]}`})
	evidence := NewFactorySourceEvidenceService(service.workspace)
	if _, err := evidence.Add(context.Background(), workspaceID, FactorySourceEvidenceRequest{ID: "evidence:selected", SourceRef: "制度.pdf", Locator: "page:2", Excerpt: "合同定义"}); err != nil {
		t.Fatal(err)
	}
	if _, err := evidence.Add(context.Background(), workspaceID, FactorySourceEvidenceRequest{ID: "evidence:other", SourceRef: "其他.pdf", Locator: "page:1", Excerpt: "无关材料"}); err != nil {
		t.Fatal(err)
	}
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同对象", Materials: []string{"制度.pdf"}})
	if err != nil || len(result.Candidates) != 1 || len(result.Candidates[0].EvidenceRefs) != 1 || result.Candidates[0].EvidenceRefs[0] != "evidence:selected" {
		t.Fatalf("selected evidence was not isolated: result=%+v err=%v", result, err)
	}
}

func TestFactorySemanticBuilderRequiresModel(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, nil)
	_, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "目标"})
	if err == nil || !strings.Contains(err.Error(), "factory semantic builder requires a configured model") {
		t.Fatalf("expected model configuration error, got %v", err)
	}
}

func TestFactorySemanticBuilderRetriesOneTransientModelFailure(t *testing.T) {
	chat := &retryingFactoryBuilderChat{}
	service, workspaceID := newFactoryBuilderTestService(t, chat)
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同对象"})
	if err != nil || chat.calls != 2 || len(result.Candidates) != 1 {
		t.Fatalf("retry result=%+v err=%v calls=%d", result, err, chat.calls)
	}
}

func TestFactorySemanticBuilderEnforcesWorkspaceInvocationBudget(t *testing.T) {
	chat := &factoryBuilderChat{reply: `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"goal","confidence":80}]}`}
	service, workspaceID := newFactoryBuilderTestService(t, chat)
	service.WithPolicy(FactorySemanticBuilderPolicy{MaxCallsPerWindow: 1, Window: time.Hour, MaxConcurrentCalls: 1})
	if _, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "第一次构建"}); err != nil {
		t.Fatalf("first build: %v", err)
	}
	if _, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "第二次构建"}); err == nil || !strings.Contains(err.Error(), "exhausted 1 calls") {
		t.Fatalf("second build should be budgeted, got %v", err)
	}
	audit, err := service.workspace.ListCognitions(context.Background(), workspaceID, "audit")
	if err != nil || len(audit) != 1 {
		t.Fatalf("budget rejection must not create a second model invocation: audit=%+v err=%v", audit, err)
	}
}

func TestFactorySemanticBuilderFailedProviderCallIsAuditedAndConsumesBudget(t *testing.T) {
	service, workspaceID := newFactoryBuilderTestService(t, factoryBuilderChat{err: context.DeadlineExceeded})
	service.WithPolicy(FactorySemanticBuilderPolicy{MaxCallsPerWindow: 1, Window: time.Hour, MaxConcurrentCalls: 1})
	if _, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "失败构建"}); err == nil {
		t.Fatal("provider failure should be returned")
	}
	if _, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "再次构建"}); err == nil || !strings.Contains(err.Error(), "exhausted 1 calls") {
		t.Fatalf("failed provider call should consume budget, got %v", err)
	}
	audit, err := service.workspace.ListCognitions(context.Background(), workspaceID, "audit")
	if err != nil || len(audit) != 1 || !strings.Contains(audit[0].Value, "model provider failed") {
		t.Fatalf("failed invocation audit missing: audit=%+v err=%v", audit, err)
	}
}

func TestFactorySemanticBuilderBindsImmutableDatasetSample(t *testing.T) {
	chat := &capturingFactoryBuilderChat{reply: `{"candidates":[{"id":"contract","title":"合同","kind":"object","source":"dataset:ds-1@batch-2026-09","confidence":90}]}`}
	service, workspaceID := newFactoryBuilderTestService(t, chat)
	repo := datasupplyinfra.NewMemDatasetRepo()
	dataset := &datasupplydomain.Dataset{ID: "ds-1", DataSourceID: "upload", Name: "合同样例", Kind: datasupplydomain.KindFile, Status: datasupplydomain.StatusParsed, Revision: "batch-2026-09", Digest: "sha256:abc", Schema: datasupplydomain.Schema{Fields: []datasupplydomain.DatasetField{{Name: "contract_amount"}}}, Rows: []map[string]string{{"case_id": "C-1", "contract_amount": "100000"}}}
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	service.WithDatasetRepo(repo)
	result, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同评审对象", DatasetID: "ds-1", DatasetRevision: "batch-2026-09", DatasetDigest: "sha256:abc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Candidates) != 1 || result.Candidates[0].Source != "dataset:ds-1@batch-2026-09" {
		t.Fatalf("dataset source was not accepted: %+v", result.Candidates)
	}
	if !strings.Contains(chat.prompt, "<locked_dataset>") || !strings.Contains(chat.prompt, "revision=batch-2026-09") || !strings.Contains(chat.prompt, "contract_amount") {
		t.Fatalf("builder prompt did not contain locked dataset context: %s", chat.prompt)
	}
	audit, err := service.workspace.GetCognitions(context.Background(), workspaceID, "audit", result.InvocationID)
	if err != nil || len(audit) != 1 {
		t.Fatalf("builder invocation audit = %+v err=%v", audit, err)
	}
	var invocation FactorySemanticBuilderInvocation
	if err := json.Unmarshal([]byte(audit[0].Value), &invocation); err != nil {
		t.Fatal(err)
	}
	if invocation.DatasetID != "ds-1" || invocation.DatasetRevision != "batch-2026-09" || invocation.DatasetDigest != "sha256:abc" {
		t.Fatalf("dataset binding was not audited: %+v", invocation)
	}
}

func TestFactorySemanticBuilderRejectsUnversionedDatasetBinding(t *testing.T) {
	chat := &capturingFactoryBuilderChat{reply: `{"candidates":[]}`}
	service, workspaceID := newFactoryBuilderTestService(t, chat)
	repo := datasupplyinfra.NewMemDatasetRepo()
	if err := repo.Save(context.Background(), &datasupplydomain.Dataset{ID: "ds-1", DataSourceID: "upload", Name: "合同样例", Kind: datasupplydomain.KindFile, Status: datasupplydomain.StatusParsed, Revision: "batch-2026-09"}); err != nil {
		t.Fatal(err)
	}
	service.WithDatasetRepo(repo)
	if _, err := service.Generate(context.Background(), workspaceID, FactorySemanticBuilderRequest{Goal: "建立合同评审对象", DatasetID: "ds-1"}); err == nil || !strings.Contains(err.Error(), "immutable revision") {
		t.Fatalf("expected immutable dataset revision error, got %v", err)
	}
}
