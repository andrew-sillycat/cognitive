package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/trace"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

type capabilityInsight struct {
	ID            string                  `json:"id"`
	Title         string                  `json:"title"`
	Scenario      string                  `json:"scenario"`
	Summary       string                  `json:"summary"`
	DataSupport   capabilityDataSupport   `json:"dataSupport"`
	LogicSupport  capabilityLogicSupport  `json:"logicSupport"`
	ActionSupport capabilityActionSupport `json:"actionSupport"`
	EvidenceIDs   []string                `json:"evidenceIds"`
	SignalIDs     []string                `json:"signalIds"`
	GapIDs        []string                `json:"gapIds"`
	SourceNodeIDs []string                `json:"sourceNodeIds"`
	UpdatedAt     time.Time               `json:"updatedAt"`
}

type capabilityDataSupport struct {
	OntologyVersion string         `json:"ontologyVersion"`
	EntityTypes     []string       `json:"entityTypes"`
	Properties      []string       `json:"properties"`
	QualityDist     map[string]int `json:"qualityDist"`
}

type capabilityLogicSupport struct {
	IntentMethods []string `json:"intentMethods"`
	ModelIDs      []string `json:"modelIds"`
	Rules         []string `json:"rules"`
}

type capabilityActionSupport struct {
	Skills []string `json:"skills"`
	Tools  []string `json:"tools"`
	SOPs   []string `json:"sops"`
}

func (a *app) buildCapabilityInsights() []capabilityInsight {
	graph := trace.BuildCognitiveGraph(a.cognitiveGraphInput())
	traces := a.tracer.List()
	changes := a.ontTrace.List()
	entities, _ := a.store.Query(context.Background(), registry.EntityFilter{})

	entityTypes := sortedEntityTypes(a.model.EntityTypes)
	if len(entityTypes) == 0 {
		return nil
	}

	var out []capabilityInsight
	for _, entityType := range entityTypes {
		relatedTraces := tracesForEntityType(traces, entityType)
		if len(relatedTraces) == 0 {
			continue
		}
		properties := propertiesForEntityType(a.model.EntityTypes[entityType].Properties)
		qualityDist := qualityDistForEntityType(entities, entityType)
		modelIDs := modelIDsForEntityType(a, entities, entityType)
		traceIDs := traceIDs(relatedTraces)
		gapIDs := gapIDsForTraces(relatedTraces)
		changeIDs := changeIDsForEntityType(changes, entityType)
		updatedAt := latestTraceTime(relatedTraces)
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}

		out = append(out, capabilityInsight{
			ID:       "capability-insight:" + strings.ToLower(entityType),
			Title:    capabilityTitle(entityType),
			Scenario: capabilityScenario(entityType),
			Summary:  capabilitySummary(entityType, len(relatedTraces), qualityDist, len(gapIDs)),
			DataSupport: capabilityDataSupport{
				OntologyVersion: graph.Stats.CurrentVersion,
				EntityTypes:     []string{entityType},
				Properties:      properties,
				QualityDist:     qualityDist,
			},
			LogicSupport: capabilityLogicSupport{
				IntentMethods: intentMethods(relatedTraces),
				ModelIDs:      modelIDs,
				Rules:         []string{"only_verified_entities", "filter_rejected_entities", "provenance_required"},
			},
			ActionSupport: capabilityActionSupport{
				Skills: []string{strings.ToLower(entityType) + "_qa_skill"},
				Tools:  []string{"query_entities", "get_provenance"},
				SOPs:   []string{"识别意图", "命中本体", "查询实体", "过滤质量状态", "组装回答", "展示证据"},
			},
			EvidenceIDs:   append(traceIDs, changeIDs...),
			SignalIDs:     traceIDs,
			GapIDs:        gapIDs,
			SourceNodeIDs: sourceNodeIDs(entityType, properties, traceIDs, changeIDs),
			UpdatedAt:     updatedAt,
		})
	}
	return out
}

