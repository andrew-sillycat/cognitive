package harvestschedule

import (
	"context"
	"sync"
)

// ScheduleStore 调度存储接口。仿 collector.CollectorStore。
// List 返回全量；过滤/分页在 handler 层做（与 lineage 模式一致）。
type ScheduleStore interface {
	Save(ctx context.Context, s ScheduleItem) error
	Get(ctx context.Context, id string) (*ScheduleItem, error)
	List(ctx context.Context) ([]ScheduleItem, error)
	Delete(ctx context.Context, id string) error
}

// MemScheduleStore 内存实现，sync.RWMutex + map。
type MemScheduleStore struct {
	mu  sync.RWMutex
	mem map[string]ScheduleItem
}

func NewMemScheduleStore() *MemScheduleStore {
	return &MemScheduleStore{mem: map[string]ScheduleItem{}}
}

func (s *MemScheduleStore) Save(_ context.Context, item ScheduleItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mem[item.ID] = item
	return nil
}

func (s *MemScheduleStore) Get(_ context.Context, id string) (*ScheduleItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.mem[id]
	if !ok {
		return nil, nil
	}
	v := item
	return &v, nil
}

func (s *MemScheduleStore) List(_ context.Context) ([]ScheduleItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ScheduleItem, 0, len(s.mem))
	for _, v := range s.mem {
		out = append(out, v)
	}
	return out, nil
}

func (s *MemScheduleStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.mem, id)
	return nil
}

// DataSourceInfoProvider 数据源信息提供者。
// 给 ScheduleItem 补 src_name/host/src_type/src_cat 等衍生字段，
// 以及为新建调度弹窗提供对象列表（表/端点/路径）。
//
// 现状（Gap）：cognitive.DataSourceService 只暴露 ListDataSources（仅 Key/Name/FieldCount/Status）
// 与 GetDataSourceSchema（字段列表）。host/src_type/src_cat 暂无来源，先用桩实现返回空串，
// Objects 先返回空 items。后续补真实数据源元信息后替换实现。
type DataSourceInfoProvider interface {
	// Info 按 src_id 返回数据源基本信息（name/type/category/host/db/status）。
	Info(ctx context.Context, srcID string) (DataSourceInfo, error)
	// Objects 返回数据源下的对象列表（表名/端点/路径），用于采集范围勾选。
	Objects(ctx context.Context, srcID string) ([]string, error)
}

// DataSourceInfo 数据源基本信息。
type DataSourceInfo struct {
	Name     string
	Type     string // Oracle / REST / OBS / PgSQL ...
	Category string // db | api | file | mq | upload
	Host     string
	DB       string
	Status   string // ok | err | pending
}

// NoopDataSourceInfoProvider 桩实现，返回空信息与空对象列表。
// 用于数据源元信息接口未就绪前的装配占位。
type NoopDataSourceInfoProvider struct{}

func (NoopDataSourceInfoProvider) Info(_ context.Context, _ string) (DataSourceInfo, error) {
	return DataSourceInfo{Status: "pending"}, nil
}

func (NoopDataSourceInfoProvider) Objects(_ context.Context, _ string) ([]string, error) {
	return []string{}, nil
}
