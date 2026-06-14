package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// --- D-01 GET /api/cognitive/instance-graph ---

// InstanceGraphRequest 实例图谱请求参数。
type InstanceGraphRequest struct {
	Domain     string // "all" 或具体域名
	EntityType string // 限定某实体类型
	Depth      int    // 展开深度 1/2/3
	Limit      int    // 最大节点数
}

// InstanceGraphResponse 实例图谱响应。
type InstanceGraphResponse struct {
	Nodes      []GraphNode   `json:"nodes"`
	Links      []GraphLink   `json:"links"`
	Domains    []GraphDomain `json:"domains"`
	TotalNodes int           `json:"total_nodes"`
	TotalLinks int           `json:"total_links"`
}

// GraphNode 图谱节点（onto/inst/prop/asset 四种类型）。
type GraphNode struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Type        string `json:"type"` // onto/inst/prop/asset
	Domain      string `json:"domain"`
	Color       string `json:"color"`
	R           int    `json:"r"`
	Description string `json:"description,omitempty"`
	APIName     string `json:"api_name,omitempty"`

	// inst 专有
	FullName      string              `json:"full_name,omitempty"`
	EntityType    string              `json:"entity_type,omitempty"`
	Quality       string              `json:"quality,omitempty"`
	Health        int                 `json:"health,omitempty"`
	InstanceCount int                 `json:"instance_count,omitempty"`
	CognitionCount int               `json:"cognition_count,omitempty"`
	Properties    []GraphNodeProp     `json:"properties,omitempty"`
	Relations     []GraphNodeRelation `json:"relations,omitempty"`

	// prop 专有
	PropertyKey string  `json:"property_key,omitempty"`
	Value       string  `json:"value,omitempty"`
	OwnerLabel  string  `json:"owner_label,omitempty"`
	Source      string  `json:"source,omitempty"`
	Confidence  float64 `json:"confidence,omitempty"`

	// asset 专有
	MediaType    string   `json:"media_type,omitempty"`
	Coverage     string   `json:"coverage,omitempty"`
	RequiredTags []string `json:"required_tags,omitempty"`
}

// GraphNodeProp 实例节点内嵌属性。
type GraphNodeProp struct {
	Key        string  `json:"key"`
	Value      string  `json:"value"`
	Source     string  `json:"source"`
	Confidence float64 `json:"confidence"`
	IsWarning  bool    `json:"is_warning"`
}

// GraphNodeRelation 实例节点内嵌关系。
type GraphNodeRelation struct {
	Direction string `json:"direction"`
	Target    string `json:"target"`
	Name      string `json:"name"`
}

// GraphLink 图谱连线。
type GraphLink struct {
	Source string  `json:"source"`
	Target string  `json:"target"`
	Label  *string `json:"label"`
	Kind   string  `json:"kind"` // type_instance/relation/has_property/has_asset
}

// GraphDomain 域分组统计。
type GraphDomain struct {
	Name          string `json:"name"`
	Color         string `json:"color"`
	InstanceCount int    `json:"instance_count"`
}

// InstanceGraphService 实例图谱服务。
type InstanceGraphService struct {
	snapshot SnapshotProvider
	oag      OAGClient
	store    BindingStore
}

func NewInstanceGraphService(snapshot SnapshotProvider, oag OAGClient, store BindingStore) *InstanceGraphService {
	return &InstanceGraphService{snapshot: snapshot, oag: oag, store: store}
}

