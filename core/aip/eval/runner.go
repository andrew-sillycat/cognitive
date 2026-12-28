package eval

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/foundry/gateway"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

type Result struct {
	ID            string   `json:"id"`
	Group         string   `json:"group,omitempty"`
	Database      string   `json:"database,omitempty"`
	Image         string   `json:"image,omitempty"`
	PackageDigest string   `json:"package_digest,omitempty"`
	SuiteDigest   string   `json:"suite_digest,omitempty"`
	AsOf          string   `json:"as_of,omitempty"`
	Passed        bool     `json:"passed"`
	Code          string   `json:"code,omitempty"`
	Difference    string   `json:"difference,omitempty"`
	Checks        []string `json:"checks,omitempty"`
	Trace         []any    `json:"trace,omitempty"`
}
type Report struct {
	Total    int      `json:"total"`
	Executed int      `json:"executed"`
	Passed   int      `json:"passed"`
	Failed   int      `json:"failed"`
	Skipped  int      `json:"skipped_error"`
	Results  []Result `json:"results"`
}

func (r Report) OK() bool {
	return r.Total > 0 && r.Total == r.Executed && r.Total == r.Passed && r.Failed == 0 && r.Skipped == 0
}
func code(err error) string {
	for _, e := range []error{ErrEmpty, ErrDigest, ErrIncomplete, ErrSnapshot, ErrInvalid, ErrMissing} {
		if errors.Is(err, e) {
			return e.Error()
		}
	}
	return "CHECK_FAILED"
}
func (r *Report) reject(id string, err error) {
	r.Skipped++
	r.Results = append(r.Results, Result{ID: id, Code: code(err), Difference: err.Error()})
}

// Run checks each required group:id independently of the discovered suites.
// This detects a missing suite even when the other files all pass.
func Run(ctx context.Context, path, groups string, required ...string) Report {
	var report Report
	paths, err := suitePaths(path)
	if err != nil {
		report.reject(filepath.Base(path), err)
		return report
	}
	modes := strings.Split(groups, ",")
	for _, g := range modes {
		if !slices.Contains([]string{"preview", "commit", "model"}, g) {
			report.reject(g, ErrInvalid)
			return report
		}
	}
	seen := map[string]string{}
	for _, file := range paths {
		suite, err := Load(file)
		if err != nil {
			report.reject(filepath.Base(file), err)
			continue
		}
		for _, c := range suite.Cases {
			if !slices.Contains(modes, c.Group) {
				continue
			}
			key := c.ID
			if seen[key] != "" {
				report.reject(key, fmt.Errorf("%w: duplicate case", ErrInvalid))
				continue
			}
			seen[key] = c.Group
			report.Total++
			result := Result{ID: c.ID, Group: c.Group, Database: "supabase", PackageDigest: suite.PackageDigest, SuiteDigest: suite.Digest, AsOf: suite.AsOf}
			err = runCase(ctx, suite, c, &result)
			if err != nil {
				if errors.Is(err, ErrMissing) {
					report.Skipped++
				} else {
					report.Executed++
					report.Failed++
				}
				result.Code, result.Difference = code(err), err.Error()
			} else {
				result.Passed = true
				report.Executed++
				report.Passed++
			}
			report.Results = append(report.Results, result)
		}
	}
	for _, spec := range required {
		group, id, ok := strings.Cut(spec, ":")
		if !ok || id == "" || !slices.Contains([]string{"preview", "commit", "model"}, group) {
			report.reject(spec, ErrInvalid)
			continue
		}
		if !slices.Contains(modes, group) {
			continue
		}
		if seen[id] != group {
			report.Total++
			report.Skipped++
			report.Results = append(report.Results, Result{
				ID: id, Database: "supabase", Group: group, Code: ErrMissing.Error(),
				Difference: "required case missing from group " + group,
			})
		}
	}
	if report.Total == 0 && report.Skipped == 0 {
		report.reject(path, ErrEmpty)
	}
	return report
}

