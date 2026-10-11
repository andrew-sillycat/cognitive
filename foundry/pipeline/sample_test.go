package pipeline

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

type sampleSourceStub struct{ rows []Row }

func (s sampleSourceStub) LoadSample(_ context.Context, _ DefinitionNode, _ OperatorDescriptor, limit int) ([]Row, error) {
	if len(s.rows) > limit {
		return cloneRows(s.rows[:limit]), nil
	}
	return cloneRows(s.rows), nil
}

func TestRunSample_ExecutesPlanWithoutWritingFacts(t *testing.T) {
	definition := validDefinition()
	plan, validation := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	if !validation.Valid {
		t.Fatalf("definition invalid: %#v", validation.Issues)
	}
	run := RunSample(context.Background(), definition, *plan, sampleSourceStub{rows: []Row{
		{"org_code": "A01", "name": "甲单位"},
		{"org_code": "A02", "name": "乙单位"},
	}}, 20)
	if run.Status != "success" || len(run.Nodes) != 5 {
		t.Fatalf("sample run failed: %#v", run)
	}
	var receipt SampleNodeResult
	for _, node := range run.Nodes {
		if node.NodeID == "load" {
			receipt = node
		}
	}
	if receipt.OutputRows["receipt"] != 1 || len(receipt.Preview) != 1 || receipt.Preview[0]["sample_only"] != true {
		t.Fatalf("sample sink must return non-writing receipt: %#v", receipt)
	}
	if receipt.Preview[0]["would_upsert"] != 2 {
		t.Fatalf("would_upsert=%v want 2", receipt.Preview[0]["would_upsert"])
	}
}

