// Package creditjourney binds the collateral pilot to the domain-neutral Journey runtime.
package creditjourney

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/dshcompiler"
	"dintal.io/harvest/foundry/functions"
	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/skills"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// This adapter is deliberately limited to the published collateral pilot.
// Other domains need their own trusted projection and evidence decoder.
const (
	creditGoal   = "collateral_review"
	marginAction = "confirm_collateral_ltv_margin"
	ltvFunction  = "calc_collateral_ltv_bps"
	ltvRule      = "RULE_FACILITY_COLLATERAL_LTV"
)

type Adapter struct {
	Operational     *operational.Coordinator
	SceneViews      *sceneview.Service
	Snapshot        snapshot.Provider
	ActionArtifacts *pipeline.FilePipelineArtifactStore
	Functions       *functions.Service
	Skills          *skills.Service
	LogicAssets     *logicassets.Store
	Evaluator       sceneview.CheckEvaluator
	RulesReady      bool
	Domain, Version string
}

type Projection struct {
	adapter    Adapter
	recovering bool
	Definition schema.JourneyDef
	dd         *operational.DDCase
	pub        *sceneview.Published
	scope      sceneview.Scope
	Facts      schema.ConditionEvaluationContext
	objects    map[string]sceneview.Record
	refs       map[string]string
	params     map[string]any
}

func (x *Projection) Owner() string    { return x.dd.OwnerActorID }
func (x *Projection) Reviewer() string { return x.dd.ReviewerActorID }
func (x *Projection) Open() bool       { return x.dd.Status != schema.CaseStatusSealed }
func (x *Projection) Identity() map[string]string {
	return map[string]string{"case_id": x.dd.ID, "collateral_asset_id": x.Facts.Subject.ID}
}

// Audit access follows current case assignments, not the availability of a
// previously published definition, an artifact store or a model endpoint.
func (s Adapter) Access(ctx context.Context, p authn.Principal, i j.Instance) (bool, error) {
	dd, err := s.lookupCase(ctx, p, i)
	if err != nil {
		return false, err
	}
	return p.Subject == dd.OwnerActorID && dd.Status != schema.CaseStatusSealed, nil
}

func (s Adapter) lookupCase(ctx context.Context, p authn.Principal, i j.Instance) (*operational.DDCase, error) {
	if p.TenantID != i.Tenant || i.Definition != creditGoal || s.Operational == nil {
		return nil, j.ErrDenied
	}
	dd, err := s.Operational.GetCaseForBranch(ctx, p.TenantID, p.OrgID, i.Case)
	if err != nil || dd == nil || dd.BranchOrgID != p.OrgID || (p.Subject != dd.OwnerActorID && p.Subject != dd.ReviewerActorID) || !p.AllowsAction(marginAction, "CreditFacility", dd.SubjectEntityID) || !p.AllowsAction(marginAction, "CollateralAsset", i.Asset) {
		return nil, j.ErrDenied
	}
	return dd, nil
}

