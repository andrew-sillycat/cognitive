package modelcheck

import (
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type blueprintActMeta struct {
	act        schema.BlueprintActivityDef
	stageIndex int
	stageID    string
}

// checkBlueprints 校验业务蓝图的治理红线：
//  1. Agent 泳道物理禁止直写正式账本或挂载终审门禁（仅限 extract_proposal / assist_readonly）；
//  2. 独立复核门禁（gate）仅限人类岗位泳道，且审批角色不得与经办角色同名自审自批（Checker != Maker）；
//  3. 系统底数与规则托底槽（system）无人工调用连线，禁止任何 BlueprintEdgeDef 指向或源自 system 槽；
//  4. 提案交接线（proposal）必须由 Agent 指向人类岗位，门禁退回线（return）必须由后序人类门禁退回前序人类经办且声明 max_returns >= 1。
func checkBlueprints(m *schema.OntologyModel, r *ModelValidationReport) {
	if len(m.Blueprints) == 0 {
		return
	}
	seenBP := make(map[string]struct{}, len(m.Blueprints))
	for bi, bp := range m.Blueprints {
		loc := fmt.Sprintf("blueprints[%d]", bi)
		id := strings.TrimSpace(bp.ID)
		if id == "" {
			r.add(SeverityError, "blueprint.id_missing", loc, "blueprint id is required")
			continue
		}
		loc = "blueprint." + id
		if _, dup := seenBP[id]; dup {
			r.add(SeverityError, "blueprint.id_duplicate", loc, "duplicate blueprint id %q", id)
			continue
		}
		seenBP[id] = struct{}{}
		if strings.TrimSpace(bp.Name) == "" {
			r.add(SeverityError, "blueprint.name_missing", loc, "blueprint %q name is required", id)
		}
		switch bp.AnchorMode {
		case "", schema.BlueprintAnchorMatter, schema.BlueprintAnchorSubject:
		default:
			r.add(SeverityError, "blueprint.anchor_mode_invalid", loc+".anchor_mode",
				"anchor_mode %q must be %q or %q", bp.AnchorMode, schema.BlueprintAnchorMatter, schema.BlueprintAnchorSubject)
		}

		for _, ent := range bp.Entities {
			if schema.IsReservedOperationalTypeName(strings.TrimSpace(ent.Key)) {
				r.add(SeverityError, "blueprint.operational_entity_pollution", loc+".entities",
					"reserved operational object %q cannot be declared as a blueprint domain entity", ent.Key)
			}
		}

		seenStages := make(map[string]struct{}, len(bp.Stages))
		acts := make(map[string]blueprintActMeta)
		var prevHumanMakerRoles []string

		for si, st := range bp.Stages {
			sloc := fmt.Sprintf("%s.stages[%d]", loc, si)
			sid := strings.TrimSpace(st.ID)
			if sid == "" {
				r.add(SeverityError, "blueprint.stage_id_missing", sloc, "stage id is required")
				continue
			}
			sloc = fmt.Sprintf("%s.stage.%s", loc, sid)
			if _, dup := seenStages[sid]; dup {
				r.add(SeverityError, "blueprint.stage_id_duplicate", sloc, "duplicate stage id %q", sid)
				continue
			}
			seenStages[sid] = struct{}{}

			for ai, act := range st.Activities {
				aloc := fmt.Sprintf("%s.activities[%d]", sloc, ai)
				aid := strings.TrimSpace(act.ID)
				if aid == "" {
					r.add(SeverityError, "blueprint.activity_id_missing", aloc, "activity id is required")
					continue
				}
				aloc = fmt.Sprintf("%s.activity.%s", sloc, aid)
				if _, dup := acts[aid]; dup {
					r.add(SeverityError, "blueprint.activity_id_duplicate", aloc, "duplicate activity id %q in blueprint %q", aid, id)
					continue
				}
				acts[aid] = blueprintActMeta{act: act, stageIndex: si, stageID: sid}

				switch act.Lane {
				case schema.BlueprintLaneHuman:
					switch act.Kind {
					case schema.BlueprintActHumanEntry, schema.BlueprintActHumanAdjudicate:
						if role := strings.TrimSpace(act.Role); role != "" {
							prevHumanMakerRoles = append(prevHumanMakerRoles, role)
						}
					case schema.BlueprintActHumanGate:
						checkerRole := strings.TrimSpace(act.Role)
						if act.MakerActivityID != "" {
							makerMeta, ok := acts[act.MakerActivityID]
							if !ok || makerMeta.act.Lane != schema.BlueprintLaneHuman || makerMeta.act.Kind == schema.BlueprintActHumanGate || makerMeta.stageIndex > si {
								r.add(SeverityError, "blueprint.gate_maker_invalid", aloc+".maker_activity_id",
									"review gate %q references invalid or downstream maker_activity_id %q", aid, act.MakerActivityID)
							} else {
								makerRole := strings.TrimSpace(makerMeta.act.Role)
								if checkerRole != "" && makerRole != "" && strings.EqualFold(checkerRole, makerRole) {
									r.add(SeverityError, "blueprint.gate_sod_violation", aloc,
										"review gate %q role %q cannot equal maker activity %q role (Checker != Maker required)",
										aid, checkerRole, act.MakerActivityID)
								}
							}
						}
						if checkerRole != "" {
							for _, mr := range prevHumanMakerRoles {
								if strings.EqualFold(mr, checkerRole) {
									r.add(SeverityError, "blueprint.gate_sod_violation", aloc,
										"review gate %q role %q overlaps upstream human maker role %q; independent checker role is required (Checker != Maker)",
										aid, checkerRole, mr)
									break
								}
							}
						}
					default:
						r.add(SeverityError, "blueprint.human_kind_invalid", aloc+".kind",
							"human lane activity %q has invalid kind %q", aid, act.Kind)
					}
				case schema.BlueprintLaneAgent:
					if act.Kind == schema.BlueprintActHumanGate {
						r.add(SeverityError, "blueprint.gate_non_human", aloc+".kind",
							"review gate %q cannot be assigned to agent lane; final review gates forbid Agent auto-approval", aid)
					} else if act.Kind != schema.BlueprintActAgentExtract && act.Kind != schema.BlueprintActAgentAssist {
						r.add(SeverityError, "blueprint.agent_direct_write_forbidden", aloc+".kind",
							"agent lane activity %q kind %q is forbidden; agent lane may only produce proposals (extract_proposal) or read-only assistance (assist_readonly)",
							aid, act.Kind)
					}
				case schema.BlueprintLaneSystem:
					if act.Kind == schema.BlueprintActHumanGate {
						r.add(SeverityError, "blueprint.gate_non_human", aloc+".kind",
							"review gate %q cannot be placed in system tray", aid)
					} else if act.Kind != schema.BlueprintActSystemSync && act.Kind != schema.BlueprintActSystemRule && act.Kind != schema.BlueprintActSystemSeal {
						r.add(SeverityError, "blueprint.system_kind_invalid", aloc+".kind",
							"system foundation tray item %q has invalid kind %q", aid, act.Kind)
					}
				default:
					r.add(SeverityError, "blueprint.lane_invalid", aloc+".lane",
						"activity %q lane %q must be human, agent or system", aid, act.Lane)
				}
			}
		}

		seenEdges := make(map[string]struct{}, len(bp.Edges))
		for ei, edge := range bp.Edges {
			eloc := fmt.Sprintf("%s.edges[%d]", loc, ei)
			eid := strings.TrimSpace(edge.ID)
			if eid != "" {
				eloc = fmt.Sprintf("%s.edge.%s", loc, eid)
				if _, dup := seenEdges[eid]; dup {
					r.add(SeverityError, "blueprint.edge_id_duplicate", eloc, "duplicate edge id %q", eid)
					continue
				}
				seenEdges[eid] = struct{}{}
			}
			fromMeta, fromOK := acts[edge.FromActivityID]
			toMeta, toOK := acts[edge.ToActivityID]
			if !fromOK {
				r.add(SeverityError, "blueprint.edge_from_dangling", eloc+".from_activity_id",
					"edge %q references unknown from_activity_id %q", eid, edge.FromActivityID)
				continue
			}
			if !toOK {
				r.add(SeverityError, "blueprint.edge_to_dangling", eloc+".to_activity_id",
					"edge %q references unknown to_activity_id %q", eid, edge.ToActivityID)
				continue
			}
			if fromMeta.act.Lane == schema.BlueprintLaneSystem || toMeta.act.Lane == schema.BlueprintLaneSystem {
				r.add(SeverityError, "blueprint.edge_system_tray_forbidden", eloc,
					"system foundation tray items execute automatically and cannot connect governance flow wires (%s -> %s)",
					edge.FromActivityID, edge.ToActivityID)
				continue
			}
			switch edge.Kind {
			case schema.BlueprintEdgeFlow:
			case schema.BlueprintEdgeProposal:
				if fromMeta.act.Lane != schema.BlueprintLaneAgent || toMeta.act.Lane != schema.BlueprintLaneHuman {
					r.add(SeverityError, "blueprint.proposal_edge_invalid", eloc,
						"proposal handoff edge must connect an agent activity to a human adjudication activity (%s -> %s)",
						edge.FromActivityID, edge.ToActivityID)
				}
			case schema.BlueprintEdgeBranch:
				if strings.TrimSpace(edge.Condition) == "" && strings.TrimSpace(edge.Label) == "" {
					r.add(SeverityWarning, "blueprint.branch_condition_missing", eloc,
						"conditional branch edge %q should declare a business condition", eid)
				}
			case schema.BlueprintEdgeReturn:
				if fromMeta.act.Lane != schema.BlueprintLaneHuman || fromMeta.act.Kind != schema.BlueprintActHumanGate {
					r.add(SeverityError, "blueprint.return_edge_invalid", eloc,
						"return edge %q must originate from a human review gate activity", eid)
				}
				if toMeta.act.Lane != schema.BlueprintLaneHuman || toMeta.act.Kind == schema.BlueprintActHumanGate || toMeta.stageIndex >= fromMeta.stageIndex {
					r.add(SeverityError, "blueprint.return_edge_invalid", eloc,
						"return edge %q must return to an earlier stage's human maker activity", eid)
				}
				maxRet := edge.MaxReturns
				if maxRet == 0 {
					maxRet = fromMeta.act.MaxReturns
				}
				if maxRet <= 0 {
					r.add(SeverityError, "blueprint.return_max_missing", eloc+".max_returns",
						"return edge %q must specify max_returns >= 1 to prevent unbounded loops", eid)
				}
			default:
				r.add(SeverityError, "blueprint.edge_kind_invalid", eloc+".kind",
					"edge kind %q must be flow, proposal, branch or return", edge.Kind)
			}
		}

		checkSolutionArchGraph(loc, bp, r)
	}
}

func validSolutionNodeCategory(cat string) bool {
	switch cat {
	case schema.SolutionNodeCatDataset,
		schema.SolutionNodeCatMaterial,
		schema.SolutionNodeCatObject,
		schema.SolutionNodeCatLink,
		schema.SolutionNodeCatFunctionRule,
		schema.SolutionNodeCatAgent,
		schema.SolutionNodeCatSceneView,
		schema.SolutionNodeCatAction,
		schema.SolutionNodeCatUserGroup,
		schema.SolutionNodeCatExternal:
		return true
	default:
		return false
	}
}

// ValidateSolutionArchEdge 校验 Solution Designer 全栈资源装配图的连线架构合法性（对标 Palantir Edge Validity）。
// 当 conceptual 为 true 时视为纯概念示意图放行；否则拦截绕过本体、绕过受控 Action 或 Agent 直写等平台非法拓扑。
func ValidateSolutionArchEdge(fromCat, toCat string, conceptual bool) (bool, string) {
	if conceptual || fromCat == "" || toCat == "" {
		return true, ""
	}
	switch fromCat {
	case schema.SolutionNodeCatUserGroup:
		switch toCat {
		case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial, schema.SolutionNodeCatObject, schema.SolutionNodeCatLink:
			return false, "业务角色组不能绕过可执行场景工作台（SceneView）或受控动作（Action）直接读写底表或本体对象"
		}
	case schema.SolutionNodeCatAgent:
		switch toCat {
		case schema.SolutionNodeCatAction, schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial, schema.SolutionNodeCatObject:
			return false, "AIP 智能体禁止直接触发落账 Action 或直写正式对象与底表，须通过《待核实单》交由场景工作台中的人类岗位裁决"
		}
	case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial:
		switch toCat {
		case schema.SolutionNodeCatSceneView, schema.SolutionNodeCatAction, schema.SolutionNodeCatUserGroup:
			return false, "底层数据集与作业原件不能绕过本体层（Object / Link）直接驱动场景工作台或受控动作"
		}
	case schema.SolutionNodeCatAction:
		switch toCat {
		case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial:
			return false, "受控业务动作作用于本体对象状态与事实账本，禁止反向直写上游原始同步数据源"
		}
	case schema.SolutionNodeCatSceneView:
		switch toCat {
		case schema.SolutionNodeCatDataset, schema.SolutionNodeCatMaterial:
			return false, "可执行场景工作台（SceneView）只能消费已发布本体对象与受控 Action，禁止直连物理底表"
		}
	}
	return true, ""
}

func checkSolutionArchGraph(loc string, bp schema.BlueprintDef, r *ModelValidationReport) {
	nodeCats := make(map[string]string, len(bp.ArchNodes))
	for ni, n := range bp.ArchNodes {
		nloc := fmt.Sprintf("%s.arch_nodes[%d]", loc, ni)
		nid := strings.TrimSpace(n.ID)
		if nid == "" {
			r.add(SeverityError, "solution.arch_node_id_missing", nloc, "solution architecture node id is required")
			continue
		}
		nloc = fmt.Sprintf("%s.arch_node.%s", loc, nid)
		if _, dup := nodeCats[nid]; dup {
			r.add(SeverityError, "solution.arch_node_id_duplicate", nloc, "duplicate solution architecture node id %q", nid)
			continue
		}
		switch n.Tier {
		case schema.SolutionNodeTierConcept, schema.SolutionNodeTierComponent, schema.SolutionNodeTierResource:
		default:
			r.add(SeverityError, "solution.arch_node_tier_invalid", nloc+".tier",
				"architecture node %q tier %q must be concept, component or resource", nid, n.Tier)
		}
		if !validSolutionNodeCategory(n.Category) {
			r.add(SeverityError, "solution.arch_node_category_invalid", nloc+".category",
				"architecture node %q has unsupported category %q", nid, n.Category)
		}
		if strings.TrimSpace(n.Label) == "" {
			r.add(SeverityError, "solution.arch_node_label_missing", nloc+".label",
				"architecture node %q label is required", nid)
		}
		if n.AIDraft && !n.Verified {
			r.add(SeverityWarning, "solution.arch_node_ai_unverified", nloc,
				"AI generated architecture node %q (%s) is marked pending human verification", nid, n.Label)
		}
		nodeCats[nid] = n.Category
	}

	seenArchEdges := make(map[string]struct{}, len(bp.ArchEdges))
	for ei, edge := range bp.ArchEdges {
		eloc := fmt.Sprintf("%s.arch_edges[%d]", loc, ei)
		eid := strings.TrimSpace(edge.ID)
		if eid != "" {
			eloc = fmt.Sprintf("%s.arch_edge.%s", loc, eid)
			if _, dup := seenArchEdges[eid]; dup {
				r.add(SeverityError, "solution.arch_edge_id_duplicate", eloc, "duplicate architecture edge id %q", eid)
				continue
			}
			seenArchEdges[eid] = struct{}{}
		}
		fromID := strings.TrimSpace(edge.FromNodeID)
		toID := strings.TrimSpace(edge.ToNodeID)
		if fromID == "" || toID == "" {
			r.add(SeverityError, "solution.arch_edge_endpoint_missing", eloc, "architecture edge endpoints are required")
			continue
		}
		if fromID == toID {
			r.add(SeverityError, "solution.arch_edge_self_loop", eloc, "architecture edge %q cannot connect node %q to itself", eid, fromID)
			continue
		}
		if ok, reason := ValidateSolutionArchEdge(nodeCats[fromID], nodeCats[toID], edge.Conceptual); !ok {
			r.add(SeverityWarning, "solution.arch_edge_invalid", eloc, "%s (%s -> %s)", reason, fromID, toID)
		}
	}
}
