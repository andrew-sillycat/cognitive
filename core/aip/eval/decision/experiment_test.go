package decision_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"dintal.io/harvest/aip/eval/decision"
	"dintal.io/harvest/foundry/functions"
)

func TestRevenueComparison(t *testing.T) {
	sample := decision.RevenueExample()
	report, err := decision.Run(context.Background(), sample.Cases, sample.Candidate, &sample.Baseline)
	if err != nil {
		t.Fatal(err)
	}
	if report.Candidate.Verdict != "passed" || report.Baseline.Verdict != "failed" ||
		report.Fixed != 1 || report.Regressed != 0 || len(report.Rows) != 3 {
		t.Fatalf("unexpected comparison: %+v", report)
	}
	missing := report.Rows[2]
	if missing.Candidate.Outputs["review"] != true || missing.Baseline.Outputs["review"] != false ||
		missing.Change != "fixed" || len(missing.Candidate.Steps) == 0 {
		t.Fatalf("missing original must trigger review: %+v", missing)
	}
	reversed, err := decision.Run(context.Background(), sample.Cases, sample.Baseline, &sample.Candidate)
	if err != nil || reversed.Regressed != 1 || reversed.DatasetDigest != report.DatasetDigest || reversed.ID == report.ID {
		t.Fatalf("expected same exam, independent run and one regression: %+v, %v", reversed, err)
	}
}

func TestIncompleteComparison(t *testing.T) {
	ex := decision.RevenueExample()
	ex.Cases[0].Expected = map[string]any{}
	delete(ex.Cases[1].Inputs, "has_original")
	report, err := decision.Run(t.Context(), ex.Cases, ex.Candidate, &ex.Baseline)
	if err != nil {
		t.Fatal(err)
	}
	if report.Candidate.Verdict != "incomplete" || report.Candidate.Incomplete != 2 || report.Candidate.Passed != 1 ||
		report.Baseline.Verdict != "failed" || report.Rows[0].Change != "incomplete" || report.Fixed != 1 {
		t.Fatalf("unknown must stay in the denominator; failure takes priority: %+v", report)
	}
}

func TestRejectNonComparable(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*decision.Example)
	}{
		{"empty", func(ex *decision.Example) { ex.Cases = nil }},
		{"duplicate", func(ex *decision.Example) { ex.Cases[1].ID = ex.Cases[0].ID }},
		{"same revision", func(ex *decision.Example) { ex.Candidate = ex.Baseline }},
		{"wrong unit", func(ex *decision.Example) { ex.Baseline.Spec.Inputs[0].Type = "integer" }},
		{"indirect call", func(ex *decision.Example) { ex.Candidate.Implementation.LogicGraph.Blocks[0].Kind = "call_function" }},
		{"llm", func(ex *decision.Example) { ex.Candidate.Implementation.LogicGraph.Blocks[0].Kind = "use_llm" }},
		{"live data", func(ex *decision.Example) { ex.Candidate.Spec.Mode = "ontology_query" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ex := decision.RevenueExample()
			tc.change(&ex)
			if _, err := decision.Run(t.Context(), ex.Cases, ex.Candidate, &ex.Baseline); !errors.Is(err, functions.ErrInvalid) {
				t.Fatalf("want invalid experiment, got %v", err)
			}
		})
	}
}

func TestExperimentDoesNotEditPublishedVersion(t *testing.T) {
	ex := decision.RevenueExample()
	ex.Candidate.Spec.Status = "published"
	if _, err := decision.Run(t.Context(), ex.Cases, ex.Candidate, nil); err != nil {
		t.Fatal(err)
	}
	if ex.Candidate.Spec.Inputs[0].Kind != "" || ex.Candidate.Spec.Status != "published" {
		t.Fatal("validation changed caller's function definition")
	}
}

func TestExpressionNumericInputs(t *testing.T) {
	def := decision.RevenueExample().Candidate
	def.Spec.Inputs = def.Spec.Inputs[:1]
	def.Spec.Inputs[0].Type = "integer"
	def.Spec.Outputs[0].Type = "integer"
	def.Implementation = functions.Implementation{Kind: "expression", Source: "audit_fen + 1"}
	sample := functions.UnitTestCase{
		ID: "add", Inputs: map[string]any{"audit_fen": json.Number("2")},
		Expected: map[string]any{"review": json.Number("3")},
	}
	report, err := decision.Run(t.Context(), []functions.UnitTestCase{sample}, def, nil)
	if err != nil || report.Candidate.Passed != 1 {
		t.Fatalf("JSON number treated as text: %+v %v", report, err)
	}
}
