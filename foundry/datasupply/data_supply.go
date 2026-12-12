package datasupply

import (
	"context"
	"database/sql"
	"dintal.io/harvest/foundry/snapshot"
	platformerrors "dintal.io/harvest/platform/errors"
	"fmt"
	"time"
)

// --- T-005 数据供给页面后端 ---

// DataSupplyStore 数据源注册表持久化接口。
// 生产注入 PostgreSQL / SQLite 实现；测试可喂内存实现。
type DataSupplyStore interface {
	ListAll(ctx context.Context) ([]*DataSourceRecord, error)
	GetByID(ctx context.Context, id string) (*DataSourceRecord, error)
	Create(ctx context.Context, rec *DataSourceRecord) error
	Update(ctx context.Context, rec *DataSourceRecord) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateSchema(ctx context.Context, id string, objects []DataSourceObject) error
	ListPermissions(ctx context.Context, id string) ([]*DataSourcePermission, error)
}

// DataSourceRecord 数据源注册记录。
type DataSourceRecord struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Category     string             `json:"category"`            // db/api/mq/file
	Type         string             `json:"type"`                // mysql/pgsql/rest/kafka/s3...
	Level        string             `json:"level"`               // readwrite/read/schema
	Status       string             `json:"status"`              // ok/err/pending
	Connection   map[string]any     `json:"connection"`          // host/port/database or base_url etc
	ConnectorRef string             `json:"connector_ref"`       // connector 标识
	Objects      []DataSourceObject `json:"objects"`             // 表/端点/topic 列表
	Directory    *FileDirectoryInfo `json:"directory,omitempty"` // file 类型专有
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// DataSourceObject 数据源内的对象（表/端点/topic/文件模式）。
type DataSourceObject struct {
	Name         string               `json:"name"`
	Label        *string              `json:"label,omitempty"`         // 中文注释（表注释/端点别名）
	ExtractPath  string               `json:"extract_path,omitempty"`  // API 类型
	SchemaFormat string               `json:"schema_format,omitempty"` // MQ 类型
	Fields       []DataSourceObjField `json:"fields"`
	// MQ 专有
	ConsumerGroups []ConsumerGroupInfo `json:"consumer_groups,omitempty"`
}

// DataSourceObjField 对象内字段（含映射状态）。
type DataSourceObjField struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	MappedTo *string `json:"mapped_to"` // null = 未映射
}

// ConsumerGroupInfo MQ consumer group 状态。
type ConsumerGroupInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok/lag
	Lag    int    `json:"lag"`
}

// FileDirectoryInfo file 类型数据源的目录信息。
type FileDirectoryInfo struct {
	Format    string `json:"format"`
	Encoding  string `json:"encoding"`
	Delimiter string `json:"delimiter"`
	Strategy  string `json:"strategy"`
	Tree      string `json:"tree"`
}

// DataSourcePermission 数据源权限记录。
type DataSourcePermission struct {
	Role      string `json:"role"`
	Level     string `json:"level"`
	GrantedBy string `json:"granted_by"`
	Expires   string `json:"expires"`
}

// --- E-01~E-07 响应类型 ---

// DataSupplySummaryResponse E-01 顶部统计栏。
type DataSupplySummaryResponse struct {
	Total         int `json:"total"`
	Healthy       int `json:"healthy"`
	Error         int `json:"error"`
	Pending       int `json:"pending"`
	TotalFields   int `json:"total_fields"`
	MappedFields  int `json:"mapped_fields"`
	MappedPercent int `json:"mapped_percent"`
}

// DataSupplyListResponse E-02 数据源列表。
type DataSupplyListResponse struct {
	Sources        []DataSupplyListItem `json:"sources"`
	Total          int                  `json:"total"`
	CategoryCounts map[string]int       `json:"category_counts"`
}

// DataSupplyListItem E-02 列表项。
type DataSupplyListItem struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	Type          string  `json:"type"`
	Level         string  `json:"level"`
	Status        string  `json:"status"`
	ObjectCount   int     `json:"object_count"`
	FieldCount    int     `json:"field_count"`
	MappedCount   int     `json:"mapped_count"`
	Host          string  `json:"host"`
	Database      *string `json:"database"`
	LastRefreshed *string `json:"last_refreshed"`
}

// DataSupplyDetailResponse E-03 数据源详情。
type DataSupplyDetailResponse struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Category      string             `json:"category"`
	Type          string             `json:"type"`
	Level         string             `json:"level"`
	Status        string             `json:"status"`
	Host          string             `json:"host"`
	Database      *string            `json:"database,omitempty"`
	LastRefreshed *string            `json:"last_refreshed,omitempty"`
	Objects       []DataSourceObject `json:"objects,omitempty"`
	Topics        []DataSourceObject `json:"topics,omitempty"` // MQ 类型
	Directory     *FileDirectoryInfo `json:"directory,omitempty"`
}

