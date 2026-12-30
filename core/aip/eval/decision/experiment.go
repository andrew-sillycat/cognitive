// Package decision runs development comparisons on disclosed scalar examples.
// It has no production database, model client, or release authority.
package decision

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/foundry/functions"
)

type Report struct {
	Mode              string             `json:"mode"`
	ID                string             `json:"id"`
	StartedAt         time.Time          `json:"started_at"`
	DatasetDigest     string             `json:"dataset_digest"`
	DatasetTier       string             `json:"dataset_tier,omitempty"`
	ConfigHash        string             `json:"config_hash,omitempty"`
	RedlineViolations int                `json:"redline_violations"`
	Candidate         Summary            `json:"candidate"`
	Baseline          *Summary           `json:"baseline,omitempty"`
	Fixed             int                `json:"fixed"`
	Regressed         int                `json:"regressed"`
	Dimensions        []DimensionSummary `json:"dimensions,omitempty"`
	Rows              []Row              `json:"rows"`
}

type Summary struct {
	FunctionID string `json:"function_id"`
	Version    string `json:"version"`
	Revision   int64  `json:"revision"`
	Digest     string `json:"digest"`
	Verdict    string `json:"verdict"`
	Passed     int    `json:"passed"`
	Failed     int    `json:"failed"`
	Incomplete int    `json:"incomplete"`
}

type Row struct {
	functions.UnitTestCase
	BaseCaseID string   `json:"base_case_id,omitempty"`
	RedlineHit string   `json:"redline_hit,omitempty"`
	Candidate  Outcome  `json:"candidate"`
	Baseline   *Outcome `json:"baseline,omitempty"`
	Change     string   `json:"change,omitempty"`
}

type Outcome struct {
	Verdict string                    `json:"verdict"`
	Outputs map[string]any            `json:"outputs,omitempty"`
	Steps   []function.BlockStepTrace `json:"steps,omitempty"`
	Reason  string                    `json:"reason,omitempty"`
}

func fingerprintBytes(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%w: 无法固定评测输入", functions.ErrInvalid)
	}
	return raw, nil
}

func fingerprint(value any) (string, error) {
	raw, err := fingerprintBytes(value)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(raw)), nil
}

// Revalidate a private copy without the author's own unit tests. A child call
// could read live objects even when the parent declares a pure calculation.
func prepare(ctx context.Context, service *functions.Service, def *functions.Definition) (*Summary, error) {
	invalid := fmt.Errorf("%w: 仅支持标量纯计算表达式和不含外部调用的计算逻辑", functions.ErrInvalid)
	def.UnitTests = nil
	def.Spec.Inputs = slices.Clone(def.Spec.Inputs)
	def.Spec.Outputs = slices.Clone(def.Spec.Outputs)
	if def.Spec.Mode != "calculation" || !def.Spec.Deterministic {
		return nil, invalid
	}
	switch def.Implementation.Kind {
	case "expression":
	case "aip_logic":
		graph := def.Implementation.LogicGraph
		if graph == nil || graph.OutputMode == "proposed_actions" {
			return nil, invalid
		}
		for _, block := range graph.Blocks {
			if block.Kind != "expression" && block.Kind != "conditional" {
				return nil, invalid
			}
		}
	default:
		return nil, invalid
	}
	hash, err := fingerprint(def)
	if err != nil {
		return nil, err
	}
	def.Spec.Status = "draft" // Validate normalizes editable definitions only.
	if err := service.Validate(ctx, "", def); err != nil {
		return nil, err
	}
	if def.BindingStatus != "ready" {
		return nil, invalid
	}
	return &Summary{FunctionID: def.Spec.ID, Version: def.Spec.Version, Revision: def.Revision, Digest: hash, Verdict: "passed"}, nil
}

// Eligible applies the same isolation checks to the catalog and execution.
func Eligible(ctx context.Context, def functions.Definition) bool {
	_, err := prepare(ctx, &functions.Service{}, &def)
	return err == nil
}

func checkCases(cases []functions.UnitTestCase) error {
	if len(cases) == 0 || len(cases) > 64 {
		return fmt.Errorf("%w: 每次评测需要 1 至 64 条样本", functions.ErrInvalid)
	}
	seen := make(map[string]bool)
	for _, c := range cases {
		id := strings.TrimSpace(c.ID)
		if id == "" || len(id) > 64 || seen[id] || id != c.ID {
			return fmt.Errorf("%w: 样本标识无效或重复", functions.ErrInvalid)
		}
		seen[id] = true
	}
	return nil
}

