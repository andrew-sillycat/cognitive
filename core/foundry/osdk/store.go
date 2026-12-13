package osdk

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/store/sqlutil"
)

type Error struct {
	Status  int      `json:"-"`
	Code    string   `json:"errorCode"`
	Message string   `json:"message"`
	Missing []string `json:"missingDependencies,omitempty"`
}

func (err *Error) Error() string { return err.Message }
func Invalid(msg string) *Error {
	return &Error{Status: 400, Code: "OSDK_INVALID_ARGUMENT", Message: msg}
}

var (
	Denied       = &Error{Status: 403, Code: "OSDK_SCOPE_DENIED", Message: "资源不在授权范围内"}
	Unauthorized = &Error{Status: 401, Code: "OSDK_UNAUTHORIZED", Message: "应用凭据无效或已过期"}
	AppDisabled  = &Error{Status: 409, Code: "OSDK_APP_DISABLED", Message: "应用已停用，请先启用应用"}
	Stale        = &Error{Status: 409, Code: "OSDK_CONTRACT_STALE", Message: "应用契约已过期，请同步版本"}
	conflict     = &Error{Status: 409, Code: "OSDK_REVISION_CONFLICT", Message: "应用已更新，请刷新重试"}
	notFound     = &Error{Status: 404, Code: "OSDK_APP_NOT_FOUND", Message: "未找到应用"}
)