type run struct {
	*Suite
	*Result
	pending   map[string]string
	dir       string
	baselines map[string]baselineRef
	ctx       context.Context
	sql       *sqlutil.DB
	db        *sql.DB
	close     func() error
	ops       *operational.Coordinator
	views     *sceneview.Service
	files     *pipeline.FilePipelineArtifactStore
	service   *graph.Service
	scope     graph.Scope
	canvas    graph.CanvasRef
	store     interface {
		gateway.RegistryRW
		registry.RelationStore
	}
}

func newRun(ctx context.Context, s *Suite, res *Result) *run {
	return &run{pending: map[string]string{}, Suite: s, Result: res, ctx: operational.WithCallerBranch(ctx, s.Actor.Org), scope: graph.Scope{Tenant: s.Actor.Tenant, DataTenant: s.Actor.Tenant, Org: s.Actor.Org, User: s.Actor.User}}
}

func runCase(ctx context.Context, s *Suite, c Case, res *Result) (err error) {
	dir, err := os.MkdirTemp("", "cog-eval-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	r := newRun(ctx, s, res)
	if err = r.open(dir); err != nil {
		return fmt.Errorf("%w: setup %w", ErrMissing, err)
	}
	defer func() { err = errors.Join(err, r.close()) }()
	if err = r.seed(dir); err != nil {
		return fmt.Errorf("%w: seed %w", ErrMissing, err)
	}
	if c.Fanout != 0 {
		if c.Group != "preview" || c.Fanout != 10001 {
			return ErrInvalid
		}
		if err = r.seedFanout(); err != nil {
			return fmt.Errorf("%w: fanout %w", ErrMissing, err)
		}
	}
	var verify func() error
	if c.Group != "commit" {
		verify, err = r.readOnly()
		if err != nil {
			return err
		}
	}
	for i, st := range c.Steps {
		if st.AsOf == "" {
			st.AsOf = s.AsOf
		}
		if err = r.execute(st); err != nil {
			return fmt.Errorf("step %d %s %s: %w", i+1, st.Op, st.Target, err)
		}
		res.Checks = append(res.Checks, strings.TrimSpace(st.Op+" "+st.Target+" "+st.Fault))
	}
	if verify != nil {
		if err = verify(); err != nil {
			return err
		}
	}
	if len(res.Checks) != len(c.Steps) {
		return ErrMissing
	}
	return nil
}

func (r *run) open(dir string) error {
	r.dir = dir
	r.baselines = make(map[string]baselineRef)
	r.Image = testsupabase.Image
	dsn, stop, err := testsupabase.Start(r.ctx)
	if err != nil {
		return err
	}
	r.db, err = supabase.Open(r.ctx, dsn)
	if err != nil {
		return errors.Join(err, stop())
	}
	r.close = func() error { return errors.Join(r.db.Close(), stop()) }
	r.store = supabase.NewRegistryStore(r.db)
	r.sql = sqlutil.Wrap(r.db)
	return nil
}

func (r *run) seed(dir string) error {
	if err := supabase.Migrate(r.ctx, r.db); err != nil {
		return err
	}
	snap := snapshot.NewLive(r.model)
	var err error
	r.files, err = pipeline.NewFilePipelineArtifactStore(filepath.Join(dir, "documents"))
	if err != nil {
		return err
	}
	r.views, err = sceneview.New(r.ctx, r.db, snap)
	if err != nil {
		return err
	}
	r.service = graph.New(r.db, snap, nil)
	if err = r.installRules(); err != nil {
		return err
	}
	gw := gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(r.store))
	r.ops = operational.NewCoordinator(snap, operational.NewSQLStore(r.db), gateway.NewGatewayProposalApplier(gw)).WithClock(func() time.Time { return r.at })
	types := map[string]string{}
	for _, e := range r.Fixture.Entities {
		def, ok := r.model.EntityTypes[e.Type]
		if !ok || e.ID == "" || types[e.ID] != "" {
			return fmt.Errorf("invalid entity %s", e.ID)
		}
		types[e.ID] = e.Type
		props := map[string]any{"id": e.ID, "name": e.Name}
		if e.Start != "" {
			if _, err := operational.ParseEnd(e.Start); err != nil {
				return err
			}
			props["effective_from"] = e.Start
			props["amount_fen"] = e.Amount
		}
		if def.States.Default != "" {
			props["business_state"] = def.States.Default
		}
		obj := registry.Entity{ID: e.ID, TenantID: r.Actor.Tenant, EntityType: e.Type, IdentityFields: map[string]any{"id": e.ID}, Props: props, BusinessState: def.States.Default, LifecycleState: registry.LifecycleActive, SchemaVersion: r.model.Version}
		if err := r.store.Put(r.ctx, &obj); err != nil {
			return err
		}
	}
	for _, edge := range r.Fixture.Relations {
		from, err := operational.ParseEnd(edge.Start)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(r.model.Relations, func(rel schema.RelationDef) bool {
			return rel.Type == edge.Type && (rel.Mapping == nil || rel.Mapping.Mode != "backing_object") && r.model.RelationEndpointMatchesEntity(rel.SourceEntity, rel.SourceTypes, types[edge.From]) && r.model.RelationEndpointMatchesEntity(rel.TargetEntity, rel.TargetTypes, types[edge.To])
		}) {
			return fmt.Errorf("invalid fixture edge %q", edge.ID)
		}
		props := map[string]any{}
		if edge.Share != 0 {
			props["share_bps"] = edge.Share
		}
		if edge.Amount != 0 {
			props["amount_fen"] = edge.Amount
		}
		v := registry.RelationInstance{ID: edge.ID, RelationType: edge.Type, TenantID: r.Actor.Tenant, FromEntityID: edge.From, ToEntityID: edge.To, Props: props, EffectiveFrom: from, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive, Confidence: 1, SchemaVersion: r.model.Version}
		if err := r.openingEvidence(&v); err != nil {
			return err
		}
		if err := r.store.PutRelation(r.ctx, &v); err != nil {
			return err
		}
	}
	for id, subject := range r.Fixture.Cases {
		if types[subject] == "" {
			return fmt.Errorf("unknown subject %s", subject)
		}
		dd := operational.DDCase{ID: id, TenantID: r.Actor.Tenant, BranchOrgID: r.Actor.Org, Title: id, SubjectEntityID: subject, OwnerActorID: r.Actor.User, ReviewerActorID: r.Actor.Reviewer, ReviewerAssignedBy: "independent-manager"}
		if _, err = r.ops.CreateCase(r.ctx, &dd); err != nil {
			return err
		}
		submit := operational.WithCaseRequest(r.ctx, operational.CaseRequest{ActorID: dd.OwnerActorID, Branch: dd.BranchOrgID})
		if _, err = r.ops.AdvanceCaseStatus(submit, dd.TenantID, id, schema.CaseStatusInReview); err != nil {
			return err
		}
	}
	if len(r.Fixture.Canvas) > 0 {
		saved, err := r.service.SaveGraph(r.ctx, r.scope, graph.GraphInstance{ID: "pinned-eval-canvas", Name: "业务评测", NodeIDs: r.Fixture.Canvas}, false)
		if err != nil {
			return err
		}
		r.canvas = graph.CanvasRef{GraphID: saved.ID, Revision: saved.Revision}
	}
	return nil
}

func (r *run) query(q graph.QueryRequest, branch *graph.GraphBranch) (*graph.QueryResponse, error) {
	b, ok := function.RegisteredGraph(q.Mode)
	if !ok {
		return nil, ErrInvalid
	}
	var out *graph.QueryResponse
	var err error
	if branch == nil {
		out, err = function.InvokeGraph(r.ctx, r.service, r.scope, q, b.SkillID, b.Spec.ID, b.Spec.Version)
	} else {
		out, err = function.InvokeGraphBranch(r.ctx, r.service, r.scope, q, b.SkillID, b.Spec.ID, b.Spec.Version, branch)
	}
	if err != nil {
		return nil, err
	}
	if out == nil || out.FunctionRun == nil || out.FunctionRun.RunID == "" {
		return nil, ErrMissing
	}
	r.Trace = append(r.Trace, out.FunctionRun)
	return out, CompletenessCheck(out)
}
