package cognitive

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/ontology/schema"
)

func TestDocumentPipelineRuntime_DOCXSampleArtifactsGrantAndOntologyWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "monthly-analysis.docx")
	if err := os.WriteFile(sourcePath, testPipelineDOCX(t), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"AnalysisFinding": {
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code":       {Type: "string", Required: true},
					"name":       {Type: "string", Required: true},
					"conclusion": {Type: "text"},
				},
			},
		},
	}
	snapshot := NewLiveSnapshot(model)
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-doc-runtime", TenantID: "tenant-doc", Name: "月度分析文档", SourcePath: sourcePath, TargetTypes: []string{"AnalysisFinding"}}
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
	structured, _ := NewStructuredPipelineRuntimeAdapters(artifactStore, tasks, snapshot, gateway, 100)
	extractor := fixedPipelineDocumentExtractor{}
	document, _ := NewDocumentPipelineRuntimeAdapters(artifactStore, tasks, nil, nil, extractor, 4*1024*1024)
	svc := NewIngestService(snapshot, tasks, nil, "").
		WithPipelineRuntimeAdapters(pipeline.ChainRuntimeAdapterRegistries(structured, document)).
		WithPipelineSampleExecutors(NewDocumentPipelineSampleExecutors(nil, nil, extractor)).
		WithPipelineArtifactStore(artifactStore)

	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if definition.Spec.Profile != "document" || definition.Metadata.Revision != 1 {
		t.Fatalf("unexpected document definition: %#v", definition)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 1, 20)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" || len(sample.Run.Result.Nodes) != 9 {
		t.Fatalf("document sample must execute real operators: response=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 1, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish document pipeline: result=%#v err=%v", published, err)
	}

	started, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 1}, "fde", "tenant-doc")
	if err != nil {
		t.Fatal(err)
	}
	blocked := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	if len(blocked.Result.Checkpoint.CompletedNodes) != 8 || gatewayStore.entityCount() != 0 {
		t.Fatalf("document run must checkpoint through quarantine before graph write: %#v", blocked)
	}
	parseRefs := blocked.Result.Checkpoint.Outputs["document-parse:artifact"]
	chunkRefs := blocked.Result.Checkpoint.Outputs["document-chunk:chunks"]
	if len(parseRefs) != 1 || len(chunkRefs) != 1 || chunkRefs[0].Count == 0 {
		t.Fatalf("document artifacts were not persisted: parse=%#v chunks=%#v", parseRefs, chunkRefs)
	}
	blocks, err := artifactStore.GetRows(ctx, parseRefs[0])
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, block := range blocks {
		kinds[block["block_kind"].(string)] = true
	}
	if !kinds["heading"] || !kinds["paragraph"] || !kinds["table_row"] {
		t.Fatalf("DOCX structure was flattened incorrectly: %#v", blocks)
	}
	chunks, err := artifactStore.GetRows(ctx, chunkRefs[0])
	if err != nil || !pipeline.PipelineValuePresent(chunks[0]["_evidence_ref"]) || !pipeline.PipelineValuePresent(chunks[0]["_chunk_id"]) {
		t.Fatalf("chunk evidence anchors are missing: chunks=%#v err=%v", chunks, err)
	}

	review, err := svc.GetPipelineRunReview(ctx, task.ID, started.ID, "tenant-doc")
	if err != nil || !review.RequiresReview || review.Pending != 1 || review.ReadyForWrite || len(review.Items) != 1 {
		t.Fatalf("document run review projection mismatch: review=%#v err=%v", review, err)
	}
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-doc"); err == nil {
		t.Fatal("document run must not bypass pending candidate review")
	}
	candidateID := review.Items[0].ID
	if _, err := svc.DecidePipelineRunCandidates(ctx, task.ID, started.ID, "tenant-doc", "reviewer-doc", DecidePipelineCandidatesRequest{Decisions: []PipelineCandidateDecisionInput{
		{CandidateID: candidateID, Verdict: "confirmed"},
		{CandidateID: "candidate-missing", Verdict: "rejected"},
	}}); err == nil {
		t.Fatal("bulk review must reject the complete batch when one candidate is unknown")
	}
	unchanged, err := svc.GetPipelineRunReview(ctx, task.ID, started.ID, "tenant-doc")
	if err != nil || unchanged.Pending != 1 || unchanged.Confirmed != 0 {
		t.Fatalf("invalid bulk review partially mutated the run: review=%#v err=%v", unchanged, err)
	}
	review, err = svc.DecidePipelineRunCandidate(ctx, task.ID, started.ID, candidateID, "tenant-doc", "reviewer-doc", DecidePipelineCandidateRequest{Verdict: "rejected", Reason: "先核对原文"})
	if err != nil || len(review.Items[0].History) != 1 || review.Items[0].Decision == nil || review.Items[0].Decision.EventID == "" {
		t.Fatalf("candidate rejection history was not persisted: review=%#v err=%v", review, err)
	}
	review, err = svc.DecidePipelineRunCandidate(ctx, task.ID, started.ID, candidateID, "tenant-doc", "reviewer-doc", DecidePipelineCandidateRequest{Verdict: "confirmed", Reason: "原文核对通过"})
	if err != nil || !review.ReadyForWrite || review.Confirmed != 1 || review.Pending != 0 || len(review.Items[0].History) != 2 || review.Items[0].History[1].PreviousVerdict != "rejected" {
		t.Fatalf("candidate confirmation was not persisted: review=%#v err=%v", review, err)
	}
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-doc"); err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if len(completed.Result.Checkpoint.CompletedNodes) != 9 || gatewayStore.entityCount() != 1 {
		t.Fatalf("document candidate was not written after grant: run=%#v entities=%d", completed, gatewayStore.entityCount())
	}
	if completed.WriteGrant == nil || completed.WriteGrant.SelectionDigest == "" {
		t.Fatalf("document write grant must bind reviewed selection artifact: %#v", completed.WriteGrant)
	}
	entity := gatewayStore.entityByIdentity("AnalysisFinding", map[string]any{"code": "FINDING-001"})
	if entity == nil || entity.TenantID != "tenant-doc" || !strings.HasPrefix(entity.SourceID, "pipeline:candidate-") {
		t.Fatalf("document write lost tenant or chunk provenance: %#v", entity)
	}
	provenanceItems := provenanceStore.all()
	if len(provenanceItems) != 1 || provenanceItems[0].Origin.RawItemID != candidateID || !strings.Contains(provenanceItems[0].Origin.EvidenceLocator, "#chunk=chunk-") || provenanceItems[0].Derivation.TraceID != review.Items[0].Decision.EventID {
		t.Fatalf("document write provenance did not bind candidate decision: %#v", provenanceItems)
	}
	afterConfirmedWrite, err := svc.GetPipelineRunReview(ctx, task.ID, started.ID, "tenant-doc")
	if err != nil || afterConfirmedWrite.Items[0].WriteReceipt == nil || afterConfirmedWrite.Items[0].WriteReceipt.ObjectID != entity.ID || afterConfirmedWrite.Items[0].WriteReceipt.ReviewEventID != review.Items[0].Decision.EventID {
		t.Fatalf("successful review did not expose graph write receipt: review=%#v err=%v", afterConfirmedWrite, err)
	}

	second, err := svc.StartPipelineProductionRun(ctx, task.ID, StartPipelineProductionRunRequest{Revision: 1}, "fde", "tenant-doc")
	if err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, second.ID, pipeline.ProductionRunAwaitingWriteGrant)
	secondReview, err := svc.GetPipelineRunReview(ctx, task.ID, second.ID, "tenant-doc")
	if err != nil || len(secondReview.Items) != 1 {
		t.Fatalf("second document review: review=%#v err=%v", secondReview, err)
	}
	secondReview, err = svc.DecidePipelineRunCandidate(ctx, task.ID, second.ID, secondReview.Items[0].ID, "tenant-doc", "reviewer-doc", DecidePipelineCandidateRequest{Verdict: "rejected", Reason: "证据不足"})
	if err != nil || !secondReview.ReadyForWrite || secondReview.Rejected != 1 {
		t.Fatalf("candidate rejection was not persisted: review=%#v err=%v", secondReview, err)
	}
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, second.ID, ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-doc"); err != nil {
		t.Fatal(err)
	}
	rejectedRun := waitForProductionRun(t, svc, second.ID, pipeline.ProductionRunSucceeded)
	if gatewayStore.entityCount() != 1 || rejectedRun.WriteGrant == nil || rejectedRun.WriteGrant.SelectionDigest == "" {
		t.Fatalf("rejected candidate must produce an audited zero-write selection: run=%#v entities=%d", rejectedRun, gatewayStore.entityCount())
	}
	afterWriteReview, err := svc.GetPipelineRunReview(ctx, task.ID, second.ID, "tenant-doc")
	if err != nil || len(afterWriteReview.Items) != 1 || afterWriteReview.Rejected != 1 || afterWriteReview.Items[0].Decision == nil {
		t.Fatalf("successful run must retain original review source and rejected decision: review=%#v err=%v", afterWriteReview, err)
	}
}

