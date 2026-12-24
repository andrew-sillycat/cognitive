package ontologydesign

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/datasupply/domain"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

var nonSceneViewIDChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// SolutionViewID returns the deterministic executable SceneView ID compiled for
// a Solution Designer blueprint (must match sceneview.SolutionViewID).
func SolutionViewID(blueprintID string) string {
	cleaned := strings.Trim(nonSceneViewIDChars.ReplaceAllString(strings.TrimSpace(blueprintID), "_"), "_-")
	if cleaned == "" {
		cleaned = "main"
	}
	id := "sv_sol_" + cleaned
	if len(id) > 64 {
		id = strings.TrimRight(id[:64], "_-")
	}
	return id
}

// SolutionResourceNavTarget 真实活资源一键跳转路由锚点。
type SolutionResourceNavTarget struct {
	Route string            `json:"route"`
	Query map[string]string `json:"query,omitempty"`
	Label string            `json:"label"`
}

// BlueprintCompiledSceneView 方案编译/绑定的下游可执行场景工作台（对标 Palantir Workshop / Autopilot）。
type BlueprintCompiledSceneView struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name"`
	Entity           string                    `json:"entity"`
	EntityLabel      string                    `json:"entity_label"`
	PerspectiveCount int                       `json:"perspective_count"`
	StageNames       []string                  `json:"stage_names"`
	ActionIDs        []string                  `json:"action_ids"`
	Status           string                    `json:"status"` // planned | live | drift
	BrokenFields     []string                  `json:"broken_fields,omitempty"`
	NavTarget        SolutionResourceNavTarget `json:"nav_target"`
}

// SolutionArchGroupView 全栈资源架构画布的逻辑分层容器（Groups）。
type SolutionArchGroupView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Layer       string `json:"layer"` // data | ontology | operations | custom
	Description string `json:"description"`
	NodeCount   int    `json:"node_count"`
}

// SolutionArchNodeView 全栈资源架构画布的三态节点（Concept / Component / Live Resource）。
type SolutionArchNodeView struct {
	ID          string                     `json:"id"`
	Tier        string                     `json:"tier"`     // concept | component | resource
	Category    string                     `json:"category"` // dataset | material | object | link | function_rule | agent | scene_view | action | user_group | external_system
	GroupID     string                     `json:"group_id"`
	Column      int                        `json:"column"`
	Label       string                     `json:"label"`
	Subtitle    string                     `json:"subtitle"`
	Description string                     `json:"description,omitempty"`
	ResourceRef string                     `json:"resource_ref,omitempty"`
	Health      string                     `json:"health"` // live | planned | gap | drift | ai_unverified
	AIDraft     bool                       `json:"ai_draft,omitempty"`
	Verified    bool                       `json:"verified,omitempty"`
	Custom      bool                       `json:"custom,omitempty"`
	StageID     string                     `json:"stage_id,omitempty"`
	Metrics     []string                   `json:"metrics,omitempty"`
	NavTarget   *SolutionResourceNavTarget `json:"nav_target,omitempty"`
}

// SolutionArchEdgeView 全栈资源架构画布连线（含 Edge Validity 合法性判定）。
type SolutionArchEdgeView struct {
	ID            string `json:"id"`
	FromNodeID    string `json:"from_node_id"`
	ToNodeID      string `json:"to_node_id"`
	Label         string `json:"label,omitempty"`
	Kind          string `json:"kind"` // supply | model | compute | proposal | workbench | action | custom
	Conceptual    bool   `json:"conceptual,omitempty"`
	Valid         bool   `json:"valid"`
	InvalidReason string `json:"invalid_reason,omitempty"`
	Custom        bool   `json:"custom,omitempty"`
}

// SolutionArchGraphView 单张方案的全栈资源装配图投影。
type SolutionArchGraphView struct {
	Groups            []SolutionArchGroupView `json:"groups"`
	Nodes             []SolutionArchNodeView  `json:"nodes"`
	Edges             []SolutionArchEdgeView  `json:"edges"`
	ConceptCount      int                     `json:"concept_count"`
	ComponentCount    int                     `json:"component_count"`
	LiveResourceCount int                     `json:"live_resource_count"`
	DriftNodeCount    int                     `json:"drift_node_count"`
	InvalidEdgeCount  int                     `json:"invalid_edge_count"`
	UnverifiedAICount int                     `json:"unverified_ai_count"`
}

// SolutionCritiqueItem AIP Critic 单条架构评审发现。
type SolutionCritiqueItem struct {
	ID             string `json:"id"`
	Dimension      string `json:"dimension"` // edge_validity | data_supply | governance_sod | ontology_modeling | executable_sceneview | runtime_drift
	Severity       string `json:"severity"`  // blocking | warning | pass
	Title          string `json:"title"`
	Detail         string `json:"detail"`
	Recommendation string `json:"recommendation,omitempty"`
	TargetTab      string `json:"target_tab,omitempty"` // arch | swimlane | projection
	NodeID         string `json:"node_id,omitempty"`
	EdgeID         string `json:"edge_id,omitempty"`
	StageID        string `json:"stage_id,omitempty"`
	BindingID      string `json:"binding_id,omitempty"`
}

// SolutionCritiqueReport AIP Critic 全栈方案架构评审报告。
type SolutionCritiqueReport struct {
	BlueprintID        string                 `json:"blueprint_id"`
	BlueprintName      string                 `json:"blueprint_name"`
	Revision           int                    `json:"revision"`
	ReadinessScore     int                    `json:"readiness_score"`
	ReadyToPublish     bool                   `json:"ready_to_publish"`
	BlockingCount      int                    `json:"blocking_count"`
	WarningCount       int                    `json:"warning_count"`
	PassedCount        int                    `json:"passed_count"`
	DataGapCount       int                    `json:"data_gap_count"`
	InvalidEdgeCount   int                    `json:"invalid_edge_count"`
	DriftNodeCount     int                    `json:"drift_node_count"`
	UnverifiedAICount  int                    `json:"unverified_ai_count"`
	LiveResourceCount  int                    `json:"live_resource_count"`
	SceneViewStatus    string                 `json:"scene_view_status"`
	Items              []SolutionCritiqueItem `json:"items"`
}

// ReferenceSolutionTemplate 参考方案库（Reference Diagrams，对接 solutions/ 工程与行业标准模板）。
type ReferenceSolutionTemplate struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Version      string              `json:"version"`
	SourceKind   string              `json:"source_kind"` // repo_solution_pack | builtin_pattern
	ManifestPath string              `json:"manifest_path,omitempty"`
	Industry     string              `json:"industry"`
	Summary      string              `json:"summary"`
	Scenarios    []string            `json:"scenarios"`
	Tags         []string            `json:"tags"`
	Domain       string              `json:"domain"`
	Blueprint    schema.BlueprintDef `json:"blueprint"`
}

func publishedHasMaterial(m *schema.OntologyModel, code string) bool {
	if m == nil {
		return false
	}
	return slices.ContainsFunc(m.MaterialCatalog, func(item schema.MaterialSpecDef) bool {
		return item.Code == code
	})
}

func findPublishedRelation(m *schema.OntologyModel, key string) (schema.RelationDef, bool) {
	if m == nil {
		return schema.RelationDef{}, false
	}
	for _, r := range m.Relations {
		if r.Type == key {
			return r, true
		}
	}
	return schema.RelationDef{}, false
}

func findPublishedAction(m *schema.OntologyModel, key string) (schema.ActionDef, bool) {
	if m == nil {
		return schema.ActionDef{}, false
	}
	for _, a := range m.Actions {
		if a.ID == key {
			return a, true
		}
	}
	return schema.ActionDef{}, false
}

func findPublishedLogic(m *schema.OntologyModel, id string) (schema.LogicDef, bool) {
	if m == nil {
		return schema.LogicDef{}, false
	}
	for _, l := range m.Logic {
		if l.ID == id {
			return l, true
		}
	}
	return schema.LogicDef{}, false
}

