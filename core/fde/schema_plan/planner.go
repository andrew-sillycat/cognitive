package schema_plan

import (
	"fmt"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// OntologyAccessor 本体元数据只读访问
type OntologyAccessor interface {
	GetEntityType(name string) *schema.EntityTypeDef
}

// ConnectorMatcher 连接器匹配接口
type ConnectorMatcher interface {
	Match(dataSource string, entityType string) (profileID string, found bool)
}

// SchemaPlanner 根据 AddPropertyRequest 生成 SchemaPlan
type SchemaPlanner struct {
	ontology  OntologyAccessor
	connector ConnectorMatcher
}

func NewSchemaPlanner(ontology OntologyAccessor, connector ConnectorMatcher) *SchemaPlanner {
	return &SchemaPlanner{ontology: ontology, connector: connector}
}

// Plan 生成执行计划
func (p *SchemaPlanner) Plan(req *AddPropertyRequest) (*SchemaPlan, error) {
	et := p.ontology.GetEntityType(req.EntityType)
	if et == nil {
		return nil, fmt.Errorf("entity type %q not found", req.EntityType)
	}
	if _, exists := et.Properties[req.PropertyName]; exists {
		return nil, fmt.Errorf("property %q already exists on %s", req.PropertyName, req.EntityType)
	}

	propType := req.PropertyType
	if propType == "" {
		propType = inferType(req.PropertyName)
	}

	storage := req.Storage
	if storage == "" {
		storage = inferStorage(propType)
	}
	needVector := storage == "ragflow"
	cron := parseCron(req.Schedule)

	connectorID := ""
	connectorAction := "新建"
	if p.connector != nil {
		if id, found := p.connector.Match(req.DataSource, req.EntityType); found {
			connectorID = id
			connectorAction = "复用"
		}
	}

	plan := &SchemaPlan{
		ID:          fmt.Sprintf("plan-%d", time.Now().UnixMilli()),
		Description: fmt.Sprintf("在 %s 上增加 %s 属性，来源 %s", req.EntityType, req.PropertyName, req.DataSource),
		Status:      PlanDraft,
		Request:     req,
		CreatedAt:   time.Now(),
		Steps: []PlanStep{
			{Order: 1, Category: "ontology", Title: "本体变更",
				Detail: map[string]any{"entity_type": req.EntityType, "property": req.PropertyName, "type": propType, "plasticity": "firm"}},
			{Order: 2, Category: "connector", Title: "连接器配置",
				Detail: map[string]any{"action": connectorAction, "profile_id": connectorID, "data_source": req.DataSource, "field_mapping": req.PropertyName}},
			{Order: 3, Category: "routing", Title: "数据路由",
				Detail: map[string]any{"storage": storage, "vectorize": needVector}},
			{Order: 4, Category: "schedule", Title: "调度配置",
				Detail: map[string]any{"cron": cron, "first_run": "immediate"}},
			{Order: 5, Category: "review", Title: "审核提交",
				Detail: map[string]any{"type": "ontology_evolution", "role": "DataArchitect", "sla_hours": 4}},
		},
	}
	return plan, nil
}

func inferType(name string) string {
	suffixes := map[string]string{
		"count": "integer", "num": "integer", "amount": "integer", "qty": "integer",
		"price": "float", "rate": "float", "ratio": "float",
		"name": "string", "desc": "string", "title": "string",
		"list": "list", "tags": "list", "options": "list",
	}
	lower := strings.ToLower(name)
	for suffix, typ := range suffixes {
		if strings.HasSuffix(lower, suffix) || strings.Contains(lower, suffix) {
			return typ
		}
	}
	return "string"
}

func inferStorage(propType string) string {
	switch propType {
	case "integer", "float":
		return "registry"
	case "text", "document", "html":
		return "ragflow"
	default:
		return "registry"
	}
}

func parseCron(schedule string) string {
	switch {
	case strings.Contains(schedule, "24小时") || strings.Contains(schedule, "每天"):
		return "0 3 * * *"
	case strings.Contains(schedule, "12小时"):
		return "0 3,15 * * *"
	case strings.Contains(schedule, "6小时"):
		return "0 */6 * * *"
	case strings.Contains(schedule, "1小时") || strings.Contains(schedule, "每小时"):
		return "0 * * * *"
	default:
		return "0 3 * * *"
	}
}