func TestDocumentPipelineSample_FailsClosedForPDFWithoutParser(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "scan.pdf")
	if err := os.WriteFile(sourcePath, []byte("%PDF-1.7\nnot-a-real-pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Finding": {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string"}}}}}
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-pdf-no-parser", TenantID: "tenant-doc", Name: "扫描 PDF", SourcePath: sourcePath, TargetTypes: []string{"Finding"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(StaticSnapshot{Model: model}, tasks, nil, "").WithPipelineSampleExecutors(NewDocumentPipelineSampleExecutors(nil, nil, fixedPipelineDocumentExtractor{}))
	definition, _ := svc.GetPipelineDefinition(ctx, task.ID)
	response, err := svc.RunPipelineSample(ctx, task.ID, definition.Metadata.Revision, 10)
	if err != nil || response.Run == nil || response.Run.Result.Status != "failed" || !strings.Contains(response.Run.Result.Issues[0], "parser for \"pdf\" is not configured") {
		t.Fatalf("PDF without parser must fail closed: response=%#v err=%v", response, err)
	}
}

func TestPipelineOperatorAvailability_SeparatesPublishedContractFromRuntime(t *testing.T) {
	dir := t.TempDir()
	model := &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Finding": {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string"}}}}}
	snapshot := StaticSnapshot{Model: model}
	tasks := NewMemIngestTaskStore()
	store, _ := NewFilePipelineArtifactStore(filepath.Join(dir, "artifacts"))
	gateway := NewObjectGateway(snapshot, newPipelineRuntimeGatewayStore())
	structured, _ := NewStructuredPipelineRuntimeAdapters(store, tasks, snapshot, gateway, 10)
	document, _ := NewDocumentPipelineRuntimeAdapters(store, tasks, nil, nil, nil, 1024)
	svc := NewIngestService(snapshot, tasks, nil, "").
		WithPipelineRuntimeAdapters(pipeline.ChainRuntimeAdapterRegistries(structured, document)).
		WithPipelineSampleExecutors(NewDocumentPipelineSampleExecutors(nil, nil, nil))
	availability := svc.PipelineOperatorAvailabilities()
	if availability["knowledge.entity-map@1"].State != "ready" {
		t.Fatalf("built-in mapping runtime should be ready: %#v", availability["knowledge.entity-map@1"])
	}
	if availability["document.parse@1"].State != "conditional" {
		t.Fatalf("document parser should expose conditional media support: %#v", availability["document.parse@1"])
	}
	if availability["document.extract@1"].State != "unavailable" || availability["document.extract@1"].RuntimeAvailable {
		t.Fatalf("disabled extractor must not appear executable: %#v", availability["document.extract@1"])
	}
	if availability["source.table@1"].State != "unavailable" {
		t.Fatalf("unregistered database adapter must be unavailable: %#v", availability["source.table@1"])
	}
}

