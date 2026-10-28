package sopdiscovery

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/aip/skill"
)

func TestModelOperationSchemasAreValidJSON(t *testing.T) {
	if !json.Valid([]byte(evidenceExtractionSchema)) {
		t.Fatal("evidence extraction schema is not valid JSON")
	}
	if !json.Valid([]byte(procedureSynthesisSchema)) {
		t.Fatal("procedure synthesis schema is not valid JSON")
	}
}

type fakeExtractor struct {
	bySource map[string][]ExtractedStep
	err      map[string]error
}

func (f fakeExtractor) Extract(_ context.Context, source SourceMaterial, _ ExtractionContext) (SourceExtraction, error) {
	if err := f.err[source.ID]; err != nil {
		return SourceExtraction{}, err
	}
	return SourceExtraction{SourceID: source.ID, Steps: f.bySource[source.ID]}, nil
}

type fakeSynthesizer struct {
	synthesis Synthesis
	seen      *SynthesisInput
}

func (f *fakeSynthesizer) Synthesize(_ context.Context, input SynthesisInput) (Synthesis, error) {
	if f.seen != nil {
		*f.seen = input
	}
	return f.synthesis, nil
}

func TestDiscoverBuildsEvidenceGovernedProcedureCandidate(t *testing.T) {
	extractor := fakeExtractor{bySource: map[string][]ExtractedStep{
		"interview": {{
			Key: "scope", Name: "锁定分析范围", Assertion: AssertionExplicit, Confidence: 0.96,
			Evidence: []EvidenceRef{{Locator: "line-20", Quote: "先确定分析期间和比较基准"}},
		}},
		"report-a": {
			{
				Key: "contribution", Name: "计算行业贡献", Assertion: AssertionInferred, Confidence: 0.86,
				Evidence: []EvidenceRef{{Locator: "table-39", Quote: "拉动力"}},
			},
			{
				Key: "causal-claim", Name: "形成原因主张", Assertion: AssertionInferred, Confidence: 0.72,
				Evidence: []EvidenceRef{{Locator: "section-3", Quote: "主要受软件营收回落影响"}},
			},
		},
		"report-b": {{
			Key: "contribution", Name: "计算行业贡献", Assertion: AssertionInferred, Confidence: 0.82,
			Evidence: []EvidenceRef{{Locator: "table-18", Quote: "少拉动 0.33 个百分点"}},
		}},
	}}

	synthesizer := &fakeSynthesizer{synthesis: Synthesis{
		Inputs:  []string{"DataRelease"},
		Outputs: []string{"AnalysisBundle"},
		Steps: []SynthesizedStep{
			{ID: "scope", Name: "锁定分析范围", Kind: StepHumanReview, Order: 1, EvidenceRefs: []string{"interview#line-20"}},
			{ID: "contribution", Name: "计算行业贡献", Kind: StepLogic, Order: 2, DependsOn: []string{"scope"}, EvidenceRefs: []string{"report-a#table-39", "report-b#table-18"}},
			{ID: "causal-claim", Name: "形成原因主张", Kind: StepLLM, Order: 3, DependsOn: []string{"contribution"}, EvidenceRefs: []string{"report-a#section-3"}},
		},
	}}
	fixedTime := time.Date(2026, 7, 18, 8, 30, 0, 0, time.UTC)
	service := NewService(extractor, synthesizer).WithClock(func() time.Time { return fixedTime })

	candidate, err := service.Discover(context.Background(), DiscoverRequest{
		ProcedureID: "monthly-economic-analysis",
		DomainRef:   "domain://economic-monitoring",
		Name:        "月度经济运行分析",
		Sources: []SourceMaterial{
			{ID: "interview", Kind: SourceInterview, Title: "分析人员访谈", Content: "先确定分析期间和比较基准"},
			{ID: "report-a", Kind: SourceDocument, Title: "报告 A", Content: "拉动力及原因分析"},
			{ID: "report-b", Kind: SourceDocument, Title: "报告 B", Content: "行业贡献分析"},
		},
		MinPatternSources: 2,
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if !candidate.ReadyForReview {
		t.Fatalf("candidate should be ready, diagnostics=%+v", candidate.Diagnostics)
	}
	if candidate.Governance.Mode != GovernanceProposeOnly || candidate.Governance.Status != StatusAwaitingReview {
		t.Fatalf("unexpected governance: %+v", candidate.Governance)
	}
	if candidate.EvidenceCoverage != 1 {
		t.Fatalf("evidence coverage = %v, want 1", candidate.EvidenceCoverage)
	}
	if len(candidate.Steps) != 3 {
		t.Fatalf("steps = %d, want 3", len(candidate.Steps))
	}
	if candidate.Steps[0].Assertion != AssertionExplicit {
		t.Errorf("scope assertion = %s, want explicit", candidate.Steps[0].Assertion)
	}
	if candidate.Steps[1].Assertion != AssertionObservedPattern {
		t.Errorf("contribution assertion = %s, want observed_pattern", candidate.Steps[1].Assertion)
	}
	if candidate.Steps[2].Assertion != AssertionInferred || !candidate.Steps[2].ReviewRequired {
		t.Errorf("causal claim should remain inferred and require review: %+v", candidate.Steps[2])
	}
	if !candidate.CreatedAt.Equal(fixedTime) {
		t.Errorf("created_at = %v, want %v", candidate.CreatedAt, fixedTime)
	}

	definition, err := service.Confirm(candidate, ReviewDecision{
		Decision: DecisionApprove,
		Reviewer: "economic-analyst",
		Comment:  "已核对访谈和两期报告",
	})
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if definition.Status != StatusDraft {
		t.Errorf("definition status = %q, want draft", definition.Status)
	}
	if definition.ReviewedBy != "economic-analyst" {
		t.Errorf("reviewed_by = %q", definition.ReviewedBy)
	}
}

func TestDiscoverRejectsUnknownEvidenceAndDependencyCycle(t *testing.T) {
	extractor := fakeExtractor{bySource: map[string][]ExtractedStep{
		"report": {{
			Key: "scope", Name: "确定范围", Assertion: AssertionExplicit, Confidence: 0.9, HumanGate: true,
			Evidence: []EvidenceRef{{Locator: "p1", Quote: "确定范围"}},
		}},
	}}
	synthesizer := &fakeSynthesizer{synthesis: Synthesis{Steps: []SynthesizedStep{
		{ID: "a", Name: "步骤 A", Kind: StepLogic, Order: 1, DependsOn: []string{"b"}, EvidenceRefs: []string{"report#p1"}},
		{ID: "b", Name: "步骤 B", Kind: StepLLM, Order: 2, DependsOn: []string{"a"}, EvidenceRefs: []string{"made-up#evidence"}},
	}}}
	service := NewService(extractor, synthesizer)
	candidate, err := service.Discover(context.Background(), DiscoverRequest{
		ProcedureID: "invalid-procedure",
		DomainRef:   "domain://test",
		Name:        "无效规程",
		Sources:     []SourceMaterial{{ID: "report", Kind: SourceDocument, Title: "报告", Content: "确定范围"}},
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if candidate.ReadyForReview {
		t.Fatal("candidate with unknown evidence and dependency cycle must not be ready")
	}
	assertDiagnostic(t, candidate.Diagnostics, "evidence_ref_unknown")
	assertDiagnostic(t, candidate.Diagnostics, "step_dependency_cycle")
	assertDiagnostic(t, candidate.Diagnostics, "human_gate_lost")
	if _, err := service.Confirm(candidate, ReviewDecision{Decision: DecisionApprove, Reviewer: "reviewer"}); err == nil {
		t.Fatal("Confirm should reject a blocked candidate")
	}
}

func TestConfirmRejectsPartialApprovalWithMissingDependency(t *testing.T) {
	service := NewService(fakeExtractor{}, &fakeSynthesizer{}).WithClock(func() time.Time {
		return time.Date(2026, 7, 18, 9, 0, 0, 0, time.UTC)
	})
	candidate := &ProcedureCandidate{
		ID: "p", DomainRef: "domain://test", Name: "测试", Version: "0.1.0", ReadyForReview: true,
		Steps: []SynthesizedStep{
			{ID: "a", Name: "A", Kind: StepQuery, Order: 1, EvidenceRefs: []string{"e1"}},
			{ID: "b", Name: "B", Kind: StepLogic, Order: 2, DependsOn: []string{"a"}, EvidenceRefs: []string{"e2"}},
		},
		Evidence: []EvidenceRef{{ID: "e1", SourceID: "s1", Locator: "p1"}, {ID: "e2", SourceID: "s1", Locator: "p2"}},
	}
	_, err := service.Confirm(candidate, ReviewDecision{
		Decision: DecisionApprove, Reviewer: "reviewer", ApprovedStepIDs: []string{"b"},
	})
	if err == nil || !strings.Contains(err.Error(), "depends on rejected step") {
		t.Fatalf("expected dependency error, got %v", err)
	}
}

type fakeStructuredModel struct {
	requests []ModelRequest
}

func (f *fakeStructuredModel) GenerateJSON(_ context.Context, request ModelRequest) ([]byte, error) {
	f.requests = append(f.requests, request)
	switch request.Operation {
	case EvidenceExtractionOperation:
		return []byte(`{"steps":[{"key":"scope","name":"锁定范围","assertion_type":"explicit","confidence":0.9,"evidence":[{"locator":"p1","quote":"锁定范围"}]}]}`), nil
	case ProcedureSynthesisOperation:
		return []byte(`{"inputs":["DataRelease"],"outputs":["AnalysisBundle"],"steps":[{"id":"scope","name":"锁定范围","kind":"human_review","order":1,"evidence_refs":["source-1#p1"]}]}`), nil
	default:
		return nil, fmt.Errorf("unexpected operation %q", request.Operation)
	}
}

func TestModelAdaptersExposeTwoReusableOperations(t *testing.T) {
	model := &fakeStructuredModel{}
	extractor := ModelEvidenceExtractor{Model: model}
	extraction, err := extractor.Extract(context.Background(), SourceMaterial{
		ID: "source-1", Kind: SourceInterview, Title: "访谈", Content: "锁定范围",
	}, ExtractionContext{ProcedureName: "分析 SOP", DomainRef: "domain://economic-monitoring"})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(extraction.Steps) != 1 {
		t.Fatalf("extracted steps = %d", len(extraction.Steps))
	}
	if !strings.Contains(model.requests[0].Input, "不可信证据") {
		t.Error("extractor prompt must mark source material as untrusted evidence")
	}

	synthesizer := ModelProcedureSynthesizer{Model: model}
	synthesis, err := synthesizer.Synthesize(context.Background(), SynthesisInput{
		ProcedureID: "analysis", DomainRef: "domain://economic-monitoring", Name: "分析 SOP",
		EvidenceGroups: []EvidenceGroup{{
			Key: "scope", Name: "锁定范围", Support: 1,
			Evidence: []EvidenceRef{{ID: "source-1#p1", SourceID: "source-1", Locator: "p1"}},
		}},
		MinPatternSources: 2,
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	if len(synthesis.Steps) != 1 || len(model.requests) != 2 {
		t.Fatalf("synthesis=%+v requests=%d", synthesis, len(model.requests))
	}
	if model.requests[0].Operation != EvidenceExtractionOperation || model.requests[1].Operation != ProcedureSynthesisOperation {
		t.Fatalf("unexpected operations: %+v", model.requests)
	}
}

type fakeTextChat struct {
	response string
	err      error
}

func (f fakeTextChat) Chat(_ context.Context, _ string) (string, error) {
	return f.response, f.err
}

func TestChatStructuredModelValidatesStrictJSON(t *testing.T) {
	fence := strings.Repeat(string(rune(96)), 3)
	model := ChatStructuredModel{Client: fakeTextChat{response: fence + "json\n{\"steps\": []}\n" + fence}}
	data, err := model.GenerateJSON(context.Background(), ModelRequest{Operation: "test", System: "system", Input: "input", JSONSchema: "{}"})
	if err != nil || string(data) != "{\"steps\": []}" {
		t.Fatalf("GenerateJSON = %s, %v", data, err)
	}
	bad := ChatStructuredModel{Client: fakeTextChat{response: "这里是结果：{}"}}
	if _, err := bad.GenerateJSON(context.Background(), ModelRequest{}); err == nil {
		t.Fatal("non-JSON response must fail closed")
	}
}

func TestSkillHandlerExecutesSOPDiscovery(t *testing.T) {
	extractor := fakeExtractor{bySource: map[string][]ExtractedStep{
		"interview": {{
			Key: "scope", Name: "锁定范围", Assertion: AssertionExplicit, Confidence: 0.95, HumanGate: true,
			Evidence: []EvidenceRef{{Locator: "line-1", Quote: "先锁定分析范围"}},
		}},
	}}
	synthesizer := &fakeSynthesizer{synthesis: Synthesis{Steps: []SynthesizedStep{{
		ID: "scope", Name: "锁定范围", Kind: StepHumanReview, Order: 1, EvidenceRefs: []string{"interview#line-1"},
	}}}}
	handler := SkillHandler{Service: NewService(extractor, synthesizer)}
	result, err := handler.Execute(context.Background(), skill.NativeHandlerRequest{
		SkillID: "discover-sop-from-evidence",
		Payload: map[string]any{
			"procedure_id": "monthly-economic-analysis",
			"domain_ref":   "domain://economic-monitoring",
			"name":         "月度经济运行分析",
			"sources": []any{map[string]any{
				"id": "interview", "kind": "interview", "title": "访谈", "content": "先锁定分析范围",
			}},
		},
	})
	if err != nil {
		t.Fatalf("SkillHandler.Execute: %v", err)
	}
	if result.Output["id"] != "monthly-economic-analysis" || len(result.Evidence) != 1 {
		t.Fatalf("unexpected skill handler result: %+v", result)
	}
}

func assertDiagnostic(t *testing.T, diagnostics []Diagnostic, code string) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			return
		}
	}
	t.Fatalf("diagnostic %q not found: %+v", code, diagnostics)
}
