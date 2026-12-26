package transport

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/aip/dshbridge"
	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

const journeyRoot = "/api/cognitive/journey-instances"

func (s *server) checkJourneyApproval(ctx context.Context, p authn.Principal, proposal string) (func() error, error) {
	store := s.deps.JourneyRuntime
	if store == nil {
		return nil, nil
	}
	i, a, err := store.Proposal(ctx, p.TenantID, proposal)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	x, err := s.creditFacts(ctx, i)
	if err != nil {
		return nil, err
	}
	if p.Subject != x.dd.ReviewerActorID || p.Subject == a.Event.Actor {
		return nil, j.ErrDenied
	}
	if i.OutcomeRef != "" {
		return nil, nil
	}
	if i.Revision != a.Package.Instance.Revision+1 || i.Waiting != "human_decision" {
		return nil, j.ErrStale
	}
	reconcile := func() error {
		current, err := s.creditFacts(ctx, i)
		if err != nil {
			return err
		}
		return store.Reconcile(ctx, i, current.def, current.facts, p.OrgID, current.dd.SubjectEntityID, current.objects["CreditFacility"].Values)
	}
	pending, err := s.deps.Operational.Store().GetProposal(ctx, p.TenantID, proposal)
	if err != nil || pending == nil {
		return nil, j.ErrStale
	}
	if pending.Status != schema.ProposalStatusAccepted {
		pack, _, err := s.creditPackage(ctx, x, a.Package.Instance)
		if err != nil || pack.PackageDigest != a.Package.PackageDigest {
			return nil, j.ErrStale
		}
	}
	return reconcile, nil
}

