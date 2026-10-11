package entityworkbench

import (
	"context"
	"fmt"
	"strings"
)

// --- B-03 POST /entity-types 创建实体 ---

// CreateEntityTypeRequest B-03 一次性创建实体的完整请求体。
type CreateEntityTypeRequest struct {
	Name           string               `json:"name"`
	Alias          string               `json:"alias"`
	Synonyms       []string             `json:"synonyms,omitempty"`
	Domain         string               `json:"domain"`
	Description    string               `json:"description"`
	IdentityField  IdentityFieldDef     `json:"identity_field"`
	SourceMappings []SourceMappingInput `json:"source_mappings"`
	AssetBindings  []AssetBindingInput  `json:"asset_bindings,omitempty"`
	Cognitions     []CognitionInput     `json:"cognitions"`
	// Object-shell fields are the current authoring contract. The legacy fields
	// above remain accepted so existing model-authoring clients do not break.
	Key            string               `json:"key,omitempty"`
	Label          string               `json:"label,omitempty"`
	LifecycleState string               `json:"lifecycle_state,omitempty"`
	PrimaryKey     *ObjectPrimaryKeyDef `json:"primary_key,omitempty"`
}

// ObjectPrimaryKeyDef is the minimal identity contract collected on the
// object-creation page. Source identity mappings are intentionally deferred to
// the entity workbench.
type ObjectPrimaryKeyDef struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Synonyms    []string `json:"synonyms,omitempty"`
}

// IdentityFieldDef 主键字段定义。
type IdentityFieldDef struct {
	SourceKey string `json:"source_key"`
	FieldName string `json:"field_name"`
	Type      string `json:"type"`
	GovKey    string `json:"gov_key"`
	GovAlias  string `json:"gov_alias"`
}

// SourceMappingInput 数据源绑定输入。
type SourceMappingInput struct {
	SourceKey      string         `json:"source_key"`
	IsPrimary      bool           `json:"is_primary"`
	IdentityMap    IdentityMapDef `json:"identity_map"`
	SelectedFields []string       `json:"selected_fields"`
	Schedule       ScheduleDef    `json:"schedule"`
}

// IdentityMapDef 身份映射定义。
type IdentityMapDef struct {
	SourceField string `json:"source_field"`
	MatchMode   string `json:"match_mode"`
}

// ScheduleDef 调度定义。
type ScheduleDef struct {
	Mode        string `json:"mode"`
	Interval    string `json:"interval,omitempty"`
	Concurrency int    `json:"concurrency,omitempty"`
}

// AssetBindingInput 文件资产绑定输入。
type AssetBindingInput struct {
	MediaType     string              `json:"media_type"`
	SubProperties []AssetSubPropInput `json:"sub_properties"`
	Schedule      ScheduleDef         `json:"schedule"`
}

// AssetSubPropInput 资产子属性输入。
type AssetSubPropInput struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// CognitionInput 认知定义输入。
type CognitionInput struct {
	SourceKey   *string `json:"source_key"`
	SourceField *string `json:"source_field"`
	GovKey      string  `json:"gov_key"`
	GovAlias    string  `json:"gov_alias"`
	Description string  `json:"description"`
	AIUsage     string  `json:"ai_usage"`
	Type        string  `json:"type"`
	Level       string  `json:"level"`
	SupplyKind  string  `json:"supply_kind"`
}

// CreateEntityTypeResponse B-03 响应。
type CreateEntityTypeResponse struct {
	EntityType string `json:"entity_type"`
	Key        string `json:"key,omitempty"`
	Status     string `json:"status"`
	ApprovalID string `json:"approval_id"`
}

// EntityTypeProposal 实体类型提案（完整定义，待 DA 审批）。
type EntityTypeProposal struct {
	Request CreateEntityTypeRequest
}

// EntityTypeProposalStore 实体类型提案持久化接口。
type EntityTypeProposalStore interface {
	CreateProposal(ctx context.Context, p *EntityTypeProposal) (approvalID string, err error)
}

// CreateEntityType B-03: 一次性创建实体定义，进入 DA 审批队列。
func (s *EntityWorkbenchService) CreateEntityType(ctx context.Context, req CreateEntityTypeRequest) (*CreateEntityTypeResponse, error) {
	normalizeObjectShellRequest(&req)
	// 基本校验
	if req.Name == "" {
		return nil, &ValidationError{Field: "name", Message: "name is required"}
	}
	if req.IdentityField.GovKey == "" {
		return nil, &ValidationError{Field: "identity_field.gov_key", Message: "identity field gov_key is required"}
	}
	if req.IdentityField.Type != "int" && req.IdentityField.Type != "string" {
		return nil, &ValidationError{Field: "identity_field.type", Message: "identity field type must be int or string"}
	}

	// 检查是否已存在
	model := s.snapshot.CurrentModel()
	if model != nil {
		if _, exists := model.EntityTypes[req.Name]; exists {
			return nil, &ValidationError{Field: "name", Message: fmt.Sprintf("entity_type %q already exists", req.Name)}
		}
	}

	// 校验认知
	for i, c := range req.Cognitions {
		if c.GovKey == "" {
			return nil, &ValidationError{
				Field:   fmt.Sprintf("cognitions[%d].gov_key", i),
				Message: "gov_key is required",
			}
		}
	}

	// Legacy authoring required a source mapping at creation time. The current
	// object shell deliberately defers federated bindings to the workbench.
	if !isObjectShellRequest(req) && len(req.SourceMappings) == 0 {
		return nil, &ValidationError{Field: "source_mappings", Message: "at least one source binding is required"}
	}

	// 提交到审批队列
	if s.entityTypeProposals == nil {
		return nil, fmt.Errorf("entity_workbench: entity type proposal store not configured")
	}
	approvalID, err := s.entityTypeProposals.CreateProposal(ctx, &EntityTypeProposal{Request: req})
	if err != nil {
		return nil, err
	}

	return &CreateEntityTypeResponse{
		EntityType: req.Name,
		Key:        req.Name,
		Status:     "pending_approval",
		ApprovalID: approvalID,
	}, nil
}