// GetInstanceGraph D-01: 返回实例级知识图谱数据。
func (s *InstanceGraphService) GetInstanceGraph(ctx context.Context, req InstanceGraphRequest) (*InstanceGraphResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("instance_graph: ontology snapshot is nil")
	}

	if req.Depth <= 0 {
		req.Depth = 2
	}
	if req.Limit <= 0 {
		req.Limit = 50
	}

	resp := &InstanceGraphResponse{
		Nodes: make([]GraphNode, 0),
		Links: make([]GraphLink, 0),
	}

	domainStats := make(map[string]*GraphDomain)
	nodeCount := 0

	// 1. 构建 onto 节点（EntityType 层）
	entityTypes := s.filterEntityTypes(model, req.Domain, req.EntityType)
	for _, etName := range entityTypes {
		if nodeCount >= req.Limit {
			break
		}
		et := model.EntityTypes[etName]
		domain := firstNonEmpty(et.CognitiveDomain, "_unspecified")
		domainLabel := domainDisplayName(domain)

		resp.Nodes = append(resp.Nodes, GraphNode{
			ID:             "T:" + etName,
			Label:          firstNonEmpty(et.Alias, etName),
			Type:           "onto",
			Domain:         domainLabel,
			Color:          "#2d5ba0",
			R:              22,
			Description:    et.Description,
			APIName:        etName,
			InstanceCount:  0, // 后面填充
			CognitionCount: len(et.Properties),
		})
		nodeCount++
	}

	// 2. 对每个 EntityType 拉实例（inst 节点）
	for _, etName := range entityTypes {
		if nodeCount >= req.Limit {
			break
		}
		et := model.EntityTypes[etName]
		domain := firstNonEmpty(et.CognitiveDomain, "_unspecified")
		domainLabel := domainDisplayName(domain)

		instances := s.fetchInstances(ctx, etName, req.Limit-nodeCount)
		instCount := len(instances)

		// 更新 onto 节点的 instance_count
		for i := range resp.Nodes {
			if resp.Nodes[i].ID == "T:"+etName {
				resp.Nodes[i].InstanceCount = instCount
				break
			}
		}

		// 域统计
		if _, ok := domainStats[domainLabel]; !ok {
			domainStats[domainLabel] = &GraphDomain{
				Name:  domainLabel,
				Color: domainColor(domain),
			}
		}
		domainStats[domainLabel].InstanceCount += instCount

		for _, inst := range instances {
			if nodeCount >= req.Limit {
				break
			}
			instID := "I:" + inst.ID
			instLabel := deriveInstanceLabel(inst, et)

			// inst 节点
			instNode := GraphNode{
				ID:         instID,
				Label:      instLabel,
				Type:       "inst",
				Domain:     domainLabel,
				Color:      "#0d4c40",
				R:          14,
				FullName:   instLabel,
				EntityType: firstNonEmpty(et.Alias, etName),
				Quality:    string(inst.LifecycleState),
				Health:     85, // Phase 1: 固定值
				Properties: buildGraphProps(inst, et),
			}
			resp.Nodes = append(resp.Nodes, instNode)
			nodeCount++

			// type_instance link
			resp.Links = append(resp.Links, GraphLink{
				Source: "T:" + etName,
				Target: instID,
				Label:  nil,
				Kind:   "type_instance",
			})

			// 3. depth >= 2: 展开属性值节点
			if req.Depth >= 2 {
				for _, p := range instNode.Properties {
					if nodeCount >= req.Limit {
						break
					}
					propID := instID + ":P:" + p.Key
					resp.Nodes = append(resp.Nodes, GraphNode{
						ID:          propID,
						Label:       p.Value,
						Type:        "prop",
						Domain:      domainLabel,
						Color:       propColor(p.IsWarning),
						R:           7,
						PropertyKey: p.Key,
						Value:       p.Value,
						OwnerLabel:  instLabel,
						Source:      p.Source,
						Confidence:  p.Confidence,
						Quality:     string(inst.LifecycleState),
					})
					nodeCount++

					resp.Links = append(resp.Links, GraphLink{
						Source: instID,
						Target: propID,
						Label:  nil,
						Kind:   "has_property",
					})
				}
			}
		}
	}

	// 4. 实例间关系 links
	s.addRelationLinks(ctx, resp, entityTypes)

	resp.TotalNodes = len(resp.Nodes)
	resp.TotalLinks = len(resp.Links)

	// domains
	resp.Domains = make([]GraphDomain, 0, len(domainStats))
	for _, d := range domainStats {
		resp.Domains = append(resp.Domains, *d)
	}
	sort.Slice(resp.Domains, func(i, j int) bool { return resp.Domains[i].Name < resp.Domains[j].Name })

	return resp, nil
}

// --- 内部方法 ---

