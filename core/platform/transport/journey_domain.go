package transport

import (
	"context"
	"net/http"

	domain "dintal.io/harvest/aip/creditjourney"
	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type journeyProjection = domain.Projection

func (s *server) journeyDomain() domain.Adapter {
	d := s.deps
	name, version := s.currentOntologyIdentity()
	return domain.Adapter{
		Operational: d.Operational, SceneViews: d.SceneViews, Snapshot: d.Snapshot, ActionArtifacts: d.ActionArtifacts,
		Functions: d.Functions, Skills: d.Skills, LogicAssets: d.LogicAssets, Evaluator: sceneEvaluator{server: s},
		RulesReady: d.LogicRuntime != nil, Domain: name, Version: version,
	}
}

func (s *server) journeyProjection(ctx context.Context, i j.Instance) (*journeyProjection, error) {
	p, err := s.journeyIdentity(ctx)
	if err != nil {
		return nil, err
	}
	return s.journeyDomain().Project(ctx, p, i)
}

func journeyDefaultTool(p j.Package) string { return domain.DefaultTool(p) }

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