func (s Adapter) Project(ctx context.Context, p authn.Principal, i j.Instance) (*Projection, error) {
	if s.Snapshot == nil || s.SceneViews == nil || s.ActionArtifacts == nil {
		return nil, j.ErrDenied
	}
	dd, err := s.lookupCase(ctx, p, i)
	if err != nil {
		return nil, err
	}
	m := s.Snapshot.CurrentModel()
	if m == nil {
		return nil, j.ErrStale
	}
	x := &Projection{adapter: s, recovering: i.Waiting == j.PendingSync, dd: dd, scope: sceneview.Scope{Tenant: p.TenantID, Org: p.OrgID, User: p.Subject, Evaluator: s.Evaluator}, refs: map[string]string{}}
	for _, def := range m.Journeys {
		if def.ID == i.Definition {
			x.Definition = def
		}
	}
	if x.Definition.Status != "published" || x.Definition.TrackedObjectType != "DDCase" || x.Definition.SubjectType != "CollateralAsset" || i.Release != "" && i.Release != j.Digest(x.Definition) {
		return nil, j.ErrStale
	}
	catalog, err := s.SceneViews.Read(ctx, x.scope, false)
	if err != nil {
		return nil, err
	}
	for _, v := range catalog.Views {
		if v.ID != "credit-facility-review" {
			continue
		}
		x.pub, err = s.SceneViews.Published(ctx, x.scope, catalog.Base, v.ID, v.PublishedRevision)
		if err != nil {
			return nil, err
		}
	}
	if x.pub == nil || x.pub.View.Source != "instances" || x.pub.View.Entity != "CreditFacility" {
		return nil, j.ErrStale
	}
	x.pub.CanExecuteActions = p.Subject == dd.OwnerActorID
	x.pub.RequireExistingCase(s.Operational, p.AllowsAction)
	detail, err := x.pub.ProjectFacts(ctx, dd.SubjectEntityID)
	if err != nil {
		return nil, err
	}
	link := detail.Linked["collateral"]
	if link.Relation != "facility_mitigation" || link.TargetEntity != "CollateralAsset" || link.Truncated || len(link.Records) != 1 || link.Records[0].ID != i.Asset {
		return nil, j.ErrDenied
	}
	x.objects = map[string]sceneview.Record{"CreditFacility": detail.Record, "CollateralAsset": link.Records[0]}
	facts := map[string]any{"case_id": dd.ID, "id": dd.ID, "subject_entity_id": dd.SubjectEntityID, "status": dd.Status, "owner_actor_id": dd.OwnerActorID, "reviewer_actor_id": dd.ReviewerActorID, "collateral_asset_id": i.Asset,
		"case_digest": j.Digest(dd), "model_base": catalog.Base, "view_revision": x.pub.View.Revision}
	for kind, obj := range x.objects {
		for key, v := range obj.Values {
			facts[kind+"."+key] = v
			facts[kind+":"+obj.ID+"."+key] = v
		}
	}
	x.Facts = schema.ConditionEvaluationContext{TrackedObject: schema.ObjectRef{Type: "DDCase", ID: dd.ID}, Subject: schema.ObjectRef{Type: "CollateralAsset", ID: i.Asset}, Facts: facts,
		Evidence: map[string]schema.EvidenceAvailability{"M56": schema.EvidenceMissing, "M41": schema.EvidenceMissing}}
	arts, err := s.Operational.Store().ListCaseArtifacts(ctx, p.TenantID, i.Case)
	if err != nil {
		return nil, err
	}
	x.readEvidence(ctx, arts, time.Now().UTC())
	return x, nil
}

func (x *Projection) readEvidence(ctx context.Context, arts []*operational.DocumentArtifact, now time.Time) {
	dd, f := x.dd, x.Facts
	candidates := map[string]*operational.DocumentArtifact{}
	for _, art := range arts {
		code := art.MaterialCode
		if _, ok := f.Evidence[code]; !ok || art.TenantID != dd.TenantID || art.CaseID != dd.ID || art.Status == schema.ArtifactStatusSuperseded {
			continue
		}
		// Preserve the original single-document snapshot for in-flight proposals.
		key := "artifact:" + code
		if _, exists := f.Facts[key]; exists {
			key += ":" + art.ID
		}
		f.Facts[key] = j.Digest(art)
		if f.Evidence[code] == schema.EvidenceConflict {
			continue
		}
		if art.IsExpiredAt(now) || art.CollectedAt.After(now) {
			if f.Evidence[code] == schema.EvidenceMissing {
				f.Evidence[code] = schema.EvidenceExpired
			}
			continue
		}
		f.Evidence[code] = schema.EvidenceUnverified
		if !art.VerifiedFor(dd, now) {
			continue
		}
		if candidates[code] != nil {
			f.Evidence[code] = schema.EvidenceConflict
			delete(candidates, code)
			continue
		}
		candidates[code] = art
	}
	// Select before decoding so a second live original always blocks,
	// regardless of row order or whether either blob can still be read.
	for code, art := range candidates {
		data, err := x.adapter.ActionArtifacts.ReadVerifiedBlob(ctx, art.StorageURI, art.ContentHash)
		if err != nil || len(data) == 0 {
			continue
		}
		if code == "M41" {
			var amount, rate int64
			const format = "核定敞口 %d 分，保证金比例 %d 基点"
			line, ok := strings.CutPrefix(string(data), "案卷 "+dd.ID+" 授信 "+dd.SubjectEntityID+" ")
			if _, err := fmt.Sscanf(line, format, &amount, &rate); !ok || err != nil || line != fmt.Sprintf(format, amount, rate) || amount <= 0 || rate <= 0 || rate > 10000 {
				continue
			}
			x.params = map[string]any{"adjusted_exposure_fen": amount, "supplement_margin_bps": rate}
		}
		f.Evidence[code] = schema.EvidenceValid
		x.refs[code] = code + ":" + art.ID + "@" + art.ContentHash
	}
}

