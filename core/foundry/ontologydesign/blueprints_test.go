package ontologydesign

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/datasupply/domain"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type bloatedBankCatalog struct {
	tables []*domain.Dataset
	byID   map[string]*domain.Dataset
}

func newBloatedBankCatalog(total int) *bloatedBankCatalog {
	c := &bloatedBankCatalog{byID: map[string]*domain.Dataset{}}
	add := func(id, name string, fields ...domain.DatasetField) {
		ds := &domain.Dataset{
			ID:           id,
			DataSourceID: "ds_core_credit_ro",
			Name:         name,
			Kind:         domain.KindTable,
			Status:       domain.StatusParsed,
			RowCount:     1200,
			Schema:       domain.Schema{Fields: fields},
		}
		c.tables = append(c.tables, ds)
		c.byID[id] = ds
	}
	add("t_org_customer", "对公客户主表",
		domain.DatasetField{Name: "org_id", Type: "string"},
		domain.DatasetField{Name: "credit_code", Type: "string", Sample: "91320100MA1X0001"},
		domain.DatasetField{Name: "legacy_ unused_col", Type: "string"},
	)
	add("t_credit_facility", "授信业务台账表",
		domain.DatasetField{Name: "facility_id", Type: "string"},
		domain.DatasetField{Name: "exposure_amt", Type: "decimal", Sample: "30000000.00"},
	)
	for i := len(c.tables) + 1; i <= total; i++ {
		id := fmt.Sprintf("t_irrelevant_staging_%03d", i)
		add(id, fmt.Sprintf("行内无关中间日志表_%03d", i),
			domain.DatasetField{Name: "log_id", Type: "string"},
			domain.DatasetField{Name: "payload", Type: "string"},
		)
	}
	return c
}

func (c *bloatedBankCatalog) Get(_ context.Context, id string) (*domain.Dataset, error) {
	return c.byID[id], nil
}

func (c *bloatedBankCatalog) List(_ context.Context, _ datasupplyports.DatasetQuery) ([]*domain.Dataset, int, error) {
	return c.tables, len(c.tables), nil
}

