package assets

import (
	"context"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	platformerrors "dintal.io/harvest/platform/errors"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// --- 资产完整性查询 + 上传绑定 ---

// AssetStore 资产文件记录持久化接口。
type AssetStore interface {
	// ListByEntity 查询实体下某个 asset_set 属性已填充的资产记录。
	ListByEntity(ctx context.Context, entityType, entityID, propertyName string) ([]*AssetRecord, error)
	// Create 创建一条资产记录。
	Create(ctx context.Context, rec *AssetRecord) error
}

// AssetRecord 单个已上传/绑定的资产文件记录。
type AssetRecord struct {
	ID           string    `json:"id"`
	EntityType   string    `json:"entity_type"`
	EntityID     string    `json:"entity_id"`
	PropertyName string    `json:"property_name"` // asset_set 属性名（如 exterior_photos）
	SubKey       string    `json:"sub_key"`       // 子属性 key（如 front_45）
	FileName     string    `json:"file_name"`
	FileSize     int64     `json:"file_size"`
	MimeType     string    `json:"mime_type"`
	StoragePath  string    `json:"storage_path"` // OBS/本地路径
	UploadedBy   string    `json:"uploaded_by"`
	Description  string    `json:"description"`
	Status       string    `json:"status"` // pending/approved/rejected
	CreatedAt    time.Time `json:"created_at"`
}

// --- 资产完整性响应 ---

// AssetCoverageResponse 资产完整性查询响应。
type AssetCoverageResponse struct {
	EntityType      string            `json:"entity_type"`
	EntityID        string            `json:"entity_id"`
	PropertyName    string            `json:"property_name"`
	PropertyLabel   string            `json:"property_label"`
	MediaType       string            `json:"media_type"`
	TotalSlots      int               `json:"total_slots"`
	FilledSlots     int               `json:"filled_slots"`
	RequiredSlots   int               `json:"required_slots"`
	FilledRequired  int               `json:"filled_required"`
	CoveragePercent int               `json:"coverage_percent"`
	Slots           []AssetSlotStatus `json:"slots"`
}

// AssetSlotStatus 单个子属性槽位状态。
type AssetSlotStatus struct {
	Key         string          `json:"key"`
	Label       string          `json:"label"`
	Description string          `json:"description"`
	Required    bool            `json:"required"`
	Filled      bool            `json:"filled"`
	Files       []AssetFileView `json:"files,omitempty"` // 已填充时返回文件列表
}

// AssetFileView 文件摘要视图。
type AssetFileView struct {
	ID          string `json:"id"`
	FileName    string `json:"file_name"`
	MimeType    string `json:"mime_type"`
	StoragePath string `json:"storage_path"`
	Status      string `json:"status"`
	UploadedBy  string `json:"uploaded_by"`
	UploadedAt  string `json:"uploaded_at"`
}

// --- 资产上传请求/响应 ---

// AssetUploadRequest 资产上传绑定请求。
type AssetUploadRequest struct {
	SubKey      string `json:"sub_key"` // 子属性 key
	FileName    string `json:"file_name"`
	FileSize    int64  `json:"file_size"`
	MimeType    string `json:"mime_type"`
	StoragePath string `json:"storage_path"` // 前端上传后返回的 OBS 路径
	UploadedBy  string `json:"uploaded_by"`
	Description string `json:"description"`
}

// AssetUploadResponse 资产上传绑定响应。
type AssetUploadResponse struct {
	ID      string `json:"id"`
	SubKey  string `json:"sub_key"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// --- AssetService ---

// AssetService 资产完整性 + 上传绑定服务。
type AssetService struct {
	snapshot snapshot.Provider
	store    AssetStore
}

func NewAssetService(snapshot snapshot.Provider, store AssetStore) *AssetService {
	return &AssetService{snapshot: snapshot, store: store}
}

// GetCoverage 资产完整性查询：对比 ontology 定义 vs 实际已填充。
func (s *AssetService) GetCoverage(ctx context.Context, entityType, entityID, propertyName string) (*AssetCoverageResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("asset: ontology snapshot is nil")
	}

	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("asset: entity type %q not found", entityType)
	}

	prop, ok := et.Properties[propertyName]
	if !ok {
		return nil, fmt.Errorf("asset: property %q not found on %s", propertyName, entityType)
	}
	if prop.Type != "asset_set" || prop.AssetMeta == nil {
		return nil, fmt.Errorf("asset: property %q is not asset_set type", propertyName)
	}

	meta := prop.AssetMeta

	// 查询已填充的资产
	records, err := s.store.ListByEntity(ctx, entityType, entityID, propertyName)
	if err != nil {
		return nil, fmt.Errorf("asset: list records: %w", err)
	}

	// 按 sub_key 分组
	filledMap := make(map[string][]*AssetRecord)
	for _, r := range records {
		filledMap[r.SubKey] = append(filledMap[r.SubKey], r)
	}

	// 构建 slot 状态
	slots := make([]AssetSlotStatus, 0, len(meta.SubProperties))
	filledCount := 0
	requiredCount := 0
	filledRequired := 0

	for _, sp := range meta.SubProperties {
		if sp.Required {
			requiredCount++
		}
		files := filledMap[sp.Key]
		filled := len(files) > 0
		if filled {
			filledCount++
			if sp.Required {
				filledRequired++
			}
		}

		slot := AssetSlotStatus{
			Key:         sp.Key,
			Label:       sp.Label,
			Description: sp.Description,
			Required:    sp.Required,
			Filled:      filled,
		}
		if filled {
			for _, f := range files {
				slot.Files = append(slot.Files, AssetFileView{
					ID:          f.ID,
					FileName:    f.FileName,
					MimeType:    f.MimeType,
					StoragePath: f.StoragePath,
					Status:      f.Status,
					UploadedBy:  f.UploadedBy,
					UploadedAt:  f.CreatedAt.Format("2006-01-02 15:04"),
				})
			}
		}
		slots = append(slots, slot)
	}

	coveragePercent := 0
	if len(meta.SubProperties) > 0 {
		coveragePercent = filledCount * 100 / len(meta.SubProperties)
	}

	propLabel := propertyName
	if prop.Semantic != nil && prop.Semantic.Alias != "" {
		propLabel = prop.Semantic.Alias
	} else if prop.Description != "" {
		propLabel = prop.Description
	}

	return &AssetCoverageResponse{
		EntityType:      entityType,
		EntityID:        entityID,
		PropertyName:    propertyName,
		PropertyLabel:   propLabel,
		MediaType:       meta.MediaType,
		TotalSlots:      len(meta.SubProperties),
		FilledSlots:     filledCount,
		RequiredSlots:   requiredCount,
		FilledRequired:  filledRequired,
		CoveragePercent: coveragePercent,
		Slots:           slots,
	}, nil
}

// Upload 资产上传绑定：验证 sub_key 合法性后创建记录。
func (s *AssetService) Upload(ctx context.Context, entityType, entityID, propertyName string, req AssetUploadRequest) (*AssetUploadResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("asset: ontology snapshot is nil")
	}

	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("asset: entity type %q not found", entityType)
	}

	prop, ok := et.Properties[propertyName]
	if !ok {
		return nil, fmt.Errorf("asset: property %q not found on %s", propertyName, entityType)
	}
	if prop.Type != "asset_set" || prop.AssetMeta == nil {
		return nil, fmt.Errorf("asset: property %q is not asset_set type", propertyName)
	}

	// 校验 sub_key 是否在 sub_properties 中定义
	validKey := false
	for _, sp := range prop.AssetMeta.SubProperties {
		if sp.Key == req.SubKey {
			validKey = true
			break
		}
	}
	if !validKey {
		return nil, &platformerrors.ValidationError{
			Field:   "sub_key",
			Message: fmt.Sprintf("子属性 %q 不在 %s.%s 的定义中", req.SubKey, entityType, propertyName),
		}
	}

	// 校验文件格式
	if prop.AssetMeta.Convention != nil && len(prop.AssetMeta.Convention.AcceptedFormats) > 0 {
		if !isAcceptedFormat(req.MimeType, req.FileName, prop.AssetMeta.Convention.AcceptedFormats) {
			return nil, &platformerrors.ValidationError{
				Field:   "mime_type",
				Message: fmt.Sprintf("文件格式不支持，允许: %v", prop.AssetMeta.Convention.AcceptedFormats),
			}
		}
	}

	id := fmt.Sprintf("asset_%d", time.Now().UnixNano())
	rec := &AssetRecord{
		ID:           id,
		EntityType:   entityType,
		EntityID:     entityID,
		PropertyName: propertyName,
		SubKey:       req.SubKey,
		FileName:     req.FileName,
		FileSize:     req.FileSize,
		MimeType:     req.MimeType,
		StoragePath:  req.StoragePath,
		UploadedBy:   req.UploadedBy,
		Description:  req.Description,
		Status:       "pending",
		CreatedAt:    time.Now(),
	}

	if err := s.store.Create(ctx, rec); err != nil {
		return nil, fmt.Errorf("asset: create record: %w", err)
	}

	return &AssetUploadResponse{
		ID:      id,
		SubKey:  req.SubKey,
		Status:  "pending",
		Message: "已提交，待审核",
	}, nil
}

// ListAssetProperties 列出实体类型中所有 asset_set 属性（供前端发现）。
func (s *AssetService) ListAssetProperties(ctx context.Context, entityType string) ([]AssetPropertyInfo, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("asset: ontology snapshot is nil")
	}

	et, ok := model.EntityTypes[entityType]
	if !ok {
		return nil, fmt.Errorf("asset: entity type %q not found", entityType)
	}

	var result []AssetPropertyInfo
	for name, prop := range et.Properties {
		if prop.Type != "asset_set" || prop.AssetMeta == nil {
			continue
		}
		info := AssetPropertyInfo{
			Name:      name,
			Label:     propLabel(prop),
			MediaType: prop.AssetMeta.MediaType,
			SlotCount: len(prop.AssetMeta.SubProperties),
		}
		for _, sp := range prop.AssetMeta.SubProperties {
			if sp.Required {
				info.RequiredCount++
			}
		}
		result = append(result, info)
	}
	return result, nil
}

// AssetPropertyInfo asset_set 属性概况。
type AssetPropertyInfo struct {
	Name          string `json:"name"`
	Label         string `json:"label"`
	MediaType     string `json:"media_type"`
	SlotCount     int    `json:"slot_count"`
	RequiredCount int    `json:"required_count"`
}

// --- helpers ---

func propLabel(prop schema.PropertyDef) string {
	if prop.Semantic != nil && prop.Semantic.Alias != "" {
		return prop.Semantic.Alias
	}
	if prop.Description != "" {
		return prop.Description
	}
	return ""
}

func isAcceptedFormat(mimeType, fileName string, accepted []string) bool {
	// 从 mime 或文件名判断
	for _, fmt := range accepted {
		switch fmt {
		case "jpg", "jpeg":
			if mimeType == "image/jpeg" {
				return true
			}
		case "png":
			if mimeType == "image/png" {
				return true
			}
		case "webp":
			if mimeType == "image/webp" {
				return true
			}
		case "pdf":
			if mimeType == "application/pdf" {
				return true
			}
		}
		// fallback: 文件名后缀
		if len(fileName) > len(fmt)+1 {
			suffix := fileName[len(fileName)-len(fmt)-1:]
			if suffix == "."+fmt {
				return true
			}
		}
	}
	return false
}
