package transport

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/dshcompiler"
	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// This adapter is deliberately limited to the published collateral pilot.
// Other domains need their own trusted projection and evidence decoder.
const (
	creditGoal   = "collateral_review"
	marginAction = "confirm_collateral_ltv_margin"
	ltvFunction  = "calc_collateral_ltv_bps"
	ltvRule      = "RULE_FACILITY_COLLATERAL_LTV"
)

type creditProjection struct {
	def     schema.JourneyDef
	dd      *operational.DDCase
	pub     *sceneview.Published
	scope   sceneview.Scope
	facts   schema.ConditionEvaluationContext
	objects map[string]sceneview.Record
	refs    map[string]string
	params  map[string]any
}

func (deps Deps) journeyAssetPublished(ctx context.Context, tenant, org string, ref schema.JourneyRefParts) bool {
	ns := (sceneview.Scope{Tenant: tenant, Org: org}).Namespace()
	switch ref.BlockType {
	case schema.ContextBlockPolicy:
		if deps.LogicAssets == nil {
			return false
		}
		active, err := deps.LogicAssets.GetActive(ctx, ns, ref.ID)
		if err != nil || active == nil || active.Version != ref.Version {
			return false
		}
		version, err := deps.LogicAssets.GetVersion(ctx, ns, ref.ID, ref.Version)
		return err == nil && version != nil
	case schema.ContextBlockTool:
		if deps.Functions == nil {
			return false
		}
		fn, err := deps.Functions.Get(ctx, ns, ref.ID, ref.Version)
		return err == nil && fn != nil && fn.Spec.Status == "published" && fn.BindingStatus == "ready"
	case schema.ContextBlockSkill, schema.ContextBlockResponse:
		if deps.Skills == nil {
			return false
		}
		sk, err := deps.Skills.Get(ctx, ns, ref.ID, ref.Version)
		return err == nil && sk != nil && sk.Status == "published"
	default:
		return false
	}
}

func (s *server) journeyIdentity(ctx context.Context) (authn.Principal, error) {
	p, ok := authn.PrincipalFromContext(ctx)
	r := (&http.Request{}).WithContext(ctx)
	if !ok || !humanCaseActor(p) || p.OrgID == "" || p.TenantID == "" || p.TenantID != s.deps.PilotTenant || !hasFactoryPermission(r, "factory:read") || !canExecuteScene(r, sceneview.Scope{}) {
		return p, j.ErrDenied
	}
	return p, nil
}

// Audit access follows current case assignments, not the availability of a
// previously published definition, an artifact store or a model endpoint.
func (s *server) creditCase(ctx context.Context, p authn.Principal, i j.Instance) (*operational.DDCase, error) {
	if p.TenantID != i.Tenant || i.Definition != creditGoal || s.deps.Operational == nil {
		return nil, j.ErrDenied
	}
	dd, err := s.deps.Operational.GetCaseForBranch(ctx, p.TenantID, p.OrgID, i.Case)
	if err != nil || dd == nil || dd.BranchOrgID != p.OrgID || (p.Subject != dd.OwnerActorID && p.Subject != dd.ReviewerActorID) || !p.AllowsAction(marginAction, "CreditFacility", dd.SubjectEntityID) || !p.AllowsAction(marginAction, "CollateralAsset", i.Asset) {
		return nil, j.ErrDenied
	}
	return dd, nil
}