func (x *Projection) Compile(ctx context.Context, i j.Instance) (j.Package, []dshbridge.CompiledSkillPack, error) {
	s := x.adapter
	var packs []dshbridge.CompiledSkillPack
	ns := x.scope.Namespace()
	allowed := schema.JourneyOAGScope{
		EntityTypes: []schema.JourneyOAGEntityScope{
			{EntityType: "CreditFacility", Properties: []string{"scope", "exposure_amount_fen", "margin_ratio_bps"}},
			{EntityType: "CollateralAsset", Properties: []string{"appraised_value_fen", "lien_rank"}},
		},
		RelationTypes: []schema.JourneyOAGRelationScope{{RelationType: "facility_mitigation", SourceTypes: []string{"CollateralAsset"}, TargetTypes: []string{"CreditFacility"}}},
		MaterialCodes: []string{"M41", "M56"},
	}
	if x.dd.Status == schema.CaseStatusSealed {
		return j.Package{}, nil, j.ErrStale
	}
	p, err := dshcompiler.CompileActivationPackage(x.Definition, i, x.Facts, allowed, func(ref string) (string, error) {
		if i.Stage != "risk_review" || x.Facts.Evidence["M41"] != schema.EvidenceValid || x.Facts.Evidence["M56"] != schema.EvidenceValid {
			return "", j.ErrDenied
		}
		if s.Functions == nil || s.Skills == nil || s.LogicAssets == nil || !s.RulesReady {
			return "", j.ErrStale
		}
		switch ref {
		case "function://" + ltvFunction + "@1.1.0":
			fn, err := s.Functions.Get(ctx, ns, ltvFunction, "1.1.0")
			if err != nil || fn == nil || fn.Spec.Status != "published" || fn.BindingStatus != "ready" {
				return "", j.ErrStale
			}
			return j.Digest(fn), nil
		case "rule://" + ltvRule + "@1.0.0":
			active, err := s.LogicAssets.GetActive(ctx, ns, ltvRule)
			if err != nil || active == nil || active.Version != "1.0.0" {
				return "", j.ErrStale
			}
			rule, err := s.LogicAssets.GetVersion(ctx, ns, ltvRule, active.Version)
			if err != nil {
				return "", err
			}
			return j.Digest([]any{active, rule}), nil
		case "skill://skill_collateral_ltv@1.0.0":
			sk, err := s.Skills.Get(ctx, ns, "skill_collateral_ltv", "1.0.0")
			if err != nil || sk == nil || sk.Status != "published" || sk.FunctionPin.FunctionID != ltvFunction || sk.FunctionPin.FunctionVersion != "1.1.0" || sk.ActionProposal.ActionID != marginAction {
				return "", j.ErrStale
			}
			fn, err := s.Functions.Get(ctx, ns, ltvFunction, "1.1.0")
			if err != nil || fn == nil || fn.Spec.Status != "published" {
				return "", j.ErrStale
			}
			b, err := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{OntologyDomain: s.Domain, OntologyVersion: s.Version, Skill: *sk, BoundFunction: *fn, AppID: "cognitive-ontology-dsh", ActivationRule: ltvRule})
			if err != nil {
				return "", err
			}
			if !slices.ContainsFunc(packs, func(pack dshbridge.CompiledSkillPack) bool { return pack.SkillID == sk.ID }) {
				packs = append(packs, dshbridge.CompiledSkillPack{SkillID: sk.ID, DSHSkillName: b.DSHSkillName, SkillMD: b.SkillMarkdown, BundleDigest: b.BundleDigest})
			}
			return j.Digest(sk), nil
		case "action://" + marginAction:
			for _, a := range s.Snapshot.CurrentModel().Actions {
				if a.ID == marginAction && a.Governance.RequiresApproval && slices.Contains(x.pub.View.Actions, a.ID) {
					return j.Digest(a), nil
				}
			}
		}
		return "", j.ErrDenied
	})
	if err != nil {
		return p, nil, err
	}
	if len(packs) > 0 && (!slices.Contains(p.Tools, "query_"+ltvFunction) || !slices.Contains(p.Tools, "rule_"+ltvRule) || !slices.Contains(p.Tools, "validate_"+marginAction)) {
		return p, nil, j.ErrDenied
	}
	return p, packs, nil
}

