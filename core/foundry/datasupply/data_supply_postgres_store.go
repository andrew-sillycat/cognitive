package datasupply

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/ontology/store/sqlutil"
)

// PostgresDataSupplyStore 数据源注册表的 PostgreSQL 持久化实现。
type PostgresDataSupplyStore struct {
	db *sql.DB
}

func NewPostgresDataSupplyStore(db *sql.DB) *PostgresDataSupplyStore {
	return &PostgresDataSupplyStore{db: db}
}

func (s *PostgresDataSupplyStore) ListAll(ctx context.Context) ([]*DataSourceRecord, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db, `SELECT id, name, category, type, level, status, connection::text, connector_ref, directory::text, created_at, updated_at FROM data_source ORDER BY id`)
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
	iterErr := rows.Err()
	rows.Close()
	if iterErr != nil {
		return nil, iterErr
	}

	for _, rec := range records {
		if err := s.loadObjects(ctx, rec); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (s *PostgresDataSupplyStore) GetByID(ctx context.Context, id string) (*DataSourceRecord, error) {
	row := sqlutil.QueryRowPostgres(ctx, s.db, `SELECT id, name, category, type, level, status, connection::text, connector_ref, directory::text, created_at, updated_at FROM data_source WHERE id = ?`, id)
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

func (s *PostgresDataSupplyStore) Create(ctx context.Context, rec *DataSourceRecord) error {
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

	_, err = sqlutil.ExecPostgres(ctx, tx,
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

func (s *PostgresDataSupplyStore) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := sqlutil.ExecPostgres(ctx, s.db, `UPDATE data_source SET status = ?, updated_at = NOW() WHERE id = ?`, status, id)
	return err
}

func (s *PostgresDataSupplyStore) Update(ctx context.Context, rec *DataSourceRecord) error {
	connJSON, _ := json.Marshal(rec.Connection)
	_, err := sqlutil.ExecPostgres(ctx, s.db,
		`UPDATE data_source SET name = ?, level = ?, connection = ?, connector_ref = ?, updated_at = NOW() WHERE id = ?`,
		rec.Name, rec.Level, string(connJSON), rec.ConnectorRef, rec.ID,
	)
	return err
}

func (s *PostgresDataSupplyStore) Delete(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, q := range []string{
		`DELETE FROM data_source_field WHERE source_id = ?`,
		`DELETE FROM data_source_object WHERE source_id = ?`,
		`DELETE FROM data_source_permission WHERE source_id = ?`,
		`DELETE FROM data_source WHERE id = ?`,
	} {
		if _, err := sqlutil.ExecPostgres(ctx, tx, q, id); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *PostgresDataSupplyStore) UpdateSchema(ctx context.Context, id string, objects []DataSourceObject) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := sqlutil.ExecPostgres(ctx, tx, `DELETE FROM data_source_field WHERE source_id = ?`, id); err != nil {
		return err
	}
	if _, err := sqlutil.ExecPostgres(ctx, tx, `DELETE FROM data_source_object WHERE source_id = ?`, id); err != nil {
		return err
	}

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
	if _, err := sqlutil.ExecPostgres(ctx, tx, `UPDATE data_source SET updated_at = NOW() WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresDataSupplyStore) ListPermissions(ctx context.Context, id string) ([]*DataSourcePermission, error) {
	rows, err := sqlutil.QueryPostgres(ctx, s.db, `SELECT role, level, COALESCE(granted_by,''), COALESCE(expires,'') FROM data_source_permission WHERE source_id = ? ORDER BY id`, id)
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
	return perms, rows.Err()
}

func (s *PostgresDataSupplyStore) loadObjects(ctx context.Context, rec *DataSourceRecord) error {
	rows, err := sqlutil.QueryPostgres(ctx, s.db, `SELECT id, name, label, extract_path, schema_format, consumer_groups::text FROM data_source_object WHERE source_id = ? ORDER BY id`, rec.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var objID int64
		obj := DataSourceObject{}
		var label, extractPath, schemaFormat, cgJSON sql.NullString
		if err := rows.Scan(&objID, &obj.Name, &label, &extractPath, &schemaFormat, &cgJSON); err != nil {
			return err
		}
		if label.Valid {
			obj.Label = &label.String
		}
		obj.ExtractPath = extractPath.String
		obj.SchemaFormat = schemaFormat.String
		if cgJSON.Valid && cgJSON.String != "" {
			_ = json.Unmarshal([]byte(cgJSON.String), &obj.ConsumerGroups)
		}

		frows, err := sqlutil.QueryPostgres(ctx, s.db, `SELECT name, type, mapped_to FROM data_source_field WHERE object_id = ? ORDER BY id`, objID)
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
		fIterErr := frows.Err()
		frows.Close()
		if fIterErr != nil {
			return fIterErr
		}
		rec.Objects = append(rec.Objects, obj)
	}
	return rows.Err()
}

func (s *PostgresDataSupplyStore) insertObject(ctx context.Context, tx *sql.Tx, sourceID string, obj *DataSourceObject) (int64, error) {
	var cgJSON []byte
	if len(obj.ConsumerGroups) > 0 {
		cgJSON, _ = json.Marshal(obj.ConsumerGroups)
	}
	var labelVal any
	if obj.Label != nil {
		labelVal = *obj.Label
	}
	var id int64
	err := sqlutil.QueryRowPostgres(ctx, tx,
		`INSERT INTO data_source_object (source_id, name, label, extract_path, schema_format, consumer_groups) VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
		sourceID, obj.Name, labelVal, dsNullStr(obj.ExtractPath), dsNullStr(obj.SchemaFormat), dsNullableJSON(cgJSON),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("data_supply_store: insert object: %w", err)
	}
	return id, nil
}

func (s *PostgresDataSupplyStore) insertField(ctx context.Context, tx *sql.Tx, objectID int64, sourceID string, f *DataSourceObjField) error {
	_, err := sqlutil.ExecPostgres(ctx, tx,
		`INSERT INTO data_source_field (object_id, source_id, name, type, mapped_to) VALUES (?, ?, ?, ?, ?)`,
		objectID, sourceID, f.Name, f.Type, f.MappedTo,
	)
	return err
}

func (s *PostgresDataSupplyStore) scanSource(rows *sql.Rows) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON, connectorRef sql.NullString
	if err := rows.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, err
	}
	rec.ConnectorRef = connectorRef.String
	if connJSON.Valid {
		_ = json.Unmarshal([]byte(connJSON.String), &rec.Connection)
	}
	if dirJSON.Valid && dirJSON.String != "" {
		rec.Directory = &FileDirectoryInfo{}
		_ = json.Unmarshal([]byte(dirJSON.String), rec.Directory)
	}
	return rec, nil
}

func (s *PostgresDataSupplyStore) scanSourceRow(row *sql.Row) (*DataSourceRecord, error) {
	rec := &DataSourceRecord{}
	var connJSON, dirJSON, connectorRef sql.NullString
	if err := row.Scan(&rec.ID, &rec.Name, &rec.Category, &rec.Type, &rec.Level, &rec.Status, &connJSON, &connectorRef, &dirJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, err
	}
	rec.ConnectorRef = connectorRef.String
	if connJSON.Valid {
		_ = json.Unmarshal([]byte(connJSON.String), &rec.Connection)
	}
	if dirJSON.Valid && dirJSON.String != "" {
		rec.Directory = &FileDirectoryInfo{}
		_ = json.Unmarshal([]byte(dirJSON.String), rec.Directory)
	}
	return rec, nil
}

func dsNullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func dsNullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

func (s *PostgresDataSupplyStore) SeedDucha(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_source`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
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
