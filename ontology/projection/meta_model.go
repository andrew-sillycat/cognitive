package projection

import (
	"sort"

	"dintal.io/ontology/schema"
)

// MetaModelSummary 元模型概览 — 用于列表展示
type MetaModelSummary struct {
	Name          string                   `json:"name"`
	Alias         string                   `json:"alias"`
	Description   string                   `json:"description"`
	Category      schema.MetaModelCategory `json:"category"`
	FieldCount    int                      `json:"field_count"`
	RefCount      int                      `json:"ref_count"`
	InstanceCount int                      `json:"instance_count"` // 当前本体中该元模型的实例数
	HasLifecycle  bool                     `json:"has_lifecycle"`
}

// MetaModelDetailView 元模型详情视图 — 包含字段、引用、约束、实例统计
type MetaModelDetailView struct {
	schema.MetaModelDef
	InstanceCount int            `json:"instance_count"`
	Topology      []MetaRefEdge  `json:"topology"` // 引用拓扑中的出边 + 入边
	Statistics    MetaModelStats `json:"statistics"`
}

// MetaRefEdge 元模型引用拓扑中的一条边
type MetaRefEdge struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Field       string `json:"field"`
	Cardinality string `json:"cardinality"`
	Direction   string `json:"direction"` // "outgoing" | "incoming"
}

// MetaModelStats 当前本体中该元模型的统计信息
type MetaModelStats struct {
	Total      int            `json:"total"`
	ByDomain   map[string]int `json:"by_domain,omitempty"`   // entity_type 按 cognitive_domain 分布
	ByType     map[string]int `json:"by_type,omitempty"`     // logic 按 logic_type 分布
	ByCategory map[string]int `json:"by_category,omitempty"` // 通用分类计数
}

// MetaModelTopology 完整的元模型引用拓扑图
type MetaModelTopology struct {
	Nodes []MetaModelSummary `json:"nodes"`
	Edges []MetaRefEdge      `json:"edges"`
}