func (s *server) registerJourneys(mux *http.ServeMux) {
	for _, route := range []string{"GET " + journeyRoot, "POST " + journeyRoot, "GET " + journeyRoot + "/{id}", "GET " + journeyRoot + "/{id}/activations", "POST " + journeyRoot + "/{id}/activations", "POST " + journeyRoot + "/{id}/events", "POST " + journeyRoot + "/{id}/activations/{activation}/proposals"} {
		mux.HandleFunc(route, s.handleJourney)
	}
}
func journeyError(w http.ResponseWriter, err error) {
	status, code := 503, "runtime_unavailable"
	switch {
	case errors.Is(err, j.ErrDenied), errors.Is(err, sql.ErrNoRows):
		status, code = 403, "access_denied"
	case errors.Is(err, j.ErrStale), errors.Is(err, sceneview.ErrDrift):
		status, code = 409, "stale"
	case errors.Is(err, j.ErrDuplicate), errors.Is(err, sceneview.ErrReplay):
		status, code = 409, "duplicate"
	case errors.Is(err, sceneview.ErrInvalid):
		status, code = 422, "review_required"
	}
	writeJSONStatus(w, status, map[string]string{"code": code, "message": code})
}
func journeyBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		writeJSONStatus(w, 400, map[string]string{"code": "invalid_request"})
		return false
	}
	return true
}
func (s *server) handleJourney(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	ctx := r.Context()
	store := s.deps.JourneyRuntime
	p, err := s.journeyIdentity(ctx)
	if err != nil || store == nil {
		journeyError(w, j.ErrDenied)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		if r.Method == "GET" {
			list, err := store.List(ctx, p.TenantID)
			if err != nil {
				journeyError(w, err)
				return
			}
			visible := []j.Instance{}
			for _, i := range list {
				if _, err := s.creditCase(ctx, p, i); err == nil {
					visible = append(visible, i)
				}
			}
			writeJSON(w, visible)
			return
		}
		var body struct {
			Definition string `json:"definition_id"`
			Case       string `json:"case_id"`
			Asset      string `json:"asset_id"`
		}
		if !journeyBody(w, r, &body) {
			return
		}
		x, err := s.creditFacts(ctx, j.Instance{Tenant: p.TenantID, Definition: body.Definition, Case: body.Case, Asset: body.Asset})
		if err != nil {
			journeyError(w, err)
			return
		}
		if x.dd.OwnerActorID != p.Subject || x.dd.Status == schema.CaseStatusSealed {
			journeyError(w, j.ErrDenied)
			return
		}
		i, err := store.Resolve(ctx, p.TenantID, x.def, body.Case, body.Asset)
		if err != nil {
			journeyError(w, err)
			return
		}
		writeJSON(w, i)
		return
	}
	i, err := store.Get(ctx, p.TenantID, id)
	if err != nil {
		journeyError(w, err)
		return
	}
	if r.Method == "GET" {
		dd, err := s.creditCase(ctx, p, i)
		if err != nil {
			journeyError(w, err)
			return
		}
		history, err := store.History(ctx, i)
		if err != nil {
			journeyError(w, err)
			return
		}
		out, err := store.Outcome(ctx, i)
		if err != nil {
			journeyError(w, err)
			return
		}
		canActivate := p.Subject == dd.OwnerActorID && dd.Status != schema.CaseStatusSealed && i.OutcomeRef == "" && i.Waiting != "human_decision"
		if canActivate {
			_, err = s.creditFacts(ctx, i)
			canActivate = err == nil
		}
		writeJSON(w, map[string]any{"instance": i, "activations": history, "outcome": out, "can_activate": canActivate})
		return
	}
	x, err := s.creditFacts(ctx, i)
	if err != nil {
		journeyError(w, err)
		return
	}
	if aid := r.PathValue("activation"); aid != "" {
		if !journeyBody(w, r, &struct{}{}) {
			return
		}
		if p.Subject != x.dd.OwnerActorID {
			journeyError(w, j.ErrDenied)
			return
		}
		history, err := store.History(ctx, i)
		if err != nil || len(history) == 0 {
			journeyError(w, j.ErrStale)
			return
		}
		a := history[len(history)-1]
		if a.ID != aid || a.Event.Actor != p.Subject || a.Result == nil || len(a.Result.Proposals) != 1 {
			journeyError(w, j.ErrStale)
			return
		}
		if i.Waiting == "human_decision" || i.OutcomeRef != "" {
			res, err := x.pub.Request(ctx, s.deps.Operational, aid, "")
			if err != nil {
				journeyError(w, err)
				return
			}
			writeJSON(w, res)
			return
		}
		pack, _, err := s.creditPackage(ctx, x, i)
		if err != nil || pack.PackageDigest != a.Package.PackageDigest || !slices.Contains(pack.Tools, "validate_"+marginAction) || j.Digest(x.params) != j.Digest(a.Result.Proposals[0].Parameters) {
			journeyError(w, j.ErrStale)
			return
		}
		in := sceneview.ActionInput{CaseID: i.Case, Parameters: x.params}
		pre, err := x.pub.Validate(ctx, x.dd.SubjectEntityID, marginAction, in)
		if err != nil || !pre.Valid || !pre.RequiresApproval {
			journeyError(w, j.ErrStale)
			return
		}
		in.PreflightToken = pre.PreflightToken
		res, err := x.pub.SubmitBound(ctx, x.dd.SubjectEntityID, marginAction, aid, in, func(tx *sqlutil.Tx, proposal string) error { return j.BindProposal(ctx, tx, a, proposal) })
		if err != nil {
			journeyError(w, err)
			return
		}
		writeJSON(w, res)
		return
	}
	var event struct {
		Key    string `json:"dedup_key"`
		Cursor int64  `json:"cursor"`
	}
	if !journeyBody(w, r, &event) {
		return
	}
	if i.Waiting == "human_decision" && strings.HasSuffix(r.URL.Path, "/events") {
		err = store.Reconcile(ctx, i, x.def, x.facts, p.OrgID, x.dd.SubjectEntityID, x.objects["CreditFacility"].Values)
		if err != nil {
			journeyError(w, err)
			return
		}
		next, err := store.Get(ctx, i.Tenant, i.ID)
		if err != nil {
			journeyError(w, err)
			return
		}
		writeJSON(w, next)
		return
	}
	run, err := s.startJourney(ctx, i, x, j.Event{Actor: p.Subject, Source: r.Pattern, Key: event.Key, Cursor: event.Cursor})
	if err != nil {
		journeyError(w, err)
		return
	}
	defer run.cancel()
	tool := "oag_evidence_explain"
	if slices.Contains(run.a.Package.Tools, "validate_"+marginAction) {
		tool = "validate_" + marginAction
	}
	_, err = run.call(tool, nil)
	a, err := run.finish(err)
	if err != nil {
		journeyError(w, err)
		return
	}
	writeJSON(w, a)
}

type journeyRun struct {
	mu      sync.Mutex
	s       *server
	ctx     context.Context
	cancel  context.CancelFunc
	a       j.Activation
	result  j.Result
	packs   []dshbridge.CompiledSkillPack
	stopped error
}

func (s *server) startJourney(ctx context.Context, i j.Instance, x *creditProjection, event j.Event) (*journeyRun, error) {
	if x.dd.OwnerActorID != event.Actor || x.dd.Status == schema.CaseStatusSealed || i.OutcomeRef != "" {
		return nil, j.ErrDenied
	}
	run := &journeyRun{s: s, result: j.Result{Kind: "no_progress"}}
	a, err := s.deps.JourneyRuntime.Activate(ctx, i, x.def, event, x.facts, func(next j.Instance) (j.Package, error) {
		p, packs, err := s.creditPackage(ctx, x, next)
		run.packs = packs
		return p, err
	})
	if err != nil {
		return nil, err
	}
	run.ctx, run.cancel = context.WithCancel(ctx)
	run.a = a
	return run, nil
}