// DataSupplyPermissionsResponse E-04 权限列表。
type DataSupplyPermissionsResponse struct {
	SourceID     string                  `json:"source_id"`
	SourceName   string                  `json:"source_name"`
	CurrentLevel string                  `json:"current_level"`
	Permissions  []*DataSourcePermission `json:"permissions"`
}

// DataSupplyRegisterRequest E-05 注册请求体。
type DataSupplyRegisterRequest struct {
	Name         string         `json:"name"`
	Category     string         `json:"category"`
	Type         string         `json:"type"`
	Connection   map[string]any `json:"connection"`
	ConnectorRef string         `json:"connector_ref"`
	Level        string         `json:"level"`
}

// DataSupplyRegisterResponse E-05 注册响应。
type DataSupplyRegisterResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// DataSupplyTestConnectionResponse E-06 测试连接响应。
type DataSupplyTestConnectionResponse struct {
	Success   bool   `json:"success"`
	LatencyMs *int   `json:"latency_ms"`
	Message   string `json:"message"`
}

// DataSupplyRefreshSchemaResponse E-07 刷新 Schema 响应。
type DataSupplyRefreshSchemaResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// --- DataSupplyService ---

// DataSupplyService 数据供给页面服务层。
type DataSupplyService struct {
	store    DataSupplyStore
	snapshot snapshot.Provider
	bindings MappingReader
}

func NewDataSupplyService(store DataSupplyStore, snapshot snapshot.Provider, bindings MappingReader) *DataSupplyService {
	return &DataSupplyService{store: store, snapshot: snapshot, bindings: bindings}
}

// GetSummary E-01: 顶部统计栏。
func (s *DataSupplyService) GetSummary(ctx context.Context) (*DataSupplySummaryResponse, error) {
	records, err := s.store.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("data_supply: list all: %w", err)
	}

	resp := &DataSupplySummaryResponse{Total: len(records)}
	for _, rec := range records {
		switch rec.Status {
		case "ok":
			resp.Healthy++
		case "err":
			resp.Error++
		case "pending":
			resp.Pending++
		}
		for _, obj := range rec.Objects {
			resp.TotalFields += len(obj.Fields)
			for _, f := range obj.Fields {
				if f.MappedTo != nil {
					resp.MappedFields++
				}
			}
		}
	}
	if resp.TotalFields > 0 {
		resp.MappedPercent = resp.MappedFields * 100 / resp.TotalFields
	}
	return resp, nil
}

// ListSources E-02: 数据源列表。
func (s *DataSupplyService) ListSources(ctx context.Context, category string) (*DataSupplyListResponse, error) {
	records, err := s.store.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("data_supply: list all: %w", err)
	}

	categoryCounts := make(map[string]int)
	// 固定 category 集合补零 — 保证前端 Tab 计数完整，缺失类别显式为 0（不靠动态键）。
	for _, c := range []string{"db", "api", "mq", "file", "upload"} {
		categoryCounts[c] = 0
	}
	items := make([]DataSupplyListItem, 0, len(records))

	for _, rec := range records {
		categoryCounts[rec.Category]++
		categoryCounts["all"]++

		if category != "" && category != "all" && rec.Category != category {
			continue
		}

		fieldCount, mappedCount := countFields(rec)
		item := DataSupplyListItem{
			ID:          rec.ID,
			Name:        rec.Name,
			Category:    rec.Category,
			Type:        rec.Type,
			Level:       rec.Level,
			Status:      rec.Status,
			ObjectCount: len(rec.Objects),
			FieldCount:  fieldCount,
			MappedCount: mappedCount,
			Host:        extractHost(rec.Connection),
		}
		if db, ok := rec.Connection["database"]; ok {
			dbStr := fmt.Sprintf("%v", db)
			item.Database = &dbStr
		}
		if !rec.UpdatedAt.IsZero() {
			lr := friendlyTime(rec.UpdatedAt)
			item.LastRefreshed = &lr
		}
		items = append(items, item)
	}

	return &DataSupplyListResponse{
		Sources:        items,
		Total:          len(items),
		CategoryCounts: categoryCounts,
	}, nil
}

// GetDetail E-03: 数据源详情。
func (s *DataSupplyService) GetDetail(ctx context.Context, id string) (*DataSupplyDetailResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	resp := &DataSupplyDetailResponse{
		ID:       rec.ID,
		Name:     rec.Name,
		Category: rec.Category,
		Type:     rec.Type,
		Level:    rec.Level,
		Status:   rec.Status,
		Host:     extractHost(rec.Connection),
	}
	if db, ok := rec.Connection["database"]; ok {
		dbStr := fmt.Sprintf("%v", db)
		resp.Database = &dbStr
	}
	if !rec.UpdatedAt.IsZero() {
		lr := friendlyTime(rec.UpdatedAt)
		resp.LastRefreshed = &lr
	}

	// 按 category 分配到不同字段
	switch rec.Category {
	case "mq":
		resp.Topics = rec.Objects
	default:
		resp.Objects = rec.Objects
	}
	resp.Directory = rec.Directory

	return resp, nil
}