func TestBlueprintColdStartAntiBloatDataGapAndAtomicPublish(t *testing.T) {
	// 空库（0 个对象类型、0 条规则）+ 已只读接入含 187 张物理表的信贷库
	empty := &schema.OntologyModel{
		Domain:      "credit_dd",
		Version:     "0.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	}
	live := snapshot.NewLive(empty)
	catalog := newBloatedBankCatalog(187)
	svc := openStore(t, ":memory:", live).WithRelationCatalog(catalog)
	ctx := t.Context()

	initialDoc, err := svc.ReadForScope(ctx, "tenant_bank", "branch_nj")
	if err != nil {
		t.Fatal(err)
	}
	if len(initialDoc.Entities) != 0 || initialDoc.CatalogTablesTotal != 187 {
		t.Fatalf("expected 0 entities and 187 catalog tables, got entities=%d tables=%d", len(initialDoc.Entities), initialDoc.CatalogTablesTotal)
	}

	// 1. S01 & KB01：只读提取 4 阶段授信尽调蓝图草案，验证零落库副作用与物理表按需匹配
	preview, err := svc.ExtractBlueprintFromProse(ctx, "tenant_bank", BlueprintExtractRequest{
		Name:          "对公授信尽调与押品核验蓝图",
		SourceDocName: "对公授信尽调作业指导书.pdf",
		Prose:         "1. 客户经理受理授信进件并核对企业信用代码与融资敞口；2. 材料提取助手解析M56评估报告与M78租赁合同产出待核实单，客户经理裁决押品估值与破租承诺并核定LTV；3. LTV超70%进入增信方案调整；4. 授信审查岗异人独立终审通过后封签。",
		AnchorMode:    schema.BlueprintAnchorMatter,
		CheckCatalog:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if preview.CatalogTablesTotal != 187 || preview.DataGapCount != 2 {
		t.Fatalf("expected 187 catalog tables and 2 initial DataGaps, got tables=%d gaps=%d", preview.CatalogTablesTotal, preview.DataGapCount)
	}
	// 提取后若用户未点保存，草稿与线上快照必须保持 0 改动
	afterPreviewDoc, err := svc.ReadForScope(ctx, "tenant_bank", "branch_nj")
	if err != nil {
		t.Fatal(err)
	}
	if afterPreviewDoc.Revision != 0 || len(afterPreviewDoc.Entities) != 0 || len(live.CurrentModel().EntityTypes) != 0 {
		t.Fatalf("preview extraction must not mutate draft or live model: rev=%d", afterPreviewDoc.Revision)
	}

	// 2. S02 & S04：确认保存蓝图草稿，验证防膨胀过滤（187 张表仅消费核心表，绝不把 185 张无关表导成 EntityType，绝不生成 JourneyDef）
	bp := preview.Blueprint
	// 将阶段 1 原本 input 的两项改为允许自动对照库表匹配
	for i := range bp.SupplyBindings {
		if bp.SupplyBindings[i].ID == "Organization.credit_code" {
			bp.SupplyBindings[i].SupplySource = schema.BlueprintSupplyTable
			bp.SupplyBindings[i].Dataset = "t_org_customer"
			bp.SupplyBindings[i].Column = "credit_code"
		}
		if bp.SupplyBindings[i].ID == "CreditFacility.exposure_amt" {
			bp.SupplyBindings[i].SupplySource = schema.BlueprintSupplyTable
			bp.SupplyBindings[i].Dataset = "t_credit_facility"
			bp.SupplyBindings[i].Column = "exposure_amt"
			bp.SupplyBindings[i].UnitTransform = "yuan_to_fen"
		}
	}
	doc, err := svc.ChangeForScope(ctx, "tenant_bank", "branch_nj", "fde_alice", Change{
		Base:      initialDoc.Base,
		Revision:  initialDoc.Revision,
		Kind:      "blueprint",
		Action:    "create",
		Key:       bp.ID,
		Label:     bp.Name,
		Blueprint: &bp,
	})
	if err != nil {
		t.Fatalf("create blueprint failed: %v", err)
	}
	if len(doc.Journeys) != 0 {
		t.Fatalf("business blueprint must NEVER generate legacy JourneyDef, got %d", len(doc.Journeys))
	}
	// 核心领域实体仅限 CreditFacility、Organization、CollateralAsset 及承载多笔担保关系的 GuaranteeContract（共 4 个，不含 M56/M78，不含 185 张无关表）
	gotEntities := []string{}
	for _, e := range doc.Entities {
		gotEntities = append(gotEntities, e.Key)
	}
	expectedEntities := []string{"CollateralAsset", "CreditFacility", "GuaranteeContract", "Organization"}
	if !slices.Equal(gotEntities, expectedEntities) {
		t.Fatalf("unexpected compiled entities: got %v, want %v", gotEntities, expectedEntities)
	}
	if len(doc.Blueprints) != 1 {
		t.Fatalf("expected 1 blueprint view, got %d", len(doc.Blueprints))
	}
	bpView := doc.Blueprints[0]
	if bpView.CatalogTablesTotal != 187 || bpView.ClaimedTablesCount != 2 || bpView.FilteredTablesCount != 185 {
		t.Fatalf("anti-bloat table stats mismatch: total=%d claimed=%d filtered=%d",
			bpView.CatalogTablesTotal, bpView.ClaimedTablesCount, bpView.FilteredTablesCount)
	}
	if bpView.DataGapCount != 2 {
		t.Fatalf("expected 2 DataGaps (has_waiver_letter + M78 slot), got %d", bpView.DataGapCount)
	}
	// 所有编译出的 Action 仅允许 human 执行且强制 RequiresApproval（严禁赋予 Agent 写账权限）
	for _, act := range doc.Actions {
		if !act.RequiresApproval || !slices.Equal(act.AllowedActorKinds, []string{schema.ActorKindHuman}) {
			t.Fatalf("compiled action %s violated human-only approval governance: %+v", act.Key, act)
		}
	}

	// 3. KB02 只读诊断与 DataGap > 0 发布阻断验证
	diag, err := svc.DiagnoseBlueprint(ctx, "tenant_bank", bp.ID, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if diag.ReadyToPublish || diag.DataGapCount != 2 || len(diag.Items) != 2 {
		t.Fatalf("unexpected KB02 diagnostic report: %+v", diag)
	}

	preBlocked, err := svc.Precheck(ctx, "tenant_bank", "branch_nj", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if preBlocked.Ready || preBlocked.BlockingCount == 0 {
		t.Fatalf("precheck must block when DataGap > 0: %+v", preBlocked)
	}
	if _, err := svc.Publish(ctx, "tenant_bank", "branch_nj", "fde_alice", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "1.0.0",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("publish must fail with ErrInvalid when DataGap > 0, got %v", err)
	}
	if len(live.CurrentModel().EntityTypes) != 0 {
		t.Fatal("blocked publish must not mutate active runtime snapshot")
	}

	// 4. S05 & S06：现场将「破租承诺状态」绑定 M78 文档抽取，并将 M78 绑定案件上传槽位，DataGap 清零后原子发布
	resolvedBP := bpView.BlueprintDef
	for i := range resolvedBP.Materials {
		if resolvedBP.Materials[i].Code == "M78" {
			resolvedBP.Materials[i].SlotBound = true
		}
	}
	for i := range resolvedBP.SupplyBindings {
		switch resolvedBP.SupplyBindings[i].ID {
		case "CollateralAsset.has_waiver_letter":
			resolvedBP.SupplyBindings[i].SupplySource = schema.BlueprintSupplyDoc
			resolvedBP.SupplyBindings[i].DocMaterialCode = "M78"
			resolvedBP.SupplyBindings[i].SlotBound = true
			resolvedBP.SupplyBindings[i].AdjudicatorRole = "客户经理"
		case "material:M78":
			resolvedBP.SupplyBindings[i].SupplySource = schema.BlueprintSupplyDoc
			resolvedBP.SupplyBindings[i].SlotBound = true
		}
	}

	doc, err = svc.ChangeForScope(ctx, "tenant_bank", "branch_nj", "de_bob", Change{
		Base:      doc.Base,
		Revision:  doc.Revision,
		Kind:      "blueprint",
		Action:    "update",
		Key:       resolvedBP.ID,
		Label:     resolvedBP.Name,
		Blueprint: &resolvedBP,
	})
	if err != nil {
		t.Fatalf("resolve DataGap update failed: %v", err)
	}
	if doc.Blueprints[0].DataGapCount != 0 {
		t.Fatalf("expected 0 DataGaps after binding M78, got %d: %+v", doc.Blueprints[0].DataGapCount, doc.Blueprints[0].SupplyItems)
	}

	preReady, err := svc.Precheck(ctx, "tenant_bank", "branch_nj", doc.Base, doc.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if !preReady.Ready || preReady.BlockingCount != 0 {
		t.Fatalf("expected precheck ready after DataGap==0, got blocking=%d gates=%+v issues=%+v",
			preReady.BlockingCount, preReady.Gates, preReady.Issues)
	}

	outcome, err := svc.Publish(ctx, "tenant_bank", "branch_nj", "lead_carol", PublishRequest{
		Base:     doc.Base,
		Revision: doc.Revision,
		Version:  "1.0.0",
	})
	if err != nil {
		t.Fatalf("atomic publish failed: %v", err)
	}
	if outcome.Document.Version != "1.0.0" || outcome.Document.Dirty {
		t.Fatalf("unexpected publish outcome: %+v", outcome.Document)
	}

	active := live.CurrentModel()
	if active.Version != "1.0.0" || len(active.Blueprints) != 1 || len(active.Journeys) != 0 {
		t.Fatalf("active snapshot mismatch: version=%s blueprints=%d journeys=%d", active.Version, len(active.Blueprints), len(active.Journeys))
	}
	if len(active.MaterialCatalog) != 2 || len(active.SlotProfiles) != 2 || len(active.Logic) != 2 {
		t.Fatalf("compiled operational materials/slots/logic missing: materials=%d slots=%d logic=%d",
			len(active.MaterialCatalog), len(active.SlotProfiles), len(active.Logic))
	}

	// 导出 YAML 必须 100% 通过 loader.Parse 装包强门禁
	exported, err := svc.Export(ctx, "tenant_bank", outcome.Document.Base, outcome.Document.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Parse(exported); err != nil {
		t.Fatalf("exported published YAML failed loader.Parse: %v", err)
	}
}

func TestBlueprintGovernanceRedlinesAndAnchorModeSwitch(t *testing.T) {
	empty := &schema.OntologyModel{
		Domain:      "credit_dd",
		Version:     "0.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{},
	}
	svc := openStore(t, ":memory:", snapshot.NewLive(empty))
	ctx := t.Context()

	doc, err := svc.Read(ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	preview, err := svc.ExtractBlueprintFromProse(ctx, "t1", BlueprintExtractRequest{
		Prose:      "授信尽调四阶段标准流程",
		AnchorMode: schema.BlueprintAnchorMatter,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 红线 1：禁止将 Agent 放入终审门禁（gate）代批
	badAgentGate := preview.Blueprint
	badAgentGate.Stages = slices.Clone(badAgentGate.Stages)
	s3 := badAgentGate.Stages[3]
	s3.Activities = slices.Clone(s3.Activities)
	s3.Activities[0].Lane = schema.BlueprintLaneAgent
	badAgentGate.Stages[3] = s3
	if _, err := svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: badAgentGate.ID, Label: badAgentGate.Name, Blueprint: &badAgentGate,
	}); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "Agent") {
		t.Fatalf("expected agent gate to be rejected, got %v", err)
	}

	// 红线 2：禁止向底部「系统底数与规则托底」槽连接人工调用线
	badSysWire := preview.Blueprint
	badSysWire.Edges = append(slices.Clone(badSysWire.Edges), schema.BlueprintEdgeDef{
		ID:             "edge_illegal_sys",
		Kind:           schema.BlueprintEdgeFlow,
		FromActivityID: "act_s2_human_adjudicate",
		ToActivityID:   "act_s2_sys_ltv",
	})
	if _, err := svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: badSysWire.ID, Label: badSysWire.Name, Blueprint: &badSysWire,
	}); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "系统底数与规则托底") {
		t.Fatalf("expected wire to system tray to be rejected, got %v", err)
	}

	// 红线 3：禁止 Maker == Checker 同岗自审自批
	badSoD := preview.Blueprint
	badSoD.Stages = slices.Clone(badSoD.Stages)
	s3SoD := badSoD.Stages[3]
	s3SoD.Activities = slices.Clone(s3SoD.Activities)
	s3SoD.Activities[0].Role = "客户经理" // 与 MakerActivityID 岗位相同
	badSoD.Stages[3] = s3SoD
	if _, err := svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: badSoD.ID, Label: badSoD.Name, Blueprint: &badSoD,
	}); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "Checker") {
		t.Fatalf("expected Maker==Checker SoD violation to be rejected, got %v", err)
	}

	// 定锚切换测试：先按 matter（融资项 + 企业客户）创建，再切换为 subject（单主体模式），确认 CreditFacility 被干净收敛回收
	good := preview.Blueprint
	doc, err = svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: good.ID, Label: good.Name, Blueprint: &good,
	})
	if err != nil {
		t.Fatal(err)
	}
	hasCreditFacility := slices.ContainsFunc(doc.Entities, func(e Entity) bool { return e.Key == "CreditFacility" })
	if !hasCreditFacility {
		t.Fatal("expected CreditFacility in matter anchor mode")
	}

	subjectBP := doc.Blueprints[0].BlueprintDef
	subjectBP.AnchorMode = schema.BlueprintAnchorSubject
	for i := range subjectBP.Relations {
		if subjectBP.Relations[i].SourceEntity == "CreditFacility" {
			subjectBP.Relations[i].SourceEntity = "Organization"
		}
	}
	doc, err = svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "update", Key: subjectBP.ID, Label: subjectBP.Name, Blueprint: &subjectBP,
	})
	if err != nil {
		t.Fatalf("switch anchor mode to subject failed: %v", err)
	}
	if slices.ContainsFunc(doc.Entities, func(e Entity) bool { return e.Key == "CreditFacility" }) {
		t.Fatalf("expected CreditFacility to be converged into Organization in subject mode, got %+v", doc.Entities)
	}

	// 红线 4（多经办岗位存在性 SoD）：Stage 1 岗位为客户经理、Stage 3 岗位为风险专员，若终审门禁设为风险专员（无 MakerActivityID 缩窄）也必须拦截
	multiRole := preview.Blueprint
	multiRole.ID = "multi_role_sod"
	multiRole.Stages = slices.Clone(multiRole.Stages)
	st2 := multiRole.Stages[2]
	st2.Activities = slices.Clone(st2.Activities)
	st2.Activities[0].Role = "风险专员"
	multiRole.Stages[2] = st2
	st3 := multiRole.Stages[3]
	st3.Activities = slices.Clone(st3.Activities)
	st3.Activities[0].MakerActivityID = ""
	st3.Activities[0].Role = "风险专员"
	multiRole.Stages[3] = st3
	if _, err := svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: multiRole.ID, Label: multiRole.Name, Blueprint: &multiRole,
	}); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "Checker") {
		t.Fatalf("expected existential multi-role SoD overlap to be rejected, got %v", err)
	}

	// 多蓝图共存与删除隔离测试：新增 bp2 共享 Organization，删除 bp1 后 Organization 必须保留且仍由 bp2 正常驱动
	bp2 := preview.Blueprint
	bp2.ID = "supply_chain_credit_bp"
	bp2.Name = "供应链融资尽调蓝图"
	doc, err = svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "create", Key: bp2.ID, Label: bp2.Name, Blueprint: &bp2,
	})
	if err != nil {
		t.Fatalf("create second blueprint failed: %v", err)
	}
	doc, err = svc.Change(ctx, "t1", "u1", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "blueprint", Action: "delete", Key: subjectBP.ID,
	})
	if err != nil {
		t.Fatalf("delete first blueprint failed: %v", err)
	}
	if !slices.ContainsFunc(doc.Entities, func(e Entity) bool { return e.Key == "Organization" }) ||
		!slices.ContainsFunc(doc.Entities, func(e Entity) bool { return e.Key == "CreditFacility" }) {
		t.Fatalf("deleting bp1 must not drop entities still consumed by bp2: %+v", doc.Entities)
	}
}