type Ref struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Revision int64  `json:"revision,omitempty"`
}
type Policy struct {
	Allow   bool     `json:"allowActionExecution"`
	Actions []string `json:"executableActions"`
}
type Application struct {
	ID          string   `json:"appId"`
	Name        string   `json:"name"`
	Package     string   `json:"packageName"`
	Description string   `json:"description"`
	Domain      string   `json:"ontologyDomain"`
	Objects     []string `json:"scopedObjectTypes"`
	Links       []string `json:"scopedLinkTypes"`
	Interfaces  []string `json:"scopedInterfaces"`
	Actions     []string `json:"scopedActionTypes"`
	Functions   []Ref    `json:"scopedFunctions"`
	Rules       []Ref    `json:"scopedRules"`
	MCP         bool     `json:"mcpEnabled"`
	Policy      Policy   `json:"executionPolicy"`
	Revision    int64    `json:"revision"`
	Status      string   `json:"status"`
	CreatedBy   string   `json:"createdBy"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedBy   string   `json:"updatedBy"`
	UpdatedAt   string   `json:"updatedAt"`
	Hash        string   `json:"contractHash"`
	Warnings    []string `json:"staleWarnings,omitempty"`
	ToolNames   []string `json:"mcpToolNames"`
}
type Store struct {
	db        *sqlutil.DB
	Model     snapshot.Provider
	Functions *functions.Service
	Rules     *logicassets.Store
	Values    *valuetypes.Service
}

func NewStore(ctx context.Context, db *sql.DB, model snapshot.Provider, fn *functions.Service, rules *logicassets.Store, values *valuetypes.Service) (*Store, error) {
	store := &Store{sqlutil.Wrap(db), model, fn, rules, values}
	return store, store.EnsureSchema(ctx)
}
func (store *Store) EnsureSchema(ctx context.Context) error {
	for _, query := range []string{
		`CREATE TABLE IF NOT EXISTS osdk_application(namespace TEXT NOT NULL,app_id TEXT NOT NULL,name TEXT NOT NULL,package_name TEXT NOT NULL,description TEXT NOT NULL,ontology_domain TEXT NOT NULL,
 scoped_object_types TEXT NOT NULL,scoped_link_types TEXT NOT NULL,scoped_interfaces TEXT NOT NULL,scoped_action_types TEXT NOT NULL,scoped_functions TEXT NOT NULL,scoped_rules TEXT NOT NULL,
 mcp_enabled BOOLEAN NOT NULL,execution_policy TEXT NOT NULL,revision BIGINT NOT NULL,status TEXT NOT NULL,created_by TEXT NOT NULL,created_at TEXT NOT NULL,updated_by TEXT NOT NULL,updated_at TEXT NOT NULL,
 PRIMARY KEY(namespace,app_id),UNIQUE(namespace,package_name))`,
		`CREATE TABLE IF NOT EXISTS osdk_credential(credential_id TEXT PRIMARY KEY,namespace TEXT NOT NULL,app_id TEXT NOT NULL,name TEXT NOT NULL,secret_digest TEXT NOT NULL,tenant_id TEXT NOT NULL,org_id TEXT NOT NULL,subject TEXT NOT NULL,permissions TEXT NOT NULL,expires_at TEXT NOT NULL,last_used_at TEXT,revoked_at TEXT,revoked_by TEXT,created_by TEXT NOT NULL,created_at TEXT NOT NULL,FOREIGN KEY(namespace,app_id) REFERENCES osdk_application(namespace,app_id))`,
		`CREATE TABLE IF NOT EXISTS osdk_action_request(namespace TEXT NOT NULL,app_id TEXT NOT NULL,idempotency_key TEXT NOT NULL,request_digest TEXT NOT NULL,action_id TEXT NOT NULL,target_id TEXT NOT NULL,status TEXT NOT NULL CHECK(status IN ('IN_FLIGHT','PENDING_APPROVAL','COMPLETED','REJECTED','FAILED')),rule_run_ref TEXT,proposal_id TEXT,result_json TEXT,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,PRIMARY KEY(namespace,app_id,idempotency_key))`,
	} {
		if _, err := store.db.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}
func now() string              { return time.Now().UTC().Format(time.RFC3339Nano) }
func encoded(value any) string { raw, _ := json.Marshal(value); return string(raw) }
func Digest(raw string) string {
	hash := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(hash[:])
}

const appColumns = `app_id,name,package_name,description,ontology_domain,scoped_object_types,scoped_link_types,scoped_interfaces,scoped_action_types,scoped_functions,scoped_rules,mcp_enabled,execution_policy,revision,status,created_by,created_at,updated_by,updated_at`

func (store *Store) Get(ctx context.Context, ns, id string) (Application, error) {
	var app Application
	var data [7]string
	err := store.db.QueryRowContext(ctx, `SELECT `+appColumns+` FROM osdk_application WHERE namespace=? AND app_id=?`, ns, id).Scan(&app.ID, &app.Name, &app.Package, &app.Description, &app.Domain, &data[0], &data[1], &data[2], &data[3], &data[4], &data[5], &app.MCP, &data[6], &app.Revision, &app.Status, &app.CreatedBy, &app.CreatedAt, &app.UpdatedBy, &app.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return app, notFound
	}
	if err != nil {
		return app, err
	}
	for index, dst := range []any{&app.Objects, &app.Links, &app.Interfaces, &app.Actions, &app.Functions, &app.Rules, &app.Policy} {
		if err = json.Unmarshal([]byte(data[index]), dst); err != nil {
			return app, err
		}
	}
	return app, nil
}
func (store *Store) List(ctx context.Context, ns string) ([]Application, error) {
	rows, err := store.db.QueryContext(ctx, `SELECT app_id FROM osdk_application WHERE namespace=? ORDER BY created_at,app_id`, ns)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	apps := []Application{}
	for _, id := range ids {
		app, err := store.Describe(ctx, ns, id)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	return apps, nil
}
func (store *Store) Describe(ctx context.Context, ns, id string) (Application, error) {
	app, err := store.Get(ctx, ns, id)
	if err != nil {
		return app, err
	}
	resolved, err := store.Resolve(ctx, ns, app)
	var problem *Error
	if errors.As(err, &problem) && problem.Status == 422 {
		if app.ToolNames == nil {
			app.ToolNames = []string{}
		}
		app.Warnings = append([]string{problem.Message}, problem.Missing...)
		return app, nil
	}
	if err != nil {
		return app, err
	}
	return resolved.App, nil
}

var packagePattern = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
var slugPattern = regexp.MustCompile(`[^A-Z0-9]+`)

func (store *Store) Save(ctx context.Context, ns, actor, id string, app Application) (Application, error) {
	if id == "" {
		app.ID = "APP_" + slugPattern.ReplaceAllString(strings.ToUpper(strings.TrimPrefix(app.Package, "@")), "_") + "_" + strings.ToUpper(rand.Text()[:6])
		app.Revision = 0
	} else {
		app.ID = id
		prev, err := store.Get(ctx, ns, id)
		if err != nil {
			return app, err
		}
		if prev.Revision != app.Revision {
			return app, conflict
		}
		if app.Status == "" {
			app.Status = prev.Status
		}
	}
	return store.save(ctx, ns, actor, app)
}
func (store *Store) UpsertSeededApp(ctx context.Context, ns string, app Application) (Application, error) {
	prev, err := store.Get(ctx, ns, app.ID)
	if err != nil && !errors.Is(err, notFound) {
		return app, err
	}
	app.Revision = prev.Revision
	return store.save(ctx, ns, "credit-seeder", app)
}
func (store *Store) save(ctx context.Context, ns, actor string, app Application) (Application, error) {
	if app.Status == "" {
		app.Status = "active"
	}
	if app.Domain == "" {
		app.Domain = store.Model.CurrentModel().Domain
	}
	if strings.TrimSpace(app.Name) == "" || len(app.Package) > 180 || !packagePattern.MatchString(app.Package) || (app.Status != "active" && app.Status != "disabled") {
		return app, Invalid("请检查应用名称、包名和状态")
	}
	for _, items := range []*[]string{&app.Objects, &app.Links, &app.Interfaces, &app.Actions, &app.Policy.Actions} {
		if *items == nil {
			*items = []string{}
		}
	}
	if app.Functions == nil {
		app.Functions = []Ref{}
	}
	if app.Rules == nil {
		app.Rules = []Ref{}
	}
	resolved, err := store.Resolve(ctx, ns, app)
	if err != nil {
		return app, err
	}
	app = resolved.App
	if len(app.Warnings) > 0 {
		return app, Stale
	}
	stamp := now()
	args := []any{app.Name, app.Package, app.Description, app.Domain, encoded(app.Objects), encoded(app.Links), encoded(app.Interfaces), encoded(app.Actions), encoded(app.Functions), encoded(app.Rules), app.MCP, encoded(app.Policy), app.Revision + 1, app.Status}
	var result sql.Result
	if app.Revision == 0 {
		result, err = store.db.ExecContext(ctx, `INSERT INTO osdk_application(namespace,`+appColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`, append(append([]any{ns, app.ID}, args...), actor, stamp, actor, stamp)...)
	} else if app.Status == "disabled" {
		tx, txErr := store.db.BeginTx(ctx, nil)
		if txErr != nil {
			return app, txErr
		}
		defer tx.Rollback()
		result, err = tx.ExecContext(ctx, `UPDATE osdk_application SET name=?,package_name=?,description=?,ontology_domain=?,scoped_object_types=?,scoped_link_types=?,scoped_interfaces=?,scoped_action_types=?,scoped_functions=?,scoped_rules=?,mcp_enabled=?,execution_policy=?,revision=?,status=?,updated_by=?,updated_at=? WHERE namespace=? AND app_id=? AND revision=?`, append(args, actor, stamp, ns, app.ID, app.Revision)...)
		if err == nil && changed(result) {
			if _, err = tx.ExecContext(ctx, `UPDATE osdk_credential SET revoked_at=?,revoked_by=? WHERE namespace=? AND app_id=? AND revoked_at IS NULL`, stamp, actor, ns, app.ID); err == nil {
				err = tx.Commit()
			}
		}
	} else {
		result, err = store.db.ExecContext(ctx, `UPDATE osdk_application SET name=?,package_name=?,description=?,ontology_domain=?,scoped_object_types=?,scoped_link_types=?,scoped_interfaces=?,scoped_action_types=?,scoped_functions=?,scoped_rules=?,mcp_enabled=?,execution_policy=?,revision=?,status=?,updated_by=?,updated_at=? WHERE namespace=? AND app_id=? AND revision=?`, append(args, actor, stamp, ns, app.ID, app.Revision)...)
	}
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "unique") {
		return app, err
	}
	if err != nil || app.Revision == 0 && !changed(result) {
		return app, &Error{Status: 409, Code: "OSDK_PACKAGE_CONFLICT", Message: "包名已被使用"}
	}
	if !changed(result) {
		return app, conflict
	}
	return store.Describe(ctx, ns, app.ID)
}
func changed(result sql.Result) bool {
	count, err := result.RowsAffected()
	return err == nil && count == 1
}
func (store *Store) Disable(ctx context.Context, ns, id, actor string) error {
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stamp := now()
	result, err := tx.ExecContext(ctx, `UPDATE osdk_application SET status='disabled',revision=revision+1,updated_by=?,updated_at=? WHERE namespace=? AND app_id=?`, actor, stamp, ns, id)
	if err != nil {
		return err
	}
	if !changed(result) {
		return notFound
	}
	if _, err = tx.ExecContext(ctx, `UPDATE osdk_credential SET revoked_at=?,revoked_by=? WHERE namespace=? AND app_id=? AND revoked_at IS NULL`, stamp, actor, ns, id); err != nil {
		return err
	}
	return tx.Commit()
}

