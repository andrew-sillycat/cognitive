// Package functions stores versioned calculation contracts, not runnable agents.
package functions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var ErrInvalid = errors.New("invalid function contract")
var ErrConflict = errors.New("function revision changed or version already exists")
var namePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.-]+)?$`)

type Implementation struct {
	Kind       string `json:"kind"`
	Source     string `json:"source"`
	Body       string `json:"body,omitempty"`
	EntryPoint string `json:"entry_point"`
	Reference  string `json:"reference"`
}
type Definition struct {
	Spec           schema.FunctionSpec `json:"spec"`
	Implementation Implementation      `json:"implementation"`
	Revision       int64               `json:"revision"`
	UpdatedAt      string              `json:"updated_at"`
	BindingStatus  string              `json:"binding_status"`
}
type Service struct {
	db    *sqlutil.DB
	model snapshot.Provider
}

func NewService(ctx context.Context, db *sql.DB, model snapshot.Provider) (*Service, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_function_revision(namespace VARCHAR(64) NOT NULL,id VARCHAR(192) NOT NULL,version VARCHAR(80) NOT NULL,revision BIGINT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(namespace,id,version,revision))`)
	if err != nil {
		return nil, err
	}
	return &Service{db: sqlutil.Wrap(db), model: model}, nil
}
func (s *Service) Get(ctx context.Context, ns, id, version string) (*Definition, error) {
	return s.GetRevision(ctx, ns, id, version, 0)
}

func (s *Service) GetRevision(ctx context.Context, ns, id, version string, revision int64) (*Definition, error) {
	query := `SELECT payload FROM ontology_function_revision WHERE namespace=? AND id=? AND version=?`
	args := []any{ns, id, version}
	if revision != 0 {
		query += ` AND revision=?`
		args = append(args, revision)
	}
	var raw string
	err := s.db.QueryRowContext(ctx, query+` ORDER BY revision DESC LIMIT 1`, args...).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var d Definition
	err = json.Unmarshal([]byte(raw), &d)
	return &d, err
}

