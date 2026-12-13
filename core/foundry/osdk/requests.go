package osdk

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

var IdempotencyConflict = &Error{Status: 409, Code: "OSDK_IDEMPOTENCY_CONFLICT", Message: "幂等键已被其他请求使用或请求仍在处理"}
var requestMissing = &Error{Status: 404, Code: "OSDK_REQUEST_NOT_FOUND", Message: "未找到行动请求"}

type RequestRecord struct {
	Tenant     string          `json:"tenant"`
	Result     json.RawMessage `json:"result"`
	Problem    *Error          `json:"problem,omitempty"`
	HTTPStatus int             `json:"httpStatus,omitempty"`
	Status     string          `json:"-"`
	Action     string          `json:"-"`
	Digest     string          `json:"-"`
}

func (store *Store) Reserve(ctx context.Context, cred Credential, key, digest, action, target string) (bool, error) {
	staleBefore := time.Now().UTC().Add(-2 * time.Minute).Format(time.RFC3339Nano)
	_, _ = store.db.ExecContext(ctx, `DELETE FROM osdk_action_request WHERE namespace=? AND app_id=? AND idempotency_key=? AND status='IN_FLIGHT' AND updated_at<?`, cred.Namespace, cred.AppID, key, staleBefore)
	stamp := now()
	result, err := store.db.ExecContext(ctx, `INSERT INTO osdk_action_request(namespace,app_id,idempotency_key,request_digest,action_id,target_id,status,result_json,created_at,updated_at) VALUES(?,?,?,?,?,?,'IN_FLIGHT',?,?,?) ON CONFLICT(namespace,app_id,idempotency_key) DO NOTHING`, cred.Namespace, cred.AppID, key, digest, action, target, encoded(RequestRecord{Tenant: cred.Tenant}), stamp, stamp)
	if err != nil {
		return false, err
	}
	return changed(result), nil
}
func (store *Store) ReleaseInFlight(ctx context.Context, cred Credential, key string) error {
	_, err := store.db.ExecContext(ctx, `DELETE FROM osdk_action_request WHERE namespace=? AND app_id=? AND idempotency_key=? AND status='IN_FLIGHT'`, cred.Namespace, cred.AppID, key)
	return err
}
func (store *Store) Request(ctx context.Context, cred Credential, key string) (RequestRecord, error) {
	var record RequestRecord
	var raw string
	err := store.db.QueryRowContext(ctx, `SELECT status,action_id,request_digest,result_json FROM osdk_action_request WHERE namespace=? AND app_id=? AND idempotency_key=?`, cred.Namespace, cred.AppID, key).Scan(&record.Status, &record.Action, &record.Digest, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return record, requestMissing
	}
	if err != nil {
		return record, err
	}
	if err = json.Unmarshal([]byte(raw), &record); err != nil {
		return record, err
	}
	if record.Tenant != cred.Tenant {
		return RequestRecord{}, requestMissing
	}
	return record, nil
}
func (store *Store) Finish(ctx context.Context, cred Credential, key, previous, status, proposal, runs string, result any, problem *Error) error {
	record := RequestRecord{Tenant: cred.Tenant, Result: json.RawMessage(encoded(result)), Problem: problem}
	if problem != nil {
		record.HTTPStatus = problem.Status
	}
	updated, err := store.db.ExecContext(ctx, `UPDATE osdk_action_request SET status=?,proposal_id=?,rule_run_ref=?,result_json=?,updated_at=? WHERE namespace=? AND app_id=? AND idempotency_key=? AND status=?`, status, proposal, runs, encoded(record), now(), cred.Namespace, cred.AppID, key, previous)
	if err != nil {
		return err
	}
	if !changed(updated) && previous == "IN_FLIGHT" {
		return IdempotencyConflict
	}
	return nil
}
