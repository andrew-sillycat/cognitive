// Package valuetypes stores reusable value constraints independently of Groups.
package valuetypes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"dintal.io/ontology/store/sqlutil"
)

var ErrInvalid = errors.New("invalid Value Type")
var ErrConflict = errors.New("Value Type already exists")

type ValueType struct {
	ID          string         `json:"id"`
	Version     string         `json:"version"`
	Name        string         `json:"name"`
	BaseType    string         `json:"base_type"`
	Constraints map[string]any `json:"constraints"`
	TermID      string         `json:"term_id,omitempty"`
	Source      string         `json:"source,omitempty"`
	Status      string         `json:"status"`
	UpdatedAt   string         `json:"updated_at"`
}
type Service struct{ db *sqlutil.DB }

func NewService(ctx context.Context, db *sql.DB) (*Service, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_value_type(namespace VARCHAR(64) NOT NULL,id VARCHAR(192) NOT NULL,version VARCHAR(80) NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(namespace,id,version))`)
	if err != nil {
		return nil, err
	}
	return &Service{sqlutil.Wrap(db)}, nil
}
func (s *Service) List(ctx context.Context, ns string) ([]ValueType, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM ontology_value_type WHERE namespace=? ORDER BY id,version`, ns)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ValueType{}
	for rows.Next() {
		var payload string
		var v ValueType
		if err = rows.Scan(&payload); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(payload), &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Service) Get(ctx context.Context, ns, id, version string) (*ValueType, error) {
	var payload string
	err := s.db.QueryRowContext(ctx, `SELECT payload FROM ontology_value_type WHERE namespace=? AND id=? AND version=?`, ns, id, version).Scan(&payload)
	if err != nil {
		return nil, err
	}
	var v ValueType
	err = json.Unmarshal([]byte(payload), &v)
	return &v, err
}
func (s *Service) Create(ctx context.Context, ns string, v ValueType) (*ValueType, error) {
	if strings.TrimSpace(v.ID) == "" || len(v.ID) > 192 || strings.TrimSpace(v.Version) == "" || len(v.Version) > 80 || strings.TrimSpace(v.Name) == "" {
		return nil, ErrInvalid
	}
	switch v.BaseType {
	case "string", "integer", "long", "double", "decimal", "boolean", "date", "timestamp":
	default:
		return nil, fmt.Errorf("%w: unsupported base_type", ErrInvalid)
	}
	if pattern, ok := v.Constraints["regex"].(string); ok {
		if _, err := regexp.Compile(pattern); err != nil {
			return nil, fmt.Errorf("%w: invalid regex", ErrInvalid)
		}
	}
	if v.Status != "" && v.Status != "draft" {
		return nil, fmt.Errorf("%w: new definitions must be drafts", ErrInvalid)
	}
	v.Status = "draft"
	v.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if v.Constraints == nil {
		v.Constraints = map[string]any{}
	}
	payload, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO ontology_value_type(namespace,id,version,payload) VALUES(?,?,?,?)`, ns, v.ID, v.Version, string(payload))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConflict, err)
	}
	return &v, nil
}