func (s *Service) buildSolutionSceneViewsAndArchGraph(
	d *draft,
	bp schema.BlueprintDef,
	bpExisted bool,
	bpChanged bool,
	supplyItems []BlueprintSupplyItemView,
	claimedTables []string,
	catalogByID map[string]*domain.Dataset,
	compiledEntities []BlueprintCompiledEntityView,
	compiledRelations []BlueprintCompiledRelationView,
	compiledMaterials []BlueprintCompiledMaterialView,
	compiledActions []BlueprintCompiledActionView,
	compiledRules []BlueprintCompiledRuleView,
	liveViews map[string]ViewSummary,
) ([]BlueprintCompiledSceneView, SolutionArchGraphView) {
	anchorKey := nonempty(bp.TrackedEntity, bp.SubjectEntity)
	anchorLabel := nonempty(bp.TrackedEntityLabel, nonempty(bp.SubjectEntityLabel, anchorKey))
	viewID := SolutionViewID(bp.ID)
	stageNames := make([]string, 0, len(bp.Stages))
	for _, st := range bp.Stages {
		stageNames = append(stageNames, st.Name)
	}
	actionIDs := make([]string, 0, len(compiledActions))
	for _, act := range compiledActions {
		actionIDs = append(actionIDs, act.Key)
	}

	svStatus := "planned"
	var brokenFields []string
	if lv, ok := liveViews[viewID]; ok && lv.Published {
		brokenFields = slices.Clone(lv.BrokenFields)
		if len(lv.BrokenFields) > 0 || bpChanged {
			svStatus = "drift"
		} else {
			svStatus = "live"
		}
	}

	svSummary := BlueprintCompiledSceneView{
		ID:               viewID,
		Name:             bp.Name + " · 场景工作台",
		Entity:           anchorKey,
		EntityLabel:      anchorLabel,
		PerspectiveCount: max(1, len(bp.Stages)),
		StageNames:       stageNames,
		ActionIDs:        actionIDs,
		Status:           svStatus,
		BrokenFields:     brokenFields,
		NavTarget: SolutionResourceNavTarget{
			Route: "CognitiveSceneViews",
			Query: map[string]string{"view": viewID},
			Label: "打开可执行场景工作台",
		},
	}
	compiledSceneViews := []BlueprintCompiledSceneView{svSummary}

	// Build Groups
	groups := []SolutionArchGroupView{
		{
			ID:          schema.SolutionGroupData,
			Name:        "数据与原件接入层",
			Layer:       "data",
			Description: "已认领物理库表与作业凭证收件槽（未消费表自动过滤）",
		},
		{
			ID:          schema.SolutionGroupOntology,
			Name:        "本体语义与智能计算层",
			Layer:       "ontology",
			Description: "领域业务对象、承载关系、确定性守卫规则与 AIP 提案智能体",
		},
		{
			ID:          schema.SolutionGroupOperations,
			Name:        "场景工作台与动作闭环层",
			Layer:       "operations",
			Description: "可执行场景视图（SceneView）、岗位角色组与受控业务动作（Action）",
		},
	}
	knownGroups := map[string]int{
		schema.SolutionGroupData:       0,
		schema.SolutionGroupOntology:   1,
		schema.SolutionGroupOperations: 2,
	}
	for _, g := range bp.ArchGroups {
		gid := strings.TrimSpace(g.ID)
		if gid == "" {
			continue
		}
		if idx, exists := knownGroups[gid]; exists {
			if strings.TrimSpace(g.Name) != "" {
				groups[idx].Name = g.Name
			}
			if strings.TrimSpace(g.Description) != "" {
				groups[idx].Description = g.Description
			}
			continue
		}
		knownGroups[gid] = len(groups)
		groups = append(groups, SolutionArchGroupView{
			ID:          gid,
			Name:        nonempty(g.Name, gid),
			Layer:       nonempty(g.Layer, "custom"),
			Description: g.Description,
		})
	}

	entityGapCount := map[string]int{}
	datasetEntities := map[string][]string{}
	materialEntities := map[string][]string{}
	for _, item := range supplyItems {
		if item.IsGap && item.Entity != "" {
			entityGapCount[item.Entity]++
		}
		if item.SupplySource == schema.BlueprintSupplyTable && strings.TrimSpace(item.Dataset) != "" && item.Entity != "" {
			ds := strings.TrimSpace(item.Dataset)
			if !slices.Contains(datasetEntities[ds], item.Entity) {
				datasetEntities[ds] = append(datasetEntities[ds], item.Entity)
			}
		}
		if item.SupplySource == schema.BlueprintSupplyDoc && strings.TrimSpace(item.DocMaterialCode) != "" && item.Entity != "" {
			mc := strings.TrimSpace(item.DocMaterialCode)
			if !slices.Contains(materialEntities[mc], item.Entity) {
				materialEntities[mc] = append(materialEntities[mc], item.Entity)
			}
		}
	}

	nodes := []SolutionArchNodeView{}
	nodeIndex := map[string]SolutionArchNodeView{}
	addNode := func(n SolutionArchNodeView) {
		if _, dup := nodeIndex[n.ID]; dup {
			return
		}
		if _, ok := knownGroups[n.GroupID]; !ok {
			n.GroupID = schema.SolutionGroupOntology
		}
		nodeIndex[n.ID] = n
		nodes = append(nodes, n)
	}

	// Column 1: Datasets & Materials (Group: data_integration)
	for _, dsID := range claimedTables {
		ds := catalogByID[dsID]
		tier := schema.SolutionNodeTierComponent
		health := "gap"
		label := dsID
		metrics := []string{"物理同步表"}
		var nav *SolutionResourceNavTarget
		if ds != nil {
			tier = schema.SolutionNodeTierResource
			health = "live"
			label = nonempty(ds.Name, dsID)
			metrics = []string{fmt.Sprintf("%d 列已注册", len(ds.Schema.Fields)), dsID}
			nav = &SolutionResourceNavTarget{
				Route: "CognitiveResourceCatalog",
				Label: "查看数据源目录",
			}
		} else if bpExisted && !bpChanged {
			tier = schema.SolutionNodeTierResource
			health = "live"
			nav = &SolutionResourceNavTarget{
				Route: "CognitiveResourceCatalog",
				Label: "查看数据源目录",
			}
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_ds_" + dsID,
			Tier:        tier,
			Category:    schema.SolutionNodeCatDataset,
			GroupID:     schema.SolutionGroupData,
			Column:      1,
			Label:       label,
			Subtitle:    "DATASET · " + dsID,
			Description: "只读按需认领消费列，未引用列零注入",
			ResourceRef: dsID,
			Health:      health,
			Metrics:     metrics,
			NavTarget:   nav,
		})
	}

	for _, mat := range compiledMaterials {
		pubLive := publishedHasMaterial(d.published, mat.Code)
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if !mat.SlotBound {
			health = "gap"
		} else if pubLive {
			tier = schema.SolutionNodeTierResource
			health = "live"
		}
		slotNote := "待绑案件槽位"
		if mat.SlotBound {
			slotNote = "已绑收件槽"
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_mat_" + mat.Code,
			Tier:        tier,
			Category:    schema.SolutionNodeCatMaterial,
			GroupID:     schema.SolutionGroupData,
			Column:      1,
			Label:       fmt.Sprintf("%s %s", mat.Code, mat.Name),
			Subtitle:    "MATERIAL · 作业凭证",
			Description: fmt.Sprintf("分流至 MaterialCatalog（有效期 %d 天 · %s）", max(1, mat.MaxAgeDays), slotNote),
			ResourceRef: mat.Code,
			Health:      health,
			StageID:     mat.StageID,
			Metrics:     []string{mat.Code, slotNote},
		})
	}

	// Column 2: Domain Objects & Links (Group: ontology_logic)
	for _, ent := range compiledEntities {
		pubET, inPub := d.published.EntityTypes[ent.Key]
		curET := d.model.EntityTypes[ent.Key]
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if entityGapCount[ent.Key] > 0 {
			if inPub {
				tier = schema.SolutionNodeTierResource
			}
			health = "gap"
		} else if inPub {
			tier = schema.SolutionNodeTierResource
			if sameDefinition(pubET, curET) {
				health = "live"
			} else {
				health = "drift"
			}
		}
		roleBadge := "业务参与对象"
		switch ent.Role {
		case "tracked":
			roleBadge = "事项状态锚点"
		case "subject":
			roleBadge = "核心业务主体"
		case "bridge":
			roleBadge = "关系承载对象"
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_obj_" + ent.Key,
			Tier:        tier,
			Category:    schema.SolutionNodeCatObject,
			GroupID:     schema.SolutionGroupOntology,
			Column:      2,
			Label:       ent.Label,
			Subtitle:    "OBJECT · " + ent.Key,
			Description: fmt.Sprintf("%s · 本方案消费 %d 个属性（主键 %s）", roleBadge, ent.ScopedPropertyCount, ent.PrimaryKey),
			ResourceRef: ent.Key,
			Health:      health,
			Metrics:     []string{roleBadge, fmt.Sprintf("%d 项属性", ent.ScopedPropertyCount)},
			NavTarget: &SolutionResourceNavTarget{
				Route: "CognitiveOntologyDesign",
				Query: map[string]string{"category": "entity", "key": ent.Key},
				Label: "打开对象定义",
			},
		})
	}

	for _, rel := range compiledRelations {
		pubRel, inPub := findPublishedRelation(d.published, rel.Key)
		curIdx, _ := findRelation(d.model, rel.Key)
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if inPub {
			tier = schema.SolutionNodeTierResource
			if curIdx >= 0 && sameDefinition(pubRel, d.model.Relations[curIdx]) {
				health = "live"
			} else {
				health = "drift"
			}
		}
		modeNote := rel.Cardinality + " 直接关联"
		if rel.BackingEntity != "" {
			modeNote = "承载对象 " + nonempty(rel.BackingEntityLabel, rel.BackingEntity)
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_rel_" + rel.Key,
			Tier:        tier,
			Category:    schema.SolutionNodeCatLink,
			GroupID:     schema.SolutionGroupOntology,
			Column:      2,
			Label:       rel.Label,
			Subtitle:    "LINK TYPE · " + rel.Key,
			Description: fmt.Sprintf("%s → %s（%s）", rel.SourceEntity, rel.TargetEntity, modeNote),
			ResourceRef: rel.Key,
			Health:      health,
			StageID:     rel.StageID,
			Metrics:     []string{rel.Cardinality, modeNote},
			NavTarget: &SolutionResourceNavTarget{
				Route: "CognitiveOntologyDesign",
				Query: map[string]string{"category": "relation", "key": rel.Key},
				Label: "打开关系定义",
			},
		})
	}

	// Column 3: Functions/Rules & AIP Agents (Group: ontology_logic)
	for _, rule := range compiledRules {
		pubRule, inPub := findPublishedLogic(d.published, rule.ID)
		curRule, _ := findPublishedLogic(d.model, rule.ID)
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if inPub {
			tier = schema.SolutionNodeTierResource
			if sameDefinition(pubRule, curRule) {
				health = "live"
			} else {
				health = "drift"
			}
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_rule_" + rule.ID,
			Tier:        tier,
			Category:    schema.SolutionNodeCatFunctionRule,
			GroupID:     schema.SolutionGroupOntology,
			Column:      3,
			Label:       rule.Name,
			Subtitle:    "RULE / FX · " + rule.ID,
			Description: fmt.Sprintf("确定性守卫表达式：%s", rule.Expression),
			ResourceRef: rule.ID,
			Health:      health,
			StageID:     rule.StageID,
			Metrics:     []string{rule.AppliesTo, rule.Expression},
			NavTarget: &SolutionResourceNavTarget{
				Route: "CognitiveBusinessMap",
				Query: map[string]string{"page": "logic"},
				Label: "查看规则逻辑",
			},
		})
	}

	type agentAgg struct {
		id        string
		role      string
		kind      string
		actName   string
		stageID   string
		materials []string
	}
	agents := []agentAgg{}
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if act.Lane != schema.BlueprintLaneAgent {
				continue
			}
			roleName := nonempty(act.Role, act.Name)
			idx := slices.IndexFunc(agents, func(a agentAgg) bool { return a.role == roleName })
			if idx < 0 {
				agents = append(agents, agentAgg{
					id:        "arch_agent_" + safeIdentifier(act.ID, fmt.Sprintf("ag_%d", len(agents)+1)),
					role:      roleName,
					kind:      act.Kind,
					actName:   act.Name,
					stageID:   st.ID,
					materials: slices.Clone(act.InputMaterials),
				})
			} else {
				for _, mcode := range act.InputMaterials {
					if !slices.Contains(agents[idx].materials, mcode) {
						agents[idx].materials = append(agents[idx].materials, mcode)
					}
				}
			}
		}
	}
	for _, ag := range agents {
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if bpExisted && !bpChanged {
			tier = schema.SolutionNodeTierResource
			health = "live"
		}
		boundary := "只读筛查参考"
		if ag.kind == schema.BlueprintActAgentExtract {
			boundary = "起草《待核实单》· 零直写"
		}
		addNode(SolutionArchNodeView{
			ID:          ag.id,
			Tier:        tier,
			Category:    schema.SolutionNodeCatAgent,
			GroupID:     schema.SolutionGroupOntology,
			Column:      3,
			Label:       ag.role,
			Subtitle:    "AIP AGENT · 数智助手",
			Description: fmt.Sprintf("%s（%s）", ag.actName, boundary),
			ResourceRef: ag.role,
			Health:      health,
			StageID:     ag.stageID,
			Metrics:     []string{boundary},
			NavTarget: &SolutionResourceNavTarget{
				Route: "CognitiveAiOrchestration",
				Label: "打开 AI 编排",
			},
		})
	}

	// Column 4: Executable SceneView Workbench (Group: operations_closing)
	svTier := schema.SolutionNodeTierComponent
	if svStatus == "live" || svStatus == "drift" {
		svTier = schema.SolutionNodeTierResource
	}
	svNav := svSummary.NavTarget
	addNode(SolutionArchNodeView{
		ID:          "arch_sv_" + viewID,
		Tier:        svTier,
		Category:    schema.SolutionNodeCatSceneView,
		GroupID:     schema.SolutionGroupOperations,
		Column:      4,
		Label:       svSummary.Name,
		Subtitle:    "SCENEVIEW · " + viewID,
		Description: fmt.Sprintf("承载 %s 在办队列、%d 个阶段视角与受控动作提交", anchorLabel, svSummary.PerspectiveCount),
		ResourceRef: viewID,
		Health:      svStatus,
		Metrics:     []string{fmt.Sprintf("%d 个阶段视角", svSummary.PerspectiveCount), fmt.Sprintf("%d 项绑定动作", len(svSummary.ActionIDs))},
		NavTarget:   &svNav,
	})

	// Column 5: User Groups & Controlled Actions (Group: operations_closing)
	type roleAgg struct {
		id     string
		role   string
		isGate bool
	}
	roles := []roleAgg{}
	for _, st := range bp.Stages {
		for _, act := range st.Activities {
			if act.Lane != schema.BlueprintLaneHuman {
				continue
			}
			rname := nonempty(strings.TrimSpace(act.Role), "业务经办岗")
			idx := slices.IndexFunc(roles, func(r roleAgg) bool { return r.role == rname })
			if idx < 0 {
				roles = append(roles, roleAgg{
					id:     "arch_role_" + safeIdentifier(fmt.Sprintf("role_%d", len(roles)+1), "role"),
					role:   rname,
					isGate: act.Kind == schema.BlueprintActHumanGate,
				})
			} else if act.Kind == schema.BlueprintActHumanGate {
				roles[idx].isGate = true
			}
		}
	}
	for _, rl := range roles {
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if bpExisted && !bpChanged {
			tier = schema.SolutionNodeTierResource
			health = "live"
		}
		duty := "Maker 经办与事实裁决"
		if rl.isGate {
			duty = "Checker 异人独立终审"
		}
		addNode(SolutionArchNodeView{
			ID:          rl.id,
			Tier:        tier,
			Category:    schema.SolutionNodeCatUserGroup,
			GroupID:     schema.SolutionGroupOperations,
			Column:      5,
			Label:       rl.role,
			Subtitle:    "USER GROUP · 岗位角色",
			Description: duty,
			ResourceRef: rl.role,
			Health:      health,
			Metrics:     []string{duty},
		})
	}

	for _, act := range compiledActions {
		pubAct, inPub := findPublishedAction(d.published, act.Key)
		curAct, _ := findPublishedAction(d.model, act.Key)
		tier := schema.SolutionNodeTierComponent
		health := "planned"
		if inPub {
			tier = schema.SolutionNodeTierResource
			if sameDefinition(pubAct, curAct) {
				health = "live"
			} else {
				health = "drift"
			}
		}
		sodLabel := "人工受控执行"
		if act.RequiresApproval && act.CheckerRole != "" {
			sodLabel = fmt.Sprintf("%s → %s 复核", nonempty(act.MakerRole, "经办"), act.CheckerRole)
		}
		addNode(SolutionArchNodeView{
			ID:          "arch_act_" + act.Key,
			Tier:        tier,
			Category:    schema.SolutionNodeCatAction,
			GroupID:     schema.SolutionGroupOperations,
			Column:      5,
			Label:       act.Label,
			Subtitle:    "ACTION · " + act.Key,
			Description: fmt.Sprintf("受控改写 %s 状态与核定属性（%s）", act.TargetEntity, sodLabel),
			ResourceRef: act.Key,
			Health:      health,
			StageID:     act.StageID,
			Metrics:     []string{act.TargetEntity, sodLabel},
			NavTarget: &SolutionResourceNavTarget{
				Route: "CognitiveBusinessMap",
				Query: map[string]string{"page": "actions"},
				Label: "查看行动定义",
			},
		})
	}

	// Merge custom Concept / Component / Resource nodes declared on bp.ArchNodes
	for _, cn := range bp.ArchNodes {
		nid := strings.TrimSpace(cn.ID)
		if nid == "" {
			continue
		}
		groupID := nonempty(cn.GroupID, defaultGroupForCategory(cn.Category))
		col := defaultColumnForCategory(cn.Category)
		health := "planned"
		var nav *SolutionResourceNavTarget
		switch {
		case cn.AIDraft && !cn.Verified:
			health = "ai_unverified"
		case cn.Tier == schema.SolutionNodeTierConcept:
			health = "planned"
		case cn.Tier == schema.SolutionNodeTierResource:
			resolvedLive, resolvedDrift, target := s.resolveCustomResourceHealth(d, cn.Category, cn.ResourceRef, catalogByID, liveViews)
			nav = target
			if resolvedDrift {
				health = "drift"
			} else if resolvedLive {
				health = "live"
			} else {
				health = "gap"
			}
		default:
			health = "planned"
		}
		metrics := []string{strings.ToUpper(cn.Tier)}
		if cn.ResourceRef != "" {
			metrics = append(metrics, cn.ResourceRef)
		}
		addNode(SolutionArchNodeView{
			ID:          nid,
			Tier:        cn.Tier,
			Category:    cn.Category,
			GroupID:     groupID,
			Column:      col,
			Label:       cn.Label,
			Subtitle:    strings.ToUpper(cn.Category) + " · " + strings.ToUpper(cn.Tier),
			Description: cn.Description,
			ResourceRef: cn.ResourceRef,
			Health:      health,
			AIDraft:     cn.AIDraft,
			Verified:    cn.Verified,
			Custom:      true,
			StageID:     cn.StageID,
			Metrics:     metrics,
			NavTarget:   nav,
		})
	}

	// Build Architecture Edges
	edges := []SolutionArchEdgeView{}
	seenEdge := map[string]bool{}
	appendEdge := func(id, fromID, toID, label, kind string, conceptual, custom bool) {
		fromNode, okFrom := nodeIndex[fromID]
		toNode, okTo := nodeIndex[toID]
		if !okFrom || !okTo || fromID == toID {
			return
		}
		key := fromID + "->" + toID + ":" + kind
		if !custom && seenEdge[key] {
			return
		}
		seenEdge[key] = true
		valid, reason := modelcheck.ValidateSolutionArchEdge(fromNode.Category, toNode.Category, conceptual)
		edges = append(edges, SolutionArchEdgeView{
			ID:            id,
			FromNodeID:    fromID,
			ToNodeID:      toID,
			Label:         label,
			Kind:          kind,
			Conceptual:    conceptual,
			Valid:         valid,
			InvalidReason: reason,
			Custom:        custom,
		})
	}

	// 1) Dataset -> Object
	for _, dsID := range claimedTables {
		targets := datasetEntities[dsID]
		if len(targets) == 0 && anchorKey != "" {
			targets = []string{anchorKey}
		}
		for _, entKey := range targets {
			appendEdge(fmt.Sprintf("ae_ds_%s_%s", dsID, entKey), "arch_ds_"+dsID, "arch_obj_"+entKey, "供数映射", "supply", false, false)
		}
	}
	// 2) Material -> Agent & Object
	for _, mat := range compiledMaterials {
		wiredToAgent := false
		for _, ag := range agents {
			if slices.Contains(ag.materials, mat.Code) {
				appendEdge(fmt.Sprintf("ae_mat_ag_%s_%s", mat.Code, ag.id), "arch_mat_"+mat.Code, ag.id, "原件解析", "supply", false, false)
				wiredToAgent = true
			}
		}
		for _, entKey := range materialEntities[mat.Code] {
			appendEdge(fmt.Sprintf("ae_mat_obj_%s_%s", mat.Code, entKey), "arch_mat_"+mat.Code, "arch_obj_"+entKey, "证据溯源", "supply", false, false)
		}
		if !wiredToAgent && len(materialEntities[mat.Code]) == 0 && mat.TargetEntity != "" {
			appendEdge(fmt.Sprintf("ae_mat_target_%s", mat.Code), "arch_mat_"+mat.Code, "arch_obj_"+mat.TargetEntity, "槽位归档", "supply", false, false)
		}
	}
	// 3) Object -> Link -> Target Object
	for _, rel := range compiledRelations {
		appendEdge("ae_rel_src_"+rel.Key, "arch_obj_"+rel.SourceEntity, "arch_rel_"+rel.Key, "起点", "model", false, false)
		appendEdge("ae_rel_dst_"+rel.Key, "arch_rel_"+rel.Key, "arch_obj_"+rel.TargetEntity, "关联", "model", false, false)
	}
	// 4) Object -> Rule & Rule -> SceneView
	svNodeID := "arch_sv_" + viewID
	for _, rule := range compiledRules {
		appendEdge("ae_obj_rule_"+rule.ID, "arch_obj_"+rule.AppliesTo, "arch_rule_"+rule.ID, "读取事实", "compute", false, false)
		appendEdge("ae_rule_sv_"+rule.ID, "arch_rule_"+rule.ID, svNodeID, "红线体检", "compute", false, false)
	}
	// 5) Object -> Agent (readonly) & Agent -> SceneView (ChangeProposal)
	for _, ag := range agents {
		if anchorKey != "" && len(ag.materials) == 0 {
			appendEdge("ae_obj_ag_"+ag.id, "arch_obj_"+anchorKey, ag.id, "只读检索", "compute", false, false)
		}
		edgeLabel := "只读辅助提示"
		if ag.kind == schema.BlueprintActAgentExtract {
			edgeLabel = "《待核实单》提案"
		}
		appendEdge("ae_ag_sv_"+ag.id, ag.id, svNodeID, edgeLabel, "proposal", false, false)
	}
	// 6) Anchor Object -> SceneView
	if anchorKey != "" {
		appendEdge("ae_anchor_sv_"+anchorKey, "arch_obj_"+anchorKey, svNodeID, "在办队列与视角", "workbench", false, false)
	}
	// 7) User Group -> SceneView
	for _, rl := range roles {
		label := "经办核验"
		if rl.isGate {
			label = "异人复核签批"
		}
		appendEdge("ae_role_sv_"+rl.id, rl.id, svNodeID, label, "workbench", false, false)
	}
	// 8) SceneView -> Action -> Target Object
	for _, act := range compiledActions {
		appendEdge("ae_sv_act_"+act.Key, svNodeID, "arch_act_"+act.Key, "受控提交", "action", false, false)
		appendEdge("ae_act_obj_"+act.Key, "arch_act_"+act.Key, "arch_obj_"+act.TargetEntity, "状态流转与回执", "action", false, false)
	}
	// 9) Custom Architecture Edges
	for i, ce := range bp.ArchEdges {
		eid := nonempty(strings.TrimSpace(ce.ID), fmt.Sprintf("ae_custom_%d", i+1))
		appendEdge(eid, strings.TrimSpace(ce.FromNodeID), strings.TrimSpace(ce.ToNodeID), ce.Label, "custom", ce.Conceptual, true)
	}

	// Tally group & graph counts
	graph := SolutionArchGraphView{
		Groups: groups,
		Nodes:  nodes,
		Edges:  edges,
	}
	for _, n := range nodes {
		if idx, ok := knownGroups[n.GroupID]; ok {
			graph.Groups[idx].NodeCount++
		}
		switch n.Tier {
		case schema.SolutionNodeTierConcept:
			graph.ConceptCount++
		case schema.SolutionNodeTierComponent:
			graph.ComponentCount++
		case schema.SolutionNodeTierResource:
			if n.Health == "live" {
				graph.LiveResourceCount++
			}
		}
		if n.Health == "drift" {
			graph.DriftNodeCount++
		}
		if n.AIDraft && !n.Verified {
			graph.UnverifiedAICount++
		}
	}
	for _, e := range edges {
		if !e.Valid {
			graph.InvalidEdgeCount++
		}
	}

	return compiledSceneViews, graph
}

