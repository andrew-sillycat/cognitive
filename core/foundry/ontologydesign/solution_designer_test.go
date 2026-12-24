package ontologydesign

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

type memSolutionViewStore struct {
	views map[string]ViewSummary
}

func newMemSolutionViewStore() *memSolutionViewStore {
	return &memSolutionViewStore{views: map[string]ViewSummary{}}
}

func (m *memSolutionViewStore) InspectViews(_ context.Context, _, _ string, _, candidate *schema.OntologyModel) ([]ViewSummary, error) {
	out := make([]ViewSummary, 0, len(m.views))
	for _, v := range m.views {
		cp := v
		if candidate != nil {
			if et, ok := candidate.EntityTypes[v.Entity]; ok {
				for _, f := range v.Fields {
					if _, has := et.Properties[f]; !has {
						cp.BrokenFields = append(cp.BrokenFields, f)
					}
				}
			}
		}
		out = append(out, cp)
	}
	return out, nil
}

func (m *memSolutionViewStore) CarryForwardViews(_ context.Context, _, _ string, _, _ *schema.OntologyModel) (int, error) {
	return len(m.views), nil
}

func (m *memSolutionViewStore) ProvisionSolutionViews(_ context.Context, _, _ string, model *schema.OntologyModel) ([]string, error) {
	ids := []string{}
	for _, bp := range model.Blueprints {
		id := SolutionViewID(bp.ID)
		anchor := nonempty(bp.TrackedEntity, bp.SubjectEntity)
		fields := []string{"business_status"}
		if et, ok := model.EntityTypes[anchor]; ok && len(et.IdentityFields) > 0 {
			fields = append([]string{et.IdentityFields[0]}, fields...)
		}
		m.views[id] = ViewSummary{
			ID:        id,
			Name:      bp.Name + " · 场景工作台",
			Entity:    anchor,
			Published: true,
			Fields:    fields,
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func TestSolutionDesignerThreeStateGraphEdgeValidityCritiqueAndPack(t *testing.T) {
	empty := &schema.OntologyModel{
		Domain:      "enterprise-operating-analysis",
		Version:     "0.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	}
	live := snapshot.NewLive(empty)
	viewStore := newMemSolutionViewStore()
	svc := openStore(t, ":memory:", live).WithRelationCatalog(newBloatedBankCatalog(20)).WithViewStore(viewStore)
	ctx := t.Context()

	// 1. Reference Solutions discovery from ../solutions/solutions/* + builtins
	refs := svc.ListReferenceSolutions(ctx, "tenant_a")
	if !slices.ContainsFunc(refs, func(r ReferenceSolutionTemplate) bool {
		return r.SourceKind == "repo_solution_pack" && r.ID == "huasheng-enterprise-operating-analysis"
	}) || !slices.ContainsFunc(refs, func(r ReferenceSolutionTemplate) bool {
		return r.SourceKind == "repo_solution_pack" && r.ID == "futian-economic-analysis"
	}) {
		t.Fatalf("expected repo solution packs from ../solutions/solutions/*, got %+v", refs)
	}

	var hsRef ReferenceSolutionTemplate
	for _, r := range refs {
		if r.ID == "huasheng-enterprise-operating-analysis" {
			hsRef = r
			break
		}
	}

	// 2. Add custom Concept node, AI-unverified Component node, and an illegal UserGroup -> Dataset edge
	bp := hsRef.Blueprint
	bp.ArchNodes = []schema.SolutionArchNodeDef{
		{
			ID:       "arch_concept_cashflow",
			Tier:     schema.SolutionNodeTierConcept,
			Category: schema.SolutionNodeCatFunctionRule,
			GroupID:  schema.SolutionGroupOntology,
			Label:    "现金流压力预测模型（规划）",
		},
		{
			ID:          "arch_ai_erp_table",
			Tier:        schema.SolutionNodeTierComponent,
			Category:    schema.SolutionNodeCatDataset,
			GroupID:     schema.SolutionGroupData,
			Label:       "t_erp_receivables",
			Description: "由 AIP Architect 建议补充的应收明细表",
			AIDraft:     true,
			Verified:    false,
		},
	}
	bp.ArchEdges = []schema.SolutionArchEdgeDef{
		{
			ID:         "ae_illegal_direct_write",
			FromNodeID: "arch_role_role_1",
			ToNodeID:   "arch_ai_erp_table",
			Label:      "人工直改底表",
			Conceptual: false,
		},
	}

	baseDoc, err := svc.ReadForScope(ctx, "tenant_a", "org_hq")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := svc.ChangeForScope(ctx, "tenant_a", "org_hq", "architect_1", Change{
		Base:      baseDoc.Base,
		Revision:  baseDoc.Revision,
		Kind:      "blueprint",
		Action:    "create",
		Key:       bp.ID,
		Label:     bp.Name,
		Blueprint: &bp,
	})
	if err != nil {
		t.Fatalf("draft save with flagged edge/AI node must succeed for visual inspection, got %v", err)
	}

	sol := doc.Blueprints[0]
	if sol.ArchGraph.ConceptCount != 1 || sol.ArchGraph.InvalidEdgeCount != 1 || sol.ArchGraph.UnverifiedAICount != 1 {
		t.Fatalf("unexpected arch graph stats: concept=%d invalidEdge=%d unverifiedAI=%d",
			sol.ArchGraph.ConceptCount, sol.ArchGraph.InvalidEdgeCount, sol.ArchGraph.UnverifiedAICount)
	}
	if len(sol.CompiledSceneViews) != 1 || sol.CompiledSceneViews[0].Status != "planned" {
		t.Fatalf("unpublished solution scene view must stay planned, got %+v", sol.CompiledSceneViews)
	}

	// 3. AIP Critic must flag invalid edge & unverified AI node and block Precheck / Publish
	critique, err := svc.CritiqueSolution(ctx, "tenant_a", "org_hq", bp.ID, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if critique.ReadyToPublish || critique.InvalidEdgeCount != 1 || critique.UnverifiedAICount != 1 {
		t.Fatalf("expected AIP Critic to block on invalid edge and unverified AI node: %+v", critique)
	}
	preBlocked, err := svc.Precheck(ctx, "tenant_a", "org_hq", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if preBlocked.Ready || preBlocked.BlockingCount == 0 {
		t.Fatalf("expected Precheck to block on solution_arch_validity: %+v", preBlocked.Gates)
	}
	if _, err := svc.Publish(ctx, "tenant_a", "org_hq", "architect_1", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "0.2.0",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected Publish to reject invalid arch edge / unverified AI node, got %v", err)
	}

	// 4. Verify AI node & remove illegal edge -> Publish -> verify SceneView provisioned & live resources marked Live!
	fixed := sol.BlueprintDef
	fixed.ArchNodes[1].Verified = true
	fixed.ArchEdges = nil
	doc, err = svc.ChangeForScope(ctx, "tenant_a", "org_hq", "architect_1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "update", Key: fixed.ID, Label: fixed.Name, Blueprint: &fixed,
	})
	if err != nil {
		t.Fatal(err)
	}

	outcome, err := svc.Publish(ctx, "tenant_a", "org_hq", "architect_1", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "0.2.0",
	})
	if err != nil {
		t.Fatalf("publish after resolving arch issues failed: %v", err)
	}
	wantSVID := SolutionViewID(fixed.ID)
	if !slices.Equal(outcome.ProvisionedViews, []string{wantSVID}) {
		t.Fatalf("expected provisioned executable scene view [%s], got %v", wantSVID, outcome.ProvisionedViews)
	}
	liveSol := outcome.Document.Blueprints[0]
	if liveSol.CompiledSceneViews[0].Status != "live" || liveSol.ArchGraph.LiveResourceCount < 4 {
		t.Fatalf("expected live SceneView and >=4 live resources after publish, got sv=%+v liveCount=%d",
			liveSol.CompiledSceneViews[0], liveSol.ArchGraph.LiveResourceCount)
	}

	// 5. Modify draft after publish -> verify Drift detection on SceneView / Architecture Graph!
	drifted := liveSol.BlueprintDef
	drifted.Description = "新增下半年度现金流考核指标后的演进草稿"
	driftedDoc, err := svc.ChangeForScope(ctx, "tenant_a", "org_hq", "architect_1", Change{
		Base: outcome.Document.Base, Revision: outcome.Document.Revision, Kind: "blueprint", Action: "update", Key: drifted.ID, Label: drifted.Name, Blueprint: &drifted,
	})
	if err != nil {
		t.Fatal(err)
	}
	if driftedDoc.Blueprints[0].CompiledSceneViews[0].Status != "drift" || driftedDoc.Blueprints[0].ArchGraph.DriftNodeCount == 0 {
		t.Fatalf("expected drift status when draft diverges from live published SceneView, got %+v", driftedDoc.Blueprints[0].CompiledSceneViews[0])
	}

	// 6. Export SolutionPack YAML bundle
	packBytes, filename, err := svc.ExportSolutionPack(ctx, "tenant_a", "org_hq", drifted.ID, driftedDoc.Base, driftedDoc.Revision)
	if err != nil {
		t.Fatalf("ExportSolutionPack failed: %v", err)
	}
	if !strings.HasSuffix(filename, ".yaml") {
		t.Fatalf("unexpected filename %s", filename)
	}
	var parsed SolutionPackBundle
	if err := yaml.Unmarshal(packBytes, &parsed); err != nil || parsed.Kind != "SolutionPack" || parsed.SolutionViewSpec.ID != wantSVID {
		t.Fatalf("invalid exported SolutionPack YAML: err=%v parsed=%+v", err, parsed)
	}
}

type failingProvisionViewStore struct {
	*memSolutionViewStore
	failProvision bool
	purgedDigests int
}

func (f *failingProvisionViewStore) ProvisionSolutionViewsDetailed(_ context.Context, _, _ string, model *schema.OntologyModel) ([]SolutionViewReceipt, error) {
	if f.failProvision {
		return []SolutionViewReceipt{{
			BlueprintID: model.Blueprints[0].ID,
			ViewID:      SolutionViewID(model.Blueprints[0].ID),
			Status:      "failed",
			Reason:      "模拟场景落库失败",
		}}, errors.New("scene_view database unavailable")
	}
	ids, err := f.memSolutionViewStore.ProvisionSolutionViews(context.Background(), "", "", model)
	out := make([]SolutionViewReceipt, 0, len(ids))
	for i, id := range ids {
		out = append(out, SolutionViewReceipt{
			BlueprintID: model.Blueprints[i].ID,
			ViewID:      id,
			Revision:    1,
			Status:      "provisioned",
		})
	}
	return out, err
}

func (f *failingProvisionViewStore) PurgeModelViews(_ context.Context, _, _ string, _ *schema.OntologyModel) error {
	f.purgedDigests++
	return nil
}

func TestPublishSolutionViewsFailureCompensatesAndPreservesActiveModel(t *testing.T) {
	ctx := t.Context()
	baseModel := &schema.OntologyModel{
		Domain:      "enterprise-operating-analysis",
		Version:     "0.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	}
	snap := snapshot.NewLive(baseModel)
	vs := &failingProvisionViewStore{memSolutionViewStore: newMemSolutionViewStore(), failProvision: true}
	svc := openStore(t, ":memory:", snap).WithRelationCatalog(newBloatedBankCatalog(10)).WithViewStore(vs)

	refs := svc.ListReferenceSolutions(ctx, "tenant_a")
	var tpl ReferenceSolutionTemplate
	for _, r := range refs {
		if r.ID == "huasheng-enterprise-operating-analysis" {
			tpl = r
			break
		}
	}

	doc, err := svc.ReadForScope(ctx, "tenant_a", "org_hq")
	if err != nil {
		t.Fatal(err)
	}
	doc, err = svc.ChangeForScope(ctx, "tenant_a", "org_hq", "architect", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: tpl.Blueprint.ID, Label: tpl.Blueprint.Name,
		Blueprint: &tpl.Blueprint,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Provisioning fails -> Publish MUST return error, invoke PurgeModelViews compensation,
	// and NEVER flip snap.CurrentModel() away from baseModel (0.1.0)!
	if _, err := svc.Publish(ctx, "tenant_a", "org_hq", "architect", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "0.2.0",
	}); err == nil {
		t.Fatal("expected Publish to fail when ProvisionSolutionViewsDetailed fails")
	}
	if vs.purgedDigests != 1 {
		t.Fatalf("expected PurgeModelViews compensation called once, got %d", vs.purgedDigests)
	}
	if snap.CurrentModel() != baseModel || snap.CurrentModel().Version != "0.1.0" {
		t.Fatalf("active model was mutated despite failed scene provisioning: %+v", snap.CurrentModel())
	}

	// Once storage recovers, Publish succeeds and returns structured ViewReceipts!
	vs.failProvision = false
	outcome, err := svc.Publish(ctx, "tenant_a", "org_hq", "architect", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "0.2.0",
	})
	if err != nil {
		t.Fatalf("Publish after recovery failed: %v", err)
	}
	if snap.CurrentModel().Version != "0.2.0" || len(outcome.ViewReceipts) != 1 || outcome.ViewReceipts[0].Status != "provisioned" {
		t.Fatalf("unexpected PublishOutcome after recovery: %+v", outcome)
	}
}
