//go:build industry

package pipeline

import (
	"context"
	"path/filepath"
	"testing"

	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestEconomicCommandExtractorCandidatesValidateAgainstSolutionSchemas(t *testing.T) {
	solutionRoot := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(solutionRoot)
	if err != nil {
		t.Fatal(err)
	}
	command := filepath.Clean(filepath.Join("..", "..", "doc-providers", "schema-extractor", "run"))
	provider, err := NewCommandDocumentExtractor(command, t.TempDir(), foundrysnapshot.Static{Model: loaded.Model})
	if err != nil {
		t.Fatal(err)
	}
	table := "行业\t1-10月模拟\t增速\t拉动力\t1-9月\t拉动力\t比1-9月\t拉动力\n" +
		"金融业（占41.1%）\t2167\t19.8\t7.45\t21.4\t8.03\t-1.6\t-0.58\n" +
		"营利性服务业（占19.0%）\t1002\t5.0\t0.94\t5.4\t1.03\t-0.4\t-0.09"
	chunks := []Row{
		{"_chunk_id": "chunk-table", "_document_digest": "sha256:abc", "_document_provider": "mineru", "_document_provider_version": "3.4.4", "_source_path": "/evidence/report.pdf", "_source_page": 3, "_source_row": 8, "_source_block_start": 8, "_source_block_end": 9, "_evidence_ref": "/evidence/report.pdf#page=3&blocks=8-9", "text": table},
		{"_chunk_id": "chunk-claim", "_document_digest": "sha256:abc", "_document_provider": "mineru", "_document_provider_version": "3.4.4", "_source_path": "/evidence/report.pdf", "_source_page": 4, "_source_row": 10, "_source_block_start": 10, "_source_block_end": 10, "_evidence_ref": "/evidence/report.pdf#page=4&blocks=10-10", "text": "金融业增速回落，主要是受证券交易额增速放缓影响。"},
	}
	documentContext := map[string]any{
		"tenant_id": "tenant-a", "source_path": "/evidence/2025年1-10月报告.pdf", "document_digest": "sha256:abc",
		"document_provider": "mineru", "document_provider_version": "3.4.4", "first_chunk_id": "chunk-table",
		"text": "2025年第38期\n福田区 1-10 月经济运行分析\n严禁外传\n2025年11月25日",
	}
	expected := map[string]int{
		"indicator-fact": 10, "industry-performance": 2, "analysis-claim": 1, "evidence": 2,
		"source-artifact": 1, "region": 1, "period": 1, "industry-definition": 2,
		"any-business-subject": 3, "indicator-concept": 10, "indicator-definition-version": 10,
		"indicator-set-edition": 1, "economic-monitoring-series": 1, "economic-analysis-year-edition": 1,
		"methodology-revision": 1, "monitoring-release": 1,
	}
	for targetRef, count := range expected {
		rows, extractErr := provider.ExtractDocumentCandidates(context.Background(), DocumentExtractRequest{
			Target:          OntologyTarget{Kind: schema.TargetKindEntity, Ref: targetRef, Domain: loaded.Model.Domain, ModelVersion: loaded.Model.Version},
			Config:          map[string]any{"target_schema_ref": "entity://" + targetRef, "min_confidence": 0.65},
			DocumentContext: documentContext, Chunks: chunks,
		})
		if extractErr != nil || len(rows) != count {
			t.Fatalf("target %s: candidates=%d want=%d err=%v", targetRef, len(rows), count, extractErr)
		}
		for index, row := range rows {
			_, problems := validatePipelineCandidate(row, schema.TargetKindEntity, targetRef, loaded.Model)
			if len(problems) > 0 {
				t.Fatalf("target %s candidate %d violates published schema: %v row=%#v", targetRef, index, problems, row)
			}
		}
	}
}