func defaultGroupForCategory(cat string) string {
	switch cat {
	case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial, schema.SolutionNodeCatExternal:
		return schema.SolutionGroupData
	case schema.SolutionNodeCatSceneView, schema.SolutionNodeCatAction, schema.SolutionNodeCatUserGroup:
		return schema.SolutionGroupOperations
	default:
		return schema.SolutionGroupOntology
	}
}

func defaultColumnForCategory(cat string) int {
	switch cat {
	case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial, schema.SolutionNodeCatExternal:
		return 1
	case schema.SolutionNodeCatObject, schema.SolutionNodeCatLink:
		return 2
	case schema.SolutionNodeCatFunctionRule, schema.SolutionNodeCatAgent:
		return 3
	case schema.SolutionNodeCatSceneView:
		return 4
	case schema.SolutionNodeCatAction, schema.SolutionNodeCatUserGroup:
		return 5
	default:
		return 2
	}
}

func (s *Service) resolveCustomResourceHealth(
	d *draft,
	category, ref string,
	catalogByID map[string]*domain.Dataset,
	liveViews map[string]ViewSummary,
) (live bool, drift bool, nav *SolutionResourceNavTarget) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return false, false, nil
	}
	switch category {
	case schema.SolutionNodeCatDataset:
		if catalogByID[ref] != nil {
			return true, false, &SolutionResourceNavTarget{Route: "CognitiveResourceCatalog", Label: "查看数据源目录"}
		}
	case schema.SolutionNodeCatObject:
		pub, inPub := d.published.EntityTypes[ref]
		cur, inCur := d.model.EntityTypes[ref]
		if inPub {
			return true, !inCur || !sameDefinition(pub, cur), &SolutionResourceNavTarget{
				Route: "CognitiveOntologyDesign",
				Query: map[string]string{"category": "entity", "key": ref},
				Label: "打开对象定义",
			}
		}
	case schema.SolutionNodeCatLink:
		pub, inPub := findPublishedRelation(d.published, ref)
		idx, _ := findRelation(d.model, ref)
		if inPub {
			return true, idx < 0 || !sameDefinition(pub, d.model.Relations[idx]), &SolutionResourceNavTarget{
				Route: "CognitiveOntologyDesign",
				Query: map[string]string{"category": "relation", "key": ref},
				Label: "打开关系定义",
			}
		}
	case schema.SolutionNodeCatSceneView:
		if lv, ok := liveViews[ref]; ok && lv.Published {
			return true, len(lv.BrokenFields) > 0, &SolutionResourceNavTarget{
				Route: "CognitiveSceneViews",
				Query: map[string]string{"view": ref},
				Label: "打开可执行场景工作台",
			}
		}
	case schema.SolutionNodeCatAction:
		pub, inPub := findPublishedAction(d.published, ref)
		cur, inCur := findPublishedAction(d.model, ref)
		if inPub {
			return true, !inCur || !sameDefinition(pub, cur), &SolutionResourceNavTarget{
				Route: "CognitiveBusinessMap",
				Query: map[string]string{"page": "actions"},
				Label: "查看行动定义",
			}
		}
	case schema.SolutionNodeCatFunctionRule:
		pub, inPub := findPublishedLogic(d.published, ref)
		cur, inCur := findPublishedLogic(d.model, ref)
		if inPub {
			return true, !inCur || !sameDefinition(pub, cur), &SolutionResourceNavTarget{
				Route: "CognitiveBusinessMap",
				Query: map[string]string{"page": "logic"},
				Label: "查看规则逻辑",
			}
		}
	}
	return false, false, nil
}