func (run *journeyRun) current() (*creditProjection, error) {
	p, err := authn.Recheck(run.ctx)
	i := run.a.Package.Instance
	old, _ := authn.PrincipalFromContext(run.ctx)
	if err != nil || old.OrgID != p.OrgID || p.Subject != run.a.Event.Actor || p.TenantID != i.Tenant {
		return nil, j.ErrDenied
	}
	ctx := authn.WithPrincipal(run.ctx, p)
	cur, err := run.s.deps.JourneyRuntime.Get(ctx, i.Tenant, i.ID)
	if err != nil || cur != i {
		return nil, j.ErrStale
	}
	x, err := run.s.creditFacts(ctx, cur)
	if err != nil {
		return nil, err
	}
	if x.dd.OwnerActorID != p.Subject {
		return nil, j.ErrDenied
	}
	now, _, err := run.s.creditPackage(ctx, x, cur)
	if err != nil || now.PackageDigest != run.a.Package.PackageDigest {
		return nil, j.ErrStale
	}
	return x, nil
}

func (run *journeyRun) call(tool string, args map[string]any) (any, error) {
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.stopped != nil {
		return nil, run.stopped
	}
	p := run.a.Package
	x, err := run.current()
	if err == nil && (len(args) != 0 || !slices.Contains(p.Tools, tool)) {
		err = j.ErrDenied
	}
	run.result.Trace = append(run.result.Trace, fmt.Sprintf("%s:%d:%s", run.a.ID, len(run.result.Trace)+1, tool))
	if err != nil {
		run.stopped = err
		run.cancel()
		return nil, err
	}
	r := &run.result
	r.Supporting = nil
	r.Uncertainties = nil
	for _, code := range p.Scope.MaterialCodes {
		if ref := x.refs[code]; ref != "" {
			r.Supporting = append(r.Supporting, ref)
		} else {
			r.Uncertainties = append(r.Uncertainties, code+":"+string(x.facts.Evidence[code]))
		}
	}
	if len(r.Uncertainties) > 0 {
		r.Kind = "missing_evidence"
	} else if p.Instance.Status == "waiting" {
		r.Kind = "blocked"
		r.Uncertainties = []string{"required_facts_incomplete"}
	} else if r.Kind == "no_progress" {
		r.Kind = "findings"
	}
	switch tool {
	case "oag_object_query":
		return x.project(p), nil
	case "oag_evidence_explain":
		return *r, nil
	case "query_" + ltvFunction, "rule_" + ltvRule:
		return x.evaluate(run.ctx, p, tool)
	case "validate_" + marginAction:
		if len(r.Uncertainties) > 0 || x.params == nil {
			return nil, j.ErrStale
		}
		fn, err := x.evaluate(run.ctx, p, "query_"+ltvFunction)
		if err != nil {
			return nil, err
		}
		rule, err := x.evaluate(run.ctx, p, "rule_"+ltvRule)
		if err != nil {
			return nil, err
		}
		r.Trace = append(r.Trace, "query_"+ltvFunction+"@1.1.0", "rule_"+ltvRule+"@1.0.0:"+rule.RunID)
		if !rule.Matched {
			return *r, nil
		}
		pre, err := x.pub.Validate(run.ctx, x.dd.SubjectEntityID, marginAction, sceneview.ActionInput{CaseID: x.dd.ID, Parameters: x.params})
		if err != nil || !pre.Valid || !pre.RequiresApproval || len(pre.RuleRuns) != 1 || pre.RuleRuns[0].ID != ltvRule || pre.RuleRuns[0].Version != "1.0.0" || !pre.RuleRuns[0].Matched {
			return nil, j.ErrStale
		}
		r.Kind = "action_proposals"
		r.Counter = []string{fmt.Sprintf("LTV %v bps > 7000 bps", fn.Value)}
		r.Proposals = []j.Proposal{{Action: marginAction, Target: x.dd.SubjectEntityID, Parameters: x.params, Rule: ltvRule + "@1.0.0:matched", Guard: "preflight_valid:human_approval_required"}}
		return *r, nil
	}
	return nil, j.ErrDenied
}