func comparable(a, b functions.Definition) bool {
	return a.Spec.ID == b.Spec.ID && (a.Spec.Version != b.Spec.Version || a.Revision != b.Revision) &&
		reflect.DeepEqual(a.Spec.Inputs, b.Spec.Inputs) && reflect.DeepEqual(a.Spec.Outputs, b.Spec.Outputs)
}

func Run(ctx context.Context, cases []functions.UnitTestCase, candidate functions.Definition, baseline *functions.Definition) (*Report, error) {
	if err := checkCases(cases); err != nil {
		return nil, err
	}
	hash, err := fingerprint(cases)
	if err != nil {
		return nil, err
	}
	// No live resources are attached to the evaluator.
	service := &functions.Service{}
	next, err := prepare(ctx, service, &candidate)
	if err != nil {
		return nil, err
	}
	report := &Report{Mode: "development", ID: rand.Text(), StartedAt: time.Now().UTC(), DatasetDigest: hash, Candidate: *next}
	var prev functions.Definition
	if baseline != nil {
		prev = *baseline
		report.Baseline, err = prepare(ctx, service, &prev)
		if err != nil {
			return nil, err
		}
		if !comparable(prev, candidate) {
			return nil, fmt.Errorf("%w: 请选择同一函数、输入输出契约一致的不同版本", functions.ErrInvalid)
		}
	}
	remaining := 4 << 20
	for _, c := range cases {
		row := Row{UnitTestCase: c, Candidate: report.Candidate.evaluate(ctx, service, candidate, c)}
		if baseline != nil {
			before := report.Baseline.evaluate(ctx, service, prev, c)
			row.Baseline = &before
			switch {
			case before.Verdict == "incomplete" || row.Candidate.Verdict == "incomplete":
				row.Change = "incomplete"
			case before.Verdict == row.Candidate.Verdict:
				row.Change = "unchanged"
			case before.Verdict == "passed":
				row.Change = "regressed"
				report.Regressed++
			default:
				row.Change = "fixed"
				report.Fixed++
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw, err := json.Marshal(row)
		if err != nil || len(raw) > remaining {
			return nil, fmt.Errorf("%w: 逐例报告无效或超过 4 MiB，请缩小样本集", functions.ErrInvalid)
		}
		remaining -= len(raw)
		report.Rows = append(report.Rows, row)
	}
	return report, nil
}

// The HTTP decoder preserves numeric literals for integer validation. After
// validation the expression runtime needs native numbers, not json.Number.
func runtimeValues(values map[string]any) map[string]any {
	out := maps.Clone(values)
	for key, value := range values {
		if n, ok := value.(json.Number); ok {
			if i, err := n.Int64(); err == nil {
				out[key] = i
			} else if f, err := n.Float64(); err == nil {
				out[key] = f
			}
		}
	}
	return out
}

func (s *Summary) evaluate(ctx context.Context, svc *functions.Service, def functions.Definition, c functions.UnitTestCase) Outcome {
	missing := func(reason string) Outcome {
		s.Incomplete++
		if s.Failed == 0 {
			s.Verdict = "incomplete"
		}
		return Outcome{Verdict: "incomplete", Reason: reason}
	}
	if c.Inputs == nil {
		return missing("缺少样本输入")
	}
	if err := svc.ValidateValues(ctx, "", def.Spec.Outputs, c.Expected); err != nil {
		return missing("预期结果不完整或无效：" + err.Error())
	}
	if err := svc.ValidateValues(ctx, "", def.Spec.Inputs, c.Inputs); err != nil {
		return missing("输入不完整或无效：" + err.Error())
	}
	got, err := function.EvaluateDefinition(ctx, svc, "", def, runtimeValues(c.Inputs))
	if err != nil {
		return missing(err.Error())
	}
	if got.Paused {
		return missing("执行未完成")
	}
	for i := range got.Steps {
		got.Steps[i].Variables = nil
	}
	result := Outcome{Verdict: "passed", Outputs: got.Outputs, Steps: got.Steps}
	expected := runtimeValues(c.Expected)
	for _, field := range def.Spec.Outputs {
		want, e1 := json.Marshal(expected[field.Name])
		actual, e2 := json.Marshal(got.Outputs[field.Name])
		if e1 != nil || e2 != nil || !bytes.Equal(want, actual) {
			s.Failed++
			s.Verdict, result.Verdict = "failed", "failed"
			result.Reason = "与预期不符：" + field.Name
			return result
		}
	}
	s.Passed++
	return result
}
