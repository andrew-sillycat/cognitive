package cognitive

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MemAssetStore 内存资产记录（开发/演示用），预填种子数据模拟部分已上传。
type MemAssetStore struct {
	mu      sync.RWMutex
	records []*AssetRecord
}

func NewMemAssetStore() *MemAssetStore {
	s := &MemAssetStore{}
	s.seed()
	return s
}

func (s *MemAssetStore) ListByEntity(_ context.Context, entityType, entityID, propertyName string) ([]*AssetRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*AssetRecord
	for _, r := range s.records {
		if r.EntityType == entityType && r.EntityID == entityID && r.PropertyName == propertyName {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *MemAssetStore) Create(_ context.Context, rec *AssetRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, rec)
	return nil
}

// seed 填充种子：模拟 Model Y 已有部分外观图片。
func (s *MemAssetStore) seed() {
	baseTime := time.Now().Add(-48 * time.Hour)
	entityID := "model_y_2025_long_range"

	// 外观已有 3/7：front_45, side, rear
	s.records = []*AssetRecord{
		{
			ID: "asset_001", EntityType: "VehicleTrim", EntityID: entityID,
			PropertyName: "exterior_photos", SubKey: "front_45",
			FileName: "front_45.jpg", FileSize: 2048000, MimeType: "image/jpeg",
			StoragePath: fmt.Sprintf("/VehicleTrim/%s/exterior/front_45.jpg", entityID),
			UploadedBy:  "采集系统", Status: "approved", CreatedAt: baseTime,
		},
		{
			ID: "asset_002", EntityType: "VehicleTrim", EntityID: entityID,
			PropertyName: "exterior_photos", SubKey: "side",
			FileName: "side.jpg", FileSize: 1850000, MimeType: "image/jpeg",
			StoragePath: fmt.Sprintf("/VehicleTrim/%s/exterior/side.jpg", entityID),
			UploadedBy:  "采集系统", Status: "approved", CreatedAt: baseTime,
		},
		{
			ID: "asset_003", EntityType: "VehicleTrim", EntityID: entityID,
			PropertyName: "exterior_photos", SubKey: "rear",
			FileName: "rear.jpg", FileSize: 1720000, MimeType: "image/jpeg",
			StoragePath: fmt.Sprintf("/VehicleTrim/%s/exterior/rear.jpg", entityID),
			UploadedBy:  "采集系统", Status: "approved", CreatedAt: baseTime,
		},
		// 内饰只有 1/7：dashboard
		{
			ID: "asset_004", EntityType: "VehicleTrim", EntityID: entityID,
			PropertyName: "interior_photos", SubKey: "dashboard",
			FileName: "dashboard.jpg", FileSize: 2100000, MimeType: "image/jpeg",
			StoragePath: fmt.Sprintf("/VehicleTrim/%s/interior/dashboard.jpg", entityID),
			UploadedBy:  "FDE-王明", Status: "approved", CreatedAt: baseTime.Add(24 * time.Hour),
		},
	}
}