// GetPermissions E-04: 权限列表。
func (s *DataSupplyService) GetPermissions(ctx context.Context, id string) (*DataSupplyPermissionsResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	perms, err := s.store.ListPermissions(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("data_supply: list permissions: %w", err)
	}
	if perms == nil {
		// 返回默认权限
		perms = []*DataSourcePermission{
			{Role: "DataArchitect", Level: "读写", GrantedBy: "系统默认", Expires: "永久"},
		}
	}

	return &DataSupplyPermissionsResponse{
		SourceID:     rec.ID,
		SourceName:   rec.Name,
		CurrentLevel: rec.Level,
		Permissions:  perms,
	}, nil
}

// Register E-05: 注册新数据源。
func (s *DataSupplyService) Register(ctx context.Context, req DataSupplyRegisterRequest) (*DataSupplyRegisterResponse, error) {
	if req.Name == "" {
		return nil, &platformerrors.ValidationError{Field: "name", Message: "数据源名称不能为空"}
	}
	if !isValidCategory(req.Category) {
		return nil, &platformerrors.ValidationError{Field: "category", Message: "无效类别，支持: db/api/mq/file"}
	}

	id := generateID("ds")
	rec := &DataSourceRecord{
		ID:           id,
		Name:         req.Name,
		Category:     req.Category,
		Type:         req.Type,
		Level:        defaultStr2(req.Level, "read"),
		Status:       "pending",
		Connection:   req.Connection,
		ConnectorRef: req.ConnectorRef,
		Objects:      []DataSourceObject{},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.store.Create(ctx, rec); err != nil {
		return nil, fmt.Errorf("data_supply: create: %w", err)
	}

	return &DataSupplyRegisterResponse{
		ID:      id,
		Name:    req.Name,
		Status:  "pending",
		Message: "已注册，正在发现 Schema...",
	}, nil
}

// TestConnection E-06: 测试连接（Phase 1: 模拟）。
func (s *DataSupplyService) TestConnection(ctx context.Context, id string) (*DataSupplyTestConnectionResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	// Phase 1: 基于当前 status 模拟
	if rec.Status == "err" {
		return &DataSupplyTestConnectionResponse{
			Success:   false,
			LatencyMs: nil,
			Message:   fmt.Sprintf("Connection refused: %s", extractHost(rec.Connection)),
		}, nil
	}

	latency := 45
	return &DataSupplyTestConnectionResponse{
		Success:   true,
		LatencyMs: &latency,
		Message:   "连接正常",
	}, nil
}

// RefreshSchema E-07: 刷新 Schema（Phase 1: 模拟异步）。
func (s *DataSupplyService) RefreshSchema(ctx context.Context, id string) (*DataSupplyRefreshSchemaResponse, error) {
	rec, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("data_supply: source %q not found", id)
	}

	return &DataSupplyRefreshSchemaResponse{
		Status:  "refreshing",
		Message: "Schema 刷新已启动，预计 10-30s 完成",
	}, nil
}

// --- helpers ---

func countFields(rec *DataSourceRecord) (total, mapped int) {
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

func extractHost(conn map[string]any) string {
	if conn == nil {
		return ""
	}
	if h, ok := conn["host"]; ok {
		host := fmt.Sprintf("%v", h)
		if p, ok := conn["port"]; ok {
			host += fmt.Sprintf(":%v", p)
		}
		return host
	}
	if u, ok := conn["base_url"]; ok {
		return fmt.Sprintf("%v", u)
	}
	if b, ok := conn["broker"]; ok {
		return fmt.Sprintf("%v", b)
	}
	if p, ok := conn["path"]; ok {
		return fmt.Sprintf("%v", p)
	}
	return ""
}

func friendlyTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh 前", int(d.Hours()))
	default:
		return fmt.Sprintf("%d天前", int(d.Hours()/24))
	}
}

// parseTimeCol 把 created_at/updated_at 列读成 time.Time。
// 兼容 SQLite/MySQL 驱动未开 parseTime 时返回的字符串，以及 NULL。
// 尝试多种常见格式：RFC3339、SQLite 默认、MySQL DATETIME。
func parseTimeCol(v sql.NullString) time.Time {
	if !v.Valid || v.String == "" {
		return time.Time{}
	}
	s := v.String
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func isValidCategory(cat string) bool {
	switch cat {
	case "db", "api", "mq", "file":
		return true
	}
	return false
}

func defaultStr2(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
