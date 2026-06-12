package cognitive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// MySQLDataSupplyStore 数据源注册表的 MySQL 持久化实现。
type MySQLDataSupplyStore struct {
	db *sql.DB
}

func NewMySQLDataSupplyStore(db *sql.DB) *MySQLDataSupplyStore {
	return &MySQLDataSupplyStore{db: db}
}

func (s *MySQLDataSupplyStore) ListAll(ctx context.Context) ([]*DataSourceRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at FROM data_source ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("data_supply_store: list: %w", err)
	}
	defer rows.Close()

	var records []*DataSourceRecord
	for rows.Next() {
		rec, err := s.scanSource(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}

	for _, rec := range records {
		if err := s.loadObjects(ctx, rec); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (s *MySQLDataSupplyStore) GetByID(ctx context.Context, id string) (*DataSourceRecord, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at FROM data_source WHERE id = ?`, id)
	rec, err := s.scanSourceRow(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("data_supply_store: get %s: %w", id, err)
	}
	if err := s.loadObjects(ctx, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *MySQLDataSupplyStore) Create(ctx context.Context, rec *DataSourceRecord) error {
	connJSON, _ := json.Marshal(rec.Connection)
	var dirJSON []byte
	if rec.Directory != nil {
		dirJSON, _ = json.Marshal(rec.Directory)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("data_supply_store: begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO data_source (id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.Name, rec.Category, rec.Type, rec.Level, rec.Status,
		string(connJSON), rec.ConnectorRef, dsNullableJSON(dirJSON),
		rec.CreatedAt, rec.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("data_supply_store: insert source: %w", err)
	}

	for _, obj := range rec.Objects {
		objID, err := s.insertObject(ctx, tx, rec.ID, &obj)
		if err != nil {
			return err
		}
		for _, f := range obj.Fields {
			if err := s.insertField(ctx, tx, objID, rec.ID, &f); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *MySQLDataSupplyStore) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE data_source SET status = ?, updated_at = NOW() WHERE id = ?`, status, id)
	return err
}

// Update E-08: 更新数据源元信息（name, level, connection, connector_ref）。
func (s *MySQLDataSupplyStore) Update(ctx context.Context, rec *DataSourceRecord) error {
	connJSON, _ := json.Marshal(rec.Connection)
	_, err := s.db.ExecContext(ctx,
		`UPDATE data_source SET name = ?, level = ?, connection = ?, connector_ref = ?, updated_at = NOW() WHERE id = ?`,
		rec.Name, rec.Level, string(connJSON), rec.ConnectorRef, rec.ID,
	)
	return err
}

// Delete E-09: 删除数据源及其 objects/fields。
func (s *MySQLDataSupplyStore) Delete(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	tx.ExecContext(ctx, `DELETE FROM data_source_field WHERE source_id = ?`, id)
	tx.ExecContext(ctx, `DELETE FROM data_source_object WHERE source_id = ?`, id)
	tx.ExecContext(ctx, `DELETE FROM data_source_permission WHERE source_id = ?`, id)
	tx.ExecContext(ctx, `DELETE FROM data_source WHERE id = ?`, id)

	return tx.Commit()
}

func (s *MySQLDataSupplyStore) UpdateSchema(ctx context.Context, id string, objects []DataSourceObject) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	tx.ExecContext(ctx, `DELETE FROM data_source_field WHERE source_id = ?`, id)
	tx.ExecContext(ctx, `DELETE FROM data_source_object WHERE source_id = ?`, id)

	for _, obj := range objects {
		objID, err := s.insertObject(ctx, tx, id, &obj)
		if err != nil {
			return err
		}
		for _, f := range obj.Fields {
			if err := s.insertField(ctx, tx, objID, id, &f); err != nil {
				return err
			}
		}
	}
	tx.ExecContext(ctx, `UPDATE data_source SET updated_at = NOW() WHERE id = ?`, id)
	return tx.Commit()
}

