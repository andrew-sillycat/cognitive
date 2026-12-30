package decision

import (
	"context"
	"database/sql"
	"fmt"

	"dintal.io/harvest/foundry/functions"
)

type Version struct {
	Version  string `json:"version"`
	Revision int64  `json:"revision"`
}

type Subject struct {
	Source     string   `json:"source"`
	FunctionID string   `json:"function_id"`
	Candidate  Version  `json:"candidate"`
	Baseline   *Version `json:"baseline,omitempty"`
}

type Plan struct {
	Asset
	Subject
	Dataset  Ref         `json:"dataset"`
	Criteria []Criterion `json:"criteria,omitempty"`
}

func (s Subject) Resolve(ctx context.Context, ns string, fs *functions.Service) (*functions.Definition, *functions.Definition, error) {
	resolve := func(ref Version) (*functions.Definition, error) {
		if s.FunctionID == "" || ref.Version == "" || ref.Revision < 1 {
			return nil, invalid("缺少函数、版本或修订号")
		}
		var def *functions.Definition
		switch s.Source {
		case "example":
			ex := RevenueExample()
			for _, d := range []*functions.Definition{&ex.Candidate, &ex.Baseline} {
				if d.Spec.ID == s.FunctionID && d.Spec.Version == ref.Version {
					copyDef := *d
					def = &copyDef
				}
			}
			if def == nil {
				return nil, sql.ErrNoRows
			}
		case "workspace":
			if fs == nil {
				return nil, fmt.Errorf("function service unavailable")
			}
			var err error
			def, err = fs.Get(ctx, ns, s.FunctionID, ref.Version)
			if err != nil {
				return nil, err
			}
		default:
			return nil, invalid("未知评测来源")
		}
		if def.Revision != ref.Revision {
			return nil, stale
		}
		return def, nil
	}
	candidate, err := resolve(s.Candidate)
	if err != nil || s.Baseline == nil {
		return candidate, nil, err
	}
	baseline, err := resolve(*s.Baseline)
	return candidate, baseline, err
}

// Validate the sample contract without executing the subject or inferring answers.
func (l *Library) SavePlan(ctx context.Context, ns, actor string, fs *functions.Service, p Plan) (*Record, error) {
	if p.Dataset.ID == "" || p.Dataset.Revision < 1 {
		return nil, invalid("请选择数据集版本")
	}
	latest, err := l.Get(ctx, ns, "datasets", Ref{ID: p.Dataset.ID})
	if err != nil {
		return nil, err
	}
	if latest.Archived {
		return nil, invalid("数据集已归档")
	}
	data := latest
	if latest.Revision != p.Dataset.Revision {
		data, err = l.Get(ctx, ns, "datasets", p.Dataset)
		if err != nil {
			return nil, err
		}
		if data.Archived {
			return nil, invalid("不能绑定归档版本")
		}
	}
	candidate, baseline, err := p.Subject.Resolve(ctx, ns, fs)
	if err != nil {
		return nil, err
	}
	binding, err := fingerprint([]*functions.Definition{candidate, baseline})
	if err != nil {
		return nil, err
	}
	svc := &functions.Service{}
	if _, err = prepare(ctx, svc, candidate); err != nil {
		return nil, err
	}
	if baseline != nil {
		if _, err = prepare(ctx, svc, baseline); err != nil {
			return nil, err
		}
		if !comparable(*candidate, *baseline) {
			return nil, invalid("基准与候选版本不可对照")
		}
	}
	if err := validateSamples(ctx, ns, candidate, data.Cases); err != nil {
		return nil, err
	}
	if _, err := l.resolveCriteria(ctx, ns, fs, p.Subject, *candidate, p.Criteria); err != nil {
		return nil, err
	}
	return l.save(ctx, ns, actor, Record{
		Metadata: Metadata{
			Asset:         p.Asset,
			Kind:          "plans",
			Origin:        data.Origin,
			Tier:          data.Tier,
			Count:         data.Count,
			Subject:       &p.Subject,
			Dataset:       &p.Dataset,
			DatasetName:   data.Name,
			CriteriaCount: len(p.Criteria),
		},
		Criteria: p.Criteria,
		Binding:  binding,
	})
}

func validateSamples(ctx context.Context, ns string, def *functions.Definition, cases []functions.UnitTestCase) error {
	svc := &functions.Service{}
	for _, c := range cases {
		if err := svc.ValidateValues(ctx, ns, def.Spec.Inputs, c.Inputs); err != nil {
			return fmt.Errorf("%s 输入：%w", c.ID, err)
		}
		if err := svc.ValidateValues(ctx, ns, def.Spec.Outputs, c.Expected); err != nil {
			return fmt.Errorf("%s 预期：%w", c.ID, err)
		}
	}
	return nil
}

func (l *Library) RunPlan(ctx context.Context, ns, actor string, fs *functions.Service, ref Ref) (*Record, error) {
	plan, err := l.current(ctx, ns, "plans", ref)
	if err != nil {
		return nil, err
	}
	if plan.Archived {
		return nil, invalid("已归档的评测不可运行")
	}
	data, err := l.Get(ctx, ns, "datasets", *plan.Dataset)
	if err != nil {
		return nil, err
	}
	candidate, baseline, err := plan.Subject.Resolve(ctx, ns, fs)
	if err != nil {
		return nil, err
	}
	binding, err := fingerprint([]*functions.Definition{candidate, baseline})
	if err != nil {
		return nil, err
	}
	if binding != plan.Binding {
		return nil, stale
	}
	resolved, err := l.resolveCriteria(ctx, ns, fs, *plan.Subject, *candidate, plan.Criteria)
	if err != nil {
		return nil, err
	}
	report, err := Run(ctx, data.Cases, *candidate, baseline)
	if err != nil {
		return nil, err
	}
	applyPlanGovernance(ctx, report, data, plan, resolved)
	meta := plan.Metadata
	meta.Kind, meta.Plan, meta.Ref = "runs", &plan.Ref, Ref{ID: report.ID}
	meta.Tier = report.DatasetTier
	meta.Verdict, meta.Passed = report.Candidate.Verdict, report.Candidate.Passed
	meta.RedlineViolations = report.RedlineViolations
	return l.append(ctx, ns, actor, Record{Metadata: meta, Report: report})
}