func (s *server) creditFacts(ctx context.Context, i j.Instance) (*creditProjection, error) {
	p, err := s.journeyIdentity(ctx)
	if err != nil || s.deps.Snapshot == nil || s.deps.SceneViews == nil || s.deps.ActionArtifacts == nil {
		return nil, j.ErrDenied
	}
	dd, err := s.creditCase(ctx, p, i)
	if err != nil {
		return nil, err
	}
	m := s.deps.Snapshot.CurrentModel()
	if m == nil {
		return nil, j.ErrStale
	}
	x := &creditProjection{dd: dd, scope: sceneview.Scope{Tenant: p.TenantID, Org: p.OrgID, User: p.Subject, Evaluator: sceneEvaluator{server: s}}, refs: map[string]string{}}
	for _, def := range m.Journeys {
		if def.ID == i.Definition {
			x.def = def
		}
	}
	if x.def.Status != "published" || x.def.TrackedObjectType != "DDCase" || x.def.SubjectType != "CollateralAsset" || i.Release != "" && i.Release != j.Digest(x.def) {
		return nil, j.ErrStale
	}
	catalog, err := s.deps.SceneViews.Read(ctx, x.scope, false)
	if err != nil {
		return nil, err
	}
	for _, v := range catalog.Views {
		if v.ID != "credit-facility-review" {
			continue
		}
		x.pub, err = s.deps.SceneViews.Published(ctx, x.scope, catalog.Base, v.ID, v.PublishedRevision)
		if err != nil {
			return nil, err
		}
	}
	if x.pub == nil || x.pub.View.Source != "instances" || x.pub.View.Entity != "CreditFacility" {
		return nil, j.ErrStale
	}
	x.pub.CanExecuteActions = p.Subject == dd.OwnerActorID
	x.pub.RequireExistingCase(s.deps.Operational, p.AllowsAction)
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
	f := schema.ConditionEvaluationContext{TrackedObject: schema.ObjectRef{Type: "DDCase", ID: dd.ID}, Subject: schema.ObjectRef{Type: "CollateralAsset", ID: i.Asset}, Facts: facts,
		Evidence: map[string]schema.EvidenceAvailability{"M56": schema.EvidenceMissing, "M41": schema.EvidenceMissing}}
	arts, err := s.deps.Operational.Store().ListCaseArtifacts(ctx, p.TenantID, i.Case)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	for _, art := range arts {
		code := art.MaterialCode
		if _, ok := f.Evidence[code]; !ok || art.TenantID != i.Tenant || art.CaseID != i.Case || art.Status == schema.ArtifactStatusSuperseded {
			continue
		}
		if f.Evidence[code] != schema.EvidenceMissing {
			f.Evidence[code] = schema.EvidenceConflict
			delete(x.refs, code)
			continue
		}
		facts["artifact:"+code] = j.Digest(art)
		f.Evidence[code] = schema.EvidenceUnverified
		if art.IsExpiredAt(now) || art.CollectedAt.After(now) || art.ExpiresAt != nil && !now.Before(*art.ExpiresAt) {
			f.Evidence[code] = schema.EvidenceExpired
			continue
		}
		if art.Status != schema.ArtifactStatusValid || dd.ReviewerActorID == "" || dd.ReviewerActorID == dd.OwnerActorID || art.Metadata["verified_hash"] != art.ContentHash || art.Metadata["verified_by"] != dd.ReviewerActorID || art.Metadata["verified_at"] == "" {
			continue
		}
		data, err := s.deps.ActionArtifacts.ReadVerifiedBlob(ctx, art.StorageURI, art.ContentHash)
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
	x.facts = f
	return x, nil
}

func (s *server) creditPackage(ctx context.Context, x *creditProjection, i j.Instance) (j.Package, []dshbridge.CompiledSkillPack, error) {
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
	p, err := dshcompiler.CompileActivationPackage(x.def, i, x.facts, allowed, func(ref string) (string, error) {
		if s.deps.Functions == nil || s.deps.Skills == nil || s.deps.LogicAssets == nil || s.deps.LogicRuntime == nil {
			return "", j.ErrStale
		}
		switch ref {
		case "function://" + ltvFunction + "@1.1.0":
			fn, err := s.deps.Functions.Get(ctx, ns, ltvFunction, "1.1.0")
			if err != nil || fn == nil || fn.Spec.Status != "published" || fn.BindingStatus != "ready" {
				return "", j.ErrStale
			}
			return j.Digest(fn), nil
		case "rule://" + ltvRule + "@1.0.0":
			active, err := s.deps.LogicAssets.GetActive(ctx, ns, ltvRule)
			if err != nil || active == nil || active.Version != "1.0.0" {
				return "", j.ErrStale
			}
			rule, err := s.deps.LogicAssets.GetVersion(ctx, ns, ltvRule, active.Version)
			if err != nil {
				return "", err
			}
			return j.Digest([]any{active, rule}), nil
		case "skill://skill_collateral_ltv@1.0.0":
			sk, err := s.deps.Skills.Get(ctx, ns, "skill_collateral_ltv", "1.0.0")
			if err != nil || sk == nil || sk.Status != "published" || sk.FunctionPin.FunctionID != ltvFunction || sk.FunctionPin.FunctionVersion != "1.1.0" || sk.ActionProposal.ActionID != marginAction {
				return "", j.ErrStale
			}
			fn, err := s.deps.Functions.Get(ctx, ns, ltvFunction, "1.1.0")
			if err != nil || fn == nil || fn.Spec.Status != "published" {
				return "", j.ErrStale
			}
			domain, v := s.currentOntologyIdentity()
			b, err := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{OntologyDomain: domain, OntologyVersion: v, Skill: *sk, BoundFunction: *fn, AppID: "cognitive-ontology-dsh"})
			if err != nil {
				return "", err
			}
			if !slices.ContainsFunc(packs, func(pack dshbridge.CompiledSkillPack) bool { return pack.SkillID == sk.ID }) {
				packs = append(packs, dshbridge.CompiledSkillPack{SkillID: sk.ID, DSHSkillName: b.DSHSkillName, SkillMD: b.SkillMarkdown, BundleDigest: b.BundleDigest})
			}
			return j.Digest(sk), nil
		case "action://" + marginAction:
			for _, a := range s.deps.Snapshot.CurrentModel().Actions {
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
	if len(packs) > 0 && (!slices.Contains(p.Tools, "query_"+ltvFunction) || !slices.Contains(p.Tools, "validate_"+marginAction)) {
		return p, nil, j.ErrDenied
	}
	return p, packs, nil
}

func (x *creditProjection) project(p j.Package) map[string]any {
	out := map[string]any{}
	for _, e := range p.Scope.EntityTypes {
		obj := x.objects[e.EntityType]
		fields := map[string]any{"id": obj.ID}
		for _, key := range e.Properties {
			if e.EntityType == "CollateralAsset" && x.facts.Evidence["M56"] != schema.EvidenceValid {
				continue
			}
			if e.EntityType == "CreditFacility" && (x.facts.Evidence["M41"] != schema.EvidenceValid || x.facts.Evidence["M56"] != schema.EvidenceValid) {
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

func (x *creditProjection) evaluate(ctx context.Context, p j.Package, tool string) (sceneview.Evaluation, error) {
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
	return x.scope.Evaluator.Evaluate(ctx, x.scope.Namespace(), x.scope.User, option, inputs, false)
}
