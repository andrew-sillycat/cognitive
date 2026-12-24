package graph

import (
	"cmp"
	"context"
	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

// Evaluator runs the same pinned computations for HTTP, Skills and read-only evaluations.
type Evaluator struct {
	Functions *functions.Service
	Runtime   *logicruntime.Runtime
}

func (adapter Evaluator) EvaluateFunction(ctx context.Context, namespace string, def functions.Definition, inputs map[string]any) (map[string]any, error) {
	if adapter.Functions == nil {
		return nil, query.ErrInvalid
	}
	run, err := aipfunction.EvaluateDefinition(ctx, adapter.Functions, namespace, def, inputs)
	if err != nil || run == nil {
		return nil, cmp.Or(err, query.ErrInvalid)
	}
	return run.Outputs, nil
}

func (adapter Evaluator) EvaluateRule(ctx context.Context, namespace, ruleID, version, actor string, inputs map[string]any) (bool, error) {
	if adapter.Runtime == nil {
		return false, query.ErrInvalid
	}
	run, err := adapter.Runtime.RunPinned(ctx, namespace, ruleID, version, actor, inputs, false)
	if err != nil {
		return false, err
	}
	if run == nil || run.Status != "completed" || (version != "" && run.Version != version) {
		return false, query.ErrInvalid
	}
	out := run.Output
	if obj, ok := out.(map[string]any); ok {
		out = obj["matched"]
	}
	matched, ok := out.(bool)
	if !ok {
		return false, query.ErrInvalid
	}
	return matched, nil
}