func sortedEntityTypes(entityTypes map[string]schema.EntityTypeDef) []string {
	names := make([]string, 0, len(entityTypes))
	for name := range entityTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func tracesForEntityType(traces []trace.FullQueryTrace, entityType string) []trace.FullQueryTrace {
	var out []trace.FullQueryTrace
	for _, t := range traces {
		if traceTouchesEntityType(t, entityType) {
			out = append(out, t)
		}
	}
	return out
}

func traceTouchesEntityType(t trace.FullQueryTrace, entityType string) bool {
	for _, entity := range t.Intent.Entities {
		if entity.Type == entityType {
			return true
		}
	}
	for _, step := range t.Plan.Steps {
		if step.EntityType == entityType {
			return true
		}
	}
	for _, result := range t.Results {
		if result.EntityType == entityType {
			return true
		}
	}
	return false
}

func propertiesForEntityType(properties map[string]schema.PropertyDef) []string {
	out := make([]string, 0, len(properties))
	for name := range properties {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func qualityDistForEntityType(entities []*registry.Entity, entityType string) map[string]int {
	dist := map[string]int{}
	for _, entity := range entities {
		if entity != nil && entity.EntityType == entityType {
			dist[string(entity.QualityState)]++
		}
	}
	return dist
}

func modelIDsForEntityType(a *app, entities []*registry.Entity, entityType string) []string {
	seen := map[string]bool{}
	for _, entity := range entities {
		if entity == nil || entity.EntityType != entityType {
			continue
		}
		provs, _ := a.prov.GetByEntity(context.Background(), entity.ID)
		for _, prov := range provs {
			if prov != nil && prov.Derivation.ModelID != "" {
				seen[prov.Derivation.ModelID] = true
			}
		}
	}
	return sortedKeys(seen)
}

func traceIDs(traces []trace.FullQueryTrace) []string {
	ids := make([]string, 0, len(traces))
	for _, t := range traces {
		ids = append(ids, t.ID)
	}
	sort.Strings(ids)
	return ids
}

func gapIDsForTraces(traces []trace.FullQueryTrace) []string {
	seen := map[string]bool{}
	for _, t := range traces {
		for _, insight := range t.Insights {
			if insight.Level == trace.InsightWarning || insight.Level == trace.InsightError {
				seen["gap:"+t.ID+":"+insight.Category] = true
			}
		}
	}
	return sortedKeys(seen)
}

func changeIDsForEntityType(changes []trace.OntologyChange, entityType string) []string {
	var out []string
	for _, change := range changes {
		if change.EntityType == entityType {
			out = append(out, change.ID)
		}
	}
	sort.Strings(out)
	return out
}

func latestTraceTime(traces []trace.FullQueryTrace) time.Time {
	var latest time.Time
	for _, t := range traces {
		if t.Timestamp.After(latest) {
			latest = t.Timestamp
		}
	}
	return latest
}

func intentMethods(traces []trace.FullQueryTrace) []string {
	seen := map[string]bool{}
	for _, t := range traces {
		if t.Intent.Method != "" {
			seen[t.Intent.Method] = true
		}
	}
	return sortedKeys(seen)
}

func sourceNodeIDs(entityType string, properties, traceIDs, changeIDs []string) []string {
	seen := map[string]bool{"ontology:" + entityType: true}
	for _, property := range properties {
		seen["property:"+entityType+"."+property] = true
	}
	for _, traceID := range traceIDs {
		seen["question:"+traceID] = true
	}
	for _, changeID := range changeIDs {
		seen["change:"+changeID] = true
	}
	return sortedKeys(seen)
}

func capabilityTitle(entityType string) string {
	switch entityType {
	case "VehicleRecall":
		return "车辆召回问答能力洞察"
	case "VehicleTrim":
		return "车型配置查询能力洞察"
	case "Dealer":
		return "经销商信息查询能力洞察"
	default:
		return entityType + " 业务能力洞察"
	}
}

func capabilityScenario(entityType string) string {
	switch entityType {
	case "VehicleRecall":
		return "售后风险监控"
	case "VehicleTrim":
		return "车型知识查询"
	case "Dealer":
		return "渠道信息查询"
	default:
		return "业务知识查询"
	}
}

func capabilitySummary(entityType string, queryCount int, qualityDist map[string]int, gapCount int) string {
	verified := qualityDist[string(registry.QualityVerified)]
	return fmt.Sprintf("当前系统围绕 %s 已沉淀 %d 条历史问题、%d 条 verified 数据，发现 %d 个需要关注的能力缺口。", entityType, queryCount, verified, gapCount)
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
