package datasupply

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SQLiteDataSupplyStore 数据源注册表的 SQLite 持久化实现。
// 镜像 MySQLDataSupplyStore，满足同一 DataSupplyStore 接口。
//
// 与 mysql 版差异（仅方言）：
//   - 3× NOW() → datetime('now')：UpdateStatus / Update / UpdateSchema 的 updated_at 列
//     （应用层填时戳，见 plan §更新策略；SQLite 无 ON UPDATE CURRENT_TIMESTAMP）
//
// 字段语义、label 列读写、Update/Delete 方法、SeedDucha 种子全部与 mysql 版一致。
// 种子数据走 seed_ducha.go 的包级自由函数，两套 store 同源。
type SQLiteDataSupplyStore struct {
	db *sql.DB
}

func NewSQLiteDataSupplyStore(db *sql.DB) *SQLiteDataSupplyStore {
	return &SQLiteDataSupplyStore{db: db}
}

func (s *SQLiteDataSupplyStore) ListAll(ctx context.Context) ([]*DataSourceRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at FROM data_source ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("data_supply_store: list: %w", err)
	}

	var records []*DataSourceRecord
	for rows.Next() {
		rec, err := s.scanSource(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		records = append(records, rec)
	}
	// 显式 Close rows 再 loadObjects:SQLite 单连接(SetMaxOpenConns(1)),
	// rows 未 Close 时 loadObjects 的 Query 会阻塞死锁。
	rows.Close()

	for _, rec := range records {
		if err := s.loadObjects(ctx, rec); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (s *SQLiteDataSupplyStore) GetByID(ctx context.Context, id string) (*DataSourceRecord, error) {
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

func (s *SQLiteDataSupplyStore) Create(ctx context.Context, rec *DataSourceRecord) error {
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

// UpdateStatus 更新状态并刷新 updated_at（NOW() → datetime('now')）。
func (s *SQLiteDataSupplyStore) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE data_source SET status = ?, updated_at = datetime('now') WHERE id = ?`, status, id)
	return err
}

// Update E-08: 更新数据源元信息（name, level, connection, connector_ref）。
func (s *SQLiteDataSupplyStore) Update(ctx context.Context, rec *DataSourceRecord) error {
	connJSON, _ := json.Marshal(rec.Connection)
	_, err := s.db.ExecContext(ctx,
		`UPDATE data_source SET name = ?, level = ?, connection = ?, connector_ref = ?, updated_at = datetime('now') WHERE id = ?`,
		rec.Name, rec.Level, string(connJSON), rec.ConnectorRef, rec.ID,
	)
	return err
}

// Delete E-09: 删除数据源及其 objects/fields。
func (s *SQLiteDataSupplyStore) Delete(ctx context.Context, id string) error {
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

func (s *SQLiteDataSupplyStore) UpdateSchema(ctx context.Context, id string, objects []DataSourceObject) error {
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
	tx.ExecContext(ctx, `UPDATE data_source SET updated_at = datetime('now') WHERE id = ?`, id)
	return tx.Commit()
}

func (s *SQLiteDataSupplyStore) ListPermissions(ctx context.Context, id string) ([]*DataSourcePermission, error) {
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

// loadObjects 加载数据源的对象列表(表/端点)及其字段。
// SQLite 单连接(SetMaxOpenConns(1)):外层 rows 未 close 时不能开新 query,
// 故分两步——先收 objects 并 close rows,再循环查 fields。
func (s *SQLiteDataSupplyStore) loadObjects(ctx context.Context, rec *DataSourceRecord) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, label, extract_path, schema_format, consumer_groups FROM data_source_object WHERE source_id = ? ORDER BY id`, rec.ID)
	if err != nil {
		return err
	}

	type objRow struct {
		objID int64
		obj   DataSourceObject
	}
	var objs []objRow
	for rows.Next() {
		var objID int64
		obj := DataSourceObject{}
		var label, extractPath, schemaFormat sql.NullString
		var cgJSON sql.NullString
		if err := rows.Scan(&objID, &obj.Name, &label, &extractPath, &schemaFormat, &cgJSON); err != nil {
			rows.Close()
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
		objs = append(objs, objRow{objID: objID, obj: obj})
	}
	rows.Close()

	for _, or := range objs {
		frows, err := s.db.QueryContext(ctx, `SELECT name, type, mapped_to FROM data_source_field WHERE object_id = ? ORDER BY id`, or.objID)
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
			or.obj.Fields = append(or.obj.Fields, f)
		}
		frows.Close()
		rec.Objects = append(rec.Objects, or.obj)
	}
	return nil
}

func (s *SQLiteDataSupplyStore) insertObject(ctx context.Context, tx *sql.Tx, sourceID string, obj *DataSourceObject) (int64, error) {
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

func (s *SQLiteDataSupplyStore) insertField(ctx context.Context, tx *sql.Tx, objectID int64, sourceID string, f *DataSourceObjField) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO data_source_field (object_id, source_id, name, type, mapped_to) VALUES (?, ?, ?, ?, ?)`,
		objectID, sourceID, f.Name, f.Type, f.MappedTo,
	)
	return err
}

func (s *SQLiteDataSupplyStore) scanSource(rows *sql.Rows) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON sql.NullString
	var connectorRef sql.NullString
	var createdAt, updatedAt sql.NullString
	if err := rows.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	rec.CreatedAt = parseTimeCol(createdAt)
	rec.UpdatedAt = parseTimeCol(updatedAt)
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

func (s *SQLiteDataSupplyStore) scanSourceRow(row *sql.Row) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON sql.NullString
	var connectorRef sql.NullString
	var createdAt, updatedAt sql.NullString
	if err := row.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	rec.CreatedAt = parseTimeCol(createdAt)
	rec.UpdatedAt = parseTimeCol(updatedAt)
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

// SeedDucha 督查场景种子数据（仅在表空时写入）。种子源与 mysql 版同源（seed_ducha.go）。
func (s *SQLiteDataSupplyStore) SeedDucha(ctx context.Context) error {
	var count int
	s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_source`).Scan(&count)
	if count > 0 {
		return nil // 已有数据，跳过
	}

	now := time.Now()
	m := func(v string) *string { return &v }

	for _, rec := range buildDuchaSeeds(now, m) {
		if err := s.Create(ctx, rec); err != nil {
			return fmt.Errorf("seed ducha datasource %s: %w", rec.ID, err)
		}
	}

	return seedDuchaPermissions(ctx, s.db)
}