// EvaluateAllSolutionArchIssues 供发布预检门禁汇总所有方案图的非法架构连线与未核实 AI 草稿节点。
func (s *Service) EvaluateAllSolutionArchIssues(m *schema.OntologyModel) (invalidEdges int, unverifiedAI int, details []string) {
	if m == nil {
		return 0, 0, nil
	}
	for _, bp := range m.Blueprints {
		cats := map[string]string{}
		for _, ent := range bp.Entities {
			cats["arch_obj_"+ent.Key] = schema.SolutionNodeCatObject
		}
		for _, rel := range bp.Relations {
			cats["arch_rel_"+rel.Key] = schema.SolutionNodeCatLink
		}
		for _, mat := range bp.Materials {
			cats["arch_mat_"+mat.Code] = schema.SolutionNodeCatMaterial
		}
		for _, sb := range bp.SupplyBindings {
			if sb.SupplySource == schema.BlueprintSupplyTable && strings.TrimSpace(sb.Dataset) != "" {
				cats["arch_ds_"+strings.TrimSpace(sb.Dataset)] = schema.SolutionNodeCatDataset
			}
		}
		cats["arch_sv_"+SolutionViewID(bp.ID)] = schema.SolutionNodeCatSceneView
		roleIdx := 0
		seenRoles := map[string]bool{}
		agIdx := 0
		seenAgents := map[string]bool{}
		for si, st := range bp.Stages {
			for ai, act := range st.Activities {
				switch act.Lane {
				case schema.BlueprintLaneHuman:
					rname := nonempty(strings.TrimSpace(act.Role), "业务经办岗")
					if !seenRoles[rname] {
						seenRoles[rname] = true
						roleIdx++
						cats["arch_role_"+safeIdentifier(fmt.Sprintf("role_%d", roleIdx), "role")] = schema.SolutionNodeCatUserGroup
					}
					if act.Kind != schema.BlueprintActHumanGate {
						actID := nonempty(act.ActionID, blueprintActionID(bp.ID, st.ID, act.ID))
						cats["arch_act_"+actID] = schema.SolutionNodeCatAction
					}
				case schema.BlueprintLaneAgent:
					rname := nonempty(act.Role, act.Name)
					if !seenAgents[rname] {
						seenAgents[rname] = true
						agIdx++
						cats["arch_agent_"+safeIdentifier(act.ID, fmt.Sprintf("ag_%d", agIdx))] = schema.SolutionNodeCatAgent
					}
				case schema.BlueprintLaneSystem:
					if act.Kind == schema.BlueprintActSystemRule {
						ruleID := nonempty(act.RuleID, fmt.Sprintf("RULE_BP_%s_S%02d_%d", strings.ToUpper(safeIdentifier(bp.ID, "MAIN")), si+1, ai+1))
						cats["arch_rule_"+ruleID] = schema.SolutionNodeCatFunctionRule
					}
					if strings.TrimSpace(act.SyncDataset) != "" {
						cats["arch_ds_"+strings.TrimSpace(act.SyncDataset)] = schema.SolutionNodeCatDataset
					}
				}
			}
		}
		for _, cn := range bp.ArchNodes {
			cats[cn.ID] = cn.Category
			if cn.AIDraft && !cn.Verified {
				unverifiedAI++
				if len(details) < 5 {
					details = append(details, fmt.Sprintf("方案「%s」存在待人工核实的 AI 生成节点「%s」", bp.Name, cn.Label))
				}
			}
		}
		for _, ce := range bp.ArchEdges {
			if ok, reason := modelcheck.ValidateSolutionArchEdge(cats[ce.FromNodeID], cats[ce.ToNodeID], ce.Conceptual); !ok {
				invalidEdges++
				if len(details) < 5 {
					details = append(details, fmt.Sprintf("方案「%s」存在非法架构连线（%s → %s）：%s", bp.Name, ce.FromNodeID, ce.ToNodeID, reason))
				}
			}
		}
	}
	return invalidEdges, unverifiedAI, details
}

