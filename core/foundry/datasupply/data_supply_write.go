package datasupply

import (
	"context"
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// --- T-005-B 数据供给写操作 E-08~E-12 ---

// DataSupplyUpdateRequest E-08 PATCH 编辑请求体（partial update）。
type DataSupplyUpdateRequest struct {
	Name         *string        `json:"name,omitempty"`
	Level        *string        `json:"level,omitempty"`
	Connection   map[string]any `json:"connection,omitempty"`
	ConnectorRef *string        `json:"connector_ref,omitempty"`
}

// DataSupplyUpdateResponse E-08 PATCH 编辑响应。
type DataSupplyUpdateResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// DataSupplyDeleteResponse E-09 DELETE 删除响应。
type DataSupplyDeleteResponse struct {
	ID             string `json:"id"`
	Deleted        bool   `json:"deleted"`
	UnmappedFields int    `json:"unmapped_fields"`
	Message        string `json:"message"`
}

// DataSupplyDeleteConflict E-09 DELETE 409 冲突响应。
type DataSupplyDeleteConflict struct {
	Error        string   `json:"error"`
	Message      string   `json:"message"`
	Dependencies []string `json:"dependencies"`
}

// FieldMappingRequest E-10 POST 批量映射请求体。
type FieldMappingRequest struct {
	ObjectName string             `json:"object_name"`
	Mappings   []FieldMappingItem `json:"mappings"`
}

// FieldMappingItem 单个字段映射。
type FieldMappingItem struct {
	Field    string `json:"field"`
	MappedTo string `json:"mapped_to"` // "EntityType.property_key"
}

// FieldMappingResponse E-10 POST / E-11 DELETE 字段映射响应。
type FieldMappingResponse struct {
	SourceID      string `json:"source_id"`
	ObjectName    string `json:"object_name"`
	Updated       int    `json:"updated,omitempty"`
	Unmapped      int    `json:"unmapped,omitempty"`
	TotalMapped   int    `json:"total_mapped"`
	TotalFields   int    `json:"total_fields"`
	MappedPercent int    `json:"mapped_percent"`
}

// FieldMappingInvalid E-10 422 无效映射响应。
type FieldMappingInvalid struct {
	Error           string   `json:"error"`
	Message         string   `json:"message"`
	InvalidMappings []string `json:"invalid_mappings"`
}

// FieldUnmappingRequest E-11 DELETE 批量取消映射请求体。
type FieldUnmappingRequest struct {
	ObjectName string   `json:"object_name"`
	Fields     []string `json:"fields"`
}

// MappingTargetItem E-12 映射目标选项。
type MappingTargetItem struct {
	Value    string `json:"value"` // "EntityType.property_key"
	Entity   string `json:"entity"`
	Property string `json:"property"`
	Type     string `json:"type"`
}

// MappingTargetsResponse E-12 映射目标列表响应。
type MappingTargetsResponse struct {
	Targets []MappingTargetItem `json:"targets"`
}

// --- E-08 PATCH ---

// UpdateSource E-08: 编辑数据源元信息。
func (s *DataSupplyService) UpdateSource(ctx context.Context, id string, req DataSupplyUpdateRequest) (*DataSupplyUpdateResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	// 名称冲突检查
	if req.Name != nil && *req.Name != rec.Name {
		all, err := s.store.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		for _, other := range all {
			if other.ID != id && other.Name == *req.Name {
				return nil, &DuplicateNameError{Name: *req.Name}
			}
		}
		rec.Name = *req.Name
	}
	if req.Level != nil {
		rec.Level = *req.Level
	}
	if req.Connection != nil {
		rec.Connection = req.Connection
	}
	if req.ConnectorRef != nil {
		rec.ConnectorRef = *req.ConnectorRef
	}

	if err := s.store.Update(ctx, rec); err != nil {
		return nil, fmt.Errorf("data_supply: update: %w", err)
	}

	return &DataSupplyUpdateResponse{
		ID:      rec.ID,
		Name:    rec.Name,
		Status:  rec.Status,
		Message: "已更新",
	}, nil
}

// --- E-09 DELETE ---

// DeleteSource E-09: 删除数据源。有 binding 引用时返回 conflict。
func (s *DataSupplyService) DeleteSource(ctx context.Context, id string) (*DataSupplyDeleteResponse, *DataSupplyDeleteConflict, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if rec == nil {
		return nil, nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	// 检查是否有 source_binding 引用此数据源
	if s.bindings != nil && s.snapshot != nil {
		model := s.snapshot.CurrentModel()
		if model != nil {
			var deps []string
			for entityType := range model.EntityTypes {
				bindings, _ := s.bindings.ListMappings(ctx, entityType)
				for _, b := range bindings {
					if srcName, ok := b.Descriptor["source"]; ok && srcName == rec.Name {
						deps = append(deps, entityType)
						break
					}
				}
			}
			if len(deps) > 0 {
				return nil, &DataSupplyDeleteConflict{
					Error:        "has_dependencies",
					Message:      fmt.Sprintf("该数据源被 %d 个实体的 source_binding 引用，无法直接删除", len(deps)),
					Dependencies: deps,
				}, nil
			}
		}
	}

	// 计算被取消映射的字段数
	unmapped := 0
	for _, obj := range rec.Objects {
		for _, f := range obj.Fields {
			if f.MappedTo != nil {
				unmapped++
			}
		}
	}

	if err := s.store.Delete(ctx, id); err != nil {
		return nil, nil, fmt.Errorf("data_supply: delete: %w", err)
	}

	msg := "已删除"
	if unmapped > 0 {
		msg = fmt.Sprintf("已删除，%d 个字段映射已解除", unmapped)
	}

	return &DataSupplyDeleteResponse{
		ID:             id,
		Deleted:        true,
		UnmappedFields: unmapped,
		Message:        msg,
	}, nil, nil
}

// --- E-10 POST field-mapping ---

// UpdateFieldMapping E-10: 批量映射字段到认知属性。
func (s *DataSupplyService) UpdateFieldMapping(ctx context.Context, id string, req FieldMappingRequest) (*FieldMappingResponse, *FieldMappingInvalid, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if rec == nil {
		return nil, nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	// 校验所有 mapped_to 目标属性是否存在
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, nil, fmt.Errorf("data_supply: ontology snapshot is nil")
	}

	var invalidFields []string
	for _, m := range req.Mappings {
		if !isValidMappingTarget(model, m.MappedTo) {
			invalidFields = append(invalidFields, m.Field)
		}
	}
	if len(invalidFields) > 0 {
		firstInvalid := req.Mappings[0].MappedTo
		for _, m := range req.Mappings {
			for _, f := range invalidFields {
				if m.Field == f {
					firstInvalid = m.MappedTo
					break
				}
			}
			break
		}
		return nil, &FieldMappingInvalid{
			Error:           "invalid_target",
			Message:         fmt.Sprintf("目标属性 %s 不存在", firstInvalid),
			InvalidMappings: invalidFields,
		}, nil
	}

	// 找到 object 并更新字段映射
	var targetObj *DataSourceObject
	for i := range rec.Objects {
		if rec.Objects[i].Name == req.ObjectName {
			targetObj = &rec.Objects[i]
			break
		}
	}
	if targetObj == nil {
		return nil, nil, fmt.Errorf("data_supply: object %q not found in source %q", req.ObjectName, id)
	}

	updated := 0
	for _, m := range req.Mappings {
		for j := range targetObj.Fields {
			if targetObj.Fields[j].Name == m.Field {
				targetObj.Fields[j].MappedTo = &m.MappedTo
				updated++
				break
			}
		}
	}

	// 持久化
	if err := s.store.UpdateSchema(ctx, id, rec.Objects); err != nil {
		return nil, nil, fmt.Errorf("data_supply: update schema: %w", err)
	}

	totalMapped, totalFields := countAllMapped(rec)
	mappedPercent := 0
	if totalFields > 0 {
		mappedPercent = totalMapped * 100 / totalFields
	}

	return &FieldMappingResponse{
		SourceID:      id,
		ObjectName:    req.ObjectName,
		Updated:       updated,
		TotalMapped:   totalMapped,
		TotalFields:   totalFields,
		MappedPercent: mappedPercent,
	}, nil, nil
}

// --- E-11 DELETE field-mapping ---

// RemoveFieldMapping E-11: 批量取消字段映射。
func (s *DataSupplyService) RemoveFieldMapping(ctx context.Context, id string, req FieldUnmappingRequest) (*FieldMappingResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	var targetObj *DataSourceObject
	for i := range rec.Objects {
		if rec.Objects[i].Name == req.ObjectName {
			targetObj = &rec.Objects[i]
			break
		}
	}
	if targetObj == nil {
		return nil, fmt.Errorf("data_supply: object %q not found in source %q", req.ObjectName, id)
	}

	fieldSet := make(map[string]struct{}, len(req.Fields))
	for _, f := range req.Fields {
		fieldSet[f] = struct{}{}
	}

	unmapped := 0
	for j := range targetObj.Fields {
		if _, ok := fieldSet[targetObj.Fields[j].Name]; ok && targetObj.Fields[j].MappedTo != nil {
			targetObj.Fields[j].MappedTo = nil
			unmapped++
		}
	}

	if err := s.store.UpdateSchema(ctx, id, rec.Objects); err != nil {
		return nil, fmt.Errorf("data_supply: update schema: %w", err)
	}

	totalMapped, totalFields := countAllMapped(rec)
	mappedPercent := 0
	if totalFields > 0 {
		mappedPercent = totalMapped * 100 / totalFields
	}

	return &FieldMappingResponse{
		SourceID:      id,
		ObjectName:    req.ObjectName,
		Unmapped:      unmapped,
		TotalMapped:   totalMapped,
		TotalFields:   totalFields,
		MappedPercent: mappedPercent,
	}, nil
}

// --- E-12 GET mapping-targets ---

// GetMappingTargets E-12: 获取可用映射目标列表。
func (s *DataSupplyService) GetMappingTargets(ctx context.Context, keyword string) (*MappingTargetsResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("data_supply: ontology snapshot is nil")
	}

	kw := strings.ToLower(keyword)
	var targets []MappingTargetItem

	for entityName, et := range model.EntityTypes {
		for propName, prop := range et.Properties {
			value := entityName + "." + propName
			if kw != "" {
				if !strings.Contains(strings.ToLower(value), kw) &&
					!strings.Contains(strings.ToLower(entityName), kw) &&
					!strings.Contains(strings.ToLower(propName), kw) {
					continue
				}
			}
			targets = append(targets, MappingTargetItem{
				Value:    value,
				Entity:   entityName,
				Property: propName,
				Type:     prop.Type,
			})
		}
	}

	return &MappingTargetsResponse{Targets: targets}, nil
}

// --- helpers ---

// DuplicateNameError E-08 名称冲突。
type DuplicateNameError struct {
	Name string
}

func (e *DuplicateNameError) Error() string {
	return fmt.Sprintf("名称已存在: %s", e.Name)
}

// isValidMappingTarget 校验 "EntityType.property_key" 格式的映射目标是否存在于本体模型中。
func isValidMappingTarget(model *schema.OntologyModel, target string) bool {
	parts := strings.SplitN(target, ".", 2)
	if len(parts) != 2 {
		return false
	}
	et, ok := model.EntityTypes[parts[0]]
	if !ok {
		return false
	}
	_, ok = et.Properties[parts[1]]
	return ok
}

// countAllMapped 统计数据源所有对象的总字段和已映射字段。
func countAllMapped(rec *DataSourceRecord) (mapped, total int) {
	for _, obj := range rec.Objects {
		total += len(obj.Fields)
		for _, f := range obj.Fields {
			if f.MappedTo != nil {
				mapped++
			}
		}
	}
	return
}