type Credential struct {
	ID          string   `json:"credentialId"`
	AppID       string   `json:"appId"`
	Namespace   string   `json:"-"`
	Name        string   `json:"name"`
	Tenant      string   `json:"-"`
	Org         string   `json:"-"`
	Subject     string   `json:"subject"`
	Permissions []string `json:"permissions"`
	ExpiresAt   string   `json:"expiresAt"`
	LastUsed    string   `json:"lastUsedAt,omitempty"`
	RevokedAt   string   `json:"revokedAt,omitempty"`
	RevokedBy   string   `json:"revokedBy,omitempty"`
	CreatedBy   string   `json:"createdBy"`
	CreatedAt   string   `json:"createdAt"`
}

func (cred Credential) Has(permission string) bool {
	return slices.Contains(cred.Permissions, permission)
}

var Permissions = []string{"objects:read", "queries:execute", "rules:evaluate", "actions:validate", "actions:execute", "mcp:connect"}

func (store *Store) Issue(ctx context.Context, cred Credential, hours int) (Credential, string, error) {
	if hours == 0 {
		hours = 24 * 30
	}
	if hours < 1 || hours > 24*365 || strings.TrimSpace(cred.Tenant) == "" || strings.TrimSpace(cred.Name) == "" || len(cred.Permissions) == 0 {
		return cred, "", Invalid("凭据需要租户、名称、权限和有效期限")
	}
	for _, permission := range cred.Permissions {
		if !slices.Contains(Permissions, permission) {
			return cred, "", Invalid("未知权限")
		}
	}
	cred.ID = rand.Text()
	cred.CreatedAt = now()
	cred.ExpiresAt = time.Now().UTC().Add(time.Duration(hours) * time.Hour).Format(time.RFC3339Nano)
	secret := make([]byte, 32)
	rand.Read(secret)
	text := hex.EncodeToString(secret)
	result, err := store.db.ExecContext(ctx, `INSERT INTO osdk_credential(credential_id,namespace,app_id,name,secret_digest,tenant_id,org_id,subject,permissions,expires_at,created_by,created_at) SELECT ?,namespace,app_id,?,?,?,?,?,?,?,?,? FROM osdk_application WHERE namespace=? AND app_id=? AND status='active'`, cred.ID, cred.Name, Digest(text), cred.Tenant, cred.Org, cred.Subject, encoded(cred.Permissions), cred.ExpiresAt, cred.CreatedBy, cred.CreatedAt, cred.Namespace, cred.AppID)
	if err != nil {
		return cred, "", err
	}
	if !changed(result) {
		if app, getErr := store.Get(ctx, cred.Namespace, cred.AppID); getErr == nil && app.Status != "active" {
			return cred, "", AppDisabled
		}
		return cred, "", Denied
	}
	return cred, "osdk_" + cred.ID + "." + text, nil
}
func (store *Store) Credentials(ctx context.Context, ns, id string) ([]Credential, error) {
	rows, err := store.db.QueryContext(ctx, `SELECT credential_id,app_id,name,subject,permissions,expires_at,COALESCE(last_used_at,''),COALESCE(revoked_at,''),COALESCE(revoked_by,''),created_by,created_at FROM osdk_credential WHERE namespace=? AND app_id=? ORDER BY created_at DESC`, ns, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Credential{}
	for rows.Next() {
		var cred Credential
		var perms string
		if err = rows.Scan(&cred.ID, &cred.AppID, &cred.Name, &cred.Subject, &perms, &cred.ExpiresAt, &cred.LastUsed, &cred.RevokedAt, &cred.RevokedBy, &cred.CreatedBy, &cred.CreatedAt); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(perms), &cred.Permissions); err != nil {
			return nil, err
		}
		out = append(out, cred)
	}
	return out, rows.Err()
}
func (store *Store) Revoke(ctx context.Context, ns, app, id, actor string) error {
	result, err := store.db.ExecContext(ctx, `UPDATE osdk_credential SET revoked_at=?,revoked_by=? WHERE namespace=? AND app_id=? AND credential_id=? AND revoked_at IS NULL`, now(), actor, ns, app, id)
	if err != nil {
		return err
	}
	if !changed(result) {
		return &Error{Status: 404, Code: "OSDK_CREDENTIAL_NOT_FOUND", Message: "未找到有效凭据"}
	}
	return nil
}

