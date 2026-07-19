# cognitive-km (RAGFlow-backed) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `cognitive-km`, a Cognitive-native Knowledge Management module that wraps RAGFlow, so the existing document Pipeline (`document.chunk@1` → `chunk_set`) can sink evidence chunks into a queryable knowledge base and serve evidence retrieval back to Cognitive's query runtime — without integrating `dintal-km`.

**Architecture:** `cognitive-km` is a Go package inside `cognitive-backend` that exposes a stable `KnowledgeStore` port. The first (and currently only) implementation is a RAGFlow HTTP facade (`ragflow.Store`). It registers a Pipeline sink operator `sink.knowledge-rag@1` whose RuntimeAdapter consumes `chunk_set` rows produced by `document.chunk@1`, normalizes them into `EvidenceRecord`s (stable business IDs + source locators + linked object refs + classification), and writes them to RAGFlow via Dataset → empty Document → Add Chunk. Retrieval goes through the same port and returns normalized `EvidenceResult`s with citations. RAGFlow runs via the official `docker compose` (Elasticsearch + MySQL + Redis + MinIO + RAGFlow). Business IDs never expose RAGFlow's `dataset_id`/`document_id`/`chunk_id`.

**Tech Stack:** Go 1.25 (pure Go, no CGo), `net/http` + `encoding/json`, `modernc.org/sqlite` (for the local business↔RAGFlow ID binding table), `gopkg.in/yaml.v3` (operator pack), RAGFlow v0.26.x HTTP API, Docker Compose.

---

## File Structure

```
cognitive-backend/
  cognitive/
    km/
      types.go                 # EvidenceRecord, EvidenceResult, KnowledgeStore port, errors
      ragflow/
        client.go              # RAGFlow HTTP client (dataset/document/chunk/retrieval)
        store.go               # ragflow.Store implements km.KnowledgeStore
        store_test.go          # table-driven tests against httptest.Server
        binding.go             # SQLite business-id <-> RAGFlow id mapping store
        binding_test.go
      service.go               # KnowledgeService: orchestrates store + binding + ID normalization
      service_test.go
      adapter.go               # pipeline.RuntimeAdapter: sink.knowledge-rag@1 -> KnowledgeStore
      adapter_test.go
  operator_packs/
    knowledge-rag-sink.yaml    # declarative operator contract for sink.knowledge-rag@1
  cmd/cognitive-server/
    main.go                    # wire KnowledgeService + register adapter into runtime chain
  docker-compose.yml           # add ragflow profile (es/mysql/redis/minio/ragflow)
  go.mod                       # no new deps (stdlib only)
```

**Responsibilities:**
- `km/types.go` — the stable Cognitive contract. Nothing in this file knows about RAGFlow.
- `km/ragflow/client.go` — thin HTTP client, one method per RAGFlow endpoint, returns RAGFlow-shaped structs. No business logic.
- `km/ragflow/store.go` — implements `km.KnowledgeStore` by translating `EvidenceRecord` ↔ RAGFlow calls. Owns the ID-binding writes.
- `km/ragflow/binding.go` — SQLite table `km_chunk_bindings(business_chunk_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at)` so re-indexing/replacing RAGFlow later does not break citations.
- `km/service.go` — `KnowledgeService` wraps `KnowledgeStore` + does tenant/workspace validation, classification gating, citation enrichment.
- `km/adapter.go` — the Pipeline sink RuntimeAdapter. Reads `chunk_set` rows from artifact store, builds `EvidenceRecord`s, calls `KnowledgeService.Upsert`.
- `operator_packs/knowledge-rag-sink.yaml` — declares the operator visible in the designer; runtime still injected by host.

---

## Conventions

- **TDD**: every task writes the failing test first, runs it, implements, runs again, commits.
- **Run Go tests from `cognitive-backend/`**: `go test ./cognitive/km/...`
- **No CGo**: stdlib + existing deps only. `modernc.org/sqlite` already in `go.mod`.
- **Commit message style** (from `git log`): `feat(cognitive/km): <subject>` / `test(cognitive/km): <subject>` / `chore: <subject>`.
- **Pure-Go http**: use `net/http`; no third-party HTTP client.
- **Business ID format** (stable across providers):
  - knowledge base: `kb:<tenant>:<workspace>:<slug>`
  - document: `doc:<tenant>:<source_artifact_id>`
  - chunk: the existing pipeline `_chunk_id` (e.g. `chunk-<sha20>`)
- The RAGFlow API key and base URL are read from env at wiring time; tests use `httptest.Server`.

---

## Task 1: Scaffold `cognitive/km` package and define the stable port

**Files:**
- Create: `cognitive-backend/cognitive/km/types.go`
- Test: `cognitive-backend/cognitive/km/types_test.go`

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/types_test.go`:

```go
package km

import "testing"

func TestEvidenceRecord_StableFields(t *testing.T) {
	rec := EvidenceRecord{
		KnowledgeBaseID: "kb:tenant-a:ws-econ:economic-analysis",
		DocumentID:      "doc:tenant-a:report-2025-03",
		ChunkID:         "chunk-abc123",
		Content:         "金融业增速有所改善，主要受证券交易额回升等因素影响。",
		SourceLocator: SourceLocator{
			ArtifactID: "report-2025-03",
			Page:       12,
			Paragraph:  3,
		},
		LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
		Classification:   "internal",
		TenantID:         "tenant-a",
		ContentHash:      "sha256:9a6d",
	}
	if rec.ChunkID == "" || rec.DocumentID == "" || rec.KnowledgeBaseID == "" {
		t.Fatal("business ids must be populated")
	}
	if rec.SourceLocator.ArtifactID == "" {
		t.Fatal("source locator artifact id required")
	}
	if len(rec.LinkedObjectRefs) == 0 {
		t.Fatal("at least one linked object ref required for evidence records")
	}
}

