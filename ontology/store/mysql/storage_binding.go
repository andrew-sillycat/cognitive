package mysql

import (
	"context"
	"encoding/json"
)

type StorageBindingDefRow struct {
	Ref           string
	EntityType    string
	Feature       string
	ConnectorRef  string
	Locator       map[string]string
	Freshness     string
	Consistency   string
	Capabilities  []string
	SchemaVersion string
}

func (s *SchemaStore) ListStorageBindings(ctx context.Context, entityType string) ([]*StorageBindingDefRow, error) {
	query := "SELECT ref,entity_type,feature,connector_ref,COALESCE(locator,JSON_OBJECT()),COALESCE(freshness,''),COALESCE(consistency,''),COALESCE(capabilities,JSON_ARRAY()),schema_version FROM storage_binding_def"
	var args []any
	if entityType != "" {
		query += " WHERE entity_type=?"
		args = append(args, entityType)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*StorageBindingDefRow
	for rows.Next() {
		var row StorageBindingDefRow
		var locator, capabilities []byte
		if err := rows.Scan(&row.Ref, &row.EntityType, &row.Feature, &row.ConnectorRef, &locator, &row.Freshness, &row.Consistency, &capabilities, &row.SchemaVersion); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(locator, &row.Locator)
		_ = json.Unmarshal(capabilities, &row.Capabilities)
		result = append(result, &row)
	}
	return result, rows.Err()
}
