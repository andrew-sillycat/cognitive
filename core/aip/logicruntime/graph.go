package logicruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"dintal.io/harvest/aip/logic"
	"dintal.io/harvest/foundry/logicassets"
)

type blockGraph struct {
	Blocks []block `json:"blocks"`
	Output struct {
		Source string `json:"source"`
	} `json:"output"`
}
type block struct {
	SetID         string            `json:"setId"`
	SetRevision   int               `json:"setRevision"`
	ID            string            `json:"id"`
	Kind          string            `json:"kind"`
	OutputName    string            `json:"outputName"`
	OutputType    string            `json:"outputType"`
	Expression    string            `json:"expression"`
	LogicRef      string            `json:"logicRef"`
	Version       string            `json:"version"`
	Arguments     map[string]string `json:"arguments"`
	ArgumentsJSON string            `json:"argumentsJSON"`
	When          struct {
		Variable string `json:"variable"`
		Operator string `json:"operator"`
		Value    any    `json:"value"`
	} `json:"when"`
	ThenMode    string  `json:"thenMode"`
	ElseMode    string  `json:"elseMode"`
	ThenExit    string  `json:"thenExit"`
	ElseExit    string  `json:"elseExit"`
	ThenBlocks  []block `json:"thenBlocks"`
	ElseBlocks  []block `json:"elseBlocks"`
	Over        string  `json:"over"`
	ItemVar     string  `json:"itemVar"`
	BodyBlocks  []block `json:"bodyBlocks"`
	CollectFrom string  `json:"collectFrom"`
}

var variablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func supportedType(kind string) bool {
	if len(kind) > 128 {
		return false
	}
	for i := 0; strings.HasSuffix(kind, "[]"); i++ {
		if i >= 8 {
			return false
		}
		kind = strings.TrimSuffix(kind, "[]")
	}
	return primitive(kind) != ""
}
func ref(value string) string { return strings.TrimPrefix(value, "/") }
func copyTypes(src map[string]string) map[string]string {
	out := map[string]string{}
	for key, value := range src {
		out[key] = value
	}
	return out
}