// ListMetaModels 返回所有元模型的概览列表
func (p *Projector) ListMetaModels() []MetaModelSummary {
	registry := schema.MetaModelRegistry
	summaries := make([]MetaModelSummary, 0, len(registry))

	for _, def := range registry {
		summaries = append(summaries, MetaModelSummary{
			Name:          def.Name,
			Alias:         def.Alias,
			Description:   def.Description,
			Category:      def.Category,
			FieldCount:    len(def.Fields),
			RefCount:      len(def.References),
			InstanceCount: p.countInstances(def.Name),
			HasLifecycle:  def.Lifecycle != nil,
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Category != summaries[j].Category {
			return summaries[i].Category < summaries[j].Category
		}
		return summaries[i].Name < summaries[j].Name
	})
	return summaries
}

// GetMetaModelDetail 返回单个元模型的详情视图
func (p *Projector) GetMetaModelDetail(name string) *MetaModelDetailView {
	def, ok := schema.MetaModelRegistry[name]
	if !ok {
		return nil
	}

	view := &MetaModelDetailView{
		MetaModelDef:  def,
		InstanceCount: p.countInstances(name),
		Topology:      p.buildTopologyEdges(name),
		Statistics:    p.buildStats(name),
	}
	return view
}

// GetMetaModelTopology 返回完整的元模型引用拓扑图
func (p *Projector) GetMetaModelTopology() *MetaModelTopology {
	summaries := p.ListMetaModels()
	edges := make([]MetaRefEdge, 0)

	for _, def := range schema.MetaModelRegistry {
		for _, ref := range def.References {
			edges = append(edges, MetaRefEdge{
				From:        def.Name,
				To:          ref.Target,
				Field:       ref.Field,
				Cardinality: ref.Cardinality,
				Direction:   "outgoing",
			})
		}
	}

	return &MetaModelTopology{
		Nodes: summaries,
		Edges: edges,
	}
}

// countInstances 统计当前本体中某元模型的实例数
func (p *Projector) countInstances(metaModelName string) int {
	if p.ontology == nil {
		return 0
	}
	switch metaModelName {
	case "entity_type":
		return len(p.ontology.EntityTypes)
	case "operational_spec":
		if _, ok := p.ontology.EffectiveOperationalSpec(); ok {
			return 4 // DDCase, DocumentArtifact, IssueAlert, ChangeProposal 四大标准作业对象
		}
		return 0
	case "struct_type":
		seen := make(map[string]struct{})
		for k := range schema.BuiltinStructTypes() {
			seen[k] = struct{}{}
		}
		for k := range p.ontology.StructTypes {
			seen[k] = struct{}{}
		}
		return len(seen)
	case "material_spec":
		return len(p.ontology.MaterialCatalog)
	case "slot_profile":
		return len(p.ontology.SlotProfiles)
	case "relation":
		return len(p.ontology.Relations)
	case "logic":
		return len(p.ontology.Logic)
	case "policy":
		return len(p.ontology.PolicyPacks)
	case "action":
		return len(p.ontology.Actions)
	case "event_type":
		return len(p.ontology.EventTypes)
	case "interface":
		return len(p.ontology.Interfaces)
	case "hypothesis":
		return len(p.ontology.Hypotheses)
	case "model_version":
		return len(p.ontology.ModelVersions)
	case "journey":
		return len(p.ontology.Journeys)
	case "orchestration":
		return len(p.ontology.Orchestrations)
	case "function":
		return len(p.ontology.Functions)
	case "evidence_type":
		return len(p.ontology.EvidenceTypes)
	case "analysis_spec":
		return len(p.ontology.AnalysisSpecs)
	case "metric_spec":
		return len(p.ontology.MetricSpecs)
	case "analysis_method_spec":
		return len(p.ontology.AnalysisMethods)
	case "report_section_spec":
		return len(p.ontology.ReportSections)
	case "report_template_spec":
		return len(p.ontology.ReportTemplates)
	case "workflow":
		return len(p.ontology.Workflows)
	case "resource_binding":
		return len(p.ontology.ResourceBindings)
	case "harness_binding":
		return len(p.ontology.HarnessBindings)
	case "delivery_manifest":
		return len(p.ontology.DeliveryManifests)
	case "storage_binding":
		return len(p.ontology.StorageBindings)
	case "business_resource":
		return len(p.ontology.BusinessResources)
	case "evidence_node":
		return len(p.ontology.EvidenceNodes)
	case "source_mapping":
		count := 0
		for _, et := range p.ontology.EntityTypes {
			count += len(et.BoundMappings)
		}
		return count
	case "affordance":
		count := 0
		for _, et := range p.ontology.EntityTypes {
			count += len(et.Affordances)
		}
		return count
	case "feature", "property":
		count := 0
		for _, et := range p.ontology.EntityTypes {
			count += countEntityFeatures(et)
		}
		return count
	default:
		return 0
	}
}

func countEntityFeatures(entity schema.EntityTypeDef) int {
	names := make(map[string]struct{}, len(entity.Properties)+len(entity.Features))
	for name := range entity.Properties {
		names[name] = struct{}{}
	}
	for name := range entity.Features {
		names[name] = struct{}{}
	}
	return len(names)
}

// buildTopologyEdges 构建某元模型在拓扑中的所有边（出边 + 入边）
func (p *Projector) buildTopologyEdges(name string) []MetaRefEdge {
	edges := make([]MetaRefEdge, 0)

	// 出边：本模型引用其他模型
	if def, ok := schema.MetaModelRegistry[name]; ok {
		for _, ref := range def.References {
			edges = append(edges, MetaRefEdge{
				From:        name,
				To:          ref.Target,
				Field:       ref.Field,
				Cardinality: ref.Cardinality,
				Direction:   "outgoing",
			})
		}
	}

	// 入边：其他模型引用本模型
	for otherName, def := range schema.MetaModelRegistry {
		if otherName == name {
			continue
		}
		for _, ref := range def.References {
			if ref.Target == name {
				edges = append(edges, MetaRefEdge{
					From:        otherName,
					To:          name,
					Field:       ref.Field,
					Cardinality: ref.Cardinality,
					Direction:   "incoming",
				})
			}
		}
	}

	return edges
}

// buildStats 构建元模型实例的统计信息
func (p *Projector) buildStats(name string) MetaModelStats {
	stats := MetaModelStats{
		Total: p.countInstances(name),
	}
	if p.ontology == nil {
		return stats
	}

	switch name {
	case "entity_type":
		stats.ByDomain = make(map[string]int)
		for _, et := range p.ontology.EntityTypes {
			domain := et.CognitiveDomain
			if domain == "" {
				domain = "(unassigned)"
			}
			stats.ByDomain[domain]++
		}
	case "logic":
		stats.ByType = make(map[string]int)
		for _, l := range p.ontology.Logic {
			stats.ByType[l.LogicType]++
		}
	case "action":
		stats.ByCategory = make(map[string]int)
		for _, a := range p.ontology.Actions {
			owner := a.SkillRef.RuntimeOwner
			if owner == "" {
				owner = "(unassigned)"
			}
			stats.ByCategory[owner]++
		}
	case "source_mapping":
		stats.ByCategory = make(map[string]int)
		for etName, et := range p.ontology.EntityTypes {
			for _, sb := range et.BoundMappings {
				binds := sb.BindsEntity
				if binds == "" {
					binds = etName
				}
				stats.ByCategory[binds]++
			}
		}
	case "storage_binding":
		stats.ByCategory = make(map[string]int)
		for _, binding := range p.ontology.StorageBindings {
			connector := binding.ConnectorRef
			if connector == "" {
				connector = "(unassigned)"
			}
			stats.ByCategory[connector]++
		}
	case "business_resource":
		stats.ByCategory = make(map[string]int)
		for _, resource := range p.ontology.BusinessResources {
			stats.ByCategory[resource.Type]++
		}
	}

	return stats
}
