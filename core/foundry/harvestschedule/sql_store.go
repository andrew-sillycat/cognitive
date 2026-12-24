package harvestschedule

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SQLScheduleStore persists the rich harvest schedule contract as JSON while
// keeping the table schema independent from the deployment configuration.
type SQLScheduleStore struct {
	db *sqlutil.DB
}

func NewSQLScheduleStore(ctx context.Context, db *sql.DB) (*SQLScheduleStore, error) {
	if db == nil {
		return nil, fmt.Errorf("harvestschedule: database is nil")
	}
	store := &SQLScheduleStore{db: sqlutil.Wrap(db)}
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS harvest_schedule (
  id VARCHAR(191) PRIMARY KEY,
  payload_json TEXT NOT NULL,
  updated_at VARCHAR(64) NOT NULL
)`); err != nil {
		return nil, fmt.Errorf("harvestschedule: create table: %w", err)
	}
	return store, nil
}

func (s *SQLScheduleStore) Save(ctx context.Context, item ScheduleItem) error {
	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("harvestschedule: encode schedule: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(ctx, `UPDATE harvest_schedule SET payload_json = ?, updated_at = ? WHERE id = ?`, string(data), now, item.ID)
	if err != nil {
		return fmt.Errorf("harvestschedule: update schedule: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed > 0 {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO harvest_schedule (id, payload_json, updated_at) VALUES (?, ?, ?)`, item.ID, string(data), now); err != nil {
		return fmt.Errorf("harvestschedule: insert schedule: %w", err)
	}
	return nil
}

func (s *SQLScheduleStore) Get(ctx context.Context, id string) (*ScheduleItem, error) {
	var payload string
	if err := s.db.QueryRowContext(ctx, `SELECT payload_json FROM harvest_schedule WHERE id = ?`, id).Scan(&payload); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var item ScheduleItem
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return nil, fmt.Errorf("harvestschedule: decode schedule %s: %w", id, err)
	}
	return &item, nil
}

func (s *SQLScheduleStore) List(ctx context.Context) ([]ScheduleItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, payload_json FROM harvest_schedule`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]ScheduleItem, 0)
	for rows.Next() {
		var id, payload string
		if err := rows.Scan(&id, &payload); err != nil {
			return nil, err
		}
		var item ScheduleItem
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("harvestschedule: decode schedule %s: %w", id, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items, nil
}

func (s *SQLScheduleStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM harvest_schedule WHERE id = ?`, id)
	return err
}