// TypeCatalog returns modeling metadata, never instance data or an access grant.
func (s *Service) TypeCatalog() (map[string]any, error) {
	if s.model == nil || s.model.CurrentModel() == nil {
		return nil, errors.New("本体类型目录尚未连接")
	}
	m := s.model.CurrentModel()
	type object struct {
		ID         string   `json:"id"`
		Name       string   `json:"name"`
		Properties []string `json:"properties"`
		Links      []string `json:"links"`
	}
	items := []object{}
	for id, def := range m.EntityTypes {
		item := object{ID: id, Name: def.Alias, Properties: []string{}, Links: []string{}}
		keys := map[string]bool{}
		for key := range def.Properties {
			keys[key] = true
		}
		for key := range def.Features {
			keys[key] = true
		}
		for key := range keys {
			item.Properties = append(item.Properties, key)
		}
		links := map[string]bool{}
		for _, rel := range m.Relations {
			if rel.SourceEntity == id || rel.TargetEntity == id {
				links[rel.Type] = true
			}
		}
		for key := range links {
			item.Links = append(item.Links, key)
		}
		sort.Strings(item.Properties)
		sort.Strings(item.Links)
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return map[string]any{"version": m.Version, "objects": items, "struct_types_available": false, "query_runner_available": false, "instance_search_available": false}, nil
}
func (s *Service) List(ctx context.Context, ns string) ([]Definition, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.payload FROM ontology_function_revision a WHERE a.namespace=? AND a.revision=(SELECT MAX(b.revision) FROM ontology_function_revision b WHERE b.namespace=a.namespace AND b.id=a.id AND b.version=a.version) ORDER BY a.id,a.version`, ns)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Definition{}
	for rows.Next() {
		var raw string
		var d Definition
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
func (s *Service) Validate(ctx context.Context, ns string, d *Definition) error {
	f := &d.Spec
	bad := func(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }
	if f.ID == "test" || f.ID == "catalog" || !namePattern.MatchString(f.ID) || len(f.ID) > 192 || !versionPattern.MatchString(f.Version) || len(f.Version) > 80 || strings.TrimSpace(f.Name) == "" || len(f.Name) > 256 {
		return bad("名称、标识或版本不完整")
	}
	if f.Mode == "" {
		f.Mode = "calculation"
	}
	if f.Mode != "calculation" && f.Mode != "ontology_query" {
		return bad("未知执行模式")
	}
	if (f.Status != "" && f.Status != "draft") || len(f.Reads) > 0 {
		return bad("本入口只保存草稿；读取范围须通过 allowed_reads 明确声明")
	}
	if f.Mode == "calculation" && (!f.Deterministic || len(f.AllowedReads) > 0) {
		return bad("Calculation 必须为确定性纯计算，不能声明本体读取")
	}
	if f.Mode == "ontology_query" && f.Deterministic {
		return bad("Ontology Query 尚无固定数据快照，不能声明确定性")
	}
	if err := s.validateOntology(d); err != nil {
		return err
	}
	if len(f.Inputs) > 32 || len(f.Outputs) < 1 || len(f.Outputs) > 16 {
		return bad("参数最多 32 个，返回值为 1–16 个")
	}
	for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
		seen := map[string]bool{}
		for i := range ports {
			p := &ports[i]
			if !namePattern.MatchString(p.Name) || len(p.Name) > 128 || p.Name == "true" || p.Name == "false" || seen[p.Name] {
				return bad("参数/返回值名称无效或重复")
			}
			seen[p.Name] = true
			if p.HasRetiredValueType() {
				return bad(schema.ErrValueTypeRetired.Error())
			}
			if p.Kind == "" {
				p.Kind = "value"
			}
			if p.Kind != "value" {
				if p.Kind != "object_ref" && p.Kind != "object_set" && p.Kind != "object_snapshot" {
					return bad("Struct Types 尚未接入或参数类型无效")
				}
				if f.Mode == "calculation" && p.Kind != "object_snapshot" {
					return bad("Calculation 仅接受固定对象快照，不接受动态对象引用")
				}
				if p.ObjectTypeRef == "" {
					return bad("本体参数必须绑定 Object Type")
				}
				if t := strings.TrimSpace(p.Type); t != "" && t != p.Kind && schema.ValidFunctionPortScalarType(t) {
					return bad("本体参数不能同时声明标量类型")
				}
				p.Type = p.Kind
				continue
			}
			if p.ObjectTypeRef != "" {
				return bad("标量参数不能同时绑定 Object Type")
			}
			p.Type = strings.TrimSpace(p.Type)
			if !schema.ValidFunctionPortScalarType(p.Type) {
				return bad("每个标量参数与返回值必须指定合法标量类型（如 string、integer、decimal、money_fen、rate_bps、credit_code 等）")
			}
			if err := schema.ValidateValidationDef(p.Validation); err != nil {
				return bad("参数 " + p.Name + " 校验约束无效: " + err.Error())
			}
		}
	}
	if len(d.Implementation.Source) > 32000 || len(d.Implementation.Body) > 32000 || len(d.Implementation.Reference) > 512 || len(d.Implementation.EntryPoint) > 192 {
		return bad("实现内容过长")
	}
	for i := range f.Outputs {
		f.Outputs[i].Required = true
	}
	d.BindingStatus = "implementation_pending"
	f.ImplementationRef = ""
	f.Status = "draft"
	switch d.Implementation.Kind {
	case "expression":
		if f.Mode != "calculation" {
			return bad("本体查询需要 Python 或 Registered 实现；Expression 只支持纯计算")
		}
		if len(f.Outputs) != 1 {
			return bad("Expression 当前只支持一个返回值")
		}
		expression := strings.TrimSpace(d.Implementation.Source)
		if len(expression) > 8192 || strings.Count(expression, "(") > 128 {
			return bad("表达式过长或嵌套过深")
		}
		if expression != "" && scalarPorts(f.Inputs) && scalarPorts(f.Outputs) {
			f.ImplementationRef = "expr://" + expression
			d.BindingStatus = "ready"
		}
	case "python":
		if d.Implementation.Body != "" {
			d.Implementation.EntryPoint = f.ID
		}
		if d.Implementation.EntryPoint != "" && !namePattern.MatchString(d.Implementation.EntryPoint) {
			return bad("Python 入口应为函数名称")
		}
	case "registered":
	default:
		return bad("未知实现类型")
	}
	return nil
}

func scalarPorts(ports []schema.FunctionPort) bool {
	for _, p := range ports {
		if p.Kind != "" && p.Kind != "value" {
			return false
		}
	}
	return true
}

func (s *Service) validateOntology(d *Definition) error {
	f := &d.Spec
	needsModel := f.Mode == "ontology_query"
	for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
		for _, p := range ports {
			needsModel = needsModel || p.ObjectTypeRef != ""
		}
	}
	if !needsModel {
		if f.OntologyVersion != "" {
			return fmt.Errorf("%w: 无本体依赖时不应固定本体版本", ErrInvalid)
		}
		return nil
	}
	if s.model == nil || s.model.CurrentModel() == nil {
		return fmt.Errorf("%w: 本体类型目录尚未连接，无法校验查询契约", ErrInvalid)
	}
	m := s.model.CurrentModel()
	if f.OntologyVersion == "" || f.OntologyVersion != m.Version {
		return fmt.Errorf("%w: 本体版本已改变或未固定，请重新选择类型及读取范围", ErrInvalid)
	}
	for _, ports := range [][]schema.FunctionPort{f.Inputs, f.Outputs} {
		for _, p := range ports {
			if p.ObjectTypeRef != "" {
				if _, ok := m.EntityTypes[p.ObjectTypeRef]; !ok {
					return fmt.Errorf("%w: Object Type 不存在：%s", ErrInvalid, p.ObjectTypeRef)
				}
			}
		}
	}
	if len(f.AllowedReads) > 128 {
		return fmt.Errorf("%w: 本体读取声明过多", ErrInvalid)
	}
	seen := map[string]bool{}
	for _, scope := range f.AllowedReads {
		entity, ok := m.EntityTypes[scope.ObjectType]
		if !ok || seen[scope.ObjectType] || len(scope.Properties) > 256 || len(scope.Links) > 256 {
			return fmt.Errorf("%w: 读取类型不存在、重复或范围过大", ErrInvalid)
		}
		seen[scope.ObjectType] = true
		for _, key := range scope.Properties {
			_, property := entity.Properties[key]
			_, feature := entity.Features[key]
			if !property && !feature {
				return fmt.Errorf("%w: 读取属性不存在：%s.%s", ErrInvalid, scope.ObjectType, key)
			}
		}
		for _, key := range scope.Links {
			found := false
			for _, rel := range m.Relations {
				if rel.Type == key && (rel.SourceEntity == scope.ObjectType || rel.TargetEntity == scope.ObjectType) {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("%w: 读取关系不存在或不关联此对象：%s", ErrInvalid, key)
			}
		}
	}
	return nil
}
func (s *Service) Save(ctx context.Context, ns string, actor groups.Actor, d Definition, create bool) (*Definition, error) {
	if err := s.Validate(ctx, ns, &d); err != nil {
		return nil, err
	}
	current, err := s.Get(ctx, ns, d.Spec.ID, d.Spec.Version)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if create {
		if err == nil || d.Revision != 0 {
			return nil, ErrConflict
		}
		d.Revision = 1
		d.Spec.Owner = actor.ID
	} else {
		if err != nil {
			return nil, err
		}
		if !actor.Admin && current.Spec.Owner != actor.ID {
			return nil, groups.ErrForbidden
		}
		if current.Spec.Status != "draft" || current.Revision != d.Revision {
			return nil, ErrConflict
		}
		d.Spec.Owner = current.Spec.Owner
		d.Revision++
	}
	if actor.ID == "" {
		return nil, groups.ErrForbidden
	}
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	payload, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`, ns, d.Spec.ID, d.Spec.Version, d.Revision, string(payload))
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &d, nil
}

// ValidateValues enforces built-in scalar types and inline ValidationDef contracts without external ValueType registries.
func (s *Service) ValidateValues(_ context.Context, _ string, ports []schema.FunctionPort, values map[string]any) error {
	known := map[string]bool{}
	for _, p := range ports {
		known[p.Name] = true
		if p.HasRetiredValueType() {
			return fmt.Errorf("%w: %s: %v", ErrInvalid, p.Name, schema.ErrValueTypeRetired)
		}
		value, present := values[p.Name]
		if !present && !p.Required {
			continue
		}
		if !present || value == nil {
			return fmt.Errorf("%w: 缺少参数 %s", ErrInvalid, p.Name)
		}
		if p.Kind != "" && p.Kind != "value" {
			continue
		}
		if err := schema.ValidateScalarValue(p.Type, value, p.Validation); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrInvalid, p.Name, err)
		}
	}
	for key := range values {
		if !known[key] {
			return fmt.Errorf("%w: 未声明的参数 %s", ErrInvalid, key)
		}
	}
	return nil
}
