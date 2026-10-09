package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// --- 数据供给注册表 SQLite 持久化 ---
// 镜像 mysql/data_supply.go。nullStr / nullableJSON 复用 helpers.go，此处不重定义。
// 与 mysql 版差异：2× NOW() → datetime('now')（UpdateStatus / UpdateSchema 的 updated_at 列）。

// DataSourceRecord 与 harvest/cognitive 同构的持久记录。
type DataSourceRecord struct {
	ID           string
	Name         string
	Category     string
	Type         string
	Level        string
	Status       string
	Connection   map[string]any
	ConnectorRef string
	Objects      []DataSourceObject
	Directory    *FileDirectoryInfo
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type DataSourceObject struct {
	ID             int64
	SourceID       string
	Name           string
	ExtractPath    string
	SchemaFormat   string
	Fields         []DataSourceObjField
	ConsumerGroups []ConsumerGroupInfo
}

type DataSourceObjField struct {
	Name     string
	Type     string
	MappedTo *string
}

type ConsumerGroupInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Lag    int    `json:"lag"`
}

type FileDirectoryInfo struct {
	Format    string `json:"format"`
	Encoding  string `json:"encoding"`
	Delimiter string `json:"delimiter"`
	Strategy  string `json:"strategy"`
	Tree      string `json:"tree"`
}

type DataSourcePermission struct {
	Role      string
	Level     string
	GrantedBy string
	Expires   string
}

// DataSupplyStore SQLite 持久化实现。
type DataSupplyStore struct {
	db *sql.DB
}

func NewDataSupplyStore(db *sql.DB) *DataSupplyStore {
	return &DataSupplyStore{db: db}
}

func (s *DataSupplyStore) ListAll(ctx context.Context) ([]*DataSourceRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at FROM data_source ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("data_supply_store: list: %w", err)
	}
	defer rows.Close()

	var records []*DataSourceRecord
	for rows.Next() {
		rec, err := scanSource(rows)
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

func (s *DataSupplyStore) GetByID(ctx context.Context, id string) (*DataSourceRecord, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, category, type, level, status, connection, connector_ref, directory, created_at, updated_at FROM data_source WHERE id = ?`, id)
	rec, err := scanSourceRow(row)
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

func (s *DataSupplyStore) Create(ctx context.Context, rec *DataSourceRecord) error {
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
		string(connJSON), rec.ConnectorRef, nullableJSON(dirJSON),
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

// UpdateStatus 更新状态并刷新 updated_at。
// 与 mysql 版差异：NOW() → datetime('now')（应用层填时戳，见 plan §更新策略）。
func (s *DataSupplyStore) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE data_source SET status = ?, updated_at = datetime('now') WHERE id = ?`, status, id)
	return err
}

func (s *DataSupplyStore) UpdateSchema(ctx context.Context, id string, objects []DataSourceObject) error {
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

func (s *DataSupplyStore) ListPermissions(ctx context.Context, id string) ([]*DataSourcePermission, error) {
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

func (s *DataSupplyStore) loadObjects(ctx context.Context, rec *DataSourceRecord) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, extract_path, schema_format, consumer_groups FROM data_source_object WHERE source_id = ? ORDER BY id`, rec.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		obj := DataSourceObject{SourceID: rec.ID}
		var extractPath, schemaFormat sql.NullString
		var cgJSON sql.NullString
		if err := rows.Scan(&obj.ID, &obj.Name, &extractPath, &schemaFormat, &cgJSON); err != nil {
			return err
		}
		obj.ExtractPath = extractPath.String
		obj.SchemaFormat = schemaFormat.String
		if cgJSON.Valid && cgJSON.String != "" {
			json.Unmarshal([]byte(cgJSON.String), &obj.ConsumerGroups)
		}

		frows, err := s.db.QueryContext(ctx, `SELECT name, type, mapped_to FROM data_source_field WHERE object_id = ? ORDER BY id`, obj.ID)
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

func (s *DataSupplyStore) insertObject(ctx context.Context, tx *sql.Tx, sourceID string, obj *DataSourceObject) (int64, error) {
	var cgJSON []byte
	if len(obj.ConsumerGroups) > 0 {
		cgJSON, _ = json.Marshal(obj.ConsumerGroups)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO data_source_object (source_id, name, extract_path, schema_format, consumer_groups) VALUES (?, ?, ?, ?, ?)`,
		sourceID, obj.Name, nullStr(obj.ExtractPath), nullStr(obj.SchemaFormat), nullableJSON(cgJSON),
	)
	if err != nil {
		return 0, fmt.Errorf("data_supply_store: insert object: %w", err)
	}
	return res.LastInsertId()
}

func (s *DataSupplyStore) insertField(ctx context.Context, tx *sql.Tx, objectID int64, sourceID string, f *DataSourceObjField) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO data_source_field (object_id, source_id, name, type, mapped_to) VALUES (?, ?, ?, ?, ?)`,
		objectID, sourceID, f.Name, f.Type, f.MappedTo,
	)
	return err
}

func scanSource(rows *sql.Rows) (*DataSourceRecord, error) {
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

func scanSourceRow(row *sql.Row) (*DataSourceRecord, error) {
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
