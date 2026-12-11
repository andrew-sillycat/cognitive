package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// --- 通用 CRUD Gateway ---
// 所有写入操作的统一入口。schema-driven，根据 OntologyModel 做校验和写入。
// 职责：WriteAdmission 校验 → Provenance 记录 → Registry 写入 → 变更事件发出。

// ObjectWriteRequest 通用写入请求
type ObjectWriteRequest struct {
	EntityType     string                 `json:"entity_type"`
	ID             string                 `json:"id,omitempty"` // 更新时必填，创建时可空（自动生成）
	TenantID       string                 `json:"tenant_id"`
	IdentityFields map[string]any         `json:"identity_fields"`
	Props          map[string]any         `json:"props"`
	SourceID       string                 `json:"source_id,omitempty"` // 数据来源标识
	BusinessState  string                 `json:"business_state,omitempty"`
	Provenance     *provenance.Provenance `json:"-"`
}

// ObjectWriteResponse 通用写入响应
type ObjectWriteResponse struct {
	ID          string `json:"id"`
	EntityType  string `json:"entity_type"`
	Version     int64  `json:"version"` // 写入后的版本号
	IsNew       bool   `json:"is_new"`  // 是新建还是更新
	ContentHash string `json:"content_hash"`
}

// RelationWriteRequest 关系写入请求
type RelationWriteRequest struct {
	RelationType  string                 `json:"relation_type"`
	TenantID      string                 `json:"tenant_id"`
	FromEntityID  string                 `json:"from_entity_id"`
	ToEntityID    string                 `json:"to_entity_id"`
	Properties    map[string]any         `json:"properties,omitempty"`
	DiscoveryMode string                 `json:"discovery_mode"` // explicit/rule_based/llm_inferred
	Confidence    float64                `json:"confidence"`
	SourceID      string                 `json:"source_id,omitempty"`
	RunID         string                 `json:"run_id,omitempty"`
	ReviewState   string                 `json:"review_state,omitempty"`
	ReviewedAt    *time.Time             `json:"reviewed_at,omitempty"`
	Provenance    *provenance.Provenance `json:"-"`
}

// RelationWriteResponse 关系写入响应
type RelationWriteResponse struct {
	RelationID string `json:"relation_id"`
	IsNew      bool   `json:"is_new"`
}

