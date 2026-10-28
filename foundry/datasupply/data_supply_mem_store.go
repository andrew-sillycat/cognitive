package datasupply

import (
	"context"
	"fmt"
	"sync"
)

// MemDataSupplyStore 内存实现（开发/演示用），预填种子数据。
type MemDataSupplyStore struct {
	mu          sync.RWMutex
	records     map[string]*DataSourceRecord
	permissions map[string][]*DataSourcePermission
}

func NewMemDataSupplyStore() *MemDataSupplyStore {
	s := &MemDataSupplyStore{
		records:     make(map[string]*DataSourceRecord),
		permissions: make(map[string][]*DataSourcePermission),
	}
	s.seed()
	return s
}

// NewEmptyMemDataSupplyStore is intended for focused tests and local wiring
// that must control the complete source set without demo seed records.
func NewEmptyMemDataSupplyStore() *MemDataSupplyStore {
	return &MemDataSupplyStore{
		records:     make(map[string]*DataSourceRecord),
		permissions: make(map[string][]*DataSourcePermission),
	}
}

func (s *MemDataSupplyStore) ListAll(_ context.Context) ([]*DataSourceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*DataSourceRecord, 0, len(s.records))
	for _, r := range s.records {
		out = append(out, r)
	}
	return out, nil
}

func (s *MemDataSupplyStore) GetByID(_ context.Context, id string) (*DataSourceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.records[id], nil
}

func (s *MemDataSupplyStore) Create(_ context.Context, rec *DataSourceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[rec.ID]; exists {
		return fmt.Errorf("datasource %q already exists", rec.ID)
	}
	s.records[rec.ID] = rec
	return nil
}

func (s *MemDataSupplyStore) Update(_ context.Context, rec *DataSourceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[rec.ID]; !exists {
		return fmt.Errorf("datasource %q not found", rec.ID)
	}
	s.records[rec.ID] = rec
	return nil
}

func (s *MemDataSupplyStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.records, id)
	delete(s.permissions, id)
	return nil
}

func (s *MemDataSupplyStore) UpdateStatus(_ context.Context, id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.records[id]; ok {
		rec.Status = status
	}
	return nil
}

func (s *MemDataSupplyStore) UpdateSchema(_ context.Context, id string, objects []DataSourceObject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.records[id]; ok {
		rec.Objects = objects
	}
	return nil
}

func (s *MemDataSupplyStore) ListPermissions(_ context.Context, id string) ([]*DataSourcePermission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.permissions[id], nil
}

