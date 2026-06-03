package cognitive

import (
	"context"
	"fmt"

	"dintal.io/ontology/modelcheck"
	"dintal.io/ontology/schema"
)

// BindingStore 抽象 SourceBinding 写回所需的最小持久化依赖。
// 生产注入 *mysqlstore.BindingStore；测试可喂内存实现。cognitive 不持有 *sql.DB。
type BindingStore interface {
	GetBinding(ctx context.Context, entityType, key string) (*schema.SourceBindingDef, error)
	ListBindings(ctx context.Context, entityType string) ([]*schema.SourceBindingDef, error)
	UpsertBinding(ctx context.Context, entityType, version, actor string, b *schema.SourceBindingDef) (created bool, err error)
	DeleteBinding(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error)
}

// MappingService 数据源字段映射（SourceBinding）的读 + declared 自审批写回。
//
// 写回前一律先过 modelcheck.ValidateMapping：单对象约束 I1/I2、field_map 落在
// binds_entity 属性、identity_map 覆盖 identity_fields。校验出 error 级 issue 即拒绝落库。
type MappingService struct {
	snapshot SnapshotProvider
	store    BindingStore
	version  string
}

func NewMappingService(snapshot SnapshotProvider, store BindingStore, version string) *MappingService {
	return &MappingService{snapshot: snapshot, store: store, version: version}
}

// ListBindings 列出某实体的全部 SourceBinding。
func (s *MappingService) ListBindings(ctx context.Context, entityType string) ([]*schema.SourceBindingDef, error) {
	if _, _, err := s.lookupEntity(entityType); err != nil {
		return nil, err
	}
	return s.store.ListBindings(ctx, entityType)
}

// UpsertResult 写回结果，含体检报告。Validation.OK=false 时未落库。
type UpsertResult struct {
	Created    bool                              `json:"created"`
	Applied    bool                              `json:"applied"`
	Validation *modelcheck.ModelValidationReport `json:"validation"`
}

// UpsertBinding declared 自审批写回一条 binding。actor = 发起的 FDE。
func (s *MappingService) UpsertBinding(ctx context.Context, entityType, actor string, b *schema.SourceBindingDef) (*UpsertResult, error) {
	et, _, err := s.lookupEntity(entityType)
	if err != nil {
		return nil, err
	}
	if b == nil || b.Key == "" {
		return nil, fmt.Errorf("mapping: binding key is required")
	}
	report := modelcheck.ValidateMapping(entityType, et, b)
	if !report.OK {
		return &UpsertResult{Applied: false, Validation: report}, nil
	}
	created, err := s.store.UpsertBinding(ctx, entityType, s.version, defaultActor(actor), b)
	if err != nil {
		return nil, err
	}
	return &UpsertResult{Created: created, Applied: true, Validation: report}, nil
}

// ValidateBinding 只体检不写回（bindings/validate 端点）。
func (s *MappingService) ValidateBinding(ctx context.Context, entityType string, b *schema.SourceBindingDef) (*modelcheck.ModelValidationReport, error) {
	et, _, err := s.lookupEntity(entityType)
	if err != nil {
		return nil, err
	}
	return modelcheck.ValidateMapping(entityType, et, b), nil
}

// DeleteBinding 删除一条 binding；不存在返回 (false, nil)。
func (s *MappingService) DeleteBinding(ctx context.Context, entityType, actor, key string) (bool, error) {
	if _, _, err := s.lookupEntity(entityType); err != nil {
		return false, err
	}
	return s.store.DeleteBinding(ctx, entityType, s.version, defaultActor(actor), key)
}

func (s *MappingService) lookupEntity(entityType string) (*schema.EntityTypeDef, *schema.OntologyModel, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, nil, fmt.Errorf("mapping: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, nil, fmt.Errorf("mapping: entity_type %q not found in ontology", entityType)
	}
	return &et, model, nil
}

func defaultActor(actor string) string {
	if actor == "" {
		return "FDE"
	}
	return actor
}