func (run *journeyRun) finish(cause error) (j.Activation, error) {
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.stopped != nil {
		cause = run.stopped
	}
	if cause == nil {
		_, cause = run.current()
	}
	if cause != nil {
		run.result.Kind = "blocked"
		run.result.Proposals = nil
		run.result.Uncertainties = []string{"runtime_unavailable"}
		if errors.Is(cause, j.ErrDenied) || errors.Is(cause, j.ErrStale) {
			run.result.Uncertainties = []string{cause.Error()}
		}
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(run.ctx), 5*time.Second)
	defer cancel()
	if err := run.s.deps.JourneyRuntime.Record(ctx, run.a, run.result); err != nil {
		return j.Activation{}, err
	}
	run.stopped = j.ErrStale
	run.a.Result = &run.result
	return run.a, cause
}

// Bound turns have no global chat history. The activation audit is the only
// durable record, so switching cases cannot replay a prior model's context.
func (s *server) journeyTurn(w http.ResponseWriter, r *http.Request, caller dshCallerIdentity, req dshTurnHTTPRequest) {
	ctx := r.Context()
	p, err := s.journeyIdentity(ctx)
	if err != nil || caller.Tenant != p.TenantID || caller.Org != p.OrgID || caller.User != p.Subject || s.deps.JourneyRuntime == nil || len(req.DirectMCPToolArgs) != 0 || req.SessionID != "" || req.Graph != nil {
		journeyError(w, j.ErrDenied)
		return
	}
	i, err := s.deps.JourneyRuntime.Get(ctx, p.TenantID, req.JourneyID)
	if err != nil {
		journeyError(w, err)
		return
	}
	x, err := s.creditFacts(ctx, i)
	if err != nil {
		journeyError(w, err)
		return
	}
	if req.DedupKey == "" {
		req.DedupKey = rand.Text()
	}
	var model dshbridge.ApprovedModel
	if s.deps.DSH != nil && s.deps.DSH.RuntimeAvailable() && req.DirectMCPTool == "" {
		if req.ModelRef == "" {
			model, _ = s.deps.DSH.DefaultModel()
		} else {
			var found bool
			model, found = s.deps.DSH.ResolveModel(req.ModelRef)
			if !found {
				journeyError(w, j.ErrDenied)
				return
			}
		}
	}
	source := "deterministic"
	if model.Live {
		source = "dsh:" + model.Provider + "/" + model.ID
	}
	run, err := s.startJourney(ctx, i, x, j.Event{Key: req.DedupKey, Actor: p.Subject, Source: source})
	if err != nil {
		journeyError(w, err)
		return
	}
	defer run.cancel()
	pack := run.a.Package
	turn := dshAgentTurn{ID: run.a.ID, Message: req.Message, Runtime: "@deepseek-ai/dsh", Engine: "cordis", CreatedAt: run.a.At, TurnMode: "direct_mcp", StepCount: 1, MountedMCPCount: len(pack.Tools)}
	if model.Live {
		var endpoint string
		endpoint, err = s.ensureInternalLoopbackMCP()
		if err == nil {
			grant := s.mintDSHGrant(caller, nil, run)
			defer s.revokeDSHGrant(grant.Token)
			info, _ := json.Marshal(pack)
			var reply *dshbridge.TurnResult
			reply, err = s.deps.DSH.RunTurn(run.ctx, dshbridge.TurnRequest{SessionID: run.a.ID, Provider: model.Provider, Model: model.ID, MCPEndpointURL: endpoint, MCPBearerToken: grant.Token, MCPServerName: "cognitive", AllowedMCPTools: pack.Tools, SkillPacks: run.packs, PageContextSummary: string(info), Message: req.Message, MaxSteps: 8, TimeoutMS: 120000})
			if err == nil {
				turn.TurnMode, turn.ModelRef, turn.Answer, turn.StepCount, turn.Trajectory = "dsh_agent_loop", model.Provider+"/"+model.ID, reply.Answer, reply.StepCount, reply.Trajectory
			}
		}
	} else {
		tool := req.DirectMCPTool
		if tool == "" {
			tool = "oag_evidence_explain"
			if slices.Contains(pack.Tools, "validate_"+marginAction) {
				tool = "validate_" + marginAction
			}
		}
		var value any
		value, err = run.call(tool, nil)
		raw, _ := json.Marshal(value)
		turn.Answer = string(raw)
	}
	a, err := run.finish(err)
	if err != nil {
		journeyError(w, err)
		return
	}
	turn.Activation = &a
	turn.TurnEndKind = a.Result.Kind
	turn.DurationMS = time.Since(a.At).Milliseconds()
	writeJSON(w, dshAgentConversation{dshAgentSessionSummary: dshAgentSessionSummary{ID: a.ID, Title: i.Case, TurnCount: 1, UpdatedAt: a.At}, Turns: []dshAgentTurn{turn}})
}