// seed 填充种子数据（对标契约文档示例）。
func (s *MemDataSupplyStore) seed() {
	m := func(v string) *string { return &v }

	s.records["s1"] = &DataSourceRecord{
		ID: "s1", Name: "ERP 订单库", Category: "db", Type: "MySQL",
		Level: "readwrite", Status: "ok",
		Connection: map[string]any{"host": "erp.internal", "port": 3306, "database": "erp_prod"},
		Objects: []DataSourceObject{
			{Name: "orders", Fields: []DataSourceObjField{
				{Name: "customer_id", Type: "varchar(32)", MappedTo: m("Customer.identity")},
				{Name: "order_no", Type: "varchar(64)", MappedTo: m("Order.order_no")},
				{Name: "amount", Type: "decimal(12,2)", MappedTo: m("Order.amount")},
				{Name: "created_at", Type: "datetime", MappedTo: nil},
			}},
			{Name: "order_items", Fields: []DataSourceObjField{
				{Name: "item_id", Type: "varchar(32)", MappedTo: m("OrderItem.item_id")},
				{Name: "sku", Type: "varchar(32)", MappedTo: nil},
			}},
		},
	}

	s.records["s2"] = &DataSourceRecord{
		ID: "s2", Name: "CRM 系统", Category: "api", Type: "REST",
		Level: "read", Status: "ok",
		Connection: map[string]any{"base_url": "https://api.crm.corp.com"},
		Objects: []DataSourceObject{
			{Name: "GET /customers", ExtractPath: "$.data.items[*]", Fields: []DataSourceObjField{
				{Name: "$.id", Type: "string", MappedTo: m("Customer.identity")},
				{Name: "$.name", Type: "string", MappedTo: m("Customer.name")},
				{Name: "$.region", Type: "string", MappedTo: m("Customer.region")},
				{Name: "$.industry", Type: "string", MappedTo: nil},
			}},
		},
	}

	s.records["s3"] = &DataSourceRecord{
		ID: "s3", Name: "车型图库 API", Category: "api", Type: "REST",
		Level: "read", Status: "ok",
		Connection: map[string]any{"base_url": "https://img.auto.internal/v2"},
		Objects: []DataSourceObject{
			{Name: "GET /models/{id}/photos", ExtractPath: "$.photos[*]", Fields: []DataSourceObjField{
				{Name: "$.category", Type: "string", MappedTo: m("Vehicle.exterior_photos")},
				{Name: "$.url", Type: "string", MappedTo: m("Vehicle.exterior_photos")},
				{Name: "$.angle", Type: "string", MappedTo: nil},
				{Name: "$.resolution", Type: "string", MappedTo: nil},
			}},
		},
	}

	s.records["s4"] = &DataSourceRecord{
		ID: "s4", Name: "订单事件流", Category: "mq", Type: "Kafka",
		Level: "read", Status: "ok",
		Connection: map[string]any{"broker": "kafka.internal:9092"},
		Objects: []DataSourceObject{
			{Name: "order-events", SchemaFormat: "Avro", Fields: []DataSourceObjField{
				{Name: "order_id", Type: "string", MappedTo: m("Order.order_no")},
				{Name: "event_type", Type: "enum", MappedTo: nil},
				{Name: "amount", Type: "double", MappedTo: m("Order.amount")},
			}, ConsumerGroups: []ConsumerGroupInfo{
				{Name: "order-processor", Status: "ok", Lag: 0},
				{Name: "analytics-sink", Status: "lag", Lag: 120},
			}},
		},
	}

	s.records["s5"] = &DataSourceRecord{
		ID: "s5", Name: "供应商数据湖", Category: "file", Type: "S3",
		Level: "read", Status: "ok",
		Connection: map[string]any{"path": "s3://data-lake/suppliers/"},
		Directory: &FileDirectoryInfo{
			Format: "CSV", Encoding: "UTF-8", Delimiter: ",",
			Strategy: "按文件修改时间 · 每日扫描",
			Tree:     "suppliers/\n  ├─ 2026-06-01.csv (128KB · 已解析)\n  ├─ 2026-06-10.csv (135KB · 已解析)\n  └─ 2026-06-11.csv (130KB · 待解析)",
		},
		Objects: []DataSourceObject{
			{Name: "suppliers/*.csv", Fields: []DataSourceObjField{
				{Name: "supplier_id", Type: "string", MappedTo: m("Supplier.identity")},
				{Name: "supplier_name", Type: "string", MappedTo: m("Supplier.name")},
				{Name: "contact_phone", Type: "string", MappedTo: nil},
			}},
		},
	}

	s.records["s6"] = &DataSourceRecord{
		ID: "s6", Name: "DMS 经销商管理", Category: "db", Type: "MySQL",
		Level: "read", Status: "err",
		Connection: map[string]any{"host": "dms.internal", "port": 3306, "database": "dms_prod"},
		Objects: []DataSourceObject{
			{Name: "dealers", Fields: []DataSourceObjField{
				{Name: "dealer_id", Type: "varchar(32)", MappedTo: m("Dealer.identity")},
				{Name: "name", Type: "varchar(128)", MappedTo: m("Dealer.name")},
				{Name: "region", Type: "varchar(64)", MappedTo: nil},
			}},
		},
	}

	// 权限种子
	s.permissions["s1"] = []*DataSourcePermission{
		{Role: "DataArchitect", Level: "读写", GrantedBy: "系统默认", Expires: "永久"},
		{Role: "FDE-张三", Level: "读取", GrantedBy: "李总", Expires: "2027-01"},
		{Role: "Agent:订单处理", Level: "读写(审批中)", GrantedBy: "—", Expires: "—"},
	}
}
