package entityworkbench

import (
	"context"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// EntitySummaryResponse C-02 节点摘要卡片响应。
type EntitySummaryResponse struct {
	EntityType   string              `json:"entity_type"`
	DisplayName  string              `json:"display_name"`
	Domain       string              `json:"domain"`
	Health       string              `json:"health"`
	Counts       EntitySummaryCounts `json:"counts"`
	TopRelations []SummaryRelation   `json:"top_relations"`
	Gaps         []SummaryGap        `json:"gaps"`
}

// EntitySummaryCounts 摘要计数。
type EntitySummaryCounts struct {
	Cognitions int `json:"cognitions"`
	Logics     int `json:"logics"`
	Actions    int `json:"actions"`
	Relations  int `json:"relations"`
	Instances  int `json:"instances"`
}

// SummaryRelation 摘要关系（最多 5 条）。
type SummaryRelation struct {
	Direction    string `json:"direction"`
	TargetEntity string `json:"target_entity"`
	Name         string `json:"name"`
}

// SummaryGap 摘要缺口。
type SummaryGap struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// GetEntitySummary C-02: 节点摘要卡片（轻量，供图谱点击弹出）。
func (s *EntityWorkbenchService) GetEntitySummary(ctx context.Context, entityType string) (*EntitySummaryResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("entity_workbench: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("entity_workbench: entity_type %q not found", entityType)
	}

	// counts
	logicCount := 0
	for _, l := range model.Logic {
		if l.AppliesTo == entityType {
			logicCount++
		}
	}
	actionCount := 0
	for _, a := range model.Actions {
		if a.TargetEntity == entityType {
			actionCount++
		}
	}
	relationCount := countRelationsForEntity(model.Relations, entityType)
	instanceCount := s.countInstances(ctx, entityType)

	// health
	bindings, _ := s.store.ListMappings(ctx, entityType)
	healthPct, healthStatus := deriveWorkbenchHealth(et, bindings)
	_ = healthPct

	// top relations (max 5)
	topRels := make([]SummaryRelation, 0, 5)
	for _, r := range model.Relations {
		if len(topRels) >= 5 {
			break
		}
		if r.SourceEntity == entityType {
			topRels = append(topRels, SummaryRelation{
				Direction:    "outgoing",
				TargetEntity: r.TargetEntity,
				Name:         firstNonEmpty(r.Alias, r.Type),
			})
		} else if r.TargetEntity == entityType {
			topRels = append(topRels, SummaryRelation{
				Direction:    "incoming",
				TargetEntity: r.SourceEntity,
				Name:         firstNonEmpty(r.Alias, r.Type),
			})
		}
	}

	// gaps
	coveredBy := buildCoveredByMap(bindings)
	for _, bs := range et.BoundMappings {
		for _, target := range bs.FieldMap {
			coveredBy[target] = append(coveredBy[target], bs.Key)
		}
	}
	gaps := make([]SummaryGap, 0)
	for pname, prop := range et.Properties {
		if prop.Supply.Kind == schema.SupplySourced && len(coveredBy[pname]) == 0 {
			gaps = append(gaps, SummaryGap{
				Type:    "source_missing",
				Message: pname + " 无数据源映射",
			})
		}
	}

	return &EntitySummaryResponse{
		EntityType:  entityType,
		DisplayName: firstNonEmpty(et.Alias, entityType),
		Domain:      firstNonEmpty(et.CognitiveDomain, "_unspecified"),
		Health:      healthStatus,
		Counts: EntitySummaryCounts{
			Cognitions: len(et.Properties),
			Logics:     logicCount,
			Actions:    actionCount,
			Relations:  relationCount,
			Instances:  instanceCount,
		},
		TopRelations: topRels,
		Gaps:         gaps,
	}, nil
}