// CritiqueSolution 执行对标 Palantir AIP Critic 的六维全栈方案架构只读评审。
func (s *Service) CritiqueSolution(ctx context.Context, tenant, org, blueprintID string, expectedRev int) (*SolutionCritiqueReport, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if expectedRev >= 0 && d.revision != expectedRev {
		return nil, ErrConflict
	}
	doc := s.designDocumentForScope(ctx, d, tenant, org)
	if len(doc.Blueprints) == 0 {
		return nil, fmt.Errorf("%w: 当前工作空间暂无方案定义", ErrNotFound)
	}
	var target *BlueprintView
	for i := range doc.Blueprints {
		if blueprintID == "" || doc.Blueprints[i].ID == blueprintID {
			target = &doc.Blueprints[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("%w: 未找到方案 %s", ErrNotFound, blueprintID)
	}

	items := []SolutionCritiqueItem{}

	// 1. Edge Validity
	if target.ArchGraph.InvalidEdgeCount > 0 {
		for _, edge := range target.ArchGraph.Edges {
			if !edge.Valid {
				items = append(items, SolutionCritiqueItem{
					ID:             "critic_edge_" + edge.ID,
					Dimension:      "edge_validity",
					Severity:       "blocking",
					Title:          fmt.Sprintf("非法跨层连线：%s → %s", edge.FromNodeID, edge.ToNodeID),
					Detail:         edge.InvalidReason,
					Recommendation: "请在「全栈方案架构」画布移除该违规连线，或改经本体对象、可执行场景工作台（SceneView）及受控动作（Action）流转。",
					TargetTab:      "arch",
					EdgeID:         edge.ID,
				})
			}
		}
	} else {
		items = append(items, SolutionCritiqueItem{
			ID:        "critic_edge_pass",
			Dimension: "edge_validity",
			Severity:  "pass",
			Title:     "全栈架构连线语法校验通过",
			Detail:    fmt.Sprintf("共核验 %d 条跨组件依赖连线，均严格遵循「数据源 → 本体 → 计算/AI → 场景工作台 → 受控动作」分层契约。", len(target.ArchGraph.Edges)),
			TargetTab: "arch",
		})
	}

	// 2. AI Draft Unverified Check
	if target.ArchGraph.UnverifiedAICount > 0 {
		for _, node := range target.ArchGraph.Nodes {
			if node.AIDraft && !node.Verified {
				items = append(items, SolutionCritiqueItem{
					ID:             "critic_ai_" + node.ID,
					Dimension:      "governance_sod",
					Severity:       "blocking",
					Title:          fmt.Sprintf("AI 生成节点待人工确认：%s", node.Label),
					Detail:         "AIP Architect 生成的候选架构组件尚未经人工架构师核实，不能直接发布为运行态契约。",
					Recommendation: "请在「全栈方案架构」选中该节点核对语义与绑定资源，点击「确认核实」或移除。",
					TargetTab:      "arch",
					NodeID:         node.ID,
				})
			}
		}
	}

	// 3. Data Supply Readiness
	if target.DataGapCount > 0 {
		for _, sitem := range target.SupplyItems {
			if !sitem.IsGap {
				continue
			}
			items = append(items, SolutionCritiqueItem{
				ID:             "critic_gap_" + sitem.ID,
				Dimension:      "data_supply",
				Severity:       "blocking",
				Title:          fmt.Sprintf("四源供数缺口：%s（%s）", sitem.Label, nonempty(sitem.StageName, sitem.StageID)),
				Detail:         sitem.GapReason,
				Recommendation: "切至「供数与就绪台账」绑定物理表消费列、材料抽取槽位，或显式声明为人工表单录入。",
				TargetTab:      "projection",
				StageID:        sitem.StageID,
				BindingID:      sitem.ID,
			})
		}
	} else {
		items = append(items, SolutionCritiqueItem{
			ID:        "critic_supply_pass",
			Dimension: "data_supply",
			Severity:  "pass",
			Title:     "四源供数契约零缺口",
			Detail:    fmt.Sprintf("全部 %d 项消费属性与作业凭证槽位已完成供数核验，未消费物理表已过滤（认领 %d 张 / 过滤 %d 张）。", len(target.SupplyItems), target.ClaimedTablesCount, target.FilteredTablesCount),
			TargetTab: "projection",
		})
	}

	// 4. Governance & SoD Gate Review
	hasGate := false
	hasReturn := false
	for _, st := range target.Stages {
		for _, act := range st.Activities {
			if act.Lane == schema.BlueprintLaneHuman && act.Kind == schema.BlueprintActHumanGate {
				hasGate = true
			}
		}
	}
	for _, edge := range target.Edges {
		if edge.Kind == schema.BlueprintEdgeReturn {
			hasReturn = true
		}
	}
	if !hasGate {
		items = append(items, SolutionCritiqueItem{
			ID:             "critic_no_gate",
			Dimension:      "governance_sod",
			Severity:       "warning",
			Title:          "方案未设置异人独立复核门禁（◆ Gate）",
			Detail:         "当前业务阶段均由经办岗位推进，缺少 Maker ≠ Checker 独立终审签批节点。",
			Recommendation: "高风险业务建议在末阶段配置独立审查岗终审门禁，防止单岗自审自批。",
			TargetTab:      "swimlane",
		})
	} else if !hasReturn {
		items = append(items, SolutionCritiqueItem{
			ID:             "critic_no_return",
			Dimension:      "governance_sod",
			Severity:       "warning",
			Title:          "终审门禁未声明驳回退回路径",
			Detail:         "存在独立终审门禁，但尚未连出未通过退回前序经办补查的回流线（含退回次数上限）。",
			Recommendation: "建议在「人机协同泳道」为终审门禁补充虚线退回连线与 maxReturns 上限。",
			TargetTab:      "swimlane",
		})
	} else {
		items = append(items, SolutionCritiqueItem{
			ID:        "critic_sod_pass",
			Dimension: "governance_sod",
			Severity:  "pass",
			Title:     "人机权责与异人复核（Maker ≠ Checker）闭合",
			Detail:    "Agent 严格限定于提案起草/只读辅助，终审门禁已启用异人独立签批与有界退回补查。",
			TargetTab: "swimlane",
		})
	}

	// 5. Ontology Modeling & Concept Check
	mnWithoutBacking := []string{}
	for _, rel := range target.Relations {
		if schema.RelationCardinalityCode(rel.Cardinality) == "M:N" && strings.TrimSpace(rel.BackingEntity) == "" {
			mnWithoutBacking = append(mnWithoutBacking, rel.Label)
		}
	}
	if len(mnWithoutBacking) > 0 {
		items = append(items, SolutionCritiqueItem{
			ID:             "critic_mn_backing",
			Dimension:      "ontology_modeling",
			Severity:       "warning",
			Title:          fmt.Sprintf("多对多关系建议采用承载对象（Object-backed Link）：%s", strings.Join(mnWithoutBacking, "、")),
			Detail:         "多笔合同或带金额、期限、独立审核状态的业务关联若仅建为普通边，难以支撑单笔追溯与证据挂载。",
			Recommendation: "建议参考 Palantir Object-backed Link 规范，为该关系指定承载业务对象（Backing Entity）。",
			TargetTab:      "arch",
		})
	}
	if target.ArchGraph.ConceptCount > 0 {
		items = append(items, SolutionCritiqueItem{
			ID:             "critic_concept_nodes",
			Dimension:      "ontology_modeling",
			Severity:       "warning",
			Title:          fmt.Sprintf("画布仍有 %d 个概念占位节点（Concept）尚未落为具体组件", target.ArchGraph.ConceptCount),
			Detail:         "Concept 节点用于前期白板规划，不会自动生成本体或场景运行契约。",
			Recommendation: "明确实现路径后，可将 Concept 节点升级为 Component 或绑定平台已有 Resource。",
			TargetTab:      "arch",
		})
	}

	// 6. Executable SceneView & Runtime Drift
	svState := "planned"
	if len(target.CompiledSceneViews) > 0 {
		sv := target.CompiledSceneViews[0]
		svState = sv.Status
		switch sv.Status {
		case "live":
			items = append(items, SolutionCritiqueItem{
				ID:        "critic_sv_live",
				Dimension: "executable_sceneview",
				Severity:  "pass",
				Title:     fmt.Sprintf("可执行场景工作台已就绪：%s", sv.Name),
				Detail:    fmt.Sprintf("已编译绑定 %d 个阶段视角与 %d 项受控动作，可直接点击进入在办实例队列执行业务。", sv.PerspectiveCount, len(sv.ActionIDs)),
				TargetTab: "arch",
				NodeID:    "arch_sv_" + sv.ID,
			})
		case "drift":
			items = append(items, SolutionCritiqueItem{
				ID:             "critic_sv_drift",
				Dimension:      "runtime_drift",
				Severity:       "warning",
				Title:          "方案设计态与线上场景工作台存在偏离（Drift）",
				Detail:         fmt.Sprintf("当前方案草稿已变更或线上视图 %s 字段待同步（受影响字段 %d 项）。", sv.ID, len(sv.BrokenFields)),
				Recommendation: "执行「预检并发布方案」后，系统将原子更新生效本体并重新同步发布可执行场景工作台。",
				TargetTab:      "arch",
				NodeID:         "arch_sv_" + sv.ID,
			})
		default:
			items = append(items, SolutionCritiqueItem{
				ID:             "critic_sv_planned",
				Dimension:      "executable_sceneview",
				Severity:       "warning",
				Title:          fmt.Sprintf("可执行场景工作台处于待发布状态（%s）", sv.ID),
				Detail:         "当前方案尚未发布到运行态，场景工作台将在方案发布时自动编译并落库。",
				Recommendation: "消清所有阻断项后点击「预检并发布方案」，即可一键生成可执行场景工作台。",
				TargetTab:      "arch",
				NodeID:         "arch_sv_" + sv.ID,
			})
		}
	}

	blocking, warning, passed := 0, 0, 0
	for _, it := range items {
		switch it.Severity {
		case "blocking":
			blocking++
		case "warning":
			warning++
		case "pass":
			passed++
		}
	}
	score := 100 - blocking*22 - warning*8
	if score < 15 {
		score = 15
	}
	if blocking == 0 && warning == 0 {
		score = 100
	}

	return &SolutionCritiqueReport{
		BlueprintID:       target.ID,
		BlueprintName:     target.Name,
		Revision:          d.revision,
		ReadinessScore:    score,
		ReadyToPublish:    blocking == 0,
		BlockingCount:     blocking,
		WarningCount:      warning,
		PassedCount:       passed,
		DataGapCount:      target.DataGapCount,
		InvalidEdgeCount:  target.ArchGraph.InvalidEdgeCount,
		DriftNodeCount:    target.ArchGraph.DriftNodeCount,
		UnverifiedAICount: target.ArchGraph.UnverifiedAICount,
		LiveResourceCount: target.ArchGraph.LiveResourceCount,
		SceneViewStatus:   svState,
		Items:             items,
	}, nil
}

// ListReferenceSolutions 读取仓库 ../solutions/solutions/* 行业方案包及内置标准参考架构（对标 Palantir Reference Diagrams）。
func (s *Service) ListReferenceSolutions(ctx context.Context, tenant string) []ReferenceSolutionTemplate {
	out := []ReferenceSolutionTemplate{}

	// 1. 扫描仓库内 ../solutions/solutions/*/solution.yaml
	for _, root := range []string{".", "..", "../..", "../../.."} {
		files, _ := filepath.Glob(filepath.Join(root, "solutions/solutions/*/solution.yaml"))
		if len(files) == 0 {
			continue
		}
		slices.Sort(files)
		for _, path := range files {
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			var manifest struct {
				Kind     string `yaml:"kind"`
				Metadata struct {
					ID        string   `yaml:"id"`
					Name      string   `yaml:"name"`
					Version   string   `yaml:"version"`
					Summary   string   `yaml:"summary"`
					Industry  string   `yaml:"industry"`
					Scenarios []string `yaml:"scenarios"`
					Tags      []string `yaml:"tags"`
				} `yaml:"metadata"`
				Spec struct {
					Domains []struct {
						Ref string `yaml:"ref"`
					} `yaml:"domains"`
				} `yaml:"spec"`
			}
			if yaml.Unmarshal(raw, &manifest) != nil || manifest.Kind != "Solution" || manifest.Metadata.ID == "" {
				continue
			}
			dom := "enterprise"
			if len(manifest.Spec.Domains) > 0 {
				dom = strings.TrimPrefix(manifest.Spec.Domains[0].Ref, "domain://")
			}
			bp := buildRepoReferenceBlueprint(manifest.Metadata.ID, manifest.Metadata.Name, manifest.Metadata.Version, manifest.Metadata.Summary, manifest.Metadata.Scenarios)
			out = append(out, ReferenceSolutionTemplate{
				ID:           manifest.Metadata.ID,
				Name:         nonempty(manifest.Metadata.Name, manifest.Metadata.ID),
				Version:      nonempty(manifest.Metadata.Version, "0.1.0"),
				SourceKind:   "repo_solution_pack",
				ManifestPath: filepath.ToSlash(filepath.Join("solutions/solutions", manifest.Metadata.ID, "solution.yaml")),
				Industry:     nonempty(manifest.Metadata.Industry, "enterprise"),
				Summary:      manifest.Metadata.Summary,
				Scenarios:    manifest.Metadata.Scenarios,
				Tags:         manifest.Metadata.Tags,
				Domain:       dom,
				Blueprint:    bp,
			})
		}
		break
	}

	// 2. 补充平台内置金融与企业风控标准参考方案架构
	builtins := []struct {
		id       string
		name     string
		industry string
		domain   string
		summary  string
		prose    string
		tags     []string
		scenes   []string
	}{
		{
			id:       "ref-corporate-credit-dd",
			name:     "对公授信尽调与押品核验参考方案",
			industry: "commercial-banking",
			domain:   "njcb_corporate_credit_dd",
			summary:  "覆盖进件底数同步、评估与租赁原件 AI 提取、押品 LTV 70% 红线分流及异人终审封签的完整授信方案架构。",
			prose:    "1. 客户经理受理授信进件核对企业信用代码与申请敞口；2. 材料提取助手解析M56评估报告与M78租赁合同产出待核实单，客户经理裁决押品估值与破租承诺并核定LTV；3. LTV超70%进入增信调整；4. 授信审查岗异人独立终审通过后封签。",
			tags:     []string{"credit-dd", "collateral-ltv", "maker-checker"},
			scenes:   []string{"对公授信准入", "押品租赁穿透核查", "增信缓释与独立终审"},
		},
		{
			id:       "ref-supply-chain-factoring",
			name:     "供应链应收账款保理准入参考方案",
			industry: "supply-chain-finance",
			domain:   "supply_chain_factoring",
			summary:  "围绕供应商应收账款转让融资的贸易背景初核、电子发票与中登网确权穿透及审查岗异人终审方案。",
			prose:    "1. 供应链客户经理受理应收账款保理申请并核对供应商信用代码与核心买方额度；2. 贸易单证提取助手解析M31增值税发票与M34中登网登记证明起草待核实单；3. 保理审查岗异人终审通过后放款落账。",
			tags:     []string{"factoring", "invoice-verify", "trade-finance"},
			scenes:   []string{"应收账款保理准入", "发票与中登确权穿透"},
		},
		{
			id:       "ref-post-loan-revaluation",
			name:     "押品贷后重估与风险预警处置参考方案",
			industry: "risk-monitoring",
			domain:   "post_loan_monitoring",
			summary:  "针对存量押品市价异动触发重估、AI 巡检起草估值核实单、管户经理制定缓释处置及风险审批官终审。",
			prose:    "1. 管户客户经理核对存量押品贷后巡检台账与市价异动预警；2. 贷后估值助手解析重估报告产出待核实单，管户经理重核重估后LTV；3. 风险审批官异人复核缓释处置方案后销警封签。",
			tags:     []string{"post-loan", "collateral-reval", "early-warning"},
			scenes:   []string{"存量押品动态重估", "贷后风险预警缓释"},
		},
	}
	_, catalogByID, _ := s.listCatalogDatasets(ctx)
	for _, b := range builtins {
		bp := buildBlueprintDraftFromProse(BlueprintExtractRequest{
			ID:           strings.TrimPrefix(b.id, "ref-"),
			Name:         b.name,
			Prose:        b.prose,
			AnchorMode:   schema.BlueprintAnchorMatter,
			CheckCatalog: true,
		}, b.prose, schema.BlueprintAnchorMatter)
		bp.SolutionRef = b.id
		bp.SolutionVersion = "1.0.0"
		autoMatchCatalogSupply(&bp, catalogByID)
		out = append(out, ReferenceSolutionTemplate{
			ID:         b.id,
			Name:       b.name,
			Version:    "1.0.0",
			SourceKind: "builtin_pattern",
			Industry:   b.industry,
			Summary:    b.summary,
			Scenarios:  b.scenes,
			Tags:       b.tags,
			Domain:     b.domain,
			Blueprint:  bp,
		})
	}
	return out
}

func buildRepoReferenceBlueprint(id, name, version, summary string, scenarios []string) schema.BlueprintDef {
	if id == "futian-economic-analysis" {
		return schema.BlueprintDef{
			ID:                  "futian_economic_monitoring",
			Name:                nonempty(name, "福田经济运行分析") + "方案",
			Description:         nonempty(summary, "将历年统计内参沉淀为可版本化的指标、趋势、归因、风险和建议对象。"),
			SolutionRef:         id,
			SolutionVersion:     nonempty(version, "0.6.1"),
			SourceDocName:       "solutions/futian-economic-analysis/solution.yaml",
			SourceProse:         "1. 经济监测专员接入统计月报/年报底数并校验跨年度指标口径；2. 内参证据抽取助手解析历史统计内参起草归因与风险待核实单，监测专员核定可比增速与风险归因；3. 经济分析主编异人独立复核政策建议并签发定稿。",
			ConcurrencyQuestion: "同一监测区域是否同时开展多期（月度/季度/年度）独立经济运行分析专题？",
			AnchorMode:          schema.BlueprintAnchorMatter,
			TrackedEntity:       "EconomicAnalysisTopic",
			TrackedEntityLabel:  "经济运行分析专题",
			SubjectEntity:       "EconomicIndicator",
			SubjectEntityLabel:  "统计监测指标",
			Entities: []schema.BlueprintEntitySpec{
				{Key: "EconomicAnalysisTopic", Label: "经济运行分析专题", PrimaryKey: "topic_id", PrimaryDisplay: "name", Role: "tracked"},
				{Key: "EconomicIndicator", Label: "统计监测指标", PrimaryKey: "indicator_id", PrimaryDisplay: "name", Role: "subject"},
				{Key: "AttributionFinding", Label: "归因与风险结论", PrimaryKey: "finding_id", PrimaryDisplay: "name", Role: "participant"},
			},
			Relations: []schema.BlueprintRelationSpec{
				{
					Key:          "topic_attribution_findings",
					Label:        "专题纳管归因结论",
					SourceEntity: "EconomicAnalysisTopic",
					TargetEntity: "AttributionFinding",
					Cardinality:  "1:N",
					ForwardLabel: "包含归因结论",
					ReverseLabel: "所属分析专题",
					StageID:      "stage_02",
				},
			},
			Materials: []schema.BlueprintMaterialSpec{
				{Code: "M81", Name: "历年统计内参原件", Category: "economic_report", TargetEntity: "EconomicAnalysisTopic", MaxAgeDays: 365, SlotBound: true, Required: true, StageID: "stage_02"},
			},
			Stages: []schema.BlueprintStageDef{
				{
					ID:    "stage_01",
					Order: 1,
					Name:  "指标底数与跨年口径核对",
					Goal:  "载入当期统计指标序列并核对跨年度口径可比性",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:   "act_ft1_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanEntry,
							Name: "核对当期统计指标与可比口径",
							Role: "经济监测专员",
							CheckItems: []schema.BlueprintElementRef{
								{Entity: "EconomicIndicator", EntityLabel: "统计监测指标", Property: "edition_year", Label: "统计年鉴口径年份", PropertyType: "string"},
							},
							Outputs: []schema.BlueprintElementRef{
								{Entity: "EconomicAnalysisTopic", EntityLabel: "经济运行分析专题", Property: "period_code", Label: "核定监测报告期", PropertyType: "string"},
							},
						},
					},
				},
				{
					ID:    "stage_02",
					Order: 2,
					Name:  "内参归因抽取与风险研判",
					Goal:  "AI 提取历年内参证据起草待核实单，监测专员裁决归因结论与增速偏差",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:             "act_ft2_agent",
							Lane:           schema.BlueprintLaneAgent,
							Kind:           schema.BlueprintActAgentExtract,
							Name:           "抽取统计内参证据起草归因待核实单",
							Role:           "内参证据抽取助手",
							InputMaterials: []string{"M81"},
							Outputs: []schema.BlueprintElementRef{
								{Kind: "deliverable", Label: "《归因待核实单》"},
							},
						},
						{
							ID:   "act_ft2_human",
							Lane: schema.BlueprintLaneHuman,
							Kind: schema.BlueprintActHumanAdjudicate,
							Name: "裁决波动归因与政策建议草案",
							Role: "经济监测专员",
							Outputs: []schema.BlueprintElementRef{
								{Entity: "EconomicAnalysisTopic", EntityLabel: "经济运行分析专题", Property: "key_attribution", Label: "核定核心波动归因", PropertyType: "string"},
							},
						},
						{
							ID:         "act_ft2_rule",
							Lane:       schema.BlueprintLaneSystem,
							Kind:       schema.BlueprintActSystemRule,
							Name:       "跨年度口径可比性守卫",
							Role:       "系统自动托底",
							RuleIntent: "确保跨年对比指标已完成口径对齐认定",
							RuleExpr:   "key_attribution != ''",
						},
					},
				},
				{
					ID:    "stage_03",
					Order: 3,
					Name:  "主编独立审定与发布封签",
					Goal:  "经济分析主编异人复核归因证据链与政策建议后正式签发",
					Activities: []schema.BlueprintActivityDef{
						{
							ID:              "act_ft3_gate",
							Lane:            schema.BlueprintLaneHuman,
							Kind:            schema.BlueprintActHumanGate,
							Name:            "经济运行专报独立终审门禁",
							Role:            "经济分析主编",
							MakerActivityID: "act_ft2_human",
							MaxReturns:      2,
						},
						{
							ID:   "act_ft3_seal",
							Lane: schema.BlueprintLaneSystem,
							Kind: schema.BlueprintActSystemSeal,
							Name: "签发后版本封签并沉淀指标血缘",
							Role: "系统自动托底",
						},
					},
				},
			},
			Edges: []schema.BlueprintEdgeDef{
				{ID: "e_ft_1", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_ft1_human", ToActivityID: "act_ft2_human"},
				{ID: "e_ft_2", Kind: schema.BlueprintEdgeProposal, FromActivityID: "act_ft2_agent", ToActivityID: "act_ft2_human", Label: "《归因待核实单》"},
				{ID: "e_ft_3", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_ft2_human", ToActivityID: "act_ft3_gate"},
				{ID: "e_ft_4", Kind: schema.BlueprintEdgeReturn, FromActivityID: "act_ft3_gate", ToActivityID: "act_ft2_human", Label: "证据不足退回补证 · 限 2 次", MaxReturns: 2},
			},
			SupplyBindings: []schema.BlueprintSupplyBinding{
				{ID: "EconomicIndicator.edition_year", TargetKind: "property", Entity: "EconomicIndicator", EntityLabel: "统计监测指标", Property: "edition_year", Label: "统计年鉴口径年份", PropertyType: "string", Required: true, StageID: "stage_01", ActivityID: "act_ft1_human", SupplySource: schema.BlueprintSupplyInput},
				{ID: "EconomicAnalysisTopic.period_code", TargetKind: "property", Entity: "EconomicAnalysisTopic", EntityLabel: "经济运行分析专题", Property: "period_code", Label: "核定监测报告期", PropertyType: "string", Required: true, StageID: "stage_01", ActivityID: "act_ft1_human", SupplySource: schema.BlueprintSupplyAction, ActionRef: blueprintActionID("futian_economic_monitoring", "stage_01", "act_ft1_human")},
				{ID: "EconomicAnalysisTopic.key_attribution", TargetKind: "property", Entity: "EconomicAnalysisTopic", EntityLabel: "经济运行分析专题", Property: "key_attribution", Label: "核定核心波动归因", PropertyType: "string", Required: true, StageID: "stage_02", ActivityID: "act_ft2_human", SupplySource: schema.BlueprintSupplyDoc, DocMaterialCode: "M81", SlotBound: true, AdjudicatorRole: "经济监测专员"},
				{ID: "material:M81", TargetKind: "material", Entity: "EconomicAnalysisTopic", Label: "历年统计内参原件", MaterialCode: "M81", StageID: "stage_02", SupplySource: schema.BlueprintSupplyDoc, SlotBound: true},
			},
		}
	}

	// Default repo solution pack mapping (e.g. huasheng-enterprise-operating-analysis)
	scSummary := strings.Join(scenarios, "、")
	bpID := safeIdentifier(strings.ReplaceAll(id, "-", "_"), "repo_solution_pack")
	return schema.BlueprintDef{
		ID:                  bpID,
		Name:                nonempty(name, id) + "方案",
		Description:         nonempty(summary, scSummary),
		SolutionRef:         id,
		SolutionVersion:     nonempty(version, "0.1.0"),
		SourceDocName:       fmt.Sprintf("solutions/%s/solution.yaml", id),
		SourceProse:         "1. 经营分析经理录入战略赛道与重点交付项目台账；2. 经营取证助手解析财报与项目交付证据起草回款风险待核实单，经营分析经理裁决收入确认与回款风险等级；3. 经营决策委员会复核岗异人审定经营改进动作并封签跟踪。",
		ConcurrencyQuestion: "同一经营周期内是否按不同重点交付项目/战略赛道分别立项跟踪经营改进事项？",
		AnchorMode:          schema.BlueprintAnchorMatter,
		TrackedEntity:       "OperatingReviewCase",
		TrackedEntityLabel:  "经营复盘与改进事项",
		SubjectEntity:       "DeliveryProject",
		SubjectEntityLabel:  "重点交付项目",
		Entities: []schema.BlueprintEntitySpec{
			{Key: "OperatingReviewCase", Label: "经营复盘与改进事项", PrimaryKey: "review_id", PrimaryDisplay: "name", Role: "tracked"},
			{Key: "DeliveryProject", Label: "重点交付项目", PrimaryKey: "project_id", PrimaryDisplay: "name", Role: "subject"},
			{Key: "StrategicTrack", Label: "战略赛道", PrimaryKey: "track_id", PrimaryDisplay: "name", Role: "participant"},
		},
		Relations: []schema.BlueprintRelationSpec{
			{
				Key:          "project_strategic_track",
				Label:        "项目归属战略赛道",
				SourceEntity: "DeliveryProject",
				TargetEntity: "StrategicTrack",
				Cardinality:  "N:1",
				ForwardLabel: "所属战略赛道",
				ReverseLabel: "赛道纳管项目",
				StageID:      "stage_01",
			},
		},
		Materials: []schema.BlueprintMaterialSpec{
			{Code: "M91", Name: "半年度经营分析与回款证据包", Category: "operating_evidence", TargetEntity: "OperatingReviewCase", MaxAgeDays: 180, SlotBound: true, Required: true, StageID: "stage_02"},
		},
		Stages: []schema.BlueprintStageDef{
			{
				ID:    "stage_01",
				Order: 1,
				Name:  "赛道与项目交付底数对账",
				Goal:  "核对重点交付项目合同额、已确认收入及所属战略赛道",
				Activities: []schema.BlueprintActivityDef{
					{
						ID:   "act_hs1_human",
						Lane: schema.BlueprintLaneHuman,
						Kind: schema.BlueprintActHumanEntry,
						Name: "建档核对战略赛道与项目收入底数",
						Role: "经营分析经理",
						CheckItems: []schema.BlueprintElementRef{
							{Entity: "DeliveryProject", EntityLabel: "重点交付项目", Property: "recognized_revenue_fen", Label: "已确认收入金额", PropertyType: "money_fen"},
						},
						Outputs: []schema.BlueprintElementRef{
							{Entity: "OperatingReviewCase", EntityLabel: "经营复盘与改进事项", Property: "review_period", Label: "核定经营复盘期次", PropertyType: "string"},
						},
					},
				},
			},
			{
				ID:    "stage_02",
				Order: 2,
				Name:  "回款风险穿透与改进方案裁决",
				Goal:  "提取经营材料起草待核实单，人工裁决逾期回款风险与行动责任项",
				Activities: []schema.BlueprintActivityDef{
					{
						ID:             "act_hs2_agent",
						Lane:           schema.BlueprintLaneAgent,
						Kind:           schema.BlueprintActAgentExtract,
						Name:           "解析半年度经营材料起草风险待核实单",
						Role:           "经营证据提取助手",
						InputMaterials: []string{"M91"},
						Outputs: []schema.BlueprintElementRef{
							{Kind: "deliverable", Label: "《回款风险待核实单》"},
						},
					},
					{
						ID:   "act_hs2_human",
						Lane: schema.BlueprintLaneHuman,
						Kind: schema.BlueprintActHumanAdjudicate,
						Name: "裁决回款风险等级与改进措施",
						Role: "经营分析经理",
						Outputs: []schema.BlueprintElementRef{
							{Entity: "OperatingReviewCase", EntityLabel: "经营复盘与改进事项", Property: "collection_action_plan", Label: "核定回款催收与改进方案", PropertyType: "string"},
						},
					},
					{
						ID:         "act_hs2_rule",
						Lane:       schema.BlueprintLaneSystem,
						Kind:       schema.BlueprintActSystemRule,
						Name:       "回款改进措施必填守卫",
						Role:       "系统自动托底",
						RuleIntent: "进入经营审定前须明确可考核的回款改进动作",
						RuleExpr:   "collection_action_plan != ''",
					},
				},
			},
			{
				ID:    "stage_03",
				Order: 3,
				Name:  "经营审定门禁与督办封签",
				Goal:  "独立复核岗异人审定经营结论与责任分工后正式下发督办",
				Activities: []schema.BlueprintActivityDef{
					{
						ID:              "act_hs3_gate",
						Lane:            schema.BlueprintLaneHuman,
						Kind:            schema.BlueprintActHumanGate,
						Name:            "经营复盘结论异人审定门禁",
						Role:            "经营审定官",
						MakerActivityID: "act_hs2_human",
						MaxReturns:      2,
					},
					{
						ID:   "act_hs3_seal",
						Lane: schema.BlueprintLaneSystem,
						Kind: schema.BlueprintActSystemSeal,
						Name: "审定后封签并转入经营行动跟踪",
						Role: "系统自动托底",
					},
				},
			},
		},
		Edges: []schema.BlueprintEdgeDef{
			{ID: "e_hs_1", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_hs1_human", ToActivityID: "act_hs2_human"},
			{ID: "e_hs_2", Kind: schema.BlueprintEdgeProposal, FromActivityID: "act_hs2_agent", ToActivityID: "act_hs2_human", Label: "《回款风险待核实单》"},
			{ID: "e_hs_3", Kind: schema.BlueprintEdgeFlow, FromActivityID: "act_hs2_human", ToActivityID: "act_hs3_gate"},
			{ID: "e_hs_4", Kind: schema.BlueprintEdgeReturn, FromActivityID: "act_hs3_gate", ToActivityID: "act_hs2_human", Label: "归因不清退回重核 · 限 2 次", MaxReturns: 2},
		},
		SupplyBindings: []schema.BlueprintSupplyBinding{
			{ID: "DeliveryProject.recognized_revenue_fen", TargetKind: "property", Entity: "DeliveryProject", EntityLabel: "重点交付项目", Property: "recognized_revenue_fen", Label: "已确认收入金额", PropertyType: "money_fen", Required: true, StageID: "stage_01", ActivityID: "act_hs1_human", SupplySource: schema.BlueprintSupplyInput},
			{ID: "OperatingReviewCase.review_period", TargetKind: "property", Entity: "OperatingReviewCase", EntityLabel: "经营复盘与改进事项", Property: "review_period", Label: "核定经营复盘期次", PropertyType: "string", Required: true, StageID: "stage_01", ActivityID: "act_hs1_human", SupplySource: schema.BlueprintSupplyAction, ActionRef: blueprintActionID(bpID, "stage_01", "act_hs1_human")},
			{ID: "OperatingReviewCase.collection_action_plan", TargetKind: "property", Entity: "OperatingReviewCase", EntityLabel: "经营复盘与改进事项", Property: "collection_action_plan", Label: "核定回款催收与改进方案", PropertyType: "string", Required: true, StageID: "stage_02", ActivityID: "act_hs2_human", SupplySource: schema.BlueprintSupplyDoc, DocMaterialCode: "M91", SlotBound: true, AdjudicatorRole: "经营分析经理"},
			{ID: "material:M91", TargetKind: "material", Entity: "OperatingReviewCase", Label: "半年度经营分析与回款证据包", MaterialCode: "M91", StageID: "stage_02", SupplySource: schema.BlueprintSupplyDoc, SlotBound: true},
		},
	}
}

// SolutionPackBundle 单张方案打包导出的可交付 YAML 资产包（对标 Palantir Foundry DevOps / Solution Product）。
type SolutionPackBundle struct {
	APIVersion string `yaml:"api_version" json:"api_version"`
	Kind       string `yaml:"kind" json:"kind"`
	Metadata   struct {
		ID         string `yaml:"id" json:"id"`
		Name       string `yaml:"name" json:"name"`
		Version    string `yaml:"version" json:"version"`
		Domain     string `yaml:"domain" json:"domain"`
		BaseDigest string `yaml:"base_digest" json:"base_digest"`
		Revision   int    `yaml:"revision" json:"revision"`
		ExportedAt string `yaml:"exported_at" json:"exported_at"`
	} `yaml:"metadata" json:"metadata"`
	SolutionViewSpec struct {
		ID            string   `yaml:"id" json:"id"`
		Name          string   `yaml:"name" json:"name"`
		PrimaryObject string   `yaml:"primary_object" json:"primary_object"`
		Stages        []string `yaml:"stages" json:"stages"`
		Actions       []string `yaml:"actions" json:"actions"`
		Status        string   `yaml:"status" json:"status"`
	} `yaml:"scene_view_spec" json:"scene_view_spec"`
	ArchitectureSummary struct {
		ConceptCount      int `yaml:"concept_count" json:"concept_count"`
		ComponentCount    int `yaml:"component_count" json:"component_count"`
		LiveResourceCount int `yaml:"live_resource_count" json:"live_resource_count"`
		InvalidEdgeCount  int `yaml:"invalid_edge_count" json:"invalid_edge_count"`
	} `yaml:"architecture_summary" json:"architecture_summary"`
	OntologySlice struct {
		Entities        map[string]schema.EntityTypeDef `yaml:"entity_types" json:"entity_types"`
		Relations       []schema.RelationDef            `yaml:"relations,omitempty" json:"relations,omitempty"`
		MaterialCatalog []schema.MaterialSpecDef        `yaml:"material_catalog,omitempty" json:"material_catalog,omitempty"`
		SlotProfiles    []schema.SlotProfileDef         `yaml:"slot_profiles,omitempty" json:"slot_profiles,omitempty"`
		Actions         []schema.ActionDef              `yaml:"actions,omitempty" json:"actions,omitempty"`
		Logic           []schema.LogicDef               `yaml:"logic,omitempty" json:"logic,omitempty"`
		Blueprint       schema.BlueprintDef             `yaml:"solution_blueprint" json:"solution_blueprint"`
	} `yaml:"ontology_slice" json:"ontology_slice"`
}

// ExportSolutionPack 导出单张方案的端到端资产包（含该方案按需消费的本体切片、场景工作台声明与架构元数据）。
func (s *Service) ExportSolutionPack(ctx context.Context, tenant, org, blueprintID, expectedBase string, expectedRev int) ([]byte, string, error) {
	d, err := s.load(ctx, tenant)
	if err != nil {
		return nil, "", err
	}
	if expectedBase != "" && d.base != expectedBase {
		return nil, "", ErrConflict
	}
	if expectedRev >= 0 && d.revision != expectedRev {
		return nil, "", ErrConflict
	}
	doc := s.designDocumentForScope(ctx, d, tenant, org)
	var target *BlueprintView
	for i := range doc.Blueprints {
		if doc.Blueprints[i].ID == blueprintID {
			target = &doc.Blueprints[i]
			break
		}
	}
	if target == nil {
		return nil, "", fmt.Errorf("%w: 未找到方案 %s", ErrNotFound, blueprintID)
	}

	bundle := SolutionPackBundle{
		APIVersion: "cognitive.io/v1alpha1",
		Kind:       "SolutionPack",
	}
	bundle.Metadata.ID = target.ID
	bundle.Metadata.Name = target.Name
	bundle.Metadata.Version = nonempty(target.SolutionVersion, nonempty(d.model.Version, "0.1.0"))
	bundle.Metadata.Domain = d.model.Domain
	bundle.Metadata.BaseDigest = d.base
	bundle.Metadata.Revision = d.revision
	bundle.Metadata.ExportedAt = time.Now().UTC().Format(time.RFC3339)

	if len(target.CompiledSceneViews) > 0 {
		sv := target.CompiledSceneViews[0]
		bundle.SolutionViewSpec.ID = sv.ID
		bundle.SolutionViewSpec.Name = sv.Name
		bundle.SolutionViewSpec.PrimaryObject = sv.Entity
		bundle.SolutionViewSpec.Stages = sv.StageNames
		bundle.SolutionViewSpec.Actions = sv.ActionIDs
		bundle.SolutionViewSpec.Status = sv.Status
	}
	bundle.ArchitectureSummary.ConceptCount = target.ArchGraph.ConceptCount
	bundle.ArchitectureSummary.ComponentCount = target.ArchGraph.ComponentCount
	bundle.ArchitectureSummary.LiveResourceCount = target.ArchGraph.LiveResourceCount
	bundle.ArchitectureSummary.InvalidEdgeCount = target.ArchGraph.InvalidEdgeCount

	bundle.OntologySlice.Entities = map[string]schema.EntityTypeDef{}
	for _, ce := range target.CompiledEntities {
		if et, ok := d.model.EntityTypes[ce.Key]; ok {
			bundle.OntologySlice.Entities[ce.Key] = et
		}
	}
	for _, cr := range target.CompiledRelations {
		if idx, _ := findRelation(d.model, cr.Key); idx >= 0 {
			bundle.OntologySlice.Relations = append(bundle.OntologySlice.Relations, d.model.Relations[idx])
		}
	}
	matCodes := map[string]bool{}
	for _, cm := range target.CompiledMaterials {
		matCodes[cm.Code] = true
	}
	for _, m := range d.model.MaterialCatalog {
		if matCodes[m.Code] {
			bundle.OntologySlice.MaterialCatalog = append(bundle.OntologySlice.MaterialCatalog, m)
		}
	}
	for _, sp := range d.model.SlotProfiles {
		if strings.HasPrefix(sp.ID, "slot_"+safeIdentifier(target.ID, "bp")+"_") {
			bundle.OntologySlice.SlotProfiles = append(bundle.OntologySlice.SlotProfiles, sp)
		}
	}
	actKeys := map[string]bool{}
	for _, ca := range target.CompiledActions {
		actKeys[ca.Key] = true
	}
	for _, a := range d.model.Actions {
		if actKeys[a.ID] {
			bundle.OntologySlice.Actions = append(bundle.OntologySlice.Actions, a)
		}
	}
	ruleIDs := map[string]bool{}
	for _, cr := range target.CompiledRules {
		ruleIDs[cr.ID] = true
	}
	for _, l := range d.model.Logic {
		if ruleIDs[l.ID] {
			bundle.OntologySlice.Logic = append(bundle.OntologySlice.Logic, l)
		}
	}
	bundle.OntologySlice.Blueprint = target.BlueprintDef

	raw, err := yaml.Marshal(bundle)
	if err != nil {
		return nil, "", fmt.Errorf("encode solution pack: %w", err)
	}
	filename := fmt.Sprintf("solution-pack-%s.yaml", safeIdentifier(target.ID, "solution"))
	return raw, filename, nil
}
