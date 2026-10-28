package datasupply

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

	var records []*DataSourceRecord
	for rows.Next() {
		rec, err := s.scanSource(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		records = append(records, rec)
	}
	// 显式 Close rows 再 loadObjects:虽然 MySQL 连接池 >1 不会死锁,
	// 但 SQL 规范不保证 rows 未 close 时同事务/连接能新 query,显式 close 更稳。
	rows.Close()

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

func (s *MySQLDataSupplyStore) scanSourceRow(row *sql.Row) (*DataSourceRecord, error) {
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
// 种子数据本身抽到 seed_ducha.go 的包级自由函数，两套 store 共用同一份源。
func (s *MySQLDataSupplyStore) SeedDucha(ctx context.Context) error {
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