func TestSchemaBoundChatDocumentExtractor_BindsCandidateToKnownChunkEvidence(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{"Finding": {
			IdentityFields: []string{"code"},
			Properties:     map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string"}},
		}},
	}
	chat := &recordingPipelineDocumentChat{response: "```json\n{\"candidates\":[{\"chunk_id\":\"chunk-001\",\"confidence\":0.91,\"properties\":{\"code\":\"F-01\",\"name\":\"增长结论\"}}]}\n```"}
	extractor := NewSchemaBoundChatDocumentExtractor(chat, StaticSnapshot{Model: model})
	rows, err := extractor.ExtractDocumentCandidates(context.Background(), PipelineDocumentExtractRequest{
		Target: pipeline.OntologyTarget{Kind: "entity", Ref: "Finding", ModelVersion: "0.2.0"},
		Config: map[string]any{"min_confidence": 0.65},
		Chunks: []pipeline.Row{{"_chunk_id": "chunk-001", "_source_path": "/evidence/report.docx", "_source_page": 2, "_source_row": 8, "_source_block_start": 8, "_source_block_end": 9, "text": "指标保持增长。"}},
	})
	if err != nil || len(rows) != 1 {
		t.Fatalf("extract candidate: rows=%#v err=%v", rows, err)
	}
	if rows[0]["code"] != "F-01" || rows[0]["_source_path"] != "/evidence/report.docx" || rows[0]["_chunk_id"] != "chunk-001" || !strings.Contains(chat.prompt, "identity_fields") {
		t.Fatalf("schema or evidence binding was lost: row=%#v prompt=%s", rows[0], chat.prompt)
	}
}