var credentialID = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func (store *Store) Authenticate(ctx context.Context, token string) (Credential, error) {
	var cred Credential
	prefix, secret, ok := strings.Cut(token, ".")
	id, valid := strings.CutPrefix(prefix, "osdk_")
	if !ok || !valid || !credentialID.MatchString(id) || len(secret) != 64 {
		return cred, Unauthorized
	}
	var digest, perms string
	err := store.db.QueryRowContext(ctx, `SELECT namespace,app_id,secret_digest,tenant_id,org_id,subject,permissions,expires_at FROM osdk_credential WHERE credential_id=? AND revoked_at IS NULL`, id).Scan(&cred.Namespace, &cred.AppID, &digest, &cred.Tenant, &cred.Org, &cred.Subject, &perms, &cred.ExpiresAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Credential{}, err
	}
	expiry, parseErr := time.Parse(time.RFC3339Nano, cred.ExpiresAt)
	if err != nil || subtle.ConstantTimeCompare([]byte(digest), []byte(Digest(secret))) != 1 || parseErr != nil || !expiry.After(time.Now()) || strings.TrimSpace(cred.Tenant) == "" || json.Unmarshal([]byte(perms), &cred.Permissions) != nil {
		return Credential{}, Unauthorized
	}
	cred.ID = id
	result, err := store.db.ExecContext(ctx, `UPDATE osdk_credential SET last_used_at=? WHERE credential_id=? AND revoked_at IS NULL`, now(), id)
	if err != nil {
		return cred, err
	}
	if !changed(result) {
		return Credential{}, Unauthorized
	}
	return cred, nil
}
