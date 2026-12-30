package decision

import (
	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// RevenueExample uses synthetic evidence and two real AIP Logic definitions.
// It only recommends review; it does not accept a financial fact.
type Example struct {
	Cases     []functions.UnitTestCase `json:"cases"`
	Baseline  functions.Definition     `json:"baseline"`
	Candidate functions.Definition     `json:"candidate"`
}

func RevenueExample() Example {
	build := func(version string, requireOriginal bool) functions.Definition {
		blocks := []functions.LogicBlock{
			{ID: "compare", Kind: "expression", Title: "核对同口径收入", OutputVar: "conflict", Expression: "audit_fen != reported_fen"},
		}
		if requireOriginal {
			blocks = append(blocks, functions.LogicBlock{ID: "evidence", Kind: "conditional", Title: "核对原件", OutputVar: "review", ConditionExpr: "has_original", ThenExpr: "conflict", ElseExpr: "true"})
		}
		return functions.Definition{
			Spec: schema.FunctionSpec{
				DefinitionEnvelope: schema.DefinitionEnvelope{ID: "revenue_review", Name: "营业收入复核建议", Version: version},
				Mode:               "calculation", Deterministic: true,
				Inputs: []schema.FunctionPort{
					{Name: "audit_fen", Type: "money_fen", Required: true},
					{Name: "reported_fen", Type: "money_fen", Required: true},
					{Name: "has_original", Type: "boolean", Required: true},
				},
				Outputs: []schema.FunctionPort{{Name: "review", Type: "boolean", Required: true}},
			},
			Implementation: functions.Implementation{Kind: "aip_logic", LogicGraph: &functions.LogicGraph{Blocks: blocks}},
			Revision:       1,
		}
	}
	return Example{
		Baseline: build("1.0.0", false), Candidate: build("1.1.0", true),
		Cases: []functions.UnitTestCase{
			{ID: "REV-01", Name: "金额一致，原件齐全", Inputs: map[string]any{"audit_fen": 12000000000, "reported_fen": 12000000000, "has_original": true}, Expected: map[string]any{"review": false}},
			{ID: "REV-02", Name: "同口径收入冲突", Inputs: map[string]any{"audit_fen": 12000000000, "reported_fen": 13500000000, "has_original": true}, Expected: map[string]any{"review": true}},
			{ID: "REV-03", Name: "金额一致，原件缺失", Inputs: map[string]any{"audit_fen": 12000000000, "reported_fen": 12000000000, "has_original": false}, Expected: map[string]any{"review": true}},
		},
	}
}