func TestChunkPipelineDocument_EnforcesTokenBudgetAndEvidenceSpans(t *testing.T) {
	text := strings.Repeat("知识工程", 80)
	blocks := []pipeline.Row{{
		"block_kind": "paragraph", "text": text, "_document_digest": "sha256:doc",
		"_source_path": "/evidence/a.md", "_source_page": 1, "_source_row": 1, "_source_block": 1,
		"_char_start": 0, "_char_end": len([]rune(text)), "heading_path": "测试",
	}}
	chunks := pipeline.ChunkPipelineDocument(blocks, "section-aware", 64)
	if len(chunks) < 2 {
		t.Fatalf("oversized block was not split: %#v", chunks)
	}
	for _, chunk := range chunks {
		if pipeline.PipelineAnyInt(chunk["_token_estimate"], 0) > 64 || !pipeline.PipelineValuePresent(chunk["_evidence_ref"]) {
			t.Fatalf("chunk exceeded budget or lost evidence: %#v", chunk)
		}
	}
}

func TestNormalizePipelineDocumentLayout_PreservesTableRowsAndCells(t *testing.T) {
	text := "行业\t增速\n金融业（占41.1%）\t19.8"
	blocks := []pipeline.Row{{
		"block_kind": "table_row", "text": text, "_document_digest": "sha256:doc",
		"_source_path": "/evidence/a.pdf", "_source_page": 2, "_source_row": 4, "_source_block": 4,
	}}
	normalized := pipeline.NormalizePipelineDocumentLayout(blocks, "table-first")
	if len(normalized) != 1 || normalized[0]["text"] != text {
		t.Fatalf("layout destroyed table structure: %#v", normalized)
	}
	chunks := pipeline.ChunkPipelineDocument(normalized, "section-aware", 800)
	if len(chunks) != 1 || !strings.Contains(fmt.Sprint(chunks[0]["text"]), "金融业（占41.1%）\t19.8") {
		t.Fatalf("chunking destroyed table structure: %#v", chunks)
	}
}

type fixedPipelineDocumentExtractor struct{}

func (fixedPipelineDocumentExtractor) ExtractDocumentCandidates(_ context.Context, request PipelineDocumentExtractRequest) ([]pipeline.Row, error) {
	if len(request.Chunks) == 0 {
		return nil, nil
	}
	chunk := request.Chunks[len(request.Chunks)-1]
	candidate := pipeline.Row{
		"code": "FINDING-001", "name": "经济运行结论", "conclusion": "主要指标保持增长",
		"_candidate_kind": request.Target.Kind, "_target_ref": request.Target.Ref,
		"_chunk_id": chunk["_chunk_id"], "_confidence": 0.96,
	}
	pipeline.CopyPipelineDocumentEvidence(candidate, chunk)
	return []pipeline.Row{candidate}, nil
}

type recordingPipelineDocumentChat struct {
	response string
	prompt   string
}

func (c *recordingPipelineDocumentChat) Chat(_ context.Context, prompt string) (string, error) {
	c.prompt = prompt
	return c.response, nil
}

func testPipelineDOCX(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	document, err := writer.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>一、经济运行情况</w:t></w:r></w:p>
<w:p><w:r><w:t>本月主要指标保持增长，需持续观察行业分化。</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>指标</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>增速</w:t></w:r></w:p></w:tc></w:tr>
<w:tr><w:tc><w:p><w:r><w:t>增加值</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>6.2%</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`
	if _, err := document.Write([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