func TestRunSample_FailsClosedOnUnsupportedExpression(t *testing.T) {
	definition := validDefinition()
	definition.Spec.Nodes = append(definition.Spec.Nodes, DefinitionNode{
		ID: "filter", OperatorRef: "transform.filter@1", Config: map[string]any{"expression": "score > 80"},
	})
	definition.Spec.Edges = []DefinitionEdge{
		{ID: "source-filter", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "filter", Port: "records"}},
		{ID: "filter-map", From: EdgeEndpoint{Node: "filter", Port: "records"}, To: EdgeEndpoint{Node: "map", Port: "records"}},
		{ID: "map-gate", From: EdgeEndpoint{Node: "map", Port: "candidates"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
		{ID: "gate-load", From: EdgeEndpoint{Node: "gate", Port: "accepted"}, To: EdgeEndpoint{Node: "load", Port: "accepted"}},
		{ID: "gate-q", From: EdgeEndpoint{Node: "gate", Port: "issues"}, To: EdgeEndpoint{Node: "quarantine", Port: "issues"}},
	}
	plan, validation := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	if !validation.Valid {
		t.Fatalf("definition should compile before runtime expression check: %#v", validation.Issues)
	}
	run := RunSample(context.Background(), definition, *plan, sampleSourceStub{rows: []Row{{"score": 90, "org_code": "A01"}}}, 10)
	if run.Status != "failed" || len(run.Issues) == 0 {
		t.Fatalf("unsupported expression must fail closed: %#v", run)
	}
}

func TestRunSample_RedactsBinaryAndBoundsPreviewText(t *testing.T) {
	definition := validDefinition()
	plan, validation := CompileDefinition(definition, BuiltinOperatorRegistry(), testOntology())
	if !validation.Valid {
		t.Fatalf("definition invalid: %#v", validation.Issues)
	}
	run := RunSample(context.Background(), definition, *plan, sampleSourceStub{rows: []Row{{
		"org_code": "A01", "name": strings.Repeat("知", maxSamplePreviewStringRunes+20), "_document_content_base64": "sensitive-binary",
		"_source_page": 2, "_source_path": "/evidence/report.pdf", "_document_digest": "sha256:test", "block_kind": "paragraph", "_ocr_status": "recognized", "_ocr_provider": "paddleocr",
	}}}, 10)
	if run.Status != "success" || len(run.Nodes) == 0 {
		t.Fatalf("sample run failed: %#v", run)
	}
	preview := run.Nodes[0].Preview[0]
	if preview["_document_content_base64"] != "[binary omitted]" || strings.Contains(fmt.Sprint(preview), "sensitive-binary") {
		t.Fatalf("binary sample evidence leaked into preview: %#v", preview)
	}
	if len([]rune(preview["name"].(string))) != maxSamplePreviewStringRunes+1 {
		t.Fatalf("long preview text was not bounded")
	}
	diagnostics := run.Nodes[0].Diagnostics
	if diagnostics == nil || diagnostics.TotalRows != 1 || diagnostics.PageCount != 1 || diagnostics.PageStart != 2 || diagnostics.PageEnd != 2 || diagnostics.EvidenceRows != 1 {
		t.Fatalf("document diagnostics missing: %#v", diagnostics)
	}
	if diagnostics.BlockKinds["paragraph"] != 1 || diagnostics.OCRStatuses["recognized"] != 1 || diagnostics.OCRProviders["paddleocr"] != 1 {
		t.Fatalf("document counters missing: %#v", diagnostics)
	}
	if strings.Join(diagnostics.RedactedFields, ",") != "_document_content_base64,name" {
		t.Fatalf("redacted field diagnostics mismatch: %#v", diagnostics.RedactedFields)
	}
}

func TestRunSample_ExtensionRequiresExplicitImplementationAdapter(t *testing.T) {
	extension := OperatorDescriptor{
		Ref: "extension.annotate@1", Name: "Annotate", Kind: "transform", Category: "AI 与扩展",
		Implementation: "mcp://knowledge/annotate@1", SchemaRef: "schema://extension/annotate@1", Profiles: []string{"structured"},
		Inputs: []PortDef{{Name: "records", Type: "record_batch", Required: true}}, Outputs: []PortDef{{Name: "records", Type: "record_batch", Required: true}},
	}
	registry, err := ComposeOperatorRegistries(BuiltinOperatorRegistry(), NewStaticOperatorRegistry([]OperatorDescriptor{extension}))
	if err != nil {
		t.Fatal(err)
	}
	definition := validDefinition()
	definition.Spec.Nodes = append(definition.Spec.Nodes, DefinitionNode{ID: "annotate", OperatorRef: extension.Ref})
	definition.Spec.Edges = []DefinitionEdge{
		{ID: "source-annotate", From: EdgeEndpoint{Node: "source", Port: "records"}, To: EdgeEndpoint{Node: "annotate", Port: "records"}},
		{ID: "annotate-map", From: EdgeEndpoint{Node: "annotate", Port: "records"}, To: EdgeEndpoint{Node: "map", Port: "records"}},
		{ID: "map-gate", From: EdgeEndpoint{Node: "map", Port: "candidates"}, To: EdgeEndpoint{Node: "gate", Port: "candidates"}},
		{ID: "gate-load", From: EdgeEndpoint{Node: "gate", Port: "accepted"}, To: EdgeEndpoint{Node: "load", Port: "accepted"}},
		{ID: "gate-q", From: EdgeEndpoint{Node: "gate", Port: "issues"}, To: EdgeEndpoint{Node: "quarantine", Port: "issues"}},
	}
	plan, validation := CompileDefinition(definition, registry, testOntology())
	if !validation.Valid || plan == nil {
		t.Fatalf("extension definition invalid: %#v", validation.Issues)
	}
	source := sampleSourceStub{rows: []Row{{"org_code": "A01"}}}
	failed := RunSample(context.Background(), definition, *plan, source, 10)
	if failed.Status != "failed" || len(failed.Issues) == 0 || !strings.Contains(failed.Issues[0], "no sample executor") {
		t.Fatalf("missing adapter must fail closed: %#v", failed)
	}

	executors := NewStaticSampleExecutorRegistry(map[string]SampleExecutor{
		extension.Implementation: SampleExecutorFunc(func(_ context.Context, _ DefinitionNode, _ OperatorDescriptor, _ OntologyTarget, inputs map[string][][]Row, _ int) (map[string][]Row, error) {
			rows := flattenSampleInputs(inputs["records"])
			for _, row := range rows {
				row["annotated"] = true
			}
			return map[string][]Row{"records": rows}, nil
		}),
	})
	succeeded := RunSampleWithExecutors(context.Background(), definition, *plan, source, executors, 10)
	if succeeded.Status != "success" {
		t.Fatalf("injected adapter should execute: %#v", succeeded)
	}
	for _, node := range succeeded.Nodes {
		if node.NodeID == "annotate" && (len(node.Preview) != 1 || node.Preview[0]["annotated"] != true) {
			t.Fatalf("extension output missing: %#v", node)
		}
	}
}

func TestDedupAndAggregateSampleRows(t *testing.T) {
	rows, err := dedupSampleRows([]Row{{"id": "1", "value": 2}, {"id": "1", "value": 5}, {"id": "2", "value": 3}}, "id", "last")
	if err != nil || len(rows) != 2 || rows[0]["value"] != 5 {
		t.Fatalf("dedup failed: rows=%#v err=%v", rows, err)
	}
	aggregated, err := aggregateSampleRows(rows, "id", "sum(value) as total")
	if err != nil || len(aggregated) != 2 || aggregated[0]["total"] != float64(5) {
		t.Fatalf("aggregate failed: rows=%#v err=%v", aggregated, err)
	}
}