// --- B-04 POST /entity-types/{type}/validate ---

// ValidateEntityTypeResponse B-04 响应。
type ValidateEntityTypeResponse struct {
	Valid    bool     `json:"valid"`
	Warnings []string `json:"warnings"`
	Errors   []string `json:"errors"`
}

// ValidateEntityType B-04: 校验实体定义（不提交，只验证）。
func (s *EntityWorkbenchService) ValidateEntityType(ctx context.Context, req CreateEntityTypeRequest) (*ValidateEntityTypeResponse, error) {
	normalizeObjectShellRequest(&req)
	var warnings []string
	var errors []string

	// 名称校验
	if req.Name == "" {
		errors = append(errors, "name is required")
	}

	// 主键类型校验
	if req.IdentityField.Type != "int" && req.IdentityField.Type != "string" {
		errors = append(errors, "identity_field 类型必须为 int 或 string")
	}

	// 数据源绑定校验
	if !isObjectShellRequest(req) && len(req.SourceMappings) == 0 {
		errors = append(errors, "至少需要一个数据源绑定")
	}

	// 检查重名
	model := s.snapshot.CurrentModel()
	if model != nil {
		if _, exists := model.EntityTypes[req.Name]; exists {
			errors = append(errors, fmt.Sprintf("entity_type %q 已存在", req.Name))
		}
	}

	// 认知校验
	govKeys := make(map[string]bool)
	for _, c := range req.Cognitions {
		if c.GovKey == "" {
			errors = append(errors, "cognition 的 gov_key 不能为空")
			continue
		}
		if govKeys[c.GovKey] {
			errors = append(errors, fmt.Sprintf("gov_key %q 重复", c.GovKey))
		}
		govKeys[c.GovKey] = true

		// 无数据源映射的认知标记为 gap 警告
		if c.SourceKey == nil && c.SupplyKind != "declared" {
			warnings = append(warnings, fmt.Sprintf("%s 无数据源映射，将标记为 gap", c.GovKey))
		}
	}

	return &ValidateEntityTypeResponse{
		Valid:    len(errors) == 0,
		Warnings: warnings,
		Errors:   errors,
	}, nil
}

func isObjectShellRequest(req CreateEntityTypeRequest) bool {
	return req.Key != "" || req.Label != "" || req.PrimaryKey != nil || req.LifecycleState != ""
}

// normalizeObjectShellRequest maps the current object-shell vocabulary onto
// the legacy proposal shape. It is intentionally deterministic and does not
// invent a source binding or any feature beyond the declared primary key.
func normalizeObjectShellRequest(req *CreateEntityTypeRequest) {
	if req == nil {
		return
	}
	req.Synonyms = dedupeNonEmpty(req.Synonyms)
	if req.Name == "" {
		req.Name = strings.TrimSpace(req.Key)
	}
	if req.Alias == "" {
		req.Alias = strings.TrimSpace(req.Label)
	}
	if req.PrimaryKey != nil && req.IdentityField.GovKey == "" {
		pk := req.PrimaryKey
		pk.Synonyms = dedupeNonEmpty(pk.Synonyms)
		req.IdentityField = IdentityFieldDef{
			SourceKey: pk.Key,
			FieldName: pk.Key,
			Type:      pk.Type,
			GovKey:    pk.Key,
			GovAlias:  pk.Label,
		}
	}
	if req.LifecycleState != "" {
		switch strings.ToLower(strings.TrimSpace(req.LifecycleState)) {
		case "active":
			req.LifecycleState = "active"
		case "deprecated":
			req.LifecycleState = "deprecated"
		default:
			req.LifecycleState = "experimental"
		}
	}
}

// --- MemEntityTypeProposalStore ---

type MemEntityTypeProposalStore struct {
	seq int
}

func NewMemEntityTypeProposalStore() *MemEntityTypeProposalStore {
	return &MemEntityTypeProposalStore{}
}

func (m *MemEntityTypeProposalStore) CreateProposal(_ context.Context, _ *EntityTypeProposal) (string, error) {
	m.seq++
	return fmt.Sprintf("approval-et-%03d", m.seq), nil
}
