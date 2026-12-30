package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/aip/eval/decision"
	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type evaluationTarget struct {
	decision.Version
	Source     string                   `json:"source"`
	FunctionID string                   `json:"function_id"`
	Name       string                   `json:"name"`
	Kind       string                   `json:"kind"`
	Inputs     []schema.FunctionPort    `json:"inputs"`
	Outputs    []schema.FunctionPort    `json:"outputs"`
	Cases      []functions.UnitTestCase `json:"cases,omitempty"`
}

func evaluationNamespace(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	if !factoryPermissionOK(w, r, "factory:read") {
		return "", false
	}
	return groupNamespace(w, r)
}

func (s *server) evaluationCatalog(w http.ResponseWriter, r *http.Request) {
	ns, ok := evaluationNamespace(w, r)
	if !ok {
		return
	}
	var items []evaluationTarget
	add := func(source string, def functions.Definition, cases []functions.UnitTestCase) {
		items = append(items, evaluationTarget{
			Version:    decision.Version{Version: def.Spec.Version, Revision: def.Revision},
			Source:     source,
			FunctionID: def.Spec.ID,
			Name:       def.Spec.Name,
			Kind:       def.Implementation.Kind,
			Inputs:     def.Spec.Inputs,
			Outputs:    def.Spec.Outputs,
			Cases:      cases,
		})
	}
	ex := decision.RevenueExample()
	add("example", ex.Candidate, ex.Cases)
	add("example", ex.Baseline, ex.Cases)
	if s.deps.Functions != nil {
		defs, err := s.deps.Functions.List(r.Context(), ns)
		if err != nil {
			functionError(w, err)
			return
		}
		for _, def := range defs {
			if decision.Eligible(r.Context(), def) {
				add("workspace", def, def.UnitTests)
			}
		}
	}
	writeJSON(w, map[string]any{
		"items":              items,
		"builtin_evaluators": decision.BuiltinEvaluators(),
		"failure_categories": decision.ValidFailureCategories(),
	})
}

func evaluationJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "评测请求格式无效或超过 1 MiB", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *server) evaluationLibrary(w http.ResponseWriter, r *http.Request) {
	ns, ok := evaluationNamespace(w, r)
	if !ok || (r.Method == "POST" && !factoryPermissionOK(w, r, "factory:write")) {
		return
	}
	if s.evaluations == nil {
		http.Error(w, "评测库暂不可用", 503)
		return
	}
	ctx, actor := r.Context(), groupActor(r).ID
	id, kind := r.PathValue("id"), r.PathValue("kind")
	var result *decision.Record
	var err error
	switch {
	case r.Method != "POST" && id == "":
		items, listErr := s.evaluations.List(ctx, ns)
		if listErr != nil {
			functionError(w, listErr)
			return
		}
		writeJSON(w, map[string]any{"items": items, "can_write": hasFactoryPermission(r, "factory:write")})
		return
	case r.Method != "POST":
		ref := decision.Ref{ID: id}
		if rev := r.URL.Query().Get("revision"); rev != "" {
			ref.Revision, err = strconv.ParseInt(rev, 10, 64)
			if err != nil || ref.Revision < 1 {
				http.Error(w, "无效修订号", 400)
				return
			}
		}
		result, err = s.evaluations.Get(ctx, ns, kind, ref)
	case id != "" && strings.HasSuffix(r.URL.Path, "/run"):
		var req struct {
			Revision int64 `json:"revision"`
		}
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.RunPlan(ctx, ns, actor, s.deps.Functions, decision.Ref{ID: id, Revision: req.Revision})
	case id != "" && strings.HasSuffix(r.URL.Path, "/promote"):
		var req decision.PromoteInput
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.PromoteReview(ctx, ns, actor, s.deps.Functions, id, req)
	case id != "":
		var req struct {
			Revision int64 `json:"revision"`
			Archived *bool `json:"archived"`
		}
		if !evaluationJSON(w, r, &req) {
			return
		}
		if req.Archived == nil {
			http.Error(w, "缺少归档状态", 400)
			return
		}
		result, err = s.evaluations.Archive(ctx, ns, actor, kind, decision.Ref{ID: id, Revision: req.Revision}, *req.Archived)
	case r.URL.Path == "/api/cognitive/evaluations/plans":
		var req decision.Plan
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.SavePlan(ctx, ns, actor, s.deps.Functions, req)
	case r.URL.Path == "/api/cognitive/evaluations/evaluators":
		var req decision.EvaluatorSpec
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.SaveEvaluator(ctx, ns, actor, s.deps.Functions, req)
	case r.URL.Path == "/api/cognitive/evaluations/reviews":
		var req decision.ReviewInput
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.SaveReview(ctx, ns, actor, req)
	default:
		var req decision.Dataset
		if !evaluationJSON(w, r, &req) {
			return
		}
		result, err = s.evaluations.SaveDataset(ctx, ns, actor, s.deps.Functions, req)
	}
	if err != nil {
		functionError(w, err)
		return
	}
	writeJSON(w, result)
}

func (s *server) runEvaluation(w http.ResponseWriter, r *http.Request) {
	ns, ok := evaluationNamespace(w, r)
	if !ok {
		return
	}
	var req struct {
		decision.Subject
		Cases []functions.UnitTestCase `json:"cases"`
	}
	if !evaluationJSON(w, r, &req) {
		return
	}
	candidate, baseline, err := req.Subject.Resolve(r.Context(), ns, s.deps.Functions)
	if err != nil {
		functionError(w, err)
		return
	}
	report, err := decision.Run(r.Context(), req.Cases, *candidate, baseline)
	if err != nil {
		functionError(w, err)
		return
	}
	writeJSON(w, struct {
		*decision.Report
		Source string `json:"source"`
	}{report, req.Source})
}