func (s *MySQLDataSupplyStore) ListPermissions(ctx context.Context, id string) ([]*DataSourcePermission, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT role, level, granted_by, expires FROM data_source_permission WHERE source_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []*DataSourcePermission
	for rows.Next() {
		p := &DataSourcePermission{}
		if err := rows.Scan(&p.Role, &p.Level, &p.GrantedBy, &p.Expires); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, nil
}

// --- internal helpers ---

func (s *MySQLDataSupplyStore) loadObjects(ctx context.Context, rec *DataSourceRecord) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, label, extract_path, schema_format, consumer_groups FROM data_source_object WHERE source_id = ? ORDER BY id`, rec.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var objID int64
		obj := DataSourceObject{}
		var label, extractPath, schemaFormat sql.NullString
		var cgJSON sql.NullString
		if err := rows.Scan(&objID, &obj.Name, &label, &extractPath, &schemaFormat, &cgJSON); err != nil {
			return err
		}
		if label.Valid {
			obj.Label = &label.String
		}
		obj.ExtractPath = extractPath.String
		obj.SchemaFormat = schemaFormat.String
		if cgJSON.Valid && cgJSON.String != "" {
			json.Unmarshal([]byte(cgJSON.String), &obj.ConsumerGroups)
		}

		frows, err := s.db.QueryContext(ctx, `SELECT name, type, mapped_to FROM data_source_field WHERE object_id = ? ORDER BY id`, objID)
		if err != nil {
			return err
		}
		for frows.Next() {
			f := DataSourceObjField{}
			var mappedTo sql.NullString
			if err := frows.Scan(&f.Name, &f.Type, &mappedTo); err != nil {
				frows.Close()
				return err
			}
			if mappedTo.Valid {
				f.MappedTo = &mappedTo.String
			}
			obj.Fields = append(obj.Fields, f)
		}
		frows.Close()
		rec.Objects = append(rec.Objects, obj)
	}
	return nil
}

func (s *MySQLDataSupplyStore) insertObject(ctx context.Context, tx *sql.Tx, sourceID string, obj *DataSourceObject) (int64, error) {
	var cgJSON []byte
	if len(obj.ConsumerGroups) > 0 {
		cgJSON, _ = json.Marshal(obj.ConsumerGroups)
	}
	var labelVal interface{}
	if obj.Label != nil {
		labelVal = *obj.Label
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO data_source_object (source_id, name, label, extract_path, schema_format, consumer_groups) VALUES (?, ?, ?, ?, ?, ?)`,
		sourceID, obj.Name, labelVal, dsNullStr(obj.ExtractPath), dsNullStr(obj.SchemaFormat), dsNullableJSON(cgJSON),
	)
	if err != nil {
		return 0, fmt.Errorf("data_supply_store: insert object: %w", err)
	}
	return res.LastInsertId()
}

