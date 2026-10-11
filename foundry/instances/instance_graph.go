package instances

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/entityworkbench"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/oag"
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
	Relation   string // "all" 或具体关系类型
}

// InstanceGraphResponse 实例图谱响应。
type InstanceGraphResponse struct {
	Nodes             []GraphNode      `json:"nodes"`
	Links             []GraphLink      `json:"links"`
	Domains           []GraphDomain    `json:"domains"`
	RelationFilters   []RelationFilter `json:"relation_filters"`
	Truncated         bool             `json:"truncated"`
	Limit             int              `json:"limit"`
	TotalNodes        int              `json:"total_nodes"`
	TotalLinks        int              `json:"total_links"`
	HiddenNodesByType map[string]int   `json:"hidden_nodes_by_type"`
}

// RelationFilter 可用关系筛选项。
type RelationFilter struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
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
	InstanceID     string              `json:"instance_id,omitempty"`
	EntityTypeKey  string              `json:"entity_type_key,omitempty"`
	FullName       string              `json:"full_name,omitempty"`
	EntityType     string              `json:"entity_type,omitempty"`
	Quality        string              `json:"quality,omitempty"`
	Health         int                 `json:"health,omitempty"`
	InstanceCount  int                 `json:"instance_count,omitempty"`
	CognitionCount int                 `json:"cognition_count,omitempty"`
	Properties     []GraphNodeProp     `json:"properties,omitempty"`
	Relations      []GraphNodeRelation `json:"relations,omitempty"`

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
	snapshot snapshot.Provider
	oag      foundryoag.Client
	store    datasupply.MappingStore
}