func (x *Projection) project(p j.Package) map[string]any {
	out := map[string]any{}
	for _, e := range p.Scope.EntityTypes {
		obj := x.objects[e.EntityType]
		fields := map[string]any{"id": obj.ID}
		for _, key := range e.Properties {
			if e.EntityType == "CollateralAsset" && x.Facts.Evidence["M56"] != schema.EvidenceValid {
				continue
			}
			if e.EntityType == "CreditFacility" && (x.Facts.Evidence["M41"] != schema.EvidenceValid || x.Facts.Evidence["M56"] != schema.EvidenceValid) {
				continue
			}
			if v, ok := obj.Values[key]; ok {
				fields[key] = v
			}
		}
		out[e.EntityType] = fields
	}
	return out
}

func (x *Projection) counter(value any) string {
	for _, check := range x.pub.View.Checks {
		if check.Kind == "function" && check.Ref == ltvFunction && check.ThresholdBps != nil {
			if bps, ok := value.(int64); ok && bps > *check.ThresholdBps {
				return fmt.Sprintf("LTV %d bps > %d bps", bps, *check.ThresholdBps)
			}
		}
	}
	return fmt.Sprintf("LTV 显示值 %v bps（已取整），按原始金额命中 %s@1.0.0", value, ltvRule)
}

func (x *Projection) evaluate(ctx context.Context, p j.Package, tool string) (sceneview.Evaluation, error) {
	if !slices.Contains(p.Tools, tool) || !slices.Contains(p.Scope.MaterialCodes, "M41") || !slices.Contains(p.Scope.MaterialCodes, "M56") || len(p.Scope.RelationTypes) != 1 {
		return sceneview.Evaluation{}, j.ErrDenied
	}
	projected := x.project(p)
	facility, _ := projected["CreditFacility"].(map[string]any)
	asset, _ := projected["CollateralAsset"].(map[string]any)
	inputs := map[string]any{"exposure_amount_fen": facility["exposure_amount_fen"], "appraised_value_fen": asset["appraised_value_fen"]}
	option := sceneview.CheckOption{Kind: "function", Ref: ltvFunction, Version: "1.1.0"}
	if tool == "rule_"+ltvRule {
		option = sceneview.CheckOption{Kind: "rule", Ref: ltvRule, Version: "1.0.0"}
		inputs["lien_rank"] = asset["lien_rank"]
	}
	for _, v := range inputs {
		if v == nil {
			return sceneview.Evaluation{}, j.ErrStale
		}
	}
	return x.scope.Evaluator.Evaluate(ctx, x.scope.Namespace(), x.scope.User, option, inputs, option.Kind == "rule")
}

