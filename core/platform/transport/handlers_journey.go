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
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

const journeyRoot = "/api/cognitive/journey-instances"

func (s *server) checkJourneyApproval(ctx context.Context, p authn.Principal, cmd *operational.ActionCommand) (func() error, error) {
	proposal := cmd.ProposalID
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
	x, err := s.journeyProjection(ctx, i)
	if err != nil {
		return nil, err
	}
	if p.Subject != x.Reviewer() || p.Subject == a.Event.Actor {
		return nil, j.ErrDenied
	}
	if i.OutcomeRef != "" {
		return nil, nil
	}
	if !i.BoundTo(a) {
		return nil, j.ErrStale
	}
	reconcile := func() error {
		return s.syncJourneyDecision(ctx, p.TenantID, proposal)
	}
	pending, err := s.deps.Operational.Store().GetProposal(ctx, p.TenantID, proposal)
	if err != nil || pending == nil {
		return nil, j.ErrStale
	}
	if pending.Status != schema.ProposalStatusAccepted {
		pack, _, err := x.Compile(ctx, a.Package.Instance)
		if err != nil || pack.PackageDigest != a.Package.PackageDigest {
			return nil, j.ErrStale
		}
		cmd.OnApplied = func(ctx context.Context, tx *sqlutil.Tx) error {
			return j.MarkApplied(ctx, tx, i, a, x.ReadDecision)
		}
	}
	return reconcile, nil
}

func (s *server) syncJourneyDecision(ctx context.Context, tenant, proposal string) error {
	store := s.deps.JourneyRuntime
	if store == nil {
		return nil
	}
	i, a, err := store.Proposal(ctx, tenant, proposal)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !i.BoundTo(a) {
		return nil
	}
	current, err := s.journeyProjection(ctx, i)
	if err != nil {
		return err
	}
	return store.Reconcile(ctx, i, current.Definition, current.Facts, nil, current.ReadDecision)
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
				if _, err := s.journeyDomain().Access(ctx, p, i); err == nil {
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
		x, err := s.journeyProjection(ctx, j.Instance{Tenant: p.TenantID, Definition: body.Definition, Case: body.Case, Asset: body.Asset})
		if err != nil {
			journeyError(w, err)
			return
		}
		if x.Owner() != p.Subject || !x.Open() {
			journeyError(w, j.ErrDenied)
			return
		}
		i, err := store.Resolve(ctx, p.TenantID, x.Definition, body.Case, body.Asset, x.Identity())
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
		allowed, err := s.journeyDomain().Access(ctx, p, i)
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
		canActivate := allowed && i.OutcomeRef == "" && !i.AwaitingDecision()
		if canActivate {
			_, err = s.journeyProjection(ctx, i)
			canActivate = err == nil
		}
		writeJSON(w, map[string]any{"instance": i, "activations": history, "outcome": out, "can_activate": canActivate})
		return
	}
	x, err := s.journeyProjection(ctx, i)
	if err != nil {
		journeyError(w, err)
		return
	}
	if aid := r.PathValue("activation"); aid != "" {
		if !journeyBody(w, r, &struct{}{}) {
			return
		}
		if p.Subject != x.Owner() {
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
		res, err := x.Submit(ctx, i, a)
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
	e := j.Event{Actor: p.Subject, Source: r.Pattern, Key: event.Key, Cursor: event.Cursor}
	if i.AwaitingDecision() && strings.HasSuffix(r.URL.Path, "/events") {
		err = store.Reconcile(ctx, i, x.Definition, x.Facts, &e, x.ReadDecision)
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
	run, err := s.startJourney(ctx, i, x, e)
	if err != nil {
		journeyError(w, err)
		return
	}
	defer run.cancel()
	tool := journeyDefaultTool(run.a.Package)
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

func (s *server) startJourney(ctx context.Context, i j.Instance, x *journeyProjection, event j.Event) (*journeyRun, error) {
	if x.Owner() != event.Actor || !x.Open() || i.OutcomeRef != "" {
		return nil, j.ErrDenied
	}
	run := &journeyRun{s: s, result: j.Result{Kind: "no_progress"}}
	a, err := s.deps.JourneyRuntime.Activate(ctx, i, x.Definition, event, x.Facts, func(next j.Instance) (j.Package, error) {
		p, packs, err := x.Compile(ctx, next)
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

func (run *journeyRun) current() (*journeyProjection, error) {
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
	x, err := run.s.journeyProjection(ctx, cur)
	if err != nil {
		return nil, err
	}
	if x.Owner() != p.Subject {
		return nil, j.ErrDenied
	}
	now, _, err := x.Compile(ctx, cur)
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
	return x.Call(run.ctx, p, tool, &run.result)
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
	x, err := s.journeyProjection(ctx, i)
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
			tool = journeyDefaultTool(pack)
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