func (s *MySQLDataSupplyStore) insertField(ctx context.Context, tx *sql.Tx, objectID int64, sourceID string, f *DataSourceObjField) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO data_source_field (object_id, source_id, name, type, mapped_to) VALUES (?, ?, ?, ?, ?)`,
		objectID, sourceID, f.Name, f.Type, f.MappedTo,
	)
	return err
}

func (s *MySQLDataSupplyStore) scanSource(rows *sql.Rows) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON sql.NullString
	var connectorRef sql.NullString
	if err := rows.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, err
	}
	rec.ConnectorRef = connectorRef.String
	if connJSON.Valid {
		json.Unmarshal([]byte(connJSON.String), &rec.Connection)
	}
	if dirJSON.Valid && dirJSON.String != "" {
		rec.Directory = &FileDirectoryInfo{}
		json.Unmarshal([]byte(dirJSON.String), rec.Directory)
	}
	return rec, nil
}

func (s *MySQLDataSupplyStore) scanSourceRow(row *sql.Row) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON sql.NullString
	var connectorRef sql.NullString
	if err := row.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, err
	}
	rec.ConnectorRef = connectorRef.String
	if connJSON.Valid {
		json.Unmarshal([]byte(connJSON.String), &rec.Connection)
	}
	if dirJSON.Valid && dirJSON.String != "" {
		rec.Directory = &FileDirectoryInfo{}
		json.Unmarshal([]byte(dirJSON.String), rec.Directory)
	}
	return rec, nil
}

func dsNullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func dsNullableJSON(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

// SeedDucha 督查场景种子数据（仅在表空时写入）。
func (s *MySQLDataSupplyStore) SeedDucha(ctx context.Context) error {
	var count int
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_source`).Scan(&count)
	if count > 0 {
		return nil // 已有数据，跳过
	}

	now := time.Now()
	m := func(v string) *string { return &v }

	seeds := []*DataSourceRecord{
		{
			ID: "ds-ducha-01", Name: "督查编码系统", Category: "db", Type: "Oracle",
			Level: "readwrite", Status: "ok",
			Connection:  map[string]any{"host": "10.8.1.50", "port": 1521, "database": "DUCHA_PROD", "service_name": "ducha"},
			CreatedAt:   now.Add(-30 * time.Minute),
			UpdatedAt:   now.Add(-30 * time.Minute),
			Objects:     s.duchaObjects(m),
		},
		{
			ID: "ds-ducha-02", Name: "组织人事系统", Category: "api", Type: "REST",
			Level: "read", Status: "ok",
			Connection: map[string]any{"base_url": "https://hr.gov.internal/api/v2"},
			CreatedAt:  now.Add(-6 * time.Hour),
			UpdatedAt:  now.Add(-6 * time.Hour),
			Objects: []DataSourceObject{
				{Name: "GET /orgs", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "org_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
					{Name: "org_name", Type: "varchar(128)", MappedTo: m("UnitHolder.name")},
					{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "org_level", Type: "int", MappedTo: m("UnitHolder.level")},
					{Name: "leader", Type: "varchar(64)", MappedTo: m("UnitHolder.leader")},
				}},
				{Name: "GET /staffs", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "staff_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
					{Name: "name", Type: "varchar(64)", MappedTo: m("UnitHolder.name")},
					{Name: "dept_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "position", Type: "varchar(64)", MappedTo: m("UnitHolder.position")},
					{Name: "phone", Type: "varchar(20)", MappedTo: nil},
				}},
				{Name: "GET /roles", ExtractPath: "$.data[*]", Fields: []DataSourceObjField{
					{Name: "role_id", Type: "varchar(32)", MappedTo: nil},
					{Name: "role_name", Type: "varchar(64)", MappedTo: nil},
					{Name: "staff_ids", Type: "json", MappedTo: nil},
					{Name: "permissions", Type: "json", MappedTo: m("UnitHolder.permissions")},
					{Name: "scope", Type: "varchar(32)", MappedTo: nil},
				}},
			},
		},
		{
			ID: "ds-ducha-03", Name: "公文流转系统", Category: "db", Type: "Oracle",
			Level: "read", Status: "ok",
			Connection: map[string]any{"host": "10.8.1.51", "port": 1521, "database": "GW_PROD", "service_name": "gongwen"},
			CreatedAt:  now.Add(-3 * time.Hour),
			UpdatedAt:  now.Add(-3 * time.Hour),
			Objects:    s.gongwenObjects(m),
		},
		{
			ID: "ds-ducha-04", Name: "AI 审核服务", Category: "api", Type: "REST",
			Level: "read", Status: "ok",
			Connection: map[string]any{"base_url": "https://ai-review.gov.internal/v1"},
			CreatedAt:  now,
			UpdatedAt:  now,
			Objects: []DataSourceObject{
				{Name: "POST /review/check", ExtractPath: "$.result", Fields: []DataSourceObjField{
					{Name: "task_id", Type: "varchar(64)", MappedTo: m("CheckRecord.task_ref")},
					{Name: "score", Type: "decimal(5,2)", MappedTo: m("CheckRecord.score")},
					{Name: "conclusion", Type: "varchar(32)", MappedTo: m("CheckRecord.conclusion")},
					{Name: "detail", Type: "json", MappedTo: nil},
				}},
				{Name: "POST /review/feedback-quality", ExtractPath: "$.result", Fields: []DataSourceObjField{
					{Name: "feedback_id", Type: "varchar(64)", MappedTo: m("Feedback.identity")},
					{Name: "quality_score", Type: "decimal(5,2)", MappedTo: m("Feedback.quality_score")},
					{Name: "issues", Type: "json", MappedTo: m("Feedback.issues")},
				}},
				{Name: "GET /review/stats", ExtractPath: "$.data", Fields: []DataSourceObjField{
					{Name: "total_reviewed", Type: "int", MappedTo: nil},
					{Name: "pass_rate", Type: "decimal(5,2)", MappedTo: nil},
					{Name: "avg_score", Type: "decimal(5,2)", MappedTo: nil},
				}},
			},
		},
		{
			ID: "ds-ducha-05", Name: "附件存储 NAS", Category: "file", Type: "NAS",
			Level: "read", Status: "pending",
			Connection: map[string]any{"path": "//nas.gov.internal/ducha-attachments/"},
			CreatedAt:  now,
			UpdatedAt:  now,
			Directory: &FileDirectoryInfo{
				Format: "Mixed", Encoding: "UTF-8", Delimiter: "",
				Strategy: "待配置",
				Tree:     "ducha-attachments/\n  └─ (待接入)",
			},
			Objects: []DataSourceObject{},
		},
	}

	for _, rec := range seeds {
		if err := s.Create(ctx, rec); err != nil {
			return fmt.Errorf("seed ducha datasource %s: %w", rec.ID, err)
		}
	}

	// 权限种子
	perms := []struct {
		sourceID string
		perms    []*DataSourcePermission
	}{
		{"ds-ducha-01", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读写", GrantedBy: "系统默认", Expires: "永久"},
			{Role: "督查员", Level: "读取", GrantedBy: "系统默认", Expires: "永久"},
		}},
		{"ds-ducha-02", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读取", GrantedBy: "人事系统对接", Expires: "永久"},
		}},
		{"ds-ducha-03", []*DataSourcePermission{
			{Role: "督查管理员", Level: "读取", GrantedBy: "公文系统对接", Expires: "永久"},
		}},
	}

	for _, p := range perms {
		for _, perm := range p.perms {
			s.db.ExecContext(ctx, `INSERT INTO data_source_permission (source_id, role, level, granted_by, expires) VALUES (?, ?, ?, ?, ?)`,
				p.sourceID, perm.Role, perm.Level, perm.GrantedBy, perm.Expires)
		}
	}

	return nil
}