func DefaultTool(p j.Package) string {
	tool := "oag_evidence_explain"
	if slices.Contains(p.Tools, "validate_"+marginAction) {
		tool = "validate_" + marginAction
	}
	return tool
}

func (x *Projection) Call(ctx context.Context, p j.Package, tool string, r *j.Result) (any, error) {
	r.Supporting = nil
	r.Uncertainties = nil
	for _, code := range p.Scope.MaterialCodes {
		if ref := x.refs[code]; ref != "" {
			r.Supporting = append(r.Supporting, ref)
		} else {
			r.Uncertainties = append(r.Uncertainties, code+":"+string(x.Facts.Evidence[code]))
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
		ev, err := x.evaluate(ctx, p, tool)
		if err == nil && tool == "rule_"+ltvRule {
			r.Trace = append(r.Trace, tool+"@1.0.0:"+ev.RunID)
		}
		return ev, err
	case "validate_" + marginAction:
		if len(r.Uncertainties) > 0 || x.params == nil {
			return nil, j.ErrStale
		}
		fn, err := x.evaluate(ctx, p, "query_"+ltvFunction)
		if err != nil {
			return nil, err
		}
		rule, err := x.evaluate(ctx, p, "rule_"+ltvRule)
		if err != nil {
			return nil, err
		}
		r.Trace = append(r.Trace, "query_"+ltvFunction+"@1.1.0", "rule_"+ltvRule+"@1.0.0:"+rule.RunID)
		if !rule.Matched {
			return *r, nil
		}
		pre, err := x.pub.Validate(ctx, x.dd.SubjectEntityID, marginAction, sceneview.ActionInput{CaseID: x.dd.ID, Parameters: x.params})
		if err != nil || !pre.Valid || !pre.RequiresApproval || len(pre.RuleRuns) != 1 || pre.RuleRuns[0].ID != ltvRule || pre.RuleRuns[0].Version != "1.0.0" || !pre.RuleRuns[0].Matched {
			return nil, j.ErrStale
		}
		r.Kind = "action_proposals"
		r.Counter = []string{x.counter(fn.Value)}
		r.Proposals = []j.Proposal{{Action: marginAction, Target: x.dd.SubjectEntityID, Parameters: x.params, Rule: ltvRule + "@1.0.0:matched", Guard: "preflight_valid:human_approval_required"}}
		return *r, nil
	}
	return nil, j.ErrDenied
}

func (x *Projection) Submit(ctx context.Context, i j.Instance, a j.Activation) (sceneview.ActionResult, error) {
	aid := a.ID
	if i.AwaitingDecision() || i.OutcomeRef != "" {
		return x.pub.Request(ctx, x.adapter.Operational, aid, "")
	}
	pack, _, err := x.Compile(ctx, i)
	if err != nil || pack.PackageDigest != a.Package.PackageDigest || !slices.Contains(pack.Tools, "validate_"+marginAction) || j.Digest(x.params) != j.Digest(a.Result.Proposals[0].Parameters) {
		return sceneview.ActionResult{}, j.ErrStale
	}
	in := sceneview.ActionInput{CaseID: i.Case, Parameters: x.params}
	pre, err := x.pub.Validate(ctx, x.dd.SubjectEntityID, marginAction, in)
	if err != nil || !pre.Valid || !pre.RequiresApproval {
		return sceneview.ActionResult{}, j.ErrStale
	}
	in.PreflightToken = pre.PreflightToken
	return x.pub.SubmitBound(ctx, x.dd.SubjectEntityID, marginAction, aid, in, func(tx *sqlutil.Tx, proposal string) error { return j.BindProposal(ctx, tx, a, proposal) })
}