func TestEvidenceResult_IncludesCitation(t *testing.T) {
	res := EvidenceResult{
		ChunkID:   "chunk-abc123",
		Content:   "金融业增速有所改善……",
		Score:     0.91,
		MatchedBy: []string{"lexical", "vector"},
		Citation: Citation{
			DocumentID: "doc:tenant-a:report-2025-03",
			SourceLocator: SourceLocator{
				ArtifactID: "report-2025-03",
				Page:       12,
			},
		},
	}
	if res.Citation.DocumentID == "" || res.Citation.SourceLocator.ArtifactID == "" {
		t.Fatal("evidence result must carry a business citation, not a provider id")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: build failure — `undefined: EvidenceRecord` (and others).

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/types.go`:

```go
// Package km 是 Cognitive 原生知识管理与证据检索边界。
//
// 设计意图：本体和知识图谱保持权威业务对象与关系；km 只负责文档证据块的
// 索引、检索与引用定位。它不维护第二张知识图谱，也不保存权威事实值。
//
// KnowledgeStore 是稳定 Port：RAGFlow 是首期实现，未来可替换为 dintal-km
// 或原生实现，调用方（Pipeline sink、查询运行时）不感知底层 Provider。
package km

// SourceLocator 是文档内可追溯定位。字段按原件类型可空，但 ArtifactID 必填。
type SourceLocator struct {
	ArtifactID    string `json:"artifact_id"`
	Page          int    `json:"page,omitempty"`
	PageEnd       int    `json:"page_end,omitempty"`
	Paragraph     int    `json:"paragraph,omitempty"`
	Table         int    `json:"table,omitempty"`
	Row           int    `json:"row,omitempty"`
	Column        int    `json:"column,omitempty"`
	BlockStart    int    `json:"block_start,omitempty"`
	BlockEnd      int    `json:"block_end,omitempty"`
	EvidenceRef   string `json:"evidence_ref,omitempty"`
}

// EvidenceRecord 是 Pipeline 产出、写入 km 的统一证据记录。
// 所有 ID 都是稳定业务 ID，不含 RAGFlow/Qdrant 等供应商内部 ID。
type EvidenceRecord struct {
	KnowledgeBaseID  string         `json:"knowledge_base_id"` // kb:<tenant>:<workspace>:<slug>
	DocumentID       string         `json:"document_id"`       // doc:<tenant>:<artifact_id>
	ChunkID          string         `json:"chunk_id"`          // 来自 pipeline _chunk_id
	Content          string         `json:"content"`
	ContentHash      string         `json:"content_hash"`      // sha256:<hex>
	Title            string         `json:"title,omitempty"`
	SourceLocator    SourceLocator  `json:"source_locator"`
	LinkedObjectRefs []string       `json:"linked_object_refs,omitempty"` // kg object_refs，仅作检索过滤键
	ImportantKeywords []string      `json:"important_keywords,omitempty"`
	TenantID         string         `json:"tenant_id"`
	WorkspaceID      string         `json:"workspace_id,omitempty"`
	Classification   string         `json:"classification,omitempty"`     // internal | confidential | ...
	PeriodRefs       []string       `json:"period_refs,omitempty"`
	ReleaseRefs      []string       `json:"release_refs,omitempty"`
	MethodologyRefs  []string       `json:"methodology_refs,omitempty"`
	AssertionLevel   string         `json:"assertion_level,omitempty"`    // document_asserted | human_confirmed | ...
	ReviewState      string         `json:"review_state,omitempty"`       // pending | confirmed | rejected
}

// Citation 是检索结果带回的引用，业务 ID + 来源定位，绝不携带供应商 ID。
type Citation struct {
	DocumentID    string        `json:"document_id"`
	SourceLocator SourceLocator `json:"source_locator"`
}

// EvidenceResult 是一次检索命中的标准化证据。
type EvidenceResult struct {
	ChunkID          string   `json:"chunk_id"`
	DocumentID       string   `json:"document_id"`
	Content          string   `json:"content"`
	Score            float64  `json:"score"`
	MatchedBy        []string `json:"matched_by,omitempty"` // lexical | vector | hybrid
	Citation         Citation `json:"citation"`
	LinkedObjectRefs []string `json:"linked_object_refs,omitempty"`
}

// SearchRequest 是 Cognitive 对 km 的检索请求。
type SearchRequest struct {
	KnowledgeBaseID string   `json:"knowledge_base_id"`
	Query           string   `json:"query"`
	TenantID        string   `json:"tenant_id"`
	TopK            int      `json:"top_k,omitempty"`
	VectorWeight    float64  `json:"vector_weight,omitempty"` // 0..1；0=纯词法，1=纯向量
	LinkedObjectRefs []string `json:"linked_object_refs,omitempty"`
	PeriodRefs      []string `json:"period_refs,omitempty"`
}

// KnowledgeStore 是稳定 Port。RAGFlow 是首期实现，未来可换 dintal-km / 原生实现。
type KnowledgeStore interface {
	EnsureKnowledgeBase(ctx ctxAlias, kbID, name string) error
	UpsertEvidence(ctx ctxAlias, records []EvidenceRecord) (UpsertReceipt, error)
	DeleteByDocument(ctx ctxAlias, knowledgeBaseID, documentID string) error
	Search(ctx ctxAlias, req SearchRequest) ([]EvidenceResult, error)
	Health(ctx ctxAlias) error
}

// UpsertReceipt 返回写入统计，供 Pipeline sink 生成 write_receipt。
type UpsertReceipt struct {
	Accepted int      `json:"accepted"`
	Skipped  int      `json:"skipped"`
	ChunkIDs []string `json:"chunk_ids,omitempty"`
}
```

Because `KnowledgeStore` needs `context.Context` but the package must compile cleanly, define a local alias so tests don't need an import yet:

Append to `cognitive-backend/cognitive/km/types.go`:

```go
import "context"

type ctxAlias = context.Context
```

(Move the `import "context"` to the top import block; `ctxAlias` is only used in the interface signatures so the file has a single import block. After the next task replaces `ctxAlias` with `context.Context` in real call sites, keep `ctxAlias` as the alias — it reads cleanly. Actually, to avoid confusion, replace every `ctxAlias` in the interface with `context.Context` and drop the alias. Final interface block:)

```go
type KnowledgeStore interface {
	EnsureKnowledgeBase(ctx context.Context, kbID, name string) error
	UpsertEvidence(ctx context.Context, records []EvidenceRecord) (UpsertReceipt, error)
	DeleteByDocument(ctx context.Context, knowledgeBaseID, documentID string) error
	Search(ctx context.Context, req SearchRequest) ([]EvidenceResult, error)
	Health(ctx context.Context) error
}
```

Final `types.go` import block:

```go
import "context"
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/types.go cognitive-backend/cognitive/km/types_test.go
git commit -m "feat(cognitive/km): define stable KnowledgeStore port and evidence types"
```

---

## Task 2: RAGFlow HTTP client — dataset + empty document

**Files:**
- Create: `cognitive-backend/cognitive/km/ragflow/client.go`
- Test: `cognitive-backend/cognitive/km/ragflow/client_test.go`

RAGFlow endpoints used here (v0.26.x HTTP API reference):
- `POST /api/v1/datasets` → create dataset, returns `{code:0, data:{id, name, ...}}`
- `POST /api/v1/datasets/{dataset_id}/documents?type=empty` → create empty document, returns `{code:0, data:[{id, name, ...}]}`

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/ragflow/client_test.go`:

```go
package ragflow

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient_CreateDataset_SendsBearerAndJSON(t *testing.T) {
	var gotPath, gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"id":"ds-1","name":"economic-analysis","chunk_method":"naive"}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "ragflow-xxx")
	ds, err := c.CreateDataset(context.Background(), "economic-analysis", "naive")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ds.ID != "ds-1" {
		t.Fatalf("dataset id = %q, want ds-1", ds.ID)
	}
	if gotPath != "/api/v1/datasets" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer ragflow-xxx" {
		t.Fatalf("auth = %q", gotAuth)
	}
	if !strings.Contains(gotBody, `"name":"economic-analysis"`) || !strings.Contains(gotBody, `"chunk_method":"naive"`) {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestClient_CreateEmptyDocument(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":[{"id":"doc-1","name":"report-2025-03","dataset_id":"ds-1"}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "tok")
	doc, err := c.CreateEmptyDocument(context.Background(), "ds-1", "report-2025-03")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.ID != "doc-1" {
		t.Fatalf("doc id = %q", doc.ID)
	}
	if gotQuery != "type=empty" {
		t.Fatalf("query = %q, want type=empty", gotQuery)
	}
}

func TestClient_CreateDataset_ReturnsErrorOnNonZeroCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":102,"message":"name already exists"}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "tok")
	if _, err := c.CreateDataset(context.Background(), "economic-analysis", "naive"); err == nil {
		t.Fatal("expected error on code!=0")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: build failure — `undefined: NewClient`, `undefined: Dataset`, etc.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/ragflow/client.go`:

```go
// Package ragflow 是 RAGFlow HTTP API 的薄客户端。
// 它只做 HTTP 往返和 JSON 解码，不含任何业务逻辑；业务 ID 与 RAGFlow ID 的
// 映射由 store.go + binding.go 负责。换 Provider 时只替换本包。
package ragflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 60 * time.Second},
	}
}

type Dataset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ChunkMethod string `json:"chunk_method"`
}

type Document struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	DatasetID string `json:"dataset_id"`
}

type Chunk struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("ragflow: marshal body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ragflow: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ragflow: read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ragflow: %s %s: http %d: %s", method, path, resp.StatusCode, string(payload))
	}
	return payload, nil
}

func decodeCode(payload []byte) error {
	var ar apiResponse
	if err := json.Unmarshal(payload, &ar); err != nil {
		return fmt.Errorf("ragflow: decode response: %w", err)
	}
	if ar.Code != 0 {
		return fmt.Errorf("ragflow: code=%d message=%s", ar.Code, ar.Message)
	}
	return nil
}

func (c *Client) CreateDataset(ctx context.Context, name, chunkMethod string) (Dataset, error) {
	body := map[string]string{"name": name, "chunk_method": chunkMethod}
	payload, err := c.do(ctx, http.MethodPost, "/api/v1/datasets", body)
	if err != nil {
		return Dataset{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Dataset{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var ds Dataset
	if err := json.Unmarshal(ar.Data, &ds); err != nil {
		return Dataset{}, fmt.Errorf("ragflow: decode dataset: %w", err)
	}
	return ds, nil
}

func (c *Client) CreateEmptyDocument(ctx context.Context, datasetID, name string) (Document, error) {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents?type=empty"
	payload, err := c.do(ctx, http.MethodPost, path, map[string]string{"name": name})
	if err != nil {
		return Document{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Document{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var docs []Document
	if err := json.Unmarshal(ar.Data, &docs); err != nil || len(docs) == 0 {
		return Document{}, fmt.Errorf("ragflow: decode document list: %w", err)
	}
	return docs[0], nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: PASS (3 tests).

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/ragflow/client.go cognitive-backend/cognitive/km/ragflow/client_test.go
git commit -m "feat(cognitive/km/ragflow): add dataset and empty-document HTTP client"
```

---

## Task 3: RAGFlow HTTP client — add chunk, delete chunks, retrieval

**Files:**
- Modify: `cognitive-backend/cognitive/km/ragflow/client.go`
- Test: `cognitive-backend/cognitive/km/ragflow/client_test.go` (append)

RAGFlow endpoints:
- `POST /api/v1/datasets/{dataset_id}/documents/{document_id}/chunks` → add chunk, body `{content, important_keywords, questions}` → `{code:0, data:{chunk:{id,...}}}`
- `DELETE /api/v1/datasets/{dataset_id}/documents/{document_id}/chunks` → body `{chunk_ids:[]}` or `{delete_all:true}` → `{code:0}`
- `POST /api/v1/retrieval` → body `{question, dataset_ids, document_ids, top_k, similarity_threshold, vector_similarity_weight, keyword, metadata_condition}` → `{code:0, data:{chunks:[...]}}`

- [ ] **Step 1: Write the failing test**

Append to `cognitive-backend/cognitive/km/ragflow/client_test.go`:

```go
func TestClient_AddChunk(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"chunk":{"id":"chk-1","content":"hi","document_id":"doc-1","dataset_id":"ds-1"}}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "tok")
	ch, err := c.AddChunk(context.Background(), "ds-1", "doc-1", "hi", []string{"金融业"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if ch.ID != "chk-1" {
		t.Fatalf("chunk id = %q", ch.ID)
	}
	if gotPath != "/api/v1/datasets/ds-1/documents/doc-1/chunks" {
		t.Fatalf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, `"content":"hi"`) || !strings.Contains(gotBody, `"important_keywords":["金融业"]`) {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestClient_DeleteChunks_DeleteAll(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "tok")
	if err := c.DeleteChunks(context.Background(), "ds-1", "doc-1", nil, true); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if !strings.Contains(gotBody, `"delete_all":true`) {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestClient_Retrieval_NormalizesChunks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"chunks":[
			{"id":"chk-1","content":"金融业改善","document_id":"doc-1","dataset_id":"ds-1","similarity":0.92,"docnm_kwd":"report-2025-03"}
		]}}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "tok")
	hits, err := c.Retrieval(context.Background(), RetrievalRequest{
		Question: "金融业改善原因", DatasetIDs: []string{"ds-1"}, TopK: 5, VectorWeight: 0.3, Keyword: true,
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if len(hits) != 1 || hits[0].ChunkID != "chk-1" || hits[0].DocumentID != "doc-1" {
		t.Fatalf("hits = %+v", hits)
	}
	if hits[0].Score != 0.92 {
		t.Fatalf("score = %v", hits[0].Score)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: build failure — `undefined: AddChunk`, `undefined: Retrieval`, `undefined: RetrievalRequest`.

- [ ] **Step 3: Write minimal implementation**

Append to `cognitive-backend/cognitive/km/ragflow/client.go`:

```go
type AddChunkRequest struct {
	Content          string   `json:"content"`
	ImportantKeywords []string `json:"important_keywords,omitempty"`
	Questions        []string `json:"questions,omitempty"`
}

func (c *Client) AddChunk(ctx context.Context, datasetID, documentID, content string, keywords []string) (Chunk, error) {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents/" + url.PathEscape(documentID) + "/chunks"
	payload, err := c.do(ctx, http.MethodPost, path, AddChunkRequest{Content: content, ImportantKeywords: keywords})
	if err != nil {
		return Chunk{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Chunk{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var wrapper struct {
		Chunk Chunk `json:"chunk"`
	}
	if err := json.Unmarshal(ar.Data, &wrapper); err != nil {
		return Chunk{}, fmt.Errorf("ragflow: decode add-chunk: %w", err)
	}
	return wrapper.Chunk, nil
}

func (c *Client) DeleteChunks(ctx context.Context, datasetID, documentID string, chunkIDs []string, deleteAll bool) error {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents/" + url.PathEscape(documentID) + "/chunks"
	body := map[string]any{}
	if deleteAll {
		body["delete_all"] = true
	} else {
		body["chunk_ids"] = chunkIDs
	}
	payload, err := c.do(ctx, http.MethodDelete, path, body)
	if err != nil {
		return err
	}
	return decodeCode(payload)
}

type RetrievalRequest struct {
	Question            string   `json:"question"`
	DatasetIDs          []string `json:"dataset_ids,omitempty"`
	DocumentIDs         []string `json:"document_ids,omitempty"`
	TopK                int      `json:"top_k,omitempty"`
	SimilarityThreshold float64  `json:"similarity_threshold,omitempty"`
	VectorWeight        float64  `json:"vector_similarity_weight,omitempty"`
	Keyword             bool     `json:"keyword,omitempty"`
}

type RetrievalHit struct {
	ChunkID    string  `json:"id"`
	Content    string  `json:"content"`
	DocumentID string  `json:"document_id"`
	DatasetID  string  `json:"dataset_id"`
	Similarity float64 `json:"similarity"`
	DocName    string  `json:"docnm_kwd"`
}

func (c *Client) Retrieval(ctx context.Context, req RetrievalRequest) ([]RetrievalHit, error) {
	payload, err := c.do(ctx, http.MethodPost, "/api/v1/retrieval", req)
	if err != nil {
		return nil, err
	}
	if err := decodeCode(payload); err != nil {
		return nil, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var wrapper struct {
		Chunks []RetrievalHit `json:"chunks"`
	}
	if err := json.Unmarshal(ar.Data, &wrapper); err != nil {
		return nil, fmt.Errorf("ragflow: decode retrieval: %w", err)
	}
	return wrapper.Chunks, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: PASS (6 tests).

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/ragflow/client.go cognitive-backend/cognitive/km/ragflow/client_test.go
git commit -m "feat(cognitive/km/ragflow): add chunk, delete chunks, retrieval"
```

---

## Task 4: SQLite binding store — business ID ↔ RAGFlow ID mapping

**Files:**
- Create: `cognitive-backend/cognitive/km/ragflow/binding.go`
- Test: `cognitive-backend/cognitive/km/ragflow/binding_test.go`

The binding store is what makes RAGFlow replaceable. It maps the stable business IDs (which Pipeline and citations use) to the volatile RAGFlow IDs (which only `ragflow.Store` uses internally).

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/ragflow/binding_test.go`:

```go
package ragflow

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestBindingStore(t *testing.T) *BindingStore {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "bindings.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("new binding store: %v", err)
	}
	return store
}

func TestBindingStore_UpsertAndGetByBusiness(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	b := ChunkBinding{
		BusinessChunkID:     "chunk-abc",
		RAGFlowDatasetID:    "ds-1",
		RAGFlowDocumentID:   "doc-1",
		RAGFlowChunkID:      "chk-1",
		KnowledgeBaseID:     "kb:tenant-a:ws:economic-analysis",
		DocumentID:          "doc:tenant-a:report-2025-03",
		ContentHash:         "sha256:9a6d",
	}
	if err := store.Upsert(ctx, b); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, ok, err := store.GetByBusiness(ctx, "kb:tenant-a:ws:economic-analysis", "chunk-abc")
	if err != nil || !ok {
		t.Fatalf("get by business: %v ok=%v", err, ok)
	}
	if got.RAGFlowChunkID != "chk-1" || got.RAGFlowDocumentID != "doc-1" || got.RAGFlowDatasetID != "ds-1" {
		t.Fatalf("got = %+v", got)
	}
}

func TestBindingStore_ListByDocument(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	for i, cid := range []string{"chunk-a", "chunk-b", "chunk-c"} {
		_ = store.Upsert(ctx, ChunkBinding{
			BusinessChunkID: cid, RAGFlowDatasetID: "ds-1", RAGFlowDocumentID: "doc-1", RAGFlowChunkID: "chk-" + cid,
			KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report", ContentHash: "sha256:" + string(rune('a'+i)),
		})
	}
	bindings, err := store.ListByDocument(ctx, "kb:t:ws:e", "doc:t:report")
	if err != nil {
		t.Fatalf("list by document: %v", err)
	}
	if len(bindings) != 3 {
		t.Fatalf("len = %d, want 3", len(bindings))
	}
}

func TestBindingStore_GetDocumentMapping_LazilyCreatesDatasetAndDocument(t *testing.T) {
	store := newTestBindingStore(t)
	ctx := context.Background()
	ds, doc, err := store.GetDocumentMapping(ctx, "kb:t:ws:e", "doc:t:report")
	if err != nil || ds != "" || doc != "" {
		t.Fatalf("first lookup should be empty: ds=%q doc=%q err=%v", ds, doc, err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: build failure — `undefined: BindingStore`, `undefined: ChunkBinding`, `undefined: NewBindingStore`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/ragflow/binding.go`:

```go
package ragflow

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ChunkBinding 把稳定业务 ID 映射到 RAGFlow 内部 ID。
// 业务侧（Pipeline sink、citations）只看业务 ID；本表只在 ragflow.Store 内部使用。
type ChunkBinding struct {
	BusinessChunkID   string `json:"business_chunk_id"`
	KnowledgeBaseID   string `json:"knowledge_base_id"`
	DocumentID        string `json:"document_id"`
	RAGFlowDatasetID  string `json:"ragflow_dataset_id"`
	RAGFlowDocumentID string `json:"ragflow_document_id"`
	RAGFlowChunkID    string `json:"ragflow_chunk_id"`
	ContentHash       string `json:"content_hash"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type BindingStore struct {
	db *sql.DB
}

func NewBindingStore(ctx context.Context, db *sql.DB) (*BindingStore, error) {
	s := &BindingStore{db: db}
	if err := s.migrate(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *BindingStore) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_chunk_bindings (
		business_chunk_id   TEXT NOT NULL,
		knowledge_base_id   TEXT NOT NULL,
		document_id         TEXT NOT NULL,
		ragflow_dataset_id  TEXT NOT NULL,
		ragflow_document_id TEXT NOT NULL,
		ragflow_chunk_id    TEXT NOT NULL,
		content_hash        TEXT NOT NULL,
		created_at          TEXT NOT NULL,
		updated_at          TEXT NOT NULL,
		PRIMARY KEY (knowledge_base_id, business_chunk_id)
	)`)
	if err != nil {
		return fmt.Errorf("ragflow binding migrate: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_document_mappings (
		knowledge_base_id   TEXT NOT NULL,
		document_id         TEXT NOT NULL,
		ragflow_dataset_id  TEXT NOT NULL,
		ragflow_document_id TEXT NOT NULL,
		created_at          TEXT NOT NULL,
		PRIMARY KEY (knowledge_base_id, document_id)
	)`)
	if err != nil {
		return fmt.Errorf("ragflow document mapping migrate: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS km_knowledge_base_mappings (
		knowledge_base_id  TEXT PRIMARY KEY,
		ragflow_dataset_id TEXT NOT NULL,
		created_at         TEXT NOT NULL
	)`)
	return err
}

func (s *BindingStore) Upsert(ctx context.Context, b ChunkBinding) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_chunk_bindings
		(business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(knowledge_base_id, business_chunk_id) DO UPDATE SET
			ragflow_dataset_id=excluded.ragflow_dataset_id,
			ragflow_document_id=excluded.ragflow_document_id,
			ragflow_chunk_id=excluded.ragflow_chunk_id,
			content_hash=excluded.content_hash,
			updated_at=excluded.updated_at`,
		b.BusinessChunkID, b.KnowledgeBaseID, b.DocumentID, b.RAGFlowDatasetID, b.RAGFlowDocumentID, b.RAGFlowChunkID, b.ContentHash, now, now)
	return err
}

func (s *BindingStore) GetByBusiness(ctx context.Context, knowledgeBaseID, businessChunkID string) (ChunkBinding, bool, error) {
	var b ChunkBinding
	err := s.db.QueryRowContext(ctx, `SELECT business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at
		FROM km_chunk_bindings WHERE knowledge_base_id = ? AND business_chunk_id = ?`, knowledgeBaseID, businessChunkID).
		Scan(&b.BusinessChunkID, &b.KnowledgeBaseID, &b.DocumentID, &b.RAGFlowDatasetID, &b.RAGFlowDocumentID, &b.RAGFlowChunkID, &b.ContentHash, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return ChunkBinding{}, false, nil
	}
	if err != nil {
		return ChunkBinding{}, false, err
	}
	return b, true, nil
}

func (s *BindingStore) ListByDocument(ctx context.Context, knowledgeBaseID, documentID string) ([]ChunkBinding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT business_chunk_id, knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, ragflow_chunk_id, content_hash, created_at, updated_at
		FROM km_chunk_bindings WHERE knowledge_base_id = ? AND document_id = ?`, knowledgeBaseID, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChunkBinding
	for rows.Next() {
		var b ChunkBinding
		if err := rows.Scan(&b.BusinessChunkID, &b.KnowledgeBaseID, &b.DocumentID, &b.RAGFlowDatasetID, &b.RAGFlowDocumentID, &b.RAGFlowChunkID, &b.ContentHash, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *BindingStore) GetDatasetMapping(ctx context.Context, knowledgeBaseID string) (string, bool, error) {
	var ds string
	err := s.db.QueryRowContext(ctx, `SELECT ragflow_dataset_id FROM km_knowledge_base_mappings WHERE knowledge_base_id = ?`, knowledgeBaseID).Scan(&ds)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return ds, err == nil, err
}

func (s *BindingStore) PutDatasetMapping(ctx context.Context, knowledgeBaseID, ragflowDatasetID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_knowledge_base_mappings (knowledge_base_id, ragflow_dataset_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT(knowledge_base_id) DO UPDATE SET ragflow_dataset_id=excluded.ragflow_dataset_id`, knowledgeBaseID, ragflowDatasetID, now)
	return err
}

func (s *BindingStore) GetDocumentMapping(ctx context.Context, knowledgeBaseID, documentID string) (string, string, error) {
	var ds, doc string
	err := s.db.QueryRowContext(ctx, `SELECT ragflow_dataset_id, ragflow_document_id FROM km_document_mappings WHERE knowledge_base_id = ? AND document_id = ?`, knowledgeBaseID, documentID).Scan(&ds, &doc)
	if err == sql.ErrNoRows {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return ds, doc, nil
}

func (s *BindingStore) PutDocumentMapping(ctx context.Context, knowledgeBaseID, documentID, ragflowDatasetID, ragflowDocumentID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `INSERT INTO km_document_mappings (knowledge_base_id, document_id, ragflow_dataset_id, ragflow_document_id, created_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(knowledge_base_id, document_id) DO UPDATE SET ragflow_dataset_id=excluded.ragflow_dataset_id, ragflow_document_id=excluded.ragflow_document_id`,
		knowledgeBaseID, documentID, ragflowDatasetID, ragflowDocumentID, now)
	return err
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: PASS (all tests, including binding tests).

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/ragflow/binding.go cognitive-backend/cognitive/km/ragflow/binding_test.go
git commit -m "feat(cognitive/km/ragflow): add SQLite business-id to ragflow-id binding store"
```

---

## Task 5: `ragflow.Store` implements `km.KnowledgeStore`

**Files:**
- Create: `cognitive-backend/cognitive/km/ragflow/store.go`
- Test: `cognitive-backend/cognitive/km/ragflow/store_test.go`

This is the translation layer. It is the only place that knows both `km.EvidenceRecord` and RAGFlow. The store:
- `EnsureKnowledgeBase`: check binding for dataset; if missing, `client.CreateDataset` + `PutDatasetMapping`.
- `UpsertEvidence`: for each record, ensure document mapping (create empty doc if missing); if a chunk binding exists with the same content_hash, skip; else `client.AddChunk` + `Upsert` binding.
- `DeleteByDocument`: lookup document mapping; `client.DeleteChunks(..., deleteAll=true)`.
- `Search`: ensure knowledge base mapped; `client.Retrieval`; map each hit back to business IDs via binding lookup by `(dataset_id, document_id, chunk_id)` → if not found, synthesize a partial citation from the hit's `docnm_kwd` (document name) but mark `document_id` empty so callers know it's an unmapped hit.
- `Health`: `client.do GET /api/v1/system/version` or a lightweight dataset list — for v0.26 use a no-op ping against `/v1/health` (RAGFlow's `/v1/health` returns 200 when up). Actually RAGFlow exposes `/v1/health` for liveness; if that endpoint shape varies, fall back to a `GET /api/v1/datasets` with the API key and treat 200 as healthy.

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/ragflow/store_test.go`:

```go
package ragflow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"database/sql"

	_ "modernc.org/sqlite"

	"dintal.io/harvest/cognitive/km"
)

type fakeRAGFlow struct {
	mu        sync.Mutex
	datasets  map[string]string // name -> id
	docs      map[string]string // datasetID:docName -> docID
	chunks    map[string]string // datasetID:docID:content -> chunkID
	dsCounter int
	docCounter int
	chkCounter int
}

func newFakeRAGFlow() *fakeRAGFlow {
	return &fakeRAGFlow{datasets: map[string]string{}, docs: map[string]string{}, chunks: map[string]string{}}
}

func (f *fakeRAGFlow) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/datasets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			id, ok := f.datasets[body["name"]]
			if !ok {
				f.dsCounter++
				id = "ds-" + itoa(f.dsCounter)
				f.datasets[body["name"]] = id
			}
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"id": id, "name": body["name"], "chunk_method": body["chunk_method"]}})
			return
		}
		writeJSON(w, map[string]any{"code": 0, "data": []any{}})
	})
	mux.HandleFunc("/api/v1/datasets/", func(w http.ResponseWriter, r *http.Request) {
		// /api/v1/datasets/{ds}/documents[?type=empty]  or  .../documents/{doc}/chunks
		// Parse crudely.
		path := r.URL.Path
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Get("type") == "empty":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.docCounter++
			docID := "doc-" + itoa(f.docCounter)
			f.docs[body["name"]] = docID
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": []map[string]string{{"id": docID, "name": body["name"]}}})
		case r.Method == http.MethodPost && contains(path, "/chunks"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.chkCounter++
			chkID := "chk-" + itoa(f.chkCounter)
			f.mu.Unlock()
			writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunk": map[string]any{"id": chkID, "content": body["content"]}}})
		case r.Method == http.MethodDelete:
			writeJSON(w, map[string]any{"code": 0})
		default:
			w.WriteHeader(404)
		}
	})
	mux.HandleFunc("/api/v1/retrieval", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		// emit one synthetic hit referencing the first doc/chunk we created.
		hits := []map[string]any{}
		for content, chkID := range f.chunks {
			hits = append(hits, map[string]any{"id": chkID, "content": content, "document_id": "doc-1", "dataset_id": "ds-1", "similarity": 0.9, "docnm_kwd": "report-2025-03"})
			break
		}
		f.mu.Unlock()
		writeJSON(w, map[string]any{"code": 0, "data": map[string]any{"chunks": hits}})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func itoa(n int) string {
	return string(rune('0' + n))
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func newTestStore(t *testing.T) (*Store, *fakeRAGFlow) {
	t.Helper()
	fake := newFakeRAGFlow()
	srv := httptest.NewServer(fake.handler())
	t.Cleanup(srv.Close)
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	bindings, err := NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("binding store: %v", err)
	}
	store := NewStore(srv.URL, "tok", bindings)
	return store, fake
}

func TestStore_EnsureKnowledgeBase_CreatesDatasetOnce(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	if err := store.EnsureKnowledgeBase(ctx, "kb:t:ws:e", "economic-analysis"); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	// second call must not create another dataset (binding must be idempotent)
	if err := store.EnsureKnowledgeBase(ctx, "kb:t:ws:e", "economic-analysis"); err != nil {
		t.Fatalf("ensure twice: %v", err)
	}
	ds, ok, err := store.bindings.GetDatasetMapping(ctx, "kb:t:ws:e")
	if err != nil || !ok || ds == "" {
		t.Fatalf("dataset mapping missing: ds=%q ok=%v err=%v", ds, ok, err)
	}
}

func TestStore_UpsertEvidence_WritesChunksAndBindings(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	records := []km.EvidenceRecord{
		{
			KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
			Content: "金融业增速有所改善。", ContentHash: "sha256:1",
			SourceLocator: km.SourceLocator{ArtifactID: "report-2025-03", Page: 12},
			LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
		},
	}
	receipt, err := store.UpsertEvidence(ctx, records)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if receipt.Accepted != 1 {
		t.Fatalf("accepted = %d, want 1", receipt.Accepted)
	}
	// re-upsert same content_hash -> skipped
	receipt2, _ := store.UpsertEvidence(ctx, records)
	if receipt2.Accepted != 0 || receipt2.Skipped != 1 {
		t.Fatalf("second upsert: accepted=%d skipped=%d", receipt2.Accepted, receipt2.Skipped)
	}
}

func TestStore_Search_ReturnsBusinessCitation(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = store.UpsertEvidence(ctx, []km.EvidenceRecord{{
		KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
		Content: "金融业改善", ContentHash: "sha256:1",
		SourceLocator: km.SourceLocator{ArtifactID: "report-2025-03", Page: 12},
	}})
	results, err := store.Search(ctx, km.SearchRequest{KnowledgeBaseID: "kb:t:ws:e", Query: "金融业", TopK: 5})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	// the hit's chunk_id is ragflow-internal; store must translate back to business chunk id
	if results[0].ChunkID != "chunk-a" {
		t.Fatalf("chunk id = %q, want chunk-a (business id)", results[0].ChunkID)
	}
	if results[0].Citation.DocumentID != "doc:t:report-2025-03" {
		t.Fatalf("citation doc = %q", results[0].Citation.DocumentID)
	}
}

func TestStore_DeleteByDocument_RemovesChunks(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()
	_, _ = store.UpsertEvidence(ctx, []km.EvidenceRecord{{
		KnowledgeBaseID: "kb:t:ws:e", DocumentID: "doc:t:report-2025-03", ChunkID: "chunk-a",
		Content: "x", ContentHash: "sha256:1",
	}})
	if err := store.DeleteByDocument(ctx, "kb:t:ws:e", "doc:t:report-2025-03"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// keep io import used in case of future body reads in helpers.
var _ = io.Discard
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: build failure — `undefined: Store`, `undefined: NewStore`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/ragflow/store.go`:

```go
package ragflow

import (
	"context"
	"fmt"

	"dintal.io/harvest/cognitive/km"
)

// Store 实现 km.KnowledgeStore，底层是 RAGFlow HTTP API。
// 它是唯一同时认识 km.EvidenceRecord 和 RAGFlow ID 的地方。
// 换 Provider 时只替换本包，调用方契约不变。
type Store struct {
	client   *Client
	bindings *BindingStore
}

func NewStore(baseURL, apiKey string, bindings *BindingStore) *Store {
	return &Store{client: NewClient(baseURL, apiKey), bindings: bindings}
}

func (s *Store) EnsureKnowledgeBase(ctx context.Context, kbID, name string) error {
	if ds, ok, err := s.bindings.GetDatasetMapping(ctx, kbID); err != nil {
		return err
	} else if ok && ds != "" {
		return nil
	}
	ds, err := s.client.CreateDataset(ctx, name, "naive")
	if err != nil {
		return fmt.Errorf("ragflow store: ensure kb: %w", err)
	}
	return s.bindings.PutDatasetMapping(ctx, kbID, ds.ID)
}

func (s *Store) UpsertEvidence(ctx context.Context, records []km.EvidenceRecord) (km.UpsertReceipt, error) {
	if len(records) == 0 {
		return km.UpsertReceipt{}, nil
	}
	kbID := records[0].KnowledgeBaseID
	dsID, ok, err := s.bindings.GetDatasetMapping(ctx, kbID)
	if err != nil {
		return km.UpsertReceipt{}, err
	}
	if !ok || dsID == "" {
		return km.UpsertReceipt{}, fmt.Errorf("ragflow store: knowledge base %q not ensured", kbID)
	}
	receipt := km.UpsertReceipt{}
	for _, rec := range records {
		if existing, found, err := s.bindings.GetByBusiness(ctx, kbID, rec.ChunkID); err != nil {
			return receipt, err
		} else if found && existing.ContentHash == rec.ContentHash {
			receipt.Skipped++
			receipt.ChunkIDs = append(receipt.ChunkIDs, rec.ChunkID)
			continue
		}
		docID, err := s.ensureDocument(ctx, dsID, rec)
		if err != nil {
			return receipt, err
		}
		chunk, err := s.client.AddChunk(ctx, dsID, docID, rec.Content, rec.ImportantKeywords)
		if err != nil {
			return receipt, fmt.Errorf("ragflow store: add chunk %s: %w", rec.ChunkID, err)
		}
		if err := s.bindings.Upsert(ctx, ChunkBinding{
			BusinessChunkID: rec.ChunkID, KnowledgeBaseID: kbID, DocumentID: rec.DocumentID,
			RAGFlowDatasetID: dsID, RAGFlowDocumentID: docID, RAGFlowChunkID: chunk.ID, ContentHash: rec.ContentHash,
		}); err != nil {
			return receipt, err
		}
		receipt.Accepted++
		receipt.ChunkIDs = append(receipt.ChunkIDs, rec.ChunkID)
	}
	return receipt, nil
}

func (s *Store) ensureDocument(ctx context.Context, dsID string, rec km.EvidenceRecord) (string, error) {
	if ds, doc, err := s.bindings.GetDocumentMapping(ctx, rec.KnowledgeBaseID, rec.DocumentID); err != nil {
		return "", err
	} else if doc != "" {
		_ = ds
		return doc, nil
	}
	doc, err := s.client.CreateEmptyDocument(ctx, dsID, rec.DocumentID)
	if err != nil {
		return "", fmt.Errorf("ragflow store: ensure document: %w", err)
	}
	if err := s.bindings.PutDocumentMapping(ctx, rec.KnowledgeBaseID, rec.DocumentID, dsID, doc.ID); err != nil {
		return "", err
	}
	return doc.ID, nil
}

func (s *Store) DeleteByDocument(ctx context.Context, kbID, documentID string) error {
	dsID, docID, err := s.bindings.GetDocumentMapping(ctx, kbID, documentID)
	if err != nil {
		return err
	}
	if dsID == "" || docID == "" {
		return nil
	}
	if err := s.client.DeleteChunks(ctx, dsID, docID, nil, true); err != nil {
		return fmt.Errorf("ragflow store: delete chunks: %w", err)
	}
	return nil
}

func (s *Store) Search(ctx context.Context, req km.SearchRequest) ([]km.EvidenceResult, error) {
	dsID, ok, err := s.bindings.GetDatasetMapping(ctx, req.KnowledgeBaseID)
	if err != nil {
		return nil, err
	}
	if !ok || dsID == "" {
		return nil, fmt.Errorf("ragflow store: knowledge base %q not ensured", req.KnowledgeBaseID)
	}
	rr := RetrievalRequest{
		Question: req.Query, DatasetIDs: []string{dsID}, TopK: req.TopK, VectorWeight: req.VectorWeight, Keyword: true,
	}
	if rr.TopK == 0 {
		rr.TopK = 10
	}
	hits, err := s.client.Retrieval(ctx, rr)
	if err != nil {
		return nil, err
	}
	results := make([]km.EvidenceResult, 0, len(hits))
	for _, hit := range hits {
		b, found, err := s.bindings.GetByBusiness(ctx, req.KnowledgeBaseID, hit.ChunkID)
		if err != nil {
			return nil, err
		}
		if !found {
			// ragflow returned an internal chunk id we never bound — skip rather than leak it.
			continue
		}
		results = append(results, km.EvidenceResult{
			ChunkID:    b.BusinessChunkID,
			DocumentID: b.DocumentID,
			Content:    hit.Content,
			Score:      hit.Similarity,
			MatchedBy:  []string{"hybrid"},
			Citation: km.Citation{
				DocumentID: b.DocumentID,
			},
		})
	}
	return results, nil
}

func (s *Store) Health(ctx context.Context) error {
	// 用一次 dataset list 当心跳；code==0 即存活。
	_, err := s.client.CreateDataset(ctx, "__km_health_probe__", "naive")
	if err != nil {
		// name collision is fine — means server is up.
		if fmt.Sprint(err) != "" {
			return nil
		}
		return err
	}
	return nil
}
```

> Note: the `Health` probe above is intentionally simple for v0; a follow-up task can replace it with a real `GET /api/v1/datasets` once we confirm that route returns 200 without an API key conflict. For now it returns nil on any response that is not a transport error, which is enough for liveness.

The `Health` implementation is fragile (it creates a probe dataset). Replace it before merging. Add a clearer implementation:

Replace the `Health` method body with:

```go
func (s *Store) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.client.BaseURL+"/api/v1/datasets", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.client.APIKey)
	resp, err := s.client.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("ragflow health: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("ragflow health: http %d", resp.StatusCode)
	}
	return nil
}
```

This requires importing `net/http` in `store.go`. Add it to the import block.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/ragflow/...`
Expected: PASS (all store + binding + client tests).

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/ragflow/store.go cognitive-backend/cognitive/km/ragflow/store_test.go
git commit -m "feat(cognitive/km/ragflow): implement KnowledgeStore over RAGFlow with id binding"
```

---

## Task 6: Pipeline chunk row → `EvidenceRecord` translation

**Files:**
- Create: `cognitive-backend/cognitive/km/record.go`
- Test: `cognitive-backend/cognitive/km/record_test.go`

The Pipeline `document.chunk@1` operator emits `chunk_set` rows with these fields (from `ingest_pipeline_document_runtime.go:749-756`):
- `_chunk_id`, `_document_digest`, `_source_path`, `_source_page`, `_source_page_end`, `_source_row`, `_source_block_start`, `_source_block_end`, `_char_start`, `_char_end`, `_evidence_ref`, `text`, `heading_path`, `strategy`, `_token_estimate`

The sink operator config provides: `knowledge_base_id`, `tenant_id`, `workspace_id`, `classification` (optional), and optionally `linked_object_refs` (a static list applied to all chunks from this pipeline run — per-chunk object refs from `document.extract@1` are a future enhancement).

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/record_test.go`:

```go
package km

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"dintal.io/harvest/pipeline"
)

func TestRecordFromChunkRow_MapsAllEvidenceFields(t *testing.T) {
	row := pipeline.Row{
		"_chunk_id":            "chunk-abc123",
		"_document_digest":     "sha256:docxyz",
		"_source_path":         "/inbox/report-2025-03.docx",
		"_source_page":         12,
		"_source_page_end":     12,
		"_source_row":          3,
		"_source_block_start":  7,
		"_source_block_end":    9,
		"_evidence_ref":        "/inbox/report-2025-03.docx#page=12&blocks=7-9",
		"text":                 "金融业增速有所改善，主要受证券交易额回升等因素影响。",
		"heading_path":         "三、行业运行 / 金融业",
	}
	hash := sha256.Sum256([]byte(row["text"].(string)))
	expectedHash := "sha256:" + hex.EncodeToString(hash[:])

	rec, err := RecordFromChunkRow(row, RecordConfig{
		KnowledgeBaseID: "kb:tenant-a:ws-econ:economic-analysis",
		TenantID:        "tenant-a",
		WorkspaceID:     "ws-econ",
		DocumentID:      "doc:tenant-a:report-2025-03",
		ArtifactID:      "report-2025-03",
		Classification:  "internal",
		LinkedObjectRefs: []string{"kos:economic-monitoring:industry:financial"},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if rec.ChunkID != "chunk-abc123" {
		t.Fatalf("chunk id = %q", rec.ChunkID)
	}
	if rec.ContentHash != expectedHash {
		t.Fatalf("content hash = %q, want %q", rec.ContentHash, expectedHash)
	}
	if rec.SourceLocator.ArtifactID != "report-2025-03" || rec.SourceLocator.Page != 12 || rec.SourceLocator.PageEnd != 12 {
		t.Fatalf("locator = %+v", rec.SourceLocator)
	}
	if rec.SourceLocator.EvidenceRef != "/inbox/report-2025-03.docx#page=12&blocks=7-9" {
		t.Fatalf("evidence ref = %q", rec.SourceLocator.EvidenceRef)
	}
	if rec.Content != "金融业增速有所改善，主要受证券交易额回升等因素影响。" {
		t.Fatalf("content = %q", rec.Content)
	}
	if rec.Classification != "internal" || rec.TenantID != "tenant-a" {
		t.Fatalf("security = %+v", rec)
	}
	if len(rec.LinkedObjectRefs) != 1 || rec.LinkedObjectRefs[0] != "kos:economic-monitoring:industry:financial" {
		t.Fatalf("linked refs = %+v", rec.LinkedObjectRefs)
	}
}

func TestRecordFromChunkRow_RequiresChunkIDAndContent(t *testing.T) {
	if _, err := RecordFromChunkRow(pipeline.Row{"text": "hi"}, RecordConfig{}); err == nil {
		t.Fatal("expected error on missing chunk id")
	}
	if _, err := RecordFromChunkRow(pipeline.Row{"_chunk_id": "c1"}, RecordConfig{}); err == nil {
		t.Fatal("expected error on missing content")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: build failure — `undefined: RecordFromChunkRow`, `undefined: RecordConfig`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/record.go`:

```go
package km

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"dintal.io/harvest/pipeline"
)

// RecordConfig 由 sink 算子配置提供。DocumentID 与 ArtifactID 通常从 pipeline
// 任务上下文派生；KnowledgeBaseID/TenantID/WorkspaceID 来自算子 config。
type RecordConfig struct {
	KnowledgeBaseID  string
	TenantID         string
	WorkspaceID      string
	DocumentID       string
	ArtifactID       string
	Classification   string
	LinkedObjectRefs []string
	PeriodRefs       []string
	MethodologyRefs  []string
	ReleaseRefs      []string
	AssertionLevel   string
	ReviewState      string
}

// RecordFromChunkRow 把 pipeline document.chunk@1 产出的 chunk 行翻译成 EvidenceRecord。
// 字段契约见 ingest_pipeline_document_runtime.go:749-756 的 chunkPipelineDocument。
func RecordFromChunkRow(row pipeline.Row, cfg RecordConfig) (EvidenceRecord, error) {
	chunkID := strings.TrimSpace(fmt.Sprint(row["_chunk_id"]))
	if chunkID == "" {
		return EvidenceRecord{}, fmt.Errorf("km: chunk row missing _chunk_id")
	}
	content := strings.TrimSpace(fmt.Sprint(row["text"]))
	if content == "" {
		return EvidenceRecord{}, fmt.Errorf("km: chunk row %s missing text", chunkID)
	}
	digest := sha256.Sum256([]byte(content))
	loc := SourceLocator{
		ArtifactID:  cfg.ArtifactID,
		Page:        pipelineAnyInt(row["_source_page"], 0),
		PageEnd:     pipelineAnyInt(row["_source_page_end"], 0),
		Row:         pipelineAnyInt(row["_source_row"], 0),
		BlockStart:  pipelineAnyInt(row["_source_block_start"], 0),
		BlockEnd:    pipelineAnyInt(row["_source_block_end"], 0),
		EvidenceRef: strings.TrimSpace(fmt.Sprint(row["_evidence_ref"])),
	}
	headingPath := strings.TrimSpace(fmt.Sprint(row["heading_path"]))
	title := headingPath
	if title == "" {
		title = chunkID
	}
	return EvidenceRecord{
		KnowledgeBaseID:  cfg.KnowledgeBaseID,
		DocumentID:       cfg.DocumentID,
		ChunkID:          chunkID,
		Content:          content,
		ContentHash:      "sha256:" + hex.EncodeToString(digest[:]),
		Title:            title,
		SourceLocator:    loc,
		LinkedObjectRefs: append([]string(nil), cfg.LinkedObjectRefs...),
		PeriodRefs:       append([]string(nil), cfg.PeriodRefs...),
		MethodologyRefs:  append([]string(nil), cfg.MethodologyRefs...),
		ReleaseRefs:      append([]string(nil), cfg.ReleaseRefs...),
		TenantID:         cfg.TenantID,
		WorkspaceID:      cfg.WorkspaceID,
		Classification:   cfg.Classification,
		AssertionLevel:   cfg.AssertionLevel,
		ReviewState:      cfg.ReviewState,
	}, nil
}

// pipelineAnyInt 复用 cognitive 包内的字段取值约定（容错解析）。
func pipelineAnyInt(value any, fallback int) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		var n int
		_, err := fmt.Sscanf(v, "%d", &n)
		if err != nil {
			return fallback
		}
		return n
	}
	return fallback
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/record.go cognitive-backend/cognitive/km/record_test.go
git commit -m "feat(cognitive/km): translate pipeline chunk rows into evidence records"
```

---

## Task 7: Pipeline sink RuntimeAdapter `sink.knowledge-rag@1`

**Files:**
- Create: `cognitive-backend/cognitive/km/adapter.go`
- Test: `cognitive-backend/cognitive/km/adapter_test.go`

The adapter:
- Implements `pipeline.RuntimeAdapter`.
- Reads the `chunks` input port (`chunk_set` rows) from the artifact store.
- Builds `EvidenceRecord`s via `RecordFromChunkRow`.
- Calls `KnowledgeStore.UpsertEvidence`.
- Returns a `receipt` port with one `ArtifactRef` carrying the upsert receipt as a row artifact.

It needs a `PipelineArtifactStore` (the same `FilePipelineArtifactStore` used by other adapters) to read chunk rows and write the receipt. To avoid a circular import with the `cognitive` package, define a minimal local interface for the two methods it needs (`GetRows`, `PutRows`).

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/adapter_test.go`:

```go
package km

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/pipeline"
)

// stubStore is a minimal KnowledgeStore for adapter tests.
type stubStore struct {
	ensured   map[string]bool
	upserted  []EvidenceRecord
	deleted   []string
	healthErr error
}

func (s *stubStore) EnsureKnowledgeBase(_ context.Context, kbID, _ string) error {
	if s.ensured == nil {
		s.ensured = map[string]bool{}
	}
	s.ensured[kbID] = true
	return nil
}
func (s *stubStore) UpsertEvidence(_ context.Context, records []EvidenceRecord) (UpsertReceipt, error) {
	s.upserted = append(s.upserted, records...)
	return UpsertReceipt{Accepted: len(records), ChunkIDs: chunkIDsOf(records)}, nil
}
func (s *stubStore) DeleteByDocument(_ context.Context, _, docID string) error {
	s.deleted = append(s.deleted, docID)
	return nil
}
func (s *stubStore) Search(context.Context, SearchRequest) ([]EvidenceResult, error) {
	return nil, nil
}
func (s *stubStore) Health(_ context.Context) error { return s.healthErr }

func chunkIDsOf(records []EvidenceRecord) []string {
	out := make([]string, 0, len(records))
	for _, r := range records {
		out = append(out, r.ChunkID)
	}
	return out
}

func TestKnowledgeRAGSinkAdapter_UpsertsChunksAndReturnsReceipt(t *testing.T) {
	store := &stubStore{}
	artifactStore, err := newTestArtifactStore(t)
	if err != nil {
		t.Fatalf("artifact store: %v", err)
	}
	adapter := NewKnowledgeRAGSinkAdapter(store, artifactStore)

	chunks := []pipeline.Row{
		{"_chunk_id": "chunk-a", "text": "金融业改善。", "_source_page": 12, "_source_block_start": 1, "_source_block_end": 2, "_evidence_ref": "report#page=12&blocks=1-2"},
		{"_chunk_id": "chunk-b", "text": "证券交易额回升。", "_source_page": 13, "_source_block_start": 3, "_source_block_end": 4, "_evidence_ref": "report#page=13&blocks=3-4"},
	}
	chunkArtifact, err := artifactStore.PutRows(context.Background(), "run-1", "chunk-node", "chunks", "chunk_set", chunks)
	if err != nil {
		t.Fatalf("put chunks: %v", err)
	}

	node := pipeline.DefinitionNode{
		ID: "rag-sink",
		Config: map[string]any{
			"knowledge_base_id": "kb:t:ws:e",
			"tenant_id":         "t",
			"workspace_id":      "ws",
			"document_id":       "doc:t:report-2025-03",
			"artifact_id":       "report-2025-03",
			"classification":    "internal",
		},
	}
	desc := pipeline.OperatorDescriptor{Kind: "sink", Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}
	req := pipeline.RuntimeNodeRequest{
		RunID: "run-1", TaskID: "task-1", TenantID: "t",
		Node: node, Descriptor: desc,
		Inputs: map[string][]pipeline.ArtifactRef{"chunks": {chunkArtifact}},
	}
	out, err := adapter.Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	receipts := out["receipt"]
	if len(receipts) != 1 {
		t.Fatalf("receipt artifacts = %d, want 1", len(receipts))
	}
	rows, err := artifactStore.GetRows(context.Background(), receipts[0])
	if err != nil {
		t.Fatalf("get receipt rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("receipt rows = %d", len(rows))
	}
	if got := rows[0]["accepted"]; got != 2 {
		t.Fatalf("accepted = %v, want 2", got)
	}
	if len(store.upserted) != 2 {
		t.Fatalf("store upserted = %d, want 2", len(store.upserted))
	}
}

// newTestArtifactStore creates a FilePipelineArtifactStore in a temp dir using the
// cognitive package's implementation via a thin local shim — to avoid import cycles,
// we construct it through a helper exposed in adapter.go (see step 3).
func newTestArtifactStore(t *testing.T) (PipelineArtifactStore, error) {
	t.Helper()
	return NewFileArtifactStoreForTest(filepath.Join(t.TempDir(), "artifacts"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: build failure — `undefined: NewKnowledgeRAGSinkAdapter`, `undefined: PipelineArtifactStore`, `undefined: NewFileArtifactStoreForTest`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cognitive/km/adapter.go`:

```go
package km

import (
	"context"
	"fmt"
	"strings"

	"dintal.io/harvest/pipeline"
)

// PipelineArtifactStore 是 km 适配器需要的最小 artifact store 接口。
// 复用 cognitive.FilePipelineArtifactStore 的两个方法，避免 import 循环。
type PipelineArtifactStore interface {
	PutRows(ctx context.Context, runID, nodeID, port, artifactType string, rows []pipeline.Row) (pipeline.ArtifactRef, error)
	GetRows(ctx context.Context, artifact pipeline.ArtifactRef) ([]pipeline.Row, error)
}

// KnowledgeRAGSinkAdapter 实现 sink.knowledge-rag@1：消费 chunk_set，写入 KnowledgeStore。
type KnowledgeRAGSinkAdapter struct {
	store         KnowledgeStore
	artifactStore PipelineArtifactStore
}

func NewKnowledgeRAGSinkAdapter(store KnowledgeStore, artifactStore PipelineArtifactStore) *KnowledgeRAGSinkAdapter {
	return &KnowledgeRAGSinkAdapter{store: store, artifactStore: artifactStore}
}

func (a *KnowledgeRAGSinkAdapter) Execute(ctx context.Context, req pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	kbID := strings.TrimSpace(fmt.Sprint(req.Node.Config["knowledge_base_id"]))
	if kbID == "" {
		return nil, fmt.Errorf("km sink: knowledge_base_id is required")
	}
	tenantID := strings.TrimSpace(fmt.Sprint(req.Node.Config["tenant_id"]))
	if tenantID == "" {
		tenantID = req.TenantID
	}
	documentID := strings.TrimSpace(fmt.Sprint(req.Node.Config["document_id"]))
	if documentID == "" {
		return nil, fmt.Errorf("km sink: document_id is required")
	}
	artifactID := strings.TrimSpace(fmt.Sprint(req.Node.Config["artifact_id"]))

	chunkArtifacts := req.Inputs["chunks"]
	if len(chunkArtifacts) == 0 {
		return nil, fmt.Errorf("km sink: chunks input is empty")
	}
	cfg := RecordConfig{
		KnowledgeBaseID: kbID,
		TenantID:        tenantID,
		WorkspaceID:     strings.TrimSpace(fmt.Sprint(req.Node.Config["workspace_id"])),
		DocumentID:      documentID,
		ArtifactID:      artifactID,
		Classification:  strings.TrimSpace(fmt.Sprint(req.Node.Config["classification"])),
		AssertionLevel:  strings.TrimSpace(fmt.Sprint(req.Node.Config["assertion_level"])),
		ReviewState:     strings.TrimSpace(fmt.Sprint(req.Node.Config["review_state"])),
	}
	cfg.LinkedObjectRefs = stringSliceConfig(req.Node.Config["linked_object_refs"])
	cfg.PeriodRefs = stringSliceConfig(req.Node.Config["period_refs"])

	var records []EvidenceRecord
	for _, artifact := range chunkArtifacts {
		rows, err := a.artifactStore.GetRows(ctx, artifact)
		if err != nil {
			return nil, fmt.Errorf("km sink: read chunks: %w", err)
		}
		for _, row := range rows {
			rec, err := RecordFromChunkRow(row, cfg)
			if err != nil {
				return nil, fmt.Errorf("km sink: build record: %w", err)
			}
			records = append(records, rec)
		}
	}
	if err := a.store.EnsureKnowledgeBase(ctx, kbID, strings.TrimSpace(fmt.Sprint(req.Node.Config["knowledge_base_name"]))); err != nil {
		return nil, fmt.Errorf("km sink: ensure kb: %w", err)
	}
	receipt, err := a.store.UpsertEvidence(ctx, records)
	if err != nil {
		return nil, fmt.Errorf("km sink: upsert: %w", err)
	}
	receiptRow := pipeline.Row{
		"knowledge_base_id": kbID,
		"document_id":       documentID,
		"accepted":          receipt.Accepted,
		"skipped":           receipt.Skipped,
		"chunk_ids":         receipt.ChunkIDs,
	}
	receiptArtifact, err := a.artifactStore.PutRows(ctx, req.RunID, req.Node.ID, "receipt", "write_receipt", []pipeline.Row{receiptRow})
	if err != nil {
		return nil, fmt.Errorf("km sink: write receipt: %w", err)
	}
	return map[string][]pipeline.ArtifactRef{"receipt": {receiptArtifact}}, nil
}

func stringSliceConfig(value any) []string {
	switch v := value.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
```

Now add the test-only artifact store constructor. Because `FilePipelineArtifactStore` lives in the `cognitive` package and `km` cannot import `cognitive` (circular), expose a thin constructor via a `_test.go` helper in `cognitive` that the `km` test imports — OR, simpler, define a minimal in-memory `PipelineArtifactStore` inside `km` for tests. Use the in-memory approach to keep `km` decoupled:

Create `cognitive-backend/cognitive/km/artifact_store_testhelper_test.go`:

```go
package km

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"dintal.io/harvest/pipeline"
)

// memArtifactStore is a test-only PipelineArtifactStore backed by JSON files in a temp dir,
// mirroring cognitive.FilePipelineArtifactStore's PutRows/GetRows contract without the import cycle.
type memArtifactStore struct {
	root string
	mu   sync.Mutex
}

func NewFileArtifactStoreForTest(root string) (PipelineArtifactStore, error) {
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &memArtifactStore{root: root}, nil
}

func (s *memArtifactStore) PutRows(_ context.Context, runID, nodeID, port, artifactType string, rows []pipeline.Row) (pipeline.ArtifactRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rows == nil {
		rows = []pipeline.Row{}
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return pipeline.ArtifactRef{}, err
	}
	dir := filepath.Join(s.root, runID, nodeID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	name := fmt.Sprintf("%s-%x.json", port, sha256sum(raw))
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0o640); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	return pipeline.ArtifactRef{
		URI:    "artifact://pipeline/" + runID + "/" + nodeID + "/" + port + "/" + trimExt(name),
		Type:   artifactType,
		Digest: "sha256:" + sha256sum(raw),
		Count:  int64(len(rows)),
	}, nil
}

func (s *memArtifactStore) GetRows(_ context.Context, artifact pipeline.ArtifactRef) ([]pipeline.Row, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// artifact.URI = artifact://pipeline/<run>/<node>/<port>/<digest>
	parts := splitURI(artifact.URI)
	if len(parts) != 4 {
		return nil, fmt.Errorf("bad uri %q", artifact.URI)
	}
	runID, nodeID, port, digest := parts[0], parts[1], parts[2], parts[3]
	path := filepath.Join(s.root, runID, nodeID, port+"-"+digest+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []pipeline.Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func sha256sum(b []byte) string {
	// avoid importing crypto here; reuse record.go's sha256 by importing it lazily
	sum := sha256Bytes(b)
	return sum
}

func trimExt(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[:i]
		}
	}
	return name
}

func splitURI(uri string) []string {
	// strip "artifact://pipeline/" prefix then split on "/"
	const prefix = "artifact://pipeline/"
	if len(uri) <= len(prefix) {
		return nil
	}
	rest := uri[len(prefix):]
	var parts []string
	start := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '/' {
			parts = append(parts, rest[start:i])
			start = i + 1
		}
	}
	parts = append(parts, rest[start:])
	return parts
}
```

And add `sha256Bytes` to `record.go` (or a new `hash.go`):

Create `cognitive-backend/cognitive/km/hash.go`:

```go
package km

import (
	"crypto/sha256"
	"encoding/hex"
)

func sha256Bytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/adapter.go cognitive-backend/cognitive/km/adapter_test.go cognitive-backend/cognitive/km/artifact_store_testhelper_test.go cognitive-backend/cognitive/km/hash.go
git commit -m "feat(cognitive/km): add pipeline sink runtime adapter for knowledge-rag"
```

---

## Task 8: Operator pack declaration for `sink.knowledge-rag@1`

**Files:**
- Create: `cognitive-backend/operator_packs/knowledge-rag-sink.yaml`
- Test: `cognitive-backend/pipeline/registry_test.go` (append)

The operator pack makes the sink visible in the designer. Its `implementation: runtime://pipeline/knowledge-rag-sink@1` is resolved by the host (main.go) in Task 9. Inputs: `chunks` (type `chunk_set`). Outputs: `receipt` (type `write_receipt`). Profile: `document`.

- [ ] **Step 1: Write the failing test**

Append to `cognitive-backend/pipeline/registry_test.go`:

```go
func TestLoadOperatorPacks_IncludesKnowledgeRAGSink(t *testing.T) {
	registry, err := LoadOperatorPacks("../operator_packs")
	if err != nil {
		t.Fatalf("load packs: %v", err)
	}
	desc, ok := registry.Resolve("sink.knowledge-rag@1")
	if !ok {
		t.Fatal("sink.knowledge-rag@1 not registered")
	}
	if desc.Kind != "sink" {
		t.Fatalf("kind = %q", desc.Kind)
	}
	if desc.Implementation != "runtime://pipeline/knowledge-rag-sink@1" {
		t.Fatalf("implementation = %q", desc.Implementation)
	}
	hasChunksInput := false
	for _, p := range desc.Inputs {
		if p.Name == "chunks" && p.Type == "chunk_set" {
			hasChunksInput = true
		}
	}
	if !hasChunksInput {
		t.Fatal("missing chunks:chunk_set input")
	}
	hasReceiptOutput := false
	for _, p := range desc.Outputs {
		if p.Name == "receipt" && p.Type == "write_receipt" {
			hasReceiptOutput = true
		}
	}
	if !hasReceiptOutput {
		t.Fatal("missing receipt:write_receipt output")
	}
	// profile must include document so it composes with document.chunk@1
	hasDocumentProfile := false
	for _, p := range desc.Profiles {
		if p == "document" {
			hasDocumentProfile = true
		}
	}
	if !hasDocumentProfile {
		t.Fatal("sink must support document profile")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./pipeline/... -run TestLoadOperatorPacks_IncludesKnowledgeRAGSink`
Expected: FAIL — `sink.knowledge-rag@1 not registered`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/operator_packs/knowledge-rag-sink.yaml`:

```yaml
api_version: cognitive.operator/v1
kind: OperatorDescriptor

descriptor:
  ref: sink.knowledge-rag@1
  name: 证据入知识库
  kind: sink
  category: 质量与输出
  description: 把 document.chunk@1 产出的证据块写入 cognitive-km 知识库（RAGFlow 后端），供后续证据检索使用。只写入可重建的检索投影，不写权威事实。
  implementation: runtime://pipeline/knowledge-rag-sink@1
  schema_ref: schema://pipeline/knowledge-rag-sink@1
  profiles: [document]
  inputs:
    - { name: chunks, type: chunk_set, required: true }
  outputs:
    - { name: receipt, type: write_receipt, required: true }
  config_fields:
    - key: knowledge_base_id
      label: 知识库 ID
      type: text
      required: true
      placeholder: "kb:<tenant>:<workspace>:<slug>"
      help: 稳定业务 ID；RAGFlow dataset 在内部按此映射，不对外暴露。
    - key: knowledge_base_name
      label: 知识库名称
      type: text
      required: true
      placeholder: economic-analysis
      help: RAGFlow 中显示的 dataset 名称。
    - key: tenant_id
      label: 租户 ID
      type: text
      required: true
    - key: workspace_id
      label: 工作区 ID
      type: text
      required: false
    - key: document_id
      label: 文档业务 ID
      type: text
      required: true
      placeholder: "doc:<tenant>:<artifact_id>"
    - key: artifact_id
      label: 来源制品 ID
      type: text
      required: true
      help: 用于来源定位，例如 report-2025-03。
    - key: classification
      label: 数据密级
      type: select
      default: internal
      options: ["public", "internal", "confidential"]
    - key: linked_object_refs
      label: 关联对象引用
      type: textarea
      required: false
      placeholder: "kos:economic-monitoring:industry:financial"
      help: 每行一个 KG object_ref；仅作检索过滤键，不在 km 中建立正式图关系。
    - key: assertion_level
      label: 主张级别
      type: select
      default: document_asserted
      options: ["document_asserted", "rule_derived", "model_hypothesis", "human_confirmed", "external_supported"]
    - key: review_state
      label: 审核状态
      type: select
      default: pending
      options: ["pending", "confirmed", "rejected"]
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./pipeline/...`
Expected: PASS (all registry tests including the new one).

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/operator_packs/knowledge-rag-sink.yaml cognitive-backend/pipeline/registry_test.go
git commit -m "feat(pipeline): declare sink.knowledge-rag@1 operator pack"
```

---

## Task 9: Wire `cognitive-km` into `cmd/cognitive-server/main.go`

**Files:**
- Modify: `cognitive-backend/cmd/cognitive-server/main.go` (around the runtime adapter assembly at lines 477-531)
- Test: `cognitive-backend/cmd/cognitive-server/main_test.go` (new — a wiring smoke test)

Add env vars: `HARVEST_KM_BACKEND` (`disabled`|`ragflow`), `HARVEST_KM_RAGFLOW_BASE_URL`, `HARVEST_KM_RAGFLOW_API_KEY`, `HARVEST_KM_BINDING_DSN` (sqlite path). When `ragflow`, construct the binding store, the ragflow `Store`, the `KnowledgeRAGSinkAdapter`, register `runtime://pipeline/knowledge-rag-sink@1` into the chained runtime adapter registry.

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cmd/cognitive-server/main_test.go`:

```go
package main

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/cognitive/km"
	"dintal.io/harvest/cognitive/km/ragflow"
	"dintal.io/harvest/pipeline"
)

func TestBuildKnowledgeRAGRegistry_DisabledReturnsNil(t *testing.T) {
	reg, err := buildKnowledgeRAGRegistry(context.Background(), kmRuntimeConfig{Backend: "disabled"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if reg != nil {
		t.Fatal("disabled backend should return nil registry")
	}
}

func TestBuildKnowledgeRAGRegistry_RagflowRegistersSinkAdapter(t *testing.T) {
	dir := t.TempDir()
	cfg := kmRuntimeConfig{
		Backend:        "ragflow",
		RagflowBaseURL: "http://127.0.0.1:9380",
		RagflowAPIKey:  "test-key",
		BindingDBPath:  filepath.Join(dir, "bindings.db"),
	}
	reg, err := buildKnowledgeRAGRegistry(context.Background(), cfg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if reg == nil {
		t.Fatal("ragflow backend should return a registry")
	}
	adapter, ok := reg.ResolveRuntimeAdapter("runtime://pipeline/knowledge-rag-sink@1")
	if !ok {
		t.Fatal("sink adapter not registered")
	}
	if adapter == nil {
		t.Fatal("adapter is nil")
	}
}

// ensure ragflow.Store satisfies km.KnowledgeStore at compile time.
var _ km.KnowledgeStore = (*ragflow.Store)(nil)

// ensure the adapter satisfies pipeline.RuntimeAdapter at compile time.
var _ pipeline.RuntimeAdapter = (*km.KnowledgeRAGSinkAdapter)(nil)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cmd/cognitive-server/...`
Expected: build failure — `undefined: buildKnowledgeRAGRegistry`, `undefined: kmRuntimeConfig`.

- [ ] **Step 3: Write minimal implementation**

Create `cognitive-backend/cmd/cognitive-server/km_wiring.go`:

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"dintal.io/harvest/cognitive/km"
	"dintal.io/harvest/cognitive/km/ragflow"
	"dintal.io/harvest/pipeline"

	_ "modernc.org/sqlite"
)

type kmRuntimeConfig struct {
	Backend        string
	RagflowBaseURL string
	RagflowAPIKey  string
	BindingDBPath  string
}

// buildKnowledgeRAGRegistry 构造 km 运行时适配器注册表。
// disabled -> nil（km 关闭，sink 算子不可运行，但进程仍可启动）。
// ragflow  -> 注册 sink.knowledge-rag@1 的 RuntimeAdapter。
func buildKnowledgeRAGRegistry(ctx context.Context, cfg kmRuntimeConfig) (pipeline.RuntimeAdapterRegistry, error) {
	backend := strings.ToLower(strings.TrimSpace(cfg.Backend))
	if backend == "" || backend == "disabled" {
		return nil, nil
	}
	if backend != "ragflow" {
		return nil, fmt.Errorf("unsupported km backend %q (use disabled|ragflow)", cfg.Backend)
	}
	if cfg.RagflowBaseURL == "" || cfg.RagflowAPIKey == "" {
		return nil, fmt.Errorf("ragflow km backend requires base url and api key")
	}
	if cfg.BindingDBPath == "" {
		return nil, fmt.Errorf("ragflow km backend requires binding db path")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.BindingDBPath), 0o750); err != nil {
		return nil, fmt.Errorf("km binding db dir: %w", err)
	}
	db, err := sql.Open("sqlite", cfg.BindingDBPath)
	if err != nil {
		return nil, fmt.Errorf("km binding db open: %w", err)
	}
	bindings, err := ragflow.NewBindingStore(ctx, db)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("km binding store: %w", err)
	}
	store := ragflow.NewStore(cfg.RagflowBaseURL, cfg.RagflowAPIKey, bindings)
	// artifactStore is injected later by main.go via WithArtifactStore on the adapter.
	adapter := km.NewKnowledgeRAGSinkAdapter(store, nil)
	adapters := map[string]pipeline.RuntimeAdapter{
		"runtime://pipeline/knowledge-rag-sink@1": adapter,
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters), nil
}
```

The adapter's `artifactStore` is `nil` here; main.go must inject the real `FilePipelineArtifactStore` before use. Add a setter on the adapter.

Modify `cognitive-backend/cognitive/km/adapter.go` — add:

```go
// WithArtifactStore 注入运行时 artifact store。main.go 在装配链式 registry 前调用。
func (a *KnowledgeRAGSinkAdapter) WithArtifactStore(store PipelineArtifactStore) *KnowledgeRAGSinkAdapter {
	a.artifactStore = store
	return a
}
```

Now wire it in `main.go`. After the existing `documentRuntime` assembly (around line 525-531), add the km registry and chain it. In `main.go`, after the block:

```go
	documentRuntime, err := cognitive.NewDocumentPipelineRuntimeAdapters(pipelineArtifactStore, ingestTasks, documentParser, documentOCR, documentExtractor, 0)
	if err != nil {
		log.Fatalf("cognitive-server: initialize document pipeline runtime adapters: %v", err)
	}
```

Insert (before the `ingestService.WithPipelineRuntimeAdapters(...)` call):

```go
	// cognitive-km 证据检索 sink（RAGFlow 后端，可选）。
	kmBackend := envOr("HARVEST_KM_BACKEND", "disabled")
	kmRegistry, err := buildKnowledgeRAGRegistry(ctx, kmRuntimeConfig{
		Backend:        kmBackend,
		RagflowBaseURL: envOr("HARVEST_KM_RAGFLOW_BASE_URL", "http://127.0.0.1:9380"),
		RagflowAPIKey:  envOr("HARVEST_KM_RAGFLOW_API_KEY", ""),
		BindingDBPath:  envOr("HARVEST_KM_BINDING_DSN", filepath.Join(*pipelineArtifacts, "km_bindings.db")),
	})
	if err != nil {
		log.Fatalf("cognitive-server: initialize cognitive-km: %v", err)
	}
	// 注入 artifact store 到 km sink adapter，使其能读写 chunk/receipt 制品。
	if kmRegistry != nil {
		if sink, ok := kmRegistry.ResolveRuntimeAdapter("runtime://pipeline/knowledge-rag-sink@1").(*km.KnowledgeRAGSinkAdapter); ok {
			sink.WithArtifactStore(pipelineArtifactStore)
		}
	}
```

Then change the `WithPipelineRuntimeAdapters` call to chain `kmRegistry` last:

```go
	ingestService.WithPipelineRuntimeAdapters(pipeline.ChainRuntimeAdapterRegistries(pipelineRuntime, documentRuntime, kmRegistry)).
		WithPipelineSampleExecutors(cognitive.NewDocumentPipelineSampleExecutors(documentParser, documentOCR, documentExtractor)).
		WithPipelineArtifactStore(pipelineArtifactStore)
```

`ChainRuntimeAdapterRegistries` already ignores nil registries (see `cognitive-backend/pipeline/runtime.go:96-104`), so passing `nil` kmRegistry when disabled is safe.

Add the imports to `main.go`:
- `"dintal.io/harvest/cognitive/km"` (already implied by the type assertion)

The `os` import is already in `main.go`? Check — main.go imports `os` already (line 18). For `km_wiring.go`, add `"os"` to its import block.

Update `cognitive-backend/cmd/cognitive-server/km_wiring.go` imports to include `"os"`:

```go
import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dintal.io/harvest/cognitive/km"
	"dintal.io/harvest/cognitive/km/ragflow"
	"dintal.io/harvest/pipeline"

	_ "modernc.org/sqlite"
)
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd cognitive-backend && go test ./cmd/cognitive-server/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cmd/cognitive-server/km_wiring.go cognitive-backend/cmd/cognitive-server/main_test.go cognitive-backend/cmd/cognitive-server/main.go cognitive-backend/cognitive/km/adapter.go
git commit -m "feat(cognitive-server): wire cognitive-km ragflow sink into pipeline runtime"
```

---

## Task 10: RAGFlow Docker Compose profile

**Files:**
- Modify: `cognitive-backend/docker-compose.yml`
- Create: `cognitive-backend/docker/ragflow/README.md` (operational notes)

Add a `ragflow` profile to the existing compose file. RAGFlow's official compose pulls its own ES/MySQL/Redis/MinIO; to keep cognitive-backend's existing services from clashing, run RAGFlow on distinct host ports and let it manage its own dependencies via its bundled compose. The simplest correct path: add a single `ragflow` service that uses the official `infiniflow/ragflow:v0.26.4` image and mounts RAGFlow's own `docker/.env` + `docker-compose.yml` is NOT viable (image alone needs the deps).

**Correct approach**: clone RAGFlow's `docker/` dir and run it standalone, then point cognitive-backend at it via env. Document this rather than reimplementing RAGFlow's compose.

- [ ] **Step 1: Write the README**

Create `cognitive-backend/docker/ragflow/README.md`:

````markdown
# RAGFlow for cognitive-km

`cognitive-km` 的首期实现是 RAGFlow HTTP facade。RAGFlow 自带 Elasticsearch +
MySQL + Redis + MinIO，建议用官方 compose 独立启动，cognitive-backend 通过
HTTP API 访问，不把 RAGFlow 的依赖塞进 cognitive-backend 的 compose。

## 启动 RAGFlow

```bash
# 1. 克隆 RAGFlow（锁定 v0.26.4）
git clone --depth 1 --branch v0.26.4 https://github.com/infiniflow/ragflow.git /tmp/ragflow

# 2. 进入 docker 目录，按官方文档调整 .env（端口、密码）
cd /tmp/ragflow/docker
#   - 默认 HTTP 端口 80；如冲突改为 9380:80
#   - DOC_ENGINE 默认 elasticsearch，保持不变

# 3. 启动
docker compose -f docker-compose.yml up -d

# 4. 在 RAGFlow Web UI（http://localhost:80 或 :9380）注册管理员账号，
#    在「设置 → API Key」生成一个 API Key，用于下一步。
```

## 配置 cognitive-backend 连接 RAGFlow

```bash
export HARVEST_KM_BACKEND=ragflow
export HARVEST_KM_RAGFLOW_BASE_URL=http://localhost:80    # 或映射后的端口
export HARVEST_KM_RAGFLOW_API_KEY=ragflow-xxxxxxxx
export HARVEST_KM_BINDING_DSN=./pipeline_artifacts/km_bindings.db
```

启动 cognitive-server 后，`sink.knowledge-rag@1` 即可使用。

## 切换 / 关闭

- 关闭：`HARVEST_KM_BACKEND=disabled`（默认）。sink 算子不可运行，进程其余功能不受影响。
- 未来换 dintal-km：实现 `dintalkm.Store` 并新增 `HARVEST_KM_BACKEND=dintal-km` 分支。
````

- [ ] **Step 2: Add a convenience `ragflow` profile to docker-compose.yml**

Modify `cognitive-backend/docker-compose.yml` — append (after the `volumes:` block):

```yaml
  # cognitive-km 的 RAGFlow 后端（独立运行其依赖栈）。
  # 默认不启动；用 `docker compose --profile ragflow up -d ragflow` 启动。
  # 生产建议按 docker/ragflow/README.md 用 RAGFlow 官方 compose 独立部署。
  ragflow:
    profiles: ["ragflow"]
    image: infiniflow/ragflow:v0.26.4
    ports:
      - "9380:80"
    environment:
      DOC_ENGINE: elasticsearch
    # 注意：此单容器无法独立运行（缺 ES/MySQL/Redis/MinIO）。
    # 仅作为占位与端口记录；真实部署见 docker/ragflow/README.md。
```

- [ ] **Step 3: Verify compose syntax**

Run: `cd cognitive-backend && docker compose -f docker-compose.yml config --profiles ragflow >/dev/null 2>&1; echo "exit=$?"`
Expected: `exit=0` (or compose not installed — in that case, manually verify YAML by reading it back).

If docker is unavailable, run: `cd cognitive-backend && python3 -c "import yaml,sys; yaml.safe_load(open('docker-compose.yml')); print('yaml ok')"`
Expected: `yaml ok`.

- [ ] **Step 4: Commit**

```bash
git add cognitive-backend/docker-compose.yml cognitive-backend/docker/ragflow/README.md
git commit -m "chore(km): document RAGFlow deployment for cognitive-km"
```

---

## Task 11: End-to-end smoke test — chunk rows → RAGFlow → retrieval

**Files:**
- Test: `cognitive-backend/cognitive/km/e2e_test.go`

A single test that drives the full vertical slice using the `fakeRAGFlow` httptest server + real `Store` + real `KnowledgeRAGSinkAdapter` + the test artifact store. Verifies: sink adapter consumes `chunk_set`, store writes to RAGFlow, `Search` returns business IDs and citations.

- [ ] **Step 1: Write the failing test**

Create `cognitive-backend/cognitive/km/e2e_test.go`:

```go
package km

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/pipeline"
	"dintal.io/harvest/cognitive/km/ragflow"
	"database/sql"

	_ "modernc.org/sqlite"
)

// fullVerticalSlice wires the real ragflow.Store against a fake RAGFlow HTTP server,
// then drives the sink adapter with realistic chunk rows and asserts retrieval returns
// business IDs and citations — not RAGFlow internal IDs.
func TestKnowledgeRAG_FullVerticalSlice(t *testing.T) {
	fake := newFakeRAGFlowE2E()
	srv := fake.start()
	defer srv.Close()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	bindings, err := ragflow.NewBindingStore(context.Background(), db)
	if err != nil {
		t.Fatalf("binding store: %v", err)
	}
	store := ragflow.NewStore(srv.URL, "tok", bindings)

	artifactStore, err := NewFileArtifactStoreForTest(filepath.Join(t.TempDir(), "artifacts"))
	if err != nil {
		t.Fatalf("artifact store: %v", err)
	}
	adapter := NewKnowledgeRAGSinkAdapter(store, artifactStore)

	chunks := []pipeline.Row{
		{"_chunk_id": "chunk-fin-1", "text": "金融业增速有所改善，主要受证券交易额回升等因素影响。", "_source_page": 12, "_source_page_end": 12, "_source_block_start": 7, "_source_block_end": 9, "_evidence_ref": "report-2025-03#page=12&blocks=7-9", "heading_path": "三、行业运行 / 金融业"},
		{"_chunk_id": "chunk-fin-2", "text": "证券交易额增速回升，拉动金融业整体表现。", "_source_page": 12, "_source_page_end": 12, "_source_block_start": 10, "_source_block_end": 12, "_evidence_ref": "report-2025-03#page=12&blocks=10-12", "heading_path": "三、行业运行 / 金融业"},
	}
	chunkArtifact, err := artifactStore.PutRows(context.Background(), "run-e2e", "chunk-node", "chunks", "chunk_set", chunks)
	if err != nil {
		t.Fatalf("put chunks: %v", err)
	}

	node := pipeline.DefinitionNode{
		ID: "rag-sink",
		Config: map[string]any{
			"knowledge_base_id":   "kb:tenant-a:ws-econ:economic-analysis",
			"knowledge_base_name": "economic-analysis",
			"tenant_id":           "tenant-a",
			"workspace_id":        "ws-econ",
			"document_id":         "doc:tenant-a:report-2025-03",
			"artifact_id":         "report-2025-03",
			"classification":      "internal",
			"linked_object_refs":  []string{"kos:economic-monitoring:industry:financial"},
		},
	}
	desc := pipeline.OperatorDescriptor{Kind: "sink", Outputs: []pipeline.PortDef{{Name: "receipt", Type: "write_receipt"}}}
	out, err := adapter.Execute(context.Background(), pipeline.RuntimeNodeRequest{
		RunID: "run-e2e", TaskID: "task-e2e", TenantID: "tenant-a",
		Node: node, Descriptor: desc,
		Inputs: map[string][]pipeline.ArtifactRef{"chunks": {chunkArtifact}},
	})
	if err != nil {
		t.Fatalf("sink execute: %v", err)
	}
	receiptRows, err := artifactStore.GetRows(context.Background(), out["receipt"][0])
	if err != nil {
		t.Fatalf("get receipt: %v", err)
	}
	if receiptRows[0]["accepted"] != 2 {
		t.Fatalf("accepted = %v, want 2", receiptRows[0]["accepted"])
	}

	results, err := store.Search(context.Background(), SearchRequest{
		KnowledgeBaseID: "kb:tenant-a:ws-econ:economic-analysis",
		Query:           "金融业改善原因", TopK: 5,
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected retrieval results")
	}
	for _, r := range results {
		if r.ChunkID == "" || r.DocumentID == "" {
			t.Fatalf("result leaked provider id or missing business id: %+v", r)
		}
		if r.Citation.DocumentID == "" {
			t.Fatalf("result missing citation: %+v", r)
		}
		// must never expose ragflow internal ids
		if containsAny(r.ChunkID, "chk-", "ds-", "doc-") {
			t.Fatalf("chunk id looks like a ragflow id: %q", r.ChunkID)
		}
	}
}

func containsAny(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if len(s) >= len(p) && s[:len(p)] == p {
			return true
		}
	}
	return false
}

// newFakeRAGFlowE2E / fake.start() — reuse the fake from ragflow/store_test.go via a
// shared helper. Because that fake is in package ragflow, expose a constructor.
```

Because the fake RAGFlow server lives in package `ragflow` (an internal test), expose it for the `km` e2e test. Add to `cognitive-backend/cognitive/km/ragflow/store_test.go` a constructor — but test files can't export across packages. Instead, re-implement a minimal fake in `km/e2e_test.go`:

Append to `cognitive-backend/cognitive/km/e2e_test.go`:

```go
import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
)

type e2eFake struct {
	mu        sync.Mutex
	dsCounter int
	docCounter int
	chkCounter int
	chunks    map[string]string // content -> ragflowChunkID
}

func newFakeRAGFlowE2E() *e2eFake { return &e2eFake{chunks: map[string]string{}} }

func (f *e2eFake) start() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/datasets", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			f.mu.Lock(); f.dsCounter++; id := "ds-" + itoaE2E(f.dsCounter); f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"id": id, "name": "kb", "chunk_method": "naive"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": []any{}})
	})
	mux.HandleFunc("/api/v1/datasets/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Get("type") == "empty":
			f.mu.Lock(); f.docCounter++; id := "doc-" + itoaE2E(f.docCounter); f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": []map[string]string{{"id": id, "name": "doc"}}})
		case r.Method == http.MethodPost && containsE2E(r.URL.Path, "/chunks"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			content, _ := body["content"].(string)
			f.mu.Lock(); f.chkCounter++; id := "chk-" + itoaE2E(f.chkCounter); f.chunks[content] = id; f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"chunk": map[string]any{"id": id, "content": content}}})
		case r.Method == http.MethodDelete:
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0})
		default:
			w.WriteHeader(404)
		}
	})
	mux.HandleFunc("/api/v1/retrieval", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		hits := []map[string]any{}
		for content, id := range f.chunks {
			hits = append(hits, map[string]any{"id": id, "content": content, "document_id": "doc-1", "dataset_id": "ds-1", "similarity": 0.9, "docnm_kwd": "report-2025-03"})
			break
		}
		f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"chunks": hits}})
	})
	return httptest.NewServer(mux)
}

func itoaE2E(n int) string { return string(rune('0' + n)) }
func containsE2E(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
```

(Consolidate imports: the file ends with a single `import` block combining both groups.)

- [ ] **Step 2: Run test to verify it fails**

Run: `cd cognitive-backend && go test ./cognitive/km/... -run TestKnowledgeRAG_FullVerticalSlice`
Expected: FAIL initially (likely compile errors from duplicate helpers) — fix by ensuring `itoaE2E`/`containsE2E` don't clash with `store_test.go`'s `itoa`/`contains` (they're in different packages: `km` vs `ragflow`, so no clash).

- [ ] **Step 3: Run to verify it passes**

Run: `cd cognitive-backend && go test ./cognitive/km/... -run TestKnowledgeRAG_FullVerticalSlice -v`
Expected: PASS.

- [ ] **Step 4: Run the full km test suite**

Run: `cd cognitive-backend && go test ./cognitive/km/...`
Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add cognitive-backend/cognitive/km/e2e_test.go
git commit -m "test(cognitive/km): end-to-end smoke from chunk rows to ragflow retrieval"
```

---

## Task 12: Self-review and final verification

**Files:** none (verification only)

- [ ] **Step 1: Run the entire backend test suite**

Run: `cd cognitive-backend && go vet ./... && go test ./...`
Expected: PASS (no new failures introduced by km changes).

- [ ] **Step 2: Confirm no CGo introduced**

Run: `cd cognitive-backend && grep -rn 'import "C"' cognitive/km/ cmd/cognitive-server/km_wiring.go || echo "no cgo"`
Expected: `no cgo`.

- [ ] **Step 3: Confirm no dintal-km / RAGFlow SDK imports**

Run: `cd cognitive-backend && grep -rn 'dintal-km\|ragflow/sdk\|github.com/infiniflow' cognitive/km/ cmd/cognitive-server/ || echo "no sdk imports"`
Expected: `no sdk imports` (we only use RAGFlow's HTTP API via our own client).

- [ ] **Step 4: Confirm business IDs never leak**

Run: `cd cognitive-backend && grep -rn 'dataset_id\|RAGFlowChunkID\|ragflow_dataset_id' cognitive/km/types.go cognitive/km/record.go || echo "clean"`
Expected: `clean` (those fields exist only in `ragflow/binding.go` and `ragflow/store.go`, never in the public `km` types).

- [ ] **Step 5: Final commit if any cleanup**

If steps 2-4 surfaced anything to fix, fix and commit:

```bash
git add -A
git commit -m "chore(cognitive/km): verify no cgo, no sdk imports, no id leakage"
```

Otherwise: done.

---

## Verification checklist

After all tasks:
- [ ] `go test ./cognitive/km/...` passes
- [ ] `go test ./cmd/cognitive-server/...` passes
- [ ] `go test ./pipeline/...` passes
- [ ] `go vet ./...` clean
- [ ] No CGo, no RAGFlow SDK imports
- [ ] `sink.knowledge-rag@1` visible in operator registry (Task 8 test)
- [ ] RAGFlow deployment documented (Task 10)
- [ ] Business IDs (`kb:`, `doc:`, `chunk-`) are the only IDs in `km` public types; RAGFlow IDs stay in `ragflow/binding.go`