func (r *Runtime) prepare(ctx context.Context, space string, v *logicassets.Version, path map[string]bool) (*plan, error) {
	if ctx.Value(budgetKey{}) == nil {
		ctx = context.WithValue(ctx, budgetKey{}, &budget{steps: 10000})
	}
	if err := step(ctx); err != nil {
		return nil, err
	}
	key := v.ID + "@" + v.Version
	if path[key] || len(path) >= 16 {
		return nil, invalid("cyclic or too deep Logic dependency: %s", key)
	}
	path[key] = true
	defer delete(path, key)
	p, err := compile(v.Definition)
	if err != nil {
		return nil, err
	}
	if err := r.bindValues(ctx, space, v, p); err != nil {
		return nil, err
	}
	if p.Code != nil {
		if r.Code == nil || r.Code.Image != p.Editor.CodeRuntime {
			return nil, invalid("code runtime digest is not configured on this host")
		}
		executor := *r.Code
		p.Executor = &executor
		request := *p.Code
		request.Mode = "validate"
		if _, err := p.Executor.invoke(ctx, request); err != nil {
			return nil, invalid("code validation failed: %v", err)
		}
		p.Dependencies = append(p.Dependencies, logicassets.Dependency{Kind: "runtime", ID: "python", Version: executor.Image})
	}
	if p.Graph == nil {
		return p, nil
	}
	p.Calls = map[string]*plan{}
	env := map[string]string{}
	for _, port := range p.Contract.Inputs {
		env[port.Name] = port.Type
	}
	ids := map[string]bool{}
	count := 0
	deps := map[string]logicassets.Dependency{}
	for _, dep := range p.Dependencies {
		deps[dep.Kind+":"+dep.ID+"@"+dep.Version] = dep
	}
	checkExpression := func(expression string, scope map[string]string) error {
		refs, err := logic.AnalyzeExpression(expression)
		if err != nil {
			return invalid("%v", err)
		}
		for _, name := range refs {
			kind, ok := scope[name]
			if !ok {
				return invalid("unknown variable: %s", name)
			}
			if primitive(kind) == "" && expression != name {
				return invalid("array variables can only be passed directly: %s", name)
			}
		}
		return nil
	}
	var check func([]block, map[string]string, int) error
	check = func(blocks []block, scope map[string]string, depth int) error {
		if depth > 16 {
			return invalid("graph nesting exceeds 16")
		}
		for _, b := range blocks {
			if err := step(ctx); err != nil {
				return err
			}
			count++
			if count > 128 || b.ID == "" || ids[b.ID] {
				return invalid("too many blocks or duplicate/missing block identity")
			}
			ids[b.ID] = true
			if !variablePattern.MatchString(b.OutputName) || !supportedType(b.OutputType) {
				return invalid("invalid output at %s", b.ID)
			}
			if _, exists := scope[b.OutputName]; exists {
				return invalid("output shadows variable: %s", b.OutputName)
			}
			switch b.Kind {
			case "object_set_count":
				if b.SetID == "" || b.SetRevision < 1 || primitive(b.OutputType) != "number" {
					return invalid("object set count requires a pinned set and Number output")
				}
				version := fmt.Sprint(b.SetRevision)
				deps["object_set:"+b.SetID+"@"+version] = logicassets.Dependency{Kind: "object_set", ID: b.SetID, Version: version}
			case "expression":
				if err := checkExpression(b.Expression, scope); err != nil {
					return err
				}
			case "logic":
				arguments, err := nodeArguments(b)
				if err != nil {
					return err
				}
				if b.LogicRef == "" || b.Version == "" {
					return invalid("Logic call requires identity and fixed version")
				}
				child, err := r.Store.GetVersion(ctx, space, b.LogicRef, b.Version)
				if err != nil {
					return invalid("unresolved Logic dependency %s@%s", b.LogicRef, b.Version)
				}
				cp, err := r.prepare(ctx, space, child, path)
				if err != nil {
					return err
				}
				if !strings.EqualFold(cp.Contract.Output.Type, b.OutputType) {
					return invalid("call output type mismatch")
				}
				declared := map[string]bool{}
				for _, port := range cp.Contract.Inputs {
					declared[port.Name] = true
					expression, exists := arguments[port.Name]
					if !exists && !port.Required {
						continue
					}
					if !exists {
						return invalid("call argument missing: %s", port.Name)
					}
					if err := checkExpression(expression, scope); err != nil {
						return err
					}
				}
				for arg := range arguments {
					if !declared[arg] {
						return invalid("unknown call argument: %s", arg)
					}
				}
				p.Calls[b.ID] = cp
				deps["logic:"+child.ID+"@"+child.Version] = logicassets.Dependency{Kind: "logic", ID: child.ID, Version: child.Version}
				for _, dep := range cp.Dependencies {
					deps[dep.Kind+":"+dep.ID+"@"+dep.Version] = dep
				}
			case "conditional":
				kind, exists := scope[ref(b.When.Variable)]
				if !exists {
					return invalid("unknown condition variable")
				}
				if _, err := comparisonValue(b.When.Value, kind); err != nil {
					return err
				}
				switch b.When.Operator {
				case "==", "!=":
					if primitive(kind) == "" {
						return invalid("condition requires scalar")
					}
				case ">", ">=", "<", "<=":
					if primitive(kind) != "number" && primitive(kind) != "integer" {
						return invalid("condition requires numeric value")
					}
				default:
					return invalid("unsupported condition operator")
				}
				for _, branch := range []struct {
					mode, exit string
					blocks     []block
				}{{b.ThenMode, b.ThenExit, b.ThenBlocks}, {b.ElseMode, b.ElseExit, b.ElseBlocks}} {
					local := copyTypes(scope)
					if branch.mode == "path" {
						if err := check(branch.blocks, local, depth+1); err != nil {
							return err
						}
					} else if branch.mode != "variable" {
						return invalid("branch mode is not configured")
					}
					if kind, ok := local[ref(branch.exit)]; !ok || !strings.EqualFold(kind, b.OutputType) {
						return invalid("branch exit missing or type mismatch")
					}
				}
			case "loop":
				kind, exists := scope[ref(b.Over)]
				if !exists || !strings.HasSuffix(kind, "[]") {
					return invalid("loop requires an array")
				}
				if !variablePattern.MatchString(b.ItemVar) {
					return invalid("invalid loop item variable")
				}
				local := copyTypes(scope)
				if _, exists := local[b.ItemVar]; exists {
					return invalid("loop item shadows variable")
				}
				local[b.ItemVar] = strings.TrimSuffix(kind, "[]")
				if err := check(b.BodyBlocks, local, depth+1); err != nil {
					return err
				}
				if kind, ok := local[ref(b.CollectFrom)]; !ok || !strings.EqualFold(kind+"[]", b.OutputType) {
					return invalid("loop collection type mismatch")
				}
			default:
				return invalid("block executor is not connected: %s", b.Kind)
			}
			scope[b.OutputName] = b.OutputType
		}
		return nil
	}
	if err := check(p.Graph.Blocks, env, 0); err != nil {
		return nil, err
	}
	if kind, exists := env[ref(p.Graph.Output.Source)]; !exists || !strings.EqualFold(kind, p.Contract.Output.Type) {
		return nil, invalid("graph output source missing or type mismatch")
	}
	keys := make([]string, 0, len(deps))
	for key := range deps {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	p.Dependencies = nil
	for _, key := range keys {
		p.Dependencies = append(p.Dependencies, deps[key])
	}
	return p, nil
}

type budgetKey struct{}
type budget struct{ steps int }

func step(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b := ctx.Value(budgetKey{}).(*budget)
	b.steps--
	if b.steps < 0 {
		return invalid("graph execution exceeds 10000 steps")
	}
	return nil
}
func copyValues(src map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range src {
		out[key] = value
	}
	return out
}

func executeGraph(ctx context.Context, p *plan, facts map[string]any, trace *[]logicassets.RunStep) (any, error) {
	if ctx.Value(budgetKey{}) == nil {
		ctx = context.WithValue(ctx, budgetKey{}, &budget{steps: 10000})
	}
	var run func([]block, map[string]any) error
	run = func(blocks []block, scope map[string]any) error {
		for _, b := range blocks {
			if err := step(ctx); err != nil {
				return err
			}
			var value any
			var err error
			switch b.Kind {
			case "object_set_count":
				value, err = countMembers(ctx, b.SetID, b.SetRevision)
			case "expression":
				value, err = logic.EvalExpression(b.Expression, scope)
			case "logic":
				arguments, e := nodeArguments(b)
				if e != nil {
					return e
				}
				args := map[string]any{}
				for name, expression := range arguments {
					args[name], err = logic.EvalExpression(expression, scope)
					if err != nil {
						break
					}
				}
				if err == nil {
					value, err = executeTrace(ctx, p.Calls[b.ID], args, trace)
				}
			case "conditional":
				got, exists := scope[ref(b.When.Variable)]
				if !exists {
					return invalid("condition input missing")
				}
				expected, e := comparisonValue(b.When.Value, inferScalar(got))
				if e != nil {
					return e
				}
				matched := false
				switch b.When.Operator {
				case "==":
					matched = got == expected
				case "!=":
					matched = got != expected
				default:
					a, ok := got.(float64)
					bv, bok := expected.(float64)
					if !ok || !bok {
						return invalid("condition value type mismatch")
					}
					switch b.When.Operator {
					case ">":
						matched = a > bv
					case ">=":
						matched = a >= bv
					case "<":
						matched = a < bv
					case "<=":
						matched = a <= bv
					}
				}
				mode, exit, branch := b.ElseMode, b.ElseExit, b.ElseBlocks
				if matched {
					mode, exit, branch = b.ThenMode, b.ThenExit, b.ThenBlocks
				}
				local := copyValues(scope)
				if mode == "path" {
					err = run(branch, local)
				}
				value = local[ref(exit)]
			case "loop":
				items, ok := scope[ref(b.Over)].([]any)
				if !ok {
					return invalid("loop input is not an array")
				}
				collected := []any{}
				for _, item := range items {
					if err = step(ctx); err != nil {
						break
					}
					local := copyValues(scope)
					local[b.ItemVar] = item
					if err = run(b.BodyBlocks, local); err != nil {
						break
					}
					collected = append(collected, local[ref(b.CollectFrom)])
				}
				value = collected
			}
			if err == nil && !matches(value, b.OutputType) {
				err = invalid("node output type mismatch: %s", b.ID)
			}
			if err == nil {
				err = boundedGraphValue(value)
			}
			if trace != nil {
				status := "completed"
				detail := b.ID
				if b.Kind == "logic" {
					detail += " → " + b.LogicRef + "@" + b.Version
				}
				if err != nil {
					status = "failed"
					detail += " · " + err.Error()
				}
				*trace = append(*trace, logicassets.RunStep{Stage: b.Kind, Status: status, Detail: detail})
			}
			if err != nil {
				return fmt.Errorf("block %s: %w", b.ID, err)
			}
			scope[b.OutputName] = value
		}
		return nil
	}
	scope := copyValues(facts)
	if err := run(p.Graph.Blocks, scope); err != nil {
		return nil, err
	}
	return scope[ref(p.Graph.Output.Source)], nil
}

// Count expanded values, including repeated references, before serializing runs.
func boundedGraphValue(value any) error {
	count, bytes := 0, 0
	var check func(any) error
	check = func(v any) error {
		count++
		if count > 10000 {
			return invalid("node output exceeds 10000 values")
		}
		switch x := v.(type) {
		case string:
			bytes += len(x)
			if bytes > 1<<20 {
				return invalid("node output exceeds 1 MiB")
			}
		case []any:
			for _, item := range x {
				if err := check(item); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return check(value)
}
func inferScalar(value any) string {
	switch value.(type) {
	case bool:
		return "Boolean"
	case string:
		return "String"
	case float64:
		return "Number"
	}
	return ""
}

func nodeArguments(b block) (map[string]string, error) {
	if b.ArgumentsJSON == "" {
		return b.Arguments, nil
	}
	var args map[string]string
	if err := json.Unmarshal([]byte(b.ArgumentsJSON), &args); err != nil || args == nil {
		return nil, invalid("call argument mapping must be a JSON object of expressions")
	}
	return args, nil
}

func (r *Runtime) Dependencies(ctx context.Context, space, id, version string) ([]logicassets.Dependency, error) {
	var v *logicassets.Version
	if version == "draft" {
		d, err := r.Store.GetDraft(ctx, space, id)
		if err != nil {
			return nil, err
		}
		v = &logicassets.Version{Draft: *d, Version: "draft"}
	} else {
		var err error
		v, err = r.Store.GetVersion(ctx, space, id, version)
		if err != nil {
			return nil, err
		}
	}
	p, err := r.prepare(ctx, space, v, map[string]bool{})
	if err != nil {
		return nil, err
	}
	deps := p.Dependencies
	if deps == nil {
		deps = []logicassets.Dependency{}
	}
	return deps, nil
}