// ChangeEvent 变更事件 — 每次写入产生，供下游消费（事理重算、通知、审计）
type ChangeEvent struct {
	EventType    string    `json:"event_type"` // object_created/object_updated/relation_created
	EntityType   string    `json:"entity_type"`
	EntityID     string    `json:"entity_id"`
	TenantID     string    `json:"tenant_id"`
	ChangedProps []string  `json:"changed_props,omitempty"` // 更新时：哪些属性变了
	OldHash      string    `json:"old_hash,omitempty"`
	NewHash      string    `json:"new_hash"`
	SourceID     string    `json:"source_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}

// ChangeListener 变更事件监听者
type ChangeListener interface {
	OnChange(ctx context.Context, event ChangeEvent)
}

// GatewayStore 网关需要的存储接口（由 ontology store 实现）
type GatewayStore interface {
	GetEntity(ctx context.Context, id string) (*registry.Entity, error)
	UpsertEntity(ctx context.Context, entity *registry.Entity) error
	DeleteEntity(ctx context.Context, id string) error
	UpsertRelation(ctx context.Context, rel *registry.RelationInstance) error
}

// TimelineStore 时序属性存储接口 — 只存变化点
type TimelineStore interface {
	// GetLatest 取某属性最近一条观测值（用于去重比较）
	GetLatest(ctx context.Context, entityID, prop string) (value any, observedAt time.Time, err error)
	// Append 追加一条观测（调用方已保证值与上一条不同）
	Append(ctx context.Context, entityID, prop string, value any, sourceID string, observedAt time.Time) error
}

type GatewayProvenanceRecorder interface {
	Record(ctx context.Context, item *provenance.Provenance) error
}

// ObjectGateway 通用 CRUD 网关
type ObjectGateway struct {
	snapshot   snapshot.Provider
	store      GatewayStore
	timeline   TimelineStore // 可选，nil 则不记 timeline
	provenance GatewayProvenanceRecorder
	listeners  []ChangeListener
}

func NewObjectGateway(snapshot snapshot.Provider, store GatewayStore) *ObjectGateway {
	return &ObjectGateway{snapshot: snapshot, store: store}
}

// SetTimeline 注入时序存储（可选）
func (g *ObjectGateway) SetTimeline(ts TimelineStore) {
	g.timeline = ts
}

func (g *ObjectGateway) SetProvenanceRecorder(recorder GatewayProvenanceRecorder) {
	g.provenance = recorder
}

// AddListener 注册变更事件监听
func (g *ObjectGateway) AddListener(l ChangeListener) {
	g.listeners = append(g.listeners, l)
}

// Store exposes the narrow registry adapter for Foundry pipeline stages that
// need a read-before-write check. Callers should still use CreateObject,
// UpdateObject and CreateRelation for mutations.
func (g *ObjectGateway) Store() GatewayStore { return g.store }

// ValidateIdentity and ValidateProps are reusable write-admission checks for
// pipeline preflight; they do not write state.
func (g *ObjectGateway) ValidateIdentity(req ObjectWriteRequest, etDef schema.EntityTypeDef) error {
	return g.validateIdentity(req, etDef)
}

func (g *ObjectGateway) ValidateProps(entityType string, props map[string]any, etDef schema.EntityTypeDef) error {
	return g.validateProps(entityType, props, etDef)
}

func (g *ObjectGateway) ValidateRelationProps(relationType string, props map[string]any, relDef *schema.RelationDef) error {
	return g.validateRelationProps(relationType, props, relDef)
}

// CreateObject 创建实例（WriteAdmission → 写入 → 事件）
func (g *ObjectGateway) CreateObject(ctx context.Context, req ObjectWriteRequest) (*ObjectWriteResponse, error) {
	model := g.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("gateway: ontology model not loaded")
	}

	// 1. EntityType 存在性
	etDef, ok := model.EntityTypes[req.EntityType]
	if !ok {
		return nil, fmt.Errorf("gateway: entity_type %q not defined in ontology", req.EntityType)
	}

	// 2. Identity fields 齐备
	if err := g.validateIdentity(req, etDef); err != nil {
		return nil, err
	}

	// 3. 属性校验（type、required、enum）
	if err := g.validateProps(req.EntityType, req.Props, etDef); err != nil {
		return nil, err
	}

	// 4. BusinessState 校验
	if req.BusinessState != "" {
		if err := g.validateBusinessState(req.EntityType, req.BusinessState, etDef); err != nil {
			return nil, err
		}
	}

	// 5. 生成 ID（如果没传）
	id := req.ID
	if id == "" {
		id = GenerateEntityID(req.EntityType, req.IdentityFields)
	}

	// 6. Content hash
	propsJSON, _ := json.Marshal(req.Props)
	contentHash := fmt.Sprintf("%x", sha256.Sum256(propsJSON))[:16]

	// 7. 写入
	entity := &registry.Entity{
		ID:             id,
		EntityType:     req.EntityType,
		TenantID:       req.TenantID,
		SourceID:       req.SourceID,
		IdentityFields: req.IdentityFields,
		Props:          req.Props,
		ContentHash:    contentHash,
		Seq:            1,
		LifecycleState: registry.LifecycleActive,
		BusinessState:  firstNonEmpty(req.BusinessState, etDef.States.Default),
		SchemaVersion:  model.Version,
	}
	if err := g.store.UpsertEntity(ctx, entity); err != nil {
		return nil, fmt.Errorf("gateway: write entity: %w", err)
	}
	if err := g.recordProvenance(ctx, id, req.Provenance); err != nil {
		return nil, err
	}

	// 8. 变更事件
	g.emit(ctx, ChangeEvent{
		EventType:  "object_created",
		EntityType: req.EntityType,
		EntityID:   id,
		TenantID:   req.TenantID,
		NewHash:    contentHash,
		SourceID:   req.SourceID,
		Timestamp:  time.Now(),
	})

	return &ObjectWriteResponse{
		ID:          id,
		EntityType:  req.EntityType,
		Version:     1,
		IsNew:       true,
		ContentHash: contentHash,
	}, nil
}

// UpdateObject 更新实例（幂等：content_hash 没变则跳过）
func (g *ObjectGateway) UpdateObject(ctx context.Context, req ObjectWriteRequest) (*ObjectWriteResponse, error) {
	model := g.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("gateway: ontology model not loaded")
	}

	if req.ID == "" {
		return nil, fmt.Errorf("gateway: id is required for update")
	}

	etDef, ok := model.EntityTypes[req.EntityType]
	if !ok {
		return nil, fmt.Errorf("gateway: entity_type %q not defined", req.EntityType)
	}

	// 属性校验
	if err := g.validateProps(req.EntityType, req.Props, etDef); err != nil {
		return nil, err
	}

	// 取现有实例
	existing, err := g.store.GetEntity(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("gateway: get existing: %w", err)
	}

	// 幂等检查
	propsJSON, _ := json.Marshal(req.Props)
	contentHash := fmt.Sprintf("%x", sha256.Sum256(propsJSON))[:16]
	if existing != nil && existing.ContentHash == contentHash {
		return &ObjectWriteResponse{
			ID:          req.ID,
			EntityType:  req.EntityType,
			Version:     existing.Seq,
			IsNew:       false,
			ContentHash: contentHash,
		}, nil
	}

	// 写入（版本+1）
	newSeq := int64(1)
	oldHash := ""
	if existing != nil {
		newSeq = existing.Seq + 1
		oldHash = existing.ContentHash
	}

	entity := &registry.Entity{
		ID:             req.ID,
		EntityType:     req.EntityType,
		TenantID:       req.TenantID,
		SourceID:       req.SourceID,
		IdentityFields: req.IdentityFields,
		Props:          req.Props,
		ContentHash:    contentHash,
		Seq:            newSeq,
		LifecycleState: registry.LifecycleActive,
		BusinessState:  req.BusinessState,
		SchemaVersion:  model.Version,
	}
	if err := g.store.UpsertEntity(ctx, entity); err != nil {
		return nil, fmt.Errorf("gateway: write entity: %w", err)
	}
	if err := g.recordProvenance(ctx, req.ID, req.Provenance); err != nil {
		return nil, err
	}

	// Timeline: 对 shape=series_ref/windowed 的属性，只在值变化时追加观测
	g.recordTimeline(ctx, req.ID, req.Props, existing, etDef, req.SourceID)

	// 变更事件
	g.emit(ctx, ChangeEvent{
		EventType:  "object_updated",
		EntityType: req.EntityType,
		EntityID:   req.ID,
		TenantID:   req.TenantID,
		OldHash:    oldHash,
		NewHash:    contentHash,
		SourceID:   req.SourceID,
		Timestamp:  time.Now(),
	})

	return &ObjectWriteResponse{
		ID:          req.ID,
		EntityType:  req.EntityType,
		Version:     newSeq,
		IsNew:       existing == nil,
		ContentHash: contentHash,
	}, nil
}

// CreateRelation 创建关系实例
func (g *ObjectGateway) CreateRelation(ctx context.Context, req RelationWriteRequest) (*RelationWriteResponse, error) {
	model := g.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("gateway: ontology model not loaded")
	}

	// 1. RelationType 存在性
	relDef := g.findRelationDef(model, req.RelationType)
	if relDef == nil {
		return nil, fmt.Errorf("gateway: relation_type %q not defined", req.RelationType)
	}

	// 2. Properties 校验（对照 RelationDef.Properties）
	if err := g.validateRelationProps(req.RelationType, req.Properties, relDef); err != nil {
		return nil, err
	}

	// 3. 生成 relation_id（支持同对主体多边区分属性 IdentityProps）
	relID := registry.ComputeScopedRelationID(req.RelationType, req.FromEntityID, req.ToEntityID, relDef.IdentityProps, req.Properties)

	// 4. 写入
	rel := &registry.RelationInstance{
		ID:             relID,
		TenantID:       req.TenantID,
		FromEntityID:   req.FromEntityID,
		RelationType:   req.RelationType,
		ToEntityID:     req.ToEntityID,
		IdentityProps:  relDef.IdentityProps,
		Props:          req.Properties,
		LifecycleState: registry.LifecycleActive,
		Confidence:     req.Confidence,
		SchemaVersion:  model.Version,
		RunID:          req.RunID,
		ReviewState:    req.ReviewState,
		ReviewedAt:     req.ReviewedAt,
	}
	if err := g.store.UpsertRelation(ctx, rel); err != nil {
		return nil, fmt.Errorf("gateway: write relation: %w", err)
	}
	if req.Provenance != nil && g.provenance != nil {
		if err := g.recordProvenance(ctx, relID, req.Provenance); err != nil {
			return nil, err
		}
		rel.ProvenanceRefs = append(rel.ProvenanceRefs, req.Provenance.ID)
		if err := g.store.UpsertRelation(ctx, rel); err != nil {
			return nil, fmt.Errorf("gateway: attach relation provenance: %w", err)
		}
	}

	// 5. 变更事件
	g.emit(ctx, ChangeEvent{
		EventType:  "relation_created",
		EntityType: req.RelationType,
		EntityID:   relID,
		TenantID:   req.TenantID,
		NewHash:    relID,
		SourceID:   req.SourceID,
		Timestamp:  time.Now(),
	})

	return &RelationWriteResponse{RelationID: relID, IsNew: true}, nil
}

func (g *ObjectGateway) recordProvenance(ctx context.Context, entityID string, item *provenance.Provenance) error {
	if item == nil || g.provenance == nil {
		return nil
	}
	item.EntityID = entityID
	if item.Derivation.DerivedAt.IsZero() {
		item.Derivation.DerivedAt = time.Now().UTC()
	}
	if err := g.provenance.Record(ctx, item); err != nil {
		return fmt.Errorf("gateway: record provenance: %w", err)
	}
	return nil
}

// --- 内部方法 ---

func (g *ObjectGateway) validateIdentity(req ObjectWriteRequest, etDef schema.EntityTypeDef) error {
	for _, idField := range etDef.IdentityFields {
		if req.IdentityFields == nil {
			return fmt.Errorf("gateway: identity_fields required")
		}
		if _, ok := req.IdentityFields[idField]; !ok {
			return fmt.Errorf("gateway: identity field %q missing", idField)
		}
	}
	return nil
}

func (g *ObjectGateway) validateProps(entityType string, props map[string]any, etDef schema.EntityTypeDef) error {
	// required 检查
	for propName, propDef := range etDef.Properties {
		if propDef.Required {
			v, ok := props[propName]
			if !ok || v == nil || v == "" {
				return fmt.Errorf("gateway: %s.%s is required", entityType, propName)
			}
		}
	}
	// 属性名必须在 schema 中声明
	for propName := range props {
		if _, ok := etDef.Properties[propName]; !ok {
			return fmt.Errorf("gateway: %s.%s not defined in schema", entityType, propName)
		}
	}
	return nil
}

func (g *ObjectGateway) validateBusinessState(entityType, state string, etDef schema.EntityTypeDef) error {
	if len(etDef.States.Values) == 0 {
		return nil // 没声明 states 则不校验
	}
	for _, v := range etDef.States.Values {
		if v == state {
			return nil
		}
	}
	return fmt.Errorf("gateway: %s.business_state %q not in allowed values %v", entityType, state, etDef.States.Values)
}

func (g *ObjectGateway) findRelationDef(model *schema.OntologyModel, relationType string) *schema.RelationDef {
	for i := range model.Relations {
		if model.Relations[i].Type == relationType {
			return &model.Relations[i]
		}
	}
	return nil
}

func (g *ObjectGateway) validateRelationProps(relationType string, props map[string]any, relDef *schema.RelationDef) error {
	if len(relDef.Properties) == 0 {
		return nil
	}
	// required 检查
	for _, propDef := range relDef.Properties {
		if propDef.Required {
			v, ok := props[propDef.Name]
			if !ok || v == nil || v == "" {
				return fmt.Errorf("gateway: relation %s property %q is required", relationType, propDef.Name)
			}
		}
		// enum 检查
		if len(propDef.Enum) > 0 {
			if v, ok := props[propDef.Name]; ok && v != nil {
				strVal := fmt.Sprintf("%v", v)
				found := false
				for _, allowed := range propDef.Enum {
					if allowed == strVal {
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("gateway: relation %s property %q value %q not in enum %v", relationType, propDef.Name, strVal, propDef.Enum)
				}
			}
		}
	}
	return nil
}

func (g *ObjectGateway) emit(ctx context.Context, event ChangeEvent) {
	for _, l := range g.listeners {
		l.OnChange(ctx, event)
	}
}

func GenerateEntityID(entityType string, identityFields map[string]any) string {
	data, _ := json.Marshal(identityFields)
	hash := sha256.Sum256(append([]byte(entityType+":"), data...))
	return fmt.Sprintf("%x", hash)[:16]
}

// recordTimeline 对 shape=series_ref 或 shape=windowed 的属性，值变化时追加到 timeline store。
// 只存变化点：新值与旧值相同则跳过（IoT 风格去重）。
func (g *ObjectGateway) recordTimeline(ctx context.Context, entityID string, newProps map[string]any, existing *registry.Entity, etDef schema.EntityTypeDef, sourceID string) {
	if g.timeline == nil {
		return
	}
	now := time.Now()
	for propKey, propDef := range etDef.Properties {
		if propDef.Shape != "series_ref" && propDef.Shape != "windowed" {
			continue
		}
		newVal, hasNew := newProps[propKey]
		if !hasNew {
			continue
		}
		// 比较旧值：从 existing 实例取（比从 timeline store 取更高效）
		if existing != nil && existing.Props != nil {
			oldVal := existing.Props[propKey]
			if fmt.Sprintf("%v", oldVal) == fmt.Sprintf("%v", newVal) {
				continue // 值没变，不记录
			}
		}
		// 值变了，追加
		_ = g.timeline.Append(ctx, entityID, propKey, newVal, sourceID, now)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
