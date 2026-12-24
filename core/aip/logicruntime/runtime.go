// Package logicruntime dispatches versioned Logic assets and records actual runs.
package logicruntime

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"dintal.io/harvest/aip/logic"
	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Runtime struct {
	Store *logicassets.Store
	Code  *DockerCodeExecutor
}
type contract struct {
	Inputs              []schema.LogicPortDef               `json:"inputs"`
	Output              *schema.LogicPortDef                `json:"output"`
	PortValidations     *logicassets.PortValidationBindings `json:"port_validations,omitempty"`
	LegacyValueBindings json.RawMessage                     `json:"value_bindings,omitempty"`
}
type rule struct {
	Fact     string `json:"fact"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}
type editor struct {
	MigrationIssues  []string    `json:"migrationIssues"`
	CodeSource       string      `json:"codeSource"`
	CodeEntry        string      `json:"codeEntry"`
	CodeLanguage     string      `json:"codeLanguage"`
	CodeRuntime      string      `json:"codeRuntime"`
	BlockGraph       *blockGraph `json:"blockGraph"`
	Expression       string      `json:"expression"`
	RuleMode         string      `json:"ruleMode"`
	Rules            []rule      `json:"rules"`
	ThenValue        string      `json:"thenValue"`
	ElseValue        string      `json:"elseValue"`
	ComplexCondition bool        `json:"complexCondition"`
	Evidence         []string    `json:"evidence"`
}
type plan struct {
	Contract     contract
	Editor       editor
	Expression   string
	Graph        *blockGraph
	Calls        map[string]*plan
	Dependencies []logicassets.Dependency
	Code         *codeRequest
	Executor     *DockerCodeExecutor
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", logicassets.ErrInvalid, fmt.Sprintf(format, args...))
}

func primitive(kind string) string {
	switch strings.ToLower(kind) {
	case "string":
		return "string"
	case "bool", "boolean":
		return "boolean"
	case "int", "integer", "long":
		return "integer"
	case "float", "double", "number":
		return "number"
	case "date":
		return "date"
	case "timestamp":
		return "timestamp"
	}
	return ""
}

// compile refuses configurations whose semantics are not implemented. A saved
// snapshot may contain them; it cannot be activated merely because JSON is valid.
func compile(d logicassets.Definition) (*plan, error) {
	if d.Implementation.Kind != "rule" && d.Implementation.Kind != "orchestration" && d.Implementation.Kind != "code" {
		return nil, invalid("%s executor is not connected yet", d.Implementation.Kind)
	}
	p := &plan{}
	if err := json.Unmarshal(d.Contract, &p.Contract); err != nil {
		return nil, invalid("invalid contract")
	}
	if p.Contract.Output == nil || p.Contract.Output.Name == "" || !supportedType(p.Contract.Output.Type) {
		return nil, invalid("a named output with a supported type is required")
	}
	inputs := map[string]schema.LogicPortDef{}
	for _, port := range p.Contract.Inputs {
		if port.Name == "" || !supportedType(port.Type) {
			return nil, invalid("input name/type is not supported: %s", port.Name)
		}
		if _, exists := inputs[port.Name]; exists {
			return nil, invalid("duplicate input: %s", port.Name)
		}
		inputs[port.Name] = port
	}
	var config struct {
		Editor editor `json:"editor"`
	}
	if err := json.Unmarshal(d.Implementation.Config, &config); err != nil {
		return nil, invalid("invalid implementation")
	}
	p.Editor = config.Editor
	if len(p.Editor.MigrationIssues) > 0 {
		return nil, invalid("migration is incomplete: %s", strings.Join(p.Editor.MigrationIssues, "; "))
	}
	if d.Implementation.Kind == "code" {
		if p.Editor.CodeLanguage != "python" || len(p.Editor.CodeSource) == 0 || len(p.Editor.CodeSource) > 32000 || !entryPattern.MatchString(p.Editor.CodeEntry) || !imagePattern.MatchString(p.Editor.CodeRuntime) {
			return nil, invalid("Python source, entry and digest-pinned runtime are required")
		}
		p.Code = &codeRequest{Mode: "run", Source: p.Editor.CodeSource, Entry: p.Editor.CodeEntry}
		return p, nil
	}
	if d.Implementation.Kind == "orchestration" {
		if p.Editor.BlockGraph == nil {
			return nil, invalid("block graph required")
		}
		p.Graph = p.Editor.BlockGraph
		return p, nil
	}
	for _, port := range p.Contract.Inputs {
		if primitive(port.Type) == "" {
			return nil, invalid("rule input requires a scalar type")
		}
	}
	if p.Editor.ComplexCondition || len(p.Editor.Evidence) > 0 {
		return nil, invalid("complex conditions and evidence constraints require their executor")
	}
	if p.Editor.RuleMode != "" && p.Editor.RuleMode != "conditions" && p.Editor.RuleMode != "expression" {
		return nil, invalid("unknown rule mode")
	}
	if p.Editor.RuleMode == "expression" || p.Editor.RuleMode == "" && p.Editor.Expression != "" {
		refs, err := logic.AnalyzeExpression(p.Editor.Expression)
		if err != nil {
			return nil, invalid("%v", err)
		}
		for _, ref := range refs {
			if _, ok := inputs[ref]; !ok {
				return nil, invalid("expression references undeclared input: %s", ref)
			}
		}
		p.Expression = p.Editor.Expression
		return p, nil
	}
	if len(p.Editor.Rules) == 0 || len(p.Editor.Rules) > 128 {
		return nil, invalid("1–128 rules required")
	}
	for _, r := range p.Editor.Rules {
		port, exists := inputs[r.Fact]
		if !exists {
			return nil, invalid("rule references undeclared input: %s", r.Fact)
		}
		switch r.Operator {
		case "eq":
			if _, err := comparisonValue(r.Value, port.Type); err != nil {
				return nil, err
			}
		case "gt":
			if primitive(port.Type) != "number" && primitive(port.Type) != "integer" {
				return nil, invalid("gt requires numeric input")
			}
			if _, err := comparisonValue(r.Value, port.Type); err != nil {
				return nil, err
			}
		case "contains", "non_empty":
			if primitive(port.Type) != "string" {
				return nil, invalid("%s requires string input", r.Operator)
			}
			if r.Operator == "contains" {
				if _, ok := r.Value.(string); !ok {
					return nil, invalid("contains value must be a string")
				}
			}
		default:
			return nil, invalid("unsupported operator: %s", r.Operator)
		}
	}
	if primitive(p.Contract.Output.Type) != "boolean" || p.Editor.ThenValue != "" || p.Editor.ElseValue != "" {
		for _, value := range []string{p.Editor.ThenValue, p.Editor.ElseValue} {
			var output any
			if json.Unmarshal([]byte(value), &output) != nil || !matches(output, p.Contract.Output.Type) {
				return nil, invalid("both THEN and ELSE must match the output type")
			}
		}
	}
	return p, nil
}

func comparisonValue(value any, kind string) (any, error) {
	text, ok := value.(string)
	if ok && primitive(kind) != "string" && primitive(kind) != "date" && primitive(kind) != "timestamp" {
		switch primitive(kind) {
		case "boolean":
			v, err := strconv.ParseBool(text)
			if err == nil {
				return v, nil
			}
		case "number", "integer":
			if v, err := strconv.ParseInt(text, 10, 64); err == nil {
				// Keep Integer editor literals within the UI's safe range.
				// Typed facts from pinned operations retain the full int64 range.
				if primitive(kind) == "integer" && (v < -9007199254740991 || v > 9007199254740991) {
					return nil, invalid("integer editor literal outside safe range")
				}
				return v, nil
			}
			v, err := strconv.ParseFloat(text, 64)
			if err == nil && matches(v, kind) {
				return v, nil
			}
		}
		return nil, invalid("comparison value does not match %s", kind)
	}
	if !matches(value, kind) {
		return nil, invalid("comparison value does not match %s", kind)
	}
	return value, nil
}

// Numeric editor rules may compare an integer fact with a JSON number.
// Do not round either operand to the representation of the other one.
func compareEditorNumbers(a, b any) (int, error) {
	number := func(v any) *big.Rat {
		switch n := v.(type) {
		case int:
			return new(big.Rat).SetInt64(int64(n))
		case int64:
			return new(big.Rat).SetInt64(n)
		case float64:
			return new(big.Rat).SetFloat64(n)
		}
		return nil
	}
	left, right := number(a), number(b)
	if left == nil || right == nil {
		return 0, invalid("invalid numeric comparison")
	}
	return left.Cmp(right), nil
}

func exactFacts(facts map[string]any) bool {
	integer := false
	for _, v := range facts {
		switch v.(type) {
		case int64:
			integer = true
		case int, bool, string, float64, json.Number:
		default:
			return false
		}
	}
	return integer
}

func matches(value any, kind string) bool {
	if strings.HasSuffix(kind, "[]") {
		items, ok := value.([]any)
		if !ok || len(items) > 1000 {
			return false
		}
		for _, item := range items {
			if !matches(item, strings.TrimSuffix(kind, "[]")) {
				return false
			}
		}
		return true
	}
	switch primitive(kind) {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "date", "timestamp":
		text, ok := value.(string)
		if !ok {
			return false
		}
		layout := "2006-01-02"
		if primitive(kind) == "timestamp" {
			layout = time.RFC3339Nano
		}
		_, err := time.Parse(layout, text)
		return err == nil
	case "number", "integer":
		switch value.(type) {
		case int, int64:
			return true
		}
		v, ok := value.(float64)
		return ok && !math.IsNaN(v) && !math.IsInf(v, 0) && (primitive(kind) != "integer" || math.Trunc(v) == v && math.Abs(v) <= 9007199254740991)
	}
	return false
}

func (r *Runtime) Activate(ctx context.Context, space, id, version string, expected int64) (*logicassets.Active, error) {
	v, err := r.Store.GetVersion(ctx, space, id, version)
	if err != nil {
		return nil, err
	}
	if _, err = r.prepare(ctx, space, v, map[string]bool{}); err != nil {
		return nil, err
	}
	return r.Store.SetActive(ctx, space, id, version, expected)
}

func (r *Runtime) Run(ctx context.Context, space, id, actor string, inputs map[string]any) (*logicassets.Run, error) {
	return r.RunPinned(ctx, space, id, "", actor, inputs, true)
}

func (r *Runtime) RunPinned(ctx context.Context, space, id, pinned, actor string, inputs map[string]any, persist bool) (*logicassets.Run, error) {
	return r.runVersion(ctx, r.Store.Reader, space, id, pinned, actor, inputs, persist, false)
}

// RunTransactionalRule reuses the normal compiler, contract checks and execution.
// No orchestration, external code, or writes outside the caller's transaction.
func (r *Runtime) RunTransactionalRule(ctx context.Context, reader *logicassets.Reader, space, id, pinned, actor string, inputs map[string]any) (*logicassets.Run, error) {
	if pinned == "" {
		return nil, logicassets.ErrConflict
	}
	return r.runVersion(ctx, reader, space, id, pinned, actor, inputs, false, true)
}
// ReplayHistoricalVersion evaluates an explicit immutable snapshot version in
// read-only mode (persist=false) without requiring it to still be the active
// live version. Blank version tags and external Docker code assets are refused,
// and zero rows are written to the run ledger.
func (r *Runtime) ReplayHistoricalVersion(ctx context.Context, space, id, version, actor string, inputs map[string]any) (*logicassets.Run, error) {
	if r == nil || r.Store == nil || strings.TrimSpace(space) == "" || strings.TrimSpace(id) == "" || strings.TrimSpace(version) == "" {
		return nil, logicassets.ErrInvalid
	}
	v, err := r.Store.GetVersion(ctx, space, id, version)
	if err != nil {
		return nil, err
	}
	if v.ID != id || v.Implementation.Kind == "code" {
		return nil, invalid("historical replay requires a deterministic non-code immutable version")
	}
	return r.executePreparedVersion(ctx, space, v, actor, inputs, false)
}

func (r *Runtime) runVersion(ctx context.Context, reader *logicassets.Reader, space, id, pinned, actor string, inputs map[string]any, persist, ruleOnly bool) (*logicassets.Run, error) {
	active, err := reader.GetActive(ctx, space, id)
	if err != nil {
		return nil, err
	}
	if pinned != "" && active.Version != pinned {
		return nil, logicassets.ErrConflict
	}
	v, err := reader.GetVersion(ctx, space, id, active.Version)
	if err != nil {
		return nil, err
	}
	if ruleOnly && (v.ID != id || v.Implementation.Kind != "rule") {
		return nil, logicassets.ErrConflict
	}
	return r.executePreparedVersion(ctx, space, v, actor, inputs, persist)
}

func (r *Runtime) executePreparedVersion(ctx context.Context, space string, v *logicassets.Version, actor string, inputs map[string]any, persist bool) (*logicassets.Run, error) {
	id := v.ID
	p, err := r.prepare(ctx, space, v, map[string]bool{})
	if err != nil {
		return nil, err
	}
	// Scalar rules must not round-trip integer facts through JSON floats.
	var facts map[string]any
	if p.Code == nil && p.Graph == nil && exactFacts(inputs) {
		facts = maps.Clone(inputs)
	} else {
		raw, err := json.Marshal(inputs)
		if err != nil {
			return nil, invalid("inputs are not JSON")
		}
		if err = json.Unmarshal(raw, &facts); err != nil {
			return nil, invalid("inputs are not an object")
		}
	}
	run := logicassets.Run{ID: rand.Text(), LogicID: id, Version: v.Version, Actor: actor, Status: "running", Inputs: facts, StartedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"), Trace: []logicassets.RunStep{{Stage: "resolve", Status: "completed", Detail: "immutable version " + v.Version}}}
	run.Dependencies = p.Dependencies
	if persist {
		if err = r.Store.CreateRun(ctx, space, run); err != nil {
			return nil, err
		}
	}
	output, executionErr := executeTrace(ctx, p, facts, &run.Trace)
	run.FinishedAt = time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	run.Output = output
	run.Status = "completed"
	if executionErr != nil {
		run.Status = "failed"
		run.Error = executionErr.Error()
	}
	stage := "rule"
	if p.Graph != nil {
		stage = "orchestration"
	}
	if p.Code != nil {
		stage = "code"
	}
	if p.Expression != "" {
		stage = "expression"
	}
	run.Trace = append(run.Trace, logicassets.RunStep{Stage: stage, Status: run.Status, Detail: run.Error})
	if !persist {
		return &run, nil
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err = r.Store.FinishRun(finish, space, run); err != nil {
		return nil, err
	}
	return &run, nil
}

func execute(ctx context.Context, p *plan, facts map[string]any) (any, error) {
	return executeTrace(ctx, p, facts, nil)
}
func executeTrace(ctx context.Context, p *plan, facts map[string]any, trace *[]logicassets.RunStep) (result any, executionErr error) {
	defer func() {
		if executionErr == nil && p.Contract.PortValidations != nil && p.Contract.PortValidations.Output != nil && p.Contract.Output != nil {
			if err := schema.ValidateScalarValue(p.Contract.Output.Type, result, p.Contract.PortValidations.Output); err != nil {
				executionErr = invalid("output validation: %v", err)
			}
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ports := map[string]schema.LogicPortDef{}
	for _, port := range p.Contract.Inputs {
		ports[port.Name] = port
		value, exists := facts[port.Name]
		if !exists && !port.Required {
			continue
		}
		if !exists || !matches(value, port.Type) {
			return nil, invalid("missing or invalid input: %s", port.Name)
		}
		if p.Contract.PortValidations != nil {
			if valDef, ok := p.Contract.PortValidations.Inputs[port.Name]; ok {
				v := valDef
				if err := schema.ValidateScalarValue(port.Type, value, &v); err != nil {
					return nil, invalid("input %s validation: %v", port.Name, err)
				}
			}
		}
	}
	for key := range facts {
		if _, ok := ports[key]; !ok {
			return nil, invalid("undeclared input: %s", key)
		}
	}
	if p.Code != nil {
		request := *p.Code
		request.Inputs = facts
		output, err := p.Executor.invoke(ctx, request)
		if err != nil {
			return nil, err
		}
		if !matches(output, p.Contract.Output.Type) {
			return nil, invalid("code output violates contract")
		}
		return output, nil
	}
	if p.Graph != nil {
		output, err := executeGraph(ctx, p, facts, trace)
		if err != nil {
			return nil, err
		}
		if !matches(output, p.Contract.Output.Type) {
			return nil, invalid("graph output violates contract")
		}
		return output, nil
	}
	if p.Expression != "" {
		evaluate := logic.EvalExpression
		if exactFacts(facts) {
			evaluate = logic.EvalExactExpression
		}
		output, err := evaluate(p.Expression, facts)
		if err != nil {
			return nil, err
		}
		if !matches(output, p.Contract.Output.Type) {
			return nil, invalid("expression output violates contract")
		}
		return output, nil
	}
	matched := true
	for _, r := range p.Editor.Rules {
		value, exists := facts[r.Fact]
		if !exists {
			return nil, invalid("rule input is missing: %s", r.Fact)
		}
		var ok bool
		switch r.Operator {
		case "eq", "gt":
			kind := ports[r.Fact].Type
			expected, err := comparisonValue(r.Value, kind)
			if err != nil {
				return nil, err
			}
			if primitive(kind) == "integer" || primitive(kind) == "number" {
				cmp, err := compareEditorNumbers(value, expected)
				if err != nil {
					return nil, err
				}
				ok = r.Operator == "eq" && cmp == 0 || r.Operator == "gt" && cmp > 0
			} else {
				ok = value == expected
			}
		case "contains":
			expected, isString := r.Value.(string)
			if !isString {
				return nil, invalid("contains value must be a string")
			}
			ok = strings.Contains(value.(string), expected)
		case "non_empty":
			ok = strings.TrimSpace(value.(string)) != ""
		}
		matched = matched && ok
	}
	var output any = matched
	if p.Editor.ThenValue != "" || p.Editor.ElseValue != "" {
		text := p.Editor.ElseValue
		if matched {
			text = p.Editor.ThenValue
		}
		if err := json.Unmarshal([]byte(text), &output); err != nil {
			return nil, err
		}
	}
	if !matches(output, p.Contract.Output.Type) {
		return nil, invalid("output violates contract")
	}
	return output, nil
}
