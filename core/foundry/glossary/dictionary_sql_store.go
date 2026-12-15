package glossary

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"dintal.io/ontology/store/sqlutil"
)

// SQLDictionaryStore 工作区扩展编码字典持久化仓储（通过 sqlutil 同时兼容 SQLite 与 PostgreSQL）。
type SQLDictionaryStore struct {
	raw *sql.DB
	db  *sqlutil.DB
}

// NewSQLDictionaryStore 初始化表结构并在首次空库时写入默认工作区种子码表（记录 seeded 标记，删除后重启不复活）。
func NewSQLDictionaryStore(ctx context.Context, db *sql.DB) (*SQLDictionaryStore, error) {
	s := &SQLDictionaryStore{raw: db, db: sqlutil.Wrap(db)}
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	if err := s.seedOnce(ctx); err != nil {
		_ = err
	}
	return s, nil
}

func (s *SQLDictionaryStore) ensureSchema(ctx context.Context) error {
	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS source_dictionary (
			dict_key VARCHAR(64) PRIMARY KEY,
			alias    VARCHAR(256) NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS source_dictionary_entry (
			dict_key VARCHAR(64) NOT NULL,
			code     VARCHAR(128) NOT NULL,
			label    VARCHAR(256) NOT NULL,
			meaning  TEXT NOT NULL,
			state    VARCHAR(32) NOT NULL,
			seq      INT NOT NULL,
			PRIMARY KEY (dict_key, code)
		)`,
		`CREATE TABLE IF NOT EXISTS source_dictionary_meta (
			meta_key VARCHAR(64) PRIMARY KEY,
			meta_val VARCHAR(64) NOT NULL
		)`,
	} {
		if _, err := s.raw.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("source_dictionary_store: ensure schema: %w", err)
		}
	}
	return nil
}

func (s *SQLDictionaryStore) seedOnce(ctx context.Context) error {
	var marker string
	err := s.db.QueryRowContext(ctx, `SELECT meta_val FROM source_dictionary_meta WHERE meta_key = ?`, "seeded").Scan(&marker)
	if err == nil && marker == "1" {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var count int
	if err := s.raw.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_dictionary`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		mem := NewMemDictionaryStore()
		seeds, _ := mem.List(ctx)
		for i := range seeds {
			if err := s.Save(ctx, &seeds[i]); err != nil {
				return err
			}
		}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO source_dictionary_meta (meta_key, meta_val) VALUES (?, ?)`, "seeded", "1")
	return err
}

func (s *SQLDictionaryStore) List(ctx context.Context) ([]Dictionary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT dict_key, alias FROM source_dictionary ORDER BY dict_key`)
	if err != nil {
		return nil, err
	}
	list := []Dictionary{}
	for rows.Next() {
		var d Dictionary
		if err := rows.Scan(&d.Key, &d.Alias); err != nil {
			rows.Close()
			return nil, err
		}
		d.Entries = []DictionaryEntry{}
		list = append(list, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	erows, err := s.db.QueryContext(ctx, `SELECT dict_key, code, label, meaning, state FROM source_dictionary_entry ORDER BY dict_key, seq, code`)
	if err != nil {
		return nil, err
	}
	defer erows.Close()

	byKey := make(map[string]*Dictionary, len(list))
	for i := range list {
		byKey[list[i].Key] = &list[i]
	}
	for erows.Next() {
		var dk string
		var e DictionaryEntry
		if err := erows.Scan(&dk, &e.Code, &e.Label, &e.Meaning, &e.State); err != nil {
			return nil, err
		}
		if d := byKey[dk]; d != nil {
			d.Entries = append(d.Entries, e)
		}
	}
	if err := erows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	return list, nil
}

func (s *SQLDictionaryStore) Get(ctx context.Context, key string) (*Dictionary, error) {
	var d Dictionary
	err := s.db.QueryRowContext(ctx, `SELECT dict_key, alias FROM source_dictionary WHERE dict_key = ?`, key).Scan(&d.Key, &d.Alias)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Entries = []DictionaryEntry{}
	rows, err := s.db.QueryContext(ctx, `SELECT code, label, meaning, state FROM source_dictionary_entry WHERE dict_key = ? ORDER BY seq, code`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e DictionaryEntry
		if err := rows.Scan(&e.Code, &e.Label, &e.Meaning, &e.State); err != nil {
			return nil, err
		}
		d.Entries = append(d.Entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *SQLDictionaryStore) Save(ctx context.Context, d *Dictionary) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_dictionary WHERE dict_key = ?`, d.Key).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE source_dictionary SET alias = ? WHERE dict_key = ?`, d.Alias, d.Key); err != nil {
			return err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO source_dictionary (dict_key, alias) VALUES (?, ?)`, d.Key, d.Alias); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM source_dictionary_entry WHERE dict_key = ?`, d.Key); err != nil {
		return err
	}
	seenCode := map[string]int{}
	deduped := make([]DictionaryEntry, 0, len(d.Entries))
	for _, e := range d.Entries {
		st := e.State
		if st == "" {
			st = "active"
		}
		e.State = st
		if idx, dup := seenCode[e.Code]; dup {
			deduped[idx] = e
			continue
		}
		seenCode[e.Code] = len(deduped)
		deduped = append(deduped, e)
	}
	for idx, e := range deduped {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO source_dictionary_entry (dict_key, code, label, meaning, state, seq) VALUES (?, ?, ?, ?, ?, ?)`,
			d.Key, e.Code, e.Label, e.Meaning, e.State, idx+1,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLDictionaryStore) AddEntry(ctx context.Context, dictKey string, e DictionaryEntry) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM source_dictionary WHERE dict_key = ?`, dictKey).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return ErrDictionaryNotFound
	}
	st := e.State
	if st == "" {
		st = "active"
	}
	var existingSeq int
	err = tx.QueryRowContext(ctx, `SELECT seq FROM source_dictionary_entry WHERE dict_key = ? AND code = ?`, dictKey, e.Code).Scan(&existingSeq)
	if err == nil {
		if _, err := tx.ExecContext(ctx,
			`UPDATE source_dictionary_entry SET label = ?, meaning = ?, state = ? WHERE dict_key = ? AND code = ?`,
			e.Label, e.Meaning, st, dictKey, e.Code,
		); err != nil {
			return err
		}
		return tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var maxSeq sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT MAX(seq) FROM source_dictionary_entry WHERE dict_key = ?`, dictKey).Scan(&maxSeq); err != nil {
		return err
	}
	nextSeq := int(maxSeq.Int64) + 1
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO source_dictionary_entry (dict_key, code, label, meaning, state, seq) VALUES (?, ?, ?, ?, ?, ?)`,
		dictKey, e.Code, e.Label, e.Meaning, st, nextSeq,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLDictionaryStore) DeleteEntry(ctx context.Context, dictKey, code string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM source_dictionary_entry WHERE dict_key = ? AND code = ?`, dictKey, code)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDictEntryNotFound
	}
	return nil
}

func (s *SQLDictionaryStore) Delete(ctx context.Context, key string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM source_dictionary_entry WHERE dict_key = ?`, key); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM source_dictionary WHERE dict_key = ?`, key)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDictionaryNotFound
	}
	return tx.Commit()
}