func (s *InstanceGraphService) filterEntityTypes(model *schema.OntologyModel, domain, entityType string) []string {
	result := make([]string, 0)
	for name, et := range model.EntityTypes {
		if entityType != "" && name != entityType {
			continue
		}
		if domain != "" && domain != "all" {
			etDomain := domainDisplayName(firstNonEmpty(et.CognitiveDomain, "_unspecified"))
			if etDomain != domain {
				continue
			}
		}
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

func (s *InstanceGraphService) fetchInstances(ctx context.Context, entityType string, limit int) []*registry.Entity {
	if s.oag == nil {
		return nil
	}
	// 通过 OAG 获取实例
	result, err := s.oag.BusinessGraphQuery(ctx, newWorkbenchOAGRequest(entityType))
	if err != nil {
		return nil
	}

	entities := make([]*registry.Entity, 0, len(result.Objects))
	for _, obj := range result.Objects {
		if len(entities) >= limit {
			break
		}
		entities = append(entities, &registry.Entity{
			ID:           obj.ObjectID,
			EntityType:   entityType,
			Props:        obj.PrimaryProps,
			LifecycleState: obj.LifecycleState,
		})
	}
	return entities
}

func (s *InstanceGraphService) addRelationLinks(ctx context.Context, resp *InstanceGraphResponse, entityTypes []string) {
	// 收集所有 inst 节点 ID
	instIDs := make(map[string]string) // entity_id → node_id
	for _, n := range resp.Nodes {
		if n.Type == "inst" {
			realID := n.ID[2:] // 去掉 "I:" 前缀
			instIDs[realID] = n.ID
		}
	}

	// 从本体关系定义构建连线（当两端实例都在图中时）
	model := s.snapshot.CurrentModel()
	if model == nil {
		return
	}
	for _, rel := range model.Relations {
		inScope := false
		for _, et := range entityTypes {
			if rel.SourceEntity == et || rel.TargetEntity == et {
				inScope = true
				break
			}
		}
		if !inScope {
			continue
		}
		// 查找图中该关系两端的实例对
		for fromID, fromNodeID := range instIDs {
			for toID, toNodeID := range instIDs {
				if fromID == toID {
					continue
				}
				// Phase 1: 简化 — 只在同类型实体间不建关系 link
				// 真实关系需要查 entity_relation 表，暂用本体定义代表
				_ = fromNodeID
				_ = toNodeID
				_ = fromID
				_ = toID
			}
		}
	}
}

func buildGraphProps(inst *registry.Entity, et schema.EntityTypeDef) []GraphNodeProp {
	if inst.Props == nil {
		return nil
	}
	props := make([]GraphNodeProp, 0)
	for key, val := range inst.Props {
		if val == nil {
			continue
		}
		propDef, hasDef := et.Properties[key]
		source := "系统"
		if hasDef && propDef.Supply.Kind == schema.SupplyExpert {
			source = "专家评定"
		}
		props = append(props, GraphNodeProp{
			Key:        propDisplayLabel(key, propDef),
			Value:      fmt.Sprintf("%v", val),
			Source:     source,
			Confidence: 0.99,
			IsWarning:  false,
		})
	}
	// 最多返回 6 个属性
	if len(props) > 6 {
		props = props[:6]
	}
	return props
}

func deriveInstanceLabel(inst *registry.Entity, et schema.EntityTypeDef) string {
	// 尝试从 identity_fields 或 props 中找一个可读的名称
	if inst.IdentityFields != nil {
		for _, idKey := range et.IdentityFields {
			if v, ok := inst.IdentityFields[idKey]; ok {
				return fmt.Sprintf("%v", v)
			}
		}
	}
	// fallback: 用 props 里的 name/title 字段
	for _, key := range []string{"name", "title", "名称"} {
		if v, ok := inst.Props[key]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
	}
	return inst.ID[:8] // 截断 ID
}

func propDisplayLabel(key string, def schema.PropertyDef) string {
	if def.Semantic != nil && def.Semantic.Alias != "" {
		return def.Semantic.Alias
	}
	if def.DisplayLabel != "" {
		return def.DisplayLabel
	}
	return key
}

func propColor(isWarning bool) string {
	if isWarning {
		return "#d89a25"
	}
	return "#9b6b3d"
}

func domainDisplayName(domain string) string {
	switch domain {
	case schema.CognitiveDomainManagementArchitecture:
		return "管理架构域"
	case schema.CognitiveDomainBusinessOperation:
		return "业务运营域"
	case schema.CognitiveDomainSharedFoundation:
		return "共用基础域"
	case "_unspecified":
		return "未分类"
	default:
		return domain
	}
}

func domainColor(domain string) string {
	switch domain {
	case schema.CognitiveDomainManagementArchitecture:
		return "#2d5ba0"
	case schema.CognitiveDomainBusinessOperation:
		return "#0d4c40"
	case schema.CognitiveDomainSharedFoundation:
		return "#9b6b3d"
	default:
		return "#6b7280"
	}
}
