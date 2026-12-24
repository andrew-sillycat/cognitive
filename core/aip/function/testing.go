package function

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var ErrImplementationPending = errors.New("implementation pending: 执行器尚未绑定")

type TestRequest struct {
	Definition functions.Definition `json:"definition"`
	Inputs     map[string]any       `json:"inputs"`
	Expected   map[string]any       `json:"expected,omitempty"`
	MaxSteps   int                  `json:"max_steps,omitempty"`
}
type TestResult struct {
	FunctionID        string           `json:"function_id"`
	Version           string           `json:"version"`
	Revision          int64            `json:"revision"`
	Digest            string           `json:"digest"`
	Inputs            map[string]any   `json:"inputs"`
	Outputs           map[string]any   `json:"outputs"`
	Passed            *bool            `json:"passed"`
	DurationMS        float64          `json:"duration_ms"`
	ImplementationRef string           `json:"implementation_ref"`
	Steps             []BlockStepTrace `json:"steps,omitempty"`
	Paused            bool             `json:"paused,omitempty"`
}

type UnitTestRunResult struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Inputs     map[string]any   `json:"inputs"`
	Expected   map[string]any   `json:"expected"`
	Outputs    map[string]any   `json:"outputs,omitempty"`
	Passed     bool             `json:"passed"`
	Error      string           `json:"error,omitempty"`
	DurationMS float64          `json:"duration_ms"`
	Steps      []BlockStepTrace `json:"steps,omitempty"`
}

func TestDefinition(ctx context.Context, contracts *functions.Service, namespace string, req TestRequest) (*TestResult, error) {
	return TestDefinitionWithScope(ctx, contracts, namespace, req, EvalScope{})
}

func TestDefinitionWithScope(ctx context.Context, contracts *functions.Service, namespace string, req TestRequest, evalScope EvalScope) (*TestResult, error) {
	if err := contracts.Validate(ctx, namespace, &req.Definition); err != nil {
		return nil, err
	}
	if req.MaxSteps > 0 {
		evalScope.MaxSteps = req.MaxSteps
	}
	f := req.Definition.Spec
	started := time.Now()
	got, err := EvaluateDefinitionWithScope(ctx, contracts, namespace, req.Definition, req.Inputs, evalScope)
	if err != nil {
		return nil, err
	}
	if req.Expected != nil && !got.Paused {
		if err := contracts.ValidateValues(ctx, namespace, f.Outputs, req.Expected); err != nil {
			return nil, err
		}
	}
	raw, _ := json.Marshal(struct {
		Definition functions.Definition
		Inputs     map[string]any
	}{req.Definition, req.Inputs})
	digest := sha256.Sum256(raw)
	result := &TestResult{
		FunctionID:        f.ID,
		Version:           f.Version,
		Revision:          req.Definition.Revision,
		Digest:            hex.EncodeToString(digest[:]),
		Inputs:            req.Inputs,
		Outputs:           got.Outputs,
		ImplementationRef: got.ImplementationRef,
		DurationMS:        float64(time.Since(started).Microseconds()) / 1000,
		Steps:             got.Steps,
		Paused:            got.Paused,
	}
	if req.Expected != nil && !got.Paused {
		passed := outputsMatchExpected(got.Outputs, req.Expected)
		result.Passed = &passed
	}
	return result, nil
}

func RunUnitTestSuite(
	ctx context.Context,
	contracts *functions.Service,
	namespace string,
	definition functions.Definition,
	evalScope EvalScope,
) ([]UnitTestRunResult, bool, error) {
	if err := contracts.Validate(ctx, namespace, &definition); err != nil {
		return nil, false, err
	}
	evalScope.MaxSteps = 0
	allPassed := true
	out := make([]UnitTestRunResult, 0, len(definition.UnitTests))
	for _, tc := range definition.UnitTests {
		started := time.Now()
		row := UnitTestRunResult{
			ID:       tc.ID,
			Name:     tc.Name,
			Inputs:   tc.Inputs,
			Expected: tc.Expected,
		}
		res, err := EvaluateDefinitionWithScope(ctx, contracts, namespace, definition, tc.Inputs, evalScope)
		row.DurationMS = float64(time.Since(started).Microseconds()) / 1000
		if err != nil {
			row.Passed = false
			row.Error = err.Error()
			allPassed = false
			out = append(out, row)
			continue
		}
		row.Outputs = res.Outputs
		row.Steps = res.Steps
		row.Passed = outputsMatchExpected(res.Outputs, tc.Expected)
		if !row.Passed {
			allPassed = false
		}
		out = append(out, row)
	}
	return out, allPassed, nil
}

func outputsMatchExpected(actual, expected map[string]any) bool {
	for k, expVal := range expected {
		actVal, exists := actual[k]
		if !exists {
			return false
		}
		expInt, expIsInt := toInt64(expVal)
		actInt, actIsInt := toInt64(actVal)
		if expIsInt && actIsInt {
			if expInt != actInt {
				return false
			}
			continue
		}
		aRaw, _ := json.Marshal(actVal)
		eRaw, _ := json.Marshal(expVal)
		if string(aRaw) != string(eRaw) {
			return false
		}
	}
	return true
}

func EvaluateDefinition(ctx context.Context, contracts *functions.Service, namespace string, definition functions.Definition, inputs map[string]any) (*RunResponse, error) {
	return EvaluateDefinitionWithScope(ctx, contracts, namespace, definition, inputs, EvalScope{})
}

func EvaluateDefinitionWithScope(ctx context.Context, contracts *functions.Service, namespace string, definition functions.Definition, inputs map[string]any, evalScope EvalScope) (*RunResponse, error) {
	if definition.BindingStatus != "ready" {
		return nil, ErrImplementationPending
	}
	if definition.Implementation.Kind == "aip_logic" {
		return evaluateAIPLogic(ctx, contracts, namespace, definition, inputs, evalScope)
	}
	if definition.Spec.Mode == "ontology_query" || definition.Implementation.Kind != "expression" {
		return nil, ErrImplementationPending
	}
	f := definition.Spec
	for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
		for _, p := range ports {
			if p.Type == "decimal" {
				return nil, fmt.Errorf("%w: decimal 精确计算尚未接入表达式执行器", ErrImplementationPending)
			}
		}
	}
	if err := contracts.ValidateValues(ctx, namespace, f.Inputs, inputs); err != nil {
		return nil, err
	}
	got, err := Evaluate(ctx, f, inputs)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", functions.ErrInvalid, err)
	}
	// Validate the output too: an expression cannot silently violate its signature.
	if err = contracts.ValidateValues(ctx, namespace, f.Outputs, got.Outputs); err != nil {
		return nil, err
	}
	return got, nil
}