// duchaObjects 督查编码系统 20 表 · 180 字段 · 映射 120/180
func (s *MySQLDataSupplyStore) duchaObjects(m func(string) *string) []DataSourceObject {
	l := func(s string) *string { return &s }
	return []DataSourceObject{
		{Name: "SPECIAL_ITEM", Label: l("督查专项表"), Fields: []DataSourceObjField{
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("SpecialItem.identity")},
			{Name: "item_name", Type: "varchar(256)", MappedTo: m("SpecialItem.name")},
			{Name: "item_code", Type: "varchar(64)", MappedTo: m("SpecialItem.code")},
			{Name: "category", Type: "varchar(32)", MappedTo: m("SpecialItem.category")},
			{Name: "priority", Type: "varchar(16)", MappedTo: m("SpecialItem.priority")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("SpecialItem.status")},
			{Name: "source_doc", Type: "varchar(128)", MappedTo: m("SpecialItem.source_doc")},
			{Name: "created_by", Type: "varchar(64)", MappedTo: m("SpecialItem.created_by")},
			{Name: "created_at", Type: "datetime", MappedTo: m("SpecialItem.created_at")},
			{Name: "deadline", Type: "datetime", MappedTo: m("SpecialItem.deadline")},
		}},
		{Name: "TASK", Label: l("督查任务表"), Fields: []DataSourceObjField{
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("Task.item_ref")},
			{Name: "task_name", Type: "varchar(256)", MappedTo: m("Task.name")},
			{Name: "task_type", Type: "varchar(32)", MappedTo: m("Task.type")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Task.status")},
			{Name: "progress", Type: "int", MappedTo: m("Task.progress")},
			{Name: "assigned_unit", Type: "varchar(64)", MappedTo: nil},
			{Name: "assigned_person", Type: "varchar(64)", MappedTo: nil},
			{Name: "start_date", Type: "datetime", MappedTo: m("Task.start_date")},
			{Name: "due_date", Type: "datetime", MappedTo: m("Task.due_date")},
		}},
		{Name: "UNIT_HOLDER", Label: l("责任单位表"), Fields: []DataSourceObjField{
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "unit_name", Type: "varchar(128)", MappedTo: m("UnitHolder.name")},
			{Name: "unit_type", Type: "varchar(32)", MappedTo: m("UnitHolder.type")},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "leader", Type: "varchar(64)", MappedTo: m("UnitHolder.leader")},
			{Name: "contact_phone", Type: "varchar(20)", MappedTo: nil},
			{Name: "level", Type: "int", MappedTo: m("UnitHolder.level")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("UnitHolder.status")},
		}},
		{Name: "FEEDBACK_NODE", Label: l("反馈节点表"), Fields: []DataSourceObjField{
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.identity")},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.task_ref")},
			{Name: "node_type", Type: "varchar(32)", MappedTo: m("FeedbackNode.type")},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("FeedbackNode.unit_ref")},
			{Name: "due_date", Type: "datetime", MappedTo: m("FeedbackNode.due_date")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("FeedbackNode.status")},
			{Name: "reminder_count", Type: "int", MappedTo: nil},
			{Name: "last_reminded", Type: "datetime", MappedTo: nil},
		}},
		{Name: "FEEDBACK", Label: l("反馈记录表"), Fields: []DataSourceObjField{
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Feedback.identity")},
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("Feedback.node_ref")},
			{Name: "content", Type: "text", MappedTo: m("Feedback.content")},
			{Name: "submit_time", Type: "datetime", MappedTo: m("Feedback.submit_time")},
			{Name: "submitter", Type: "varchar(64)", MappedTo: m("Feedback.submitter")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Feedback.status")},
			{Name: "quality_score", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "attachments", Type: "json", MappedTo: nil},
			{Name: "review_result", Type: "varchar(16)", MappedTo: m("Feedback.review_result")},
			{Name: "reviewer", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "MEASURE", Label: l("措施表"), Fields: []DataSourceObjField{
			{Name: "measure_id", Type: "varchar(32)", MappedTo: m("Measure.identity")},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Measure.feedback_ref")},
			{Name: "description", Type: "text", MappedTo: m("Measure.description")},
			{Name: "responsible", Type: "varchar(64)", MappedTo: m("Measure.responsible")},
			{Name: "target_date", Type: "datetime", MappedTo: m("Measure.target_date")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Measure.status")},
			{Name: "completion_pct", Type: "int", MappedTo: nil},
			{Name: "evidence", Type: "json", MappedTo: nil},
		}},
		{Name: "IMPLEMENTATION", Label: l("落实记录表"), Fields: []DataSourceObjField{
			{Name: "impl_id", Type: "varchar(32)", MappedTo: m("Implementation.identity")},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Implementation.feedback_ref")},
			{Name: "type", Type: "varchar(32)", MappedTo: m("Implementation.type")},
			{Name: "description", Type: "text", MappedTo: m("Implementation.description")},
			{Name: "executor", Type: "varchar(64)", MappedTo: m("Implementation.executor")},
			{Name: "start_date", Type: "datetime", MappedTo: nil},
			{Name: "end_date", Type: "datetime", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Implementation.status")},
			{Name: "result", Type: "text", MappedTo: m("Implementation.result")},
		}},
		{Name: "CHECK_RECORD", Label: l("复核记录表"), Fields: []DataSourceObjField{
			{Name: "check_id", Type: "varchar(32)", MappedTo: m("CheckRecord.identity")},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("CheckRecord.task_ref")},
			{Name: "checker", Type: "varchar(64)", MappedTo: m("CheckRecord.checker")},
			{Name: "check_time", Type: "datetime", MappedTo: m("CheckRecord.check_time")},
			{Name: "check_type", Type: "varchar(32)", MappedTo: m("CheckRecord.type")},
			{Name: "score", Type: "decimal(5,2)", MappedTo: m("CheckRecord.score")},
			{Name: "conclusion", Type: "varchar(32)", MappedTo: m("CheckRecord.conclusion")},
			{Name: "issues", Type: "json", MappedTo: nil},
			{Name: "suggestions", Type: "text", MappedTo: nil},
		}},
		{Name: "REMINDER", Label: l("催办记录表"), Fields: []DataSourceObjField{
			{Name: "reminder_id", Type: "varchar(32)", MappedTo: m("Reminder.identity")},
			{Name: "node_id", Type: "varchar(32)", MappedTo: m("Reminder.node_ref")},
			{Name: "reminder_type", Type: "varchar(16)", MappedTo: m("Reminder.type")},
			{Name: "send_time", Type: "datetime", MappedTo: m("Reminder.send_time")},
			{Name: "recipient", Type: "varchar(64)", MappedTo: m("Reminder.recipient")},
			{Name: "channel", Type: "varchar(16)", MappedTo: nil},
			{Name: "content", Type: "text", MappedTo: nil},
			{Name: "ack_time", Type: "datetime", MappedTo: nil},
		}},
		{Name: "INSTRUCTION", Label: l("批示表"), Fields: []DataSourceObjField{
			{Name: "instruction_id", Type: "varchar(32)", MappedTo: m("Instruction.identity")},
			{Name: "item_id", Type: "varchar(32)", MappedTo: m("Instruction.item_ref")},
			{Name: "instructor", Type: "varchar(64)", MappedTo: m("Instruction.instructor")},
			{Name: "content", Type: "text", MappedTo: m("Instruction.content")},
			{Name: "instruct_time", Type: "datetime", MappedTo: m("Instruction.instruct_time")},
			{Name: "priority", Type: "varchar(16)", MappedTo: m("Instruction.priority")},
			{Name: "target_units", Type: "json", MappedTo: nil},
			{Name: "deadline", Type: "datetime", MappedTo: m("Instruction.deadline")},
			{Name: "status", Type: "varchar(16)", MappedTo: m("Instruction.status")},
		}},
		{Name: "OFFICIAL_DOC", Label: l("公文件表"), Fields: []DataSourceObjField{
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "doc_no", Type: "varchar(64)", MappedTo: m("OfficialDoc.doc_no")},
			{Name: "title", Type: "varchar(256)", MappedTo: m("OfficialDoc.title")},
			{Name: "doc_type", Type: "varchar(32)", MappedTo: m("OfficialDoc.type")},
			{Name: "issuer", Type: "varchar(64)", MappedTo: m("OfficialDoc.issuer")},
			{Name: "issue_date", Type: "datetime", MappedTo: m("OfficialDoc.issue_date")},
			{Name: "urgency", Type: "varchar(16)", MappedTo: nil},
			{Name: "security_level", Type: "varchar(16)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("OfficialDoc.status")},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
		}},
		{Name: "DOC_COMMENT", Label: l("公文意见表"), Fields: []DataSourceObjField{
			{Name: "comment_id", Type: "varchar(32)", MappedTo: m("DocComment.identity")},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("DocComment.doc_ref")},
			{Name: "commenter", Type: "varchar(64)", MappedTo: m("DocComment.commenter")},
			{Name: "content", Type: "text", MappedTo: m("DocComment.content")},
			{Name: "comment_time", Type: "datetime", MappedTo: m("DocComment.comment_time")},
			{Name: "comment_type", Type: "varchar(16)", MappedTo: nil},
		}},
		{Name: "TASK_ASSIGNMENT", Label: l("任务分配表"), Fields: []DataSourceObjField{
			{Name: "assign_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "assign_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "assigned_at", Type: "datetime", MappedTo: nil},
			{Name: "assigned_by", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "ITEM_CATEGORY", Label: l("专项分类表"), Fields: []DataSourceObjField{
			{Name: "category_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "category_name", Type: "varchar(64)", MappedTo: m("SpecialItem.category")},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "sort_order", Type: "int", MappedTo: nil},
			{Name: "icon", Type: "varchar(64)", MappedTo: nil},
			{Name: "description", Type: "text", MappedTo: nil},
		}},
		{Name: "TASK_PROGRESS_LOG", Label: l("进度日志表"), Fields: []DataSourceObjField{
			{Name: "log_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "task_id", Type: "varchar(32)", MappedTo: m("Task.identity")},
			{Name: "old_progress", Type: "int", MappedTo: nil},
			{Name: "new_progress", Type: "int", MappedTo: m("Task.progress")},
			{Name: "operator", Type: "varchar(64)", MappedTo: nil},
			{Name: "operate_time", Type: "datetime", MappedTo: nil},
			{Name: "remark", Type: "text", MappedTo: nil},
		}},
		{Name: "UNIT_CONTACT", Label: l("单位联系人表"), Fields: []DataSourceObjField{
			{Name: "contact_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "unit_id", Type: "varchar(32)", MappedTo: m("UnitHolder.identity")},
			{Name: "contact_name", Type: "varchar(64)", MappedTo: nil},
			{Name: "phone", Type: "varchar(20)", MappedTo: nil},
			{Name: "email", Type: "varchar(128)", MappedTo: nil},
			{Name: "is_primary", Type: "tinyint", MappedTo: nil},
		}},
		{Name: "FEEDBACK_ATTACHMENT", Label: l("反馈附件表"), Fields: []DataSourceObjField{
			{Name: "attach_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "feedback_id", Type: "varchar(32)", MappedTo: m("Feedback.identity")},
			{Name: "file_name", Type: "varchar(256)", MappedTo: nil},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "file_size", Type: "bigint", MappedTo: nil},
			{Name: "upload_time", Type: "datetime", MappedTo: nil},
		}},
		{Name: "SCORE_RULE", Label: l("评分规则表"), Fields: []DataSourceObjField{
			{Name: "rule_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "rule_name", Type: "varchar(128)", MappedTo: nil},
			{Name: "category", Type: "varchar(32)", MappedTo: nil},
			{Name: "weight", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "max_score", Type: "decimal(5,2)", MappedTo: nil},
			{Name: "description", Type: "text", MappedTo: nil},
			{Name: "enabled", Type: "tinyint", MappedTo: nil},
		}},
		{Name: "SYSTEM_CONFIG", Label: l("系统配置表"), Fields: []DataSourceObjField{
			{Name: "config_key", Type: "varchar(64)", MappedTo: nil},
			{Name: "config_value", Type: "text", MappedTo: nil},
			{Name: "description", Type: "varchar(256)", MappedTo: nil},
			{Name: "updated_at", Type: "datetime", MappedTo: nil},
			{Name: "updated_by", Type: "varchar(64)", MappedTo: nil},
		}},
		{Name: "AUDIT_LOG", Label: l("审计日志表"), Fields: []DataSourceObjField{
			{Name: "log_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "operator", Type: "varchar(64)", MappedTo: nil},
			{Name: "action", Type: "varchar(32)", MappedTo: nil},
			{Name: "target_type", Type: "varchar(32)", MappedTo: nil},
			{Name: "target_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "detail", Type: "json", MappedTo: nil},
			{Name: "operate_time", Type: "datetime", MappedTo: nil},
			{Name: "ip_address", Type: "varchar(45)", MappedTo: nil},
		}},
	}
}

// gongwenObjects 公文流转系统 4 表 · 38 字段 · 映射 12/38
func (s *MySQLDataSupplyStore) gongwenObjects(m func(string) *string) []DataSourceObject {
	l := func(s string) *string { return &s }
	return []DataSourceObject{
		{Name: "GW_DOCUMENT", Label: l("公文主表"), Fields: []DataSourceObjField{
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "doc_no", Type: "varchar(64)", MappedTo: m("OfficialDoc.doc_no")},
			{Name: "title", Type: "varchar(256)", MappedTo: m("OfficialDoc.title")},
			{Name: "doc_type", Type: "varchar(32)", MappedTo: m("OfficialDoc.type")},
			{Name: "draft_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "drafter", Type: "varchar(64)", MappedTo: m("OfficialDoc.issuer")},
			{Name: "issue_date", Type: "datetime", MappedTo: m("OfficialDoc.issue_date")},
			{Name: "urgency", Type: "varchar(16)", MappedTo: nil},
			{Name: "security_level", Type: "varchar(16)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: m("OfficialDoc.status")},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "keywords", Type: "varchar(256)", MappedTo: nil},
		}},
		{Name: "GW_FLOW_RECORD", Label: l("流转记录表"), Fields: []DataSourceObjField{
			{Name: "record_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("OfficialDoc.identity")},
			{Name: "from_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "to_unit", Type: "varchar(128)", MappedTo: nil},
			{Name: "flow_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "send_time", Type: "datetime", MappedTo: nil},
			{Name: "receive_time", Type: "datetime", MappedTo: nil},
			{Name: "handler", Type: "varchar(64)", MappedTo: nil},
			{Name: "opinion", Type: "text", MappedTo: nil},
		}},
		{Name: "GW_COMMENT", Label: l("公文意见表"), Fields: []DataSourceObjField{
			{Name: "comment_id", Type: "varchar(32)", MappedTo: m("DocComment.identity")},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: m("DocComment.doc_ref")},
			{Name: "commenter", Type: "varchar(64)", MappedTo: m("DocComment.commenter")},
			{Name: "content", Type: "text", MappedTo: m("DocComment.content")},
			{Name: "comment_time", Type: "datetime", MappedTo: m("DocComment.comment_time")},
			{Name: "comment_type", Type: "varchar(16)", MappedTo: nil},
			{Name: "parent_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "status", Type: "varchar(16)", MappedTo: nil},
		}},
		{Name: "GW_ATTACHMENT", Label: l("公文附件表"), Fields: []DataSourceObjField{
			{Name: "attach_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "doc_id", Type: "varchar(32)", MappedTo: nil},
			{Name: "file_name", Type: "varchar(256)", MappedTo: nil},
			{Name: "file_path", Type: "varchar(512)", MappedTo: nil},
			{Name: "file_size", Type: "bigint", MappedTo: nil},
			{Name: "file_type", Type: "varchar(32)", MappedTo: nil},
			{Name: "upload_time", Type: "datetime", MappedTo: nil},
			{Name: "uploader", Type: "varchar(64)", MappedTo: nil},
			{Name: "version", Type: "int", MappedTo: nil},
		}},
	}
}