func NewInstanceGraphService(snapshot snapshot.Provider, oag foundryoag.Client, store datasupply.MappingStore) *InstanceGraphService {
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
	if req.Relation == "" {
		req.Relation = "all"
	}

	resp := &InstanceGraphResponse{
		Nodes:             make([]GraphNode, 0),
		Links:             make([]GraphLink, 0),
		Limit:             req.Limit,
		HiddenNodesByType: map[string]int{},
	}

	domainStats := make(map[string]*GraphDomain)
	visibleNodeIDs := make(map[string]struct{})
	allInstanceIDs := make([]string, 0)
	instanceNodeIDs := make(map[string]string)
	instanceTypeKeys := make(map[string]string)
	addNode := func(node GraphNode) bool {
		resp.TotalNodes++
		if len(resp.Nodes) >= req.Limit {
			resp.Truncated = true
			resp.HiddenNodesByType[node.Type]++
			return false
		}
		resp.Nodes = append(resp.Nodes, node)
		visibleNodeIDs[node.ID] = struct{}{}
		return true
	}
	addLink := func(link GraphLink) {
		resp.TotalLinks++
		if _, ok := visibleNodeIDs[link.Source]; !ok {
			return
		}
		if _, ok := visibleNodeIDs[link.Target]; !ok {
			return
		}
		resp.Links = append(resp.Links, link)
	}

	// 1. 构建 onto 节点（EntityType 层）
	entityTypes := s.filterEntityTypes(model, req.Domain, req.EntityType)
	for _, etName := range entityTypes {
		et := model.EntityTypes[etName]
		domain := firstNonEmpty(et.CognitiveDomain, "_unspecified")
		domainLabel := model.DomainLabel(domain)

		addNode(GraphNode{
			ID:             "T:" + etName,
			Label:          firstNonEmpty(et.Alias, etName),
			Type:           "onto",
			Domain:         domainLabel,
			Color:          "",
			R:              22,
			Description:    et.Description,
			APIName:        etName,
			InstanceCount:  0, // 后面填充
			CognitionCount: len(et.Properties),
		})
	}

	// 2. 对每个 EntityType 拉实例（inst 节点）
	for _, etName := range entityTypes {
		et := model.EntityTypes[etName]
		domain := firstNonEmpty(et.CognitiveDomain, "_unspecified")
		domainLabel := model.DomainLabel(domain)

		instances := s.fetchInstances(ctx, etName, req.Limit)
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
				Color: "",
			}
		}
		domainStats[domainLabel].InstanceCount += instCount

		for _, inst := range instances {
			instID := "I:" + inst.ID
			instLabel := deriveInstanceLabel(inst, et)
			allInstanceIDs = append(allInstanceIDs, inst.ID)
			instanceNodeIDs[inst.ID] = instID
			instanceTypeKeys[inst.ID] = etName

			// inst 节点
			instNode := GraphNode{
				ID:            instID,
				Label:         instLabel,
				Type:          "inst",
				Domain:        domainLabel,
				Color:         "",
				R:             14,
				InstanceID:    inst.ID,
				EntityTypeKey: etName,
				FullName:      instLabel,
				EntityType:    firstNonEmpty(et.Alias, etName),
				Quality:       string(inst.LifecycleState),
				Health:        85, // Phase 1: 固定值
				Properties:    buildGraphProps(inst, et),
			}
			visibleInst := addNode(instNode)

			// type_instance link
			addLink(GraphLink{
				Source: "T:" + etName,
				Target: instID,
				Label:  nil,
				Kind:   "type_instance",
			})

			// 3. depth >= 2: 展开属性值节点
			if visibleInst && req.Depth >= 2 {
				for _, p := range instNode.Properties {
					propID := instID + ":P:" + p.Key
					addNode(GraphNode{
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

					addLink(GraphLink{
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
	relations := s.fetchRelations(ctx, allInstanceIDs, "all", req.Limit*2)
	resp.RelationFilters = buildRelationFilters(model, relations, entityTypes)
	for _, rel := range relations {
		if !relationMatches(req.Relation, rel.RelationType) {
			continue
		}
		fromNodeID, hasFrom := instanceNodeIDs[rel.FromObjectID]
		toNodeID, hasTo := instanceNodeIDs[rel.ToObjectID]
		if !hasFrom || !hasTo {
			continue
		}
		if !relationInEntityScope(model, rel.RelationType, entityTypes, instanceTypeKeys[rel.FromObjectID], instanceTypeKeys[rel.ToObjectID]) {
			continue
		}
		label := relationLabel(model, rel.RelationType)
		addLink(GraphLink{
			Source: fromNodeID,
			Target: toNodeID,
			Label:  &label,
			Kind:   "relation",
		})
	}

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
			etDomain := model.DomainLabel(firstNonEmpty(et.CognitiveDomain, "_unspecified"))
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
	result, err := s.oag.BusinessGraphQuery(ctx, entityworkbench.NewWorkbenchOAGRequest(entityType))
	if err != nil {
		return nil
	}

	entities := make([]*registry.Entity, 0, len(result.Objects))
	for _, obj := range result.Objects {
		if len(entities) >= limit {
			break
		}
		entities = append(entities, &registry.Entity{
			ID:             obj.ObjectID,
			EntityType:     entityType,
			Props:          obj.PrimaryProps,
			LifecycleState: obj.LifecycleState,
		})
	}
	return entities
}

func (s *InstanceGraphService) fetchRelations(ctx context.Context, instanceIDs []string, relation string, limit int) []oag.BusinessRelationView {
	if s.oag == nil || len(instanceIDs) == 0 {
		return nil
	}
	if limit <= 0 {
		limit = 100
	}
	seen := make(map[string]struct{})
	relations := make([]oag.BusinessRelationView, 0)
	for _, instanceID := range instanceIDs {
		req := oag.QueryRequest{
			QueryType: oag.QueryNeighborhood,
			Target:    oag.Target{ObjectIDs: []string{instanceID}},
			Constraints: oag.Constraints{
				PermissionScope: oag.ScopeAgentDefault,
				LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
				Limit:           limit,
			},
		}
		if relation != "" && relation != "all" {
			req.Target.RelationTypes = []string{relation}
		}
		result, err := s.oag.BusinessGraphQuery(ctx, req)
		if err != nil {
			continue
		}
		for _, rel := range result.Relations {
			key := rel.RelationID
			if key == "" {
				key = rel.RelationType + "\x00" + rel.FromObjectID + "\x00" + rel.ToObjectID
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			relations = append(relations, rel)
		}
	}
	return relations
}

func buildRelationFilters(model *schema.OntologyModel, relations []oag.BusinessRelationView, entityTypes []string) []RelationFilter {
	counts := map[string]int{"all": 0}
	labels := map[string]string{"all": "全部关系"}
	inScope := make(map[string]struct{}, len(entityTypes))
	for _, et := range entityTypes {
		inScope[et] = struct{}{}
	}
	for _, rel := range model.Relations {
		if _, ok := inScope[rel.SourceEntity]; !ok {
			if _, ok := inScope[rel.TargetEntity]; !ok {
				continue
			}
		}
		labels[rel.Type] = firstNonEmpty(rel.Alias, rel.Type)
		if _, ok := counts[rel.Type]; !ok {
			counts[rel.Type] = 0
		}
	}
	for _, rel := range relations {
		if rel.RelationType == "" {
			continue
		}
		counts["all"]++
		counts[rel.RelationType]++
		if _, ok := labels[rel.RelationType]; !ok {
			labels[rel.RelationType] = rel.RelationType
		}
	}
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i] == "all" {
			return true
		}
		if keys[j] == "all" {
			return false
		}
		return keys[i] < keys[j]
	})
	filters := make([]RelationFilter, 0, len(keys))
	for _, key := range keys {
		filters = append(filters, RelationFilter{Key: key, Label: labels[key], Count: counts[key]})
	}
	return filters
}

func relationMatches(filter, relationType string) bool {
	return filter == "" || filter == "all" || filter == relationType
}

func relationInEntityScope(model *schema.OntologyModel, relationType string, entityTypes []string, fromType string, toType string) bool {
	if relationType == "" {
		return false
	}
	inScope := make(map[string]struct{}, len(entityTypes))
	for _, et := range entityTypes {
		inScope[et] = struct{}{}
	}
	for _, rel := range model.Relations {
		if rel.Type != relationType {
			continue
		}
		if rel.SourceEntity != "" && rel.SourceEntity != fromType {
			continue
		}
		if rel.TargetEntity != "" && rel.TargetEntity != toType {
			continue
		}
		_, sourceOK := inScope[rel.SourceEntity]
		_, targetOK := inScope[rel.TargetEntity]
		return sourceOK || targetOK
	}
	_, sourceOK := inScope[fromType]
	_, targetOK := inScope[toType]
	return sourceOK || targetOK
}

func relationLabel(model *schema.OntologyModel, relationType string) string {
	for _, rel := range model.Relations {
		if rel.Type == relationType {
			return firstNonEmpty(rel.Alias, rel.Type)
		}
	}
	return relationType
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
	if len(inst.ID) <= 8 {
		return inst.ID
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
	// 颜色由前端决定，后端不提供色值
	return ""
}

func domainDisplayName(domain string) string {
	// 不再硬编码——调用方应使用 model.DomainLabel(key)。
	// 此函数仅作 fallback，当 model 不可用时使用。
	if domain == "" || domain == "_unspecified" {
		return "未分类"
	}
	return domain
}

func domainColor(domain string) string {
	// 颜色由前端决定，后端不再提供硬编码色值。
	return ""
}
