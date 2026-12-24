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

type QueryFilterSpec struct {
	Property string `json:"property"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

type QueryTraversalSpec struct {
	RelationType string `json:"relation_type"`
	Direction    string `json:"direction"`
	TargetType   string `json:"target_type"`
}

type LogicBlock struct {
	ID              string               `json:"id"`
	Kind            string               `json:"kind"`
	Title           string               `json:"title,omitempty"`
	OutputVar       string               `json:"output_var"`
	EntityType      string               `json:"entity_type,omitempty"`
	IDFromInput     string               `json:"id_from_input,omitempty"`
	Filters         []QueryFilterSpec    `json:"filters,omitempty"`
	Traversals      []QueryTraversalSpec `json:"traversals,omitempty"`
	ExtractFields   []string             `json:"extract_fields,omitempty"`
	Aggregate       string               `json:"aggregate,omitempty"`
	MetricField     string               `json:"metric_field,omitempty"`
	ReturnLimit     int                  `json:"return_limit,omitempty"`
	FunctionRef     string               `json:"function_ref,omitempty"`
	FunctionVersion string               `json:"function_version,omitempty"`
	ArgBindings     map[string]string    `json:"arg_bindings,omitempty"`
	Expression      string               `json:"expression,omitempty"`
	ConditionExpr   string               `json:"condition_expr,omitempty"`
	ThenExpr        string               `json:"then_expr,omitempty"`
	ElseExpr        string               `json:"else_expr,omitempty"`
	OverVar         string               `json:"over_var,omitempty"`
	ItemVar         string               `json:"item_var,omitempty"`
	FilterExpr      string               `json:"filter_expr,omitempty"`
	MapExpr         string               `json:"map_expr,omitempty"`
	ReduceOp        string               `json:"reduce_op,omitempty"`
	EvidenceLimit   int                  `json:"evidence_span_limit,omitempty"`
	PinnedModel     string               `json:"pinned_model,omitempty"`
	SystemPrompt    string               `json:"system_prompt,omitempty"`
	PromptVars      []string             `json:"task_prompt_variables,omitempty"`
	EnforceSetIDs   bool                 `json:"enforce_input_set_ids,omitempty"`
	FallbackExpr    string               `json:"fallback_expr,omitempty"`
	ThresholdFen    int64                `json:"threshold_fen,omitempty"`
	Inclusive       bool                 `json:"inclusive,omitempty"`
}

type LogicGraph struct {
	Blocks         []LogicBlock      `json:"blocks"`
	OutputMode     string            `json:"output_mode,omitempty"`
	OutputBindings map[string]string `json:"output_bindings,omitempty"`
}

type UnitTestCase struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Inputs   map[string]any `json:"inputs"`
	Expected map[string]any `json:"expected"`
}

type Implementation struct {
	Kind       string      `json:"kind"`
	Source     string      `json:"source"`
	Body       string      `json:"body,omitempty"`
	EntryPoint string      `json:"entry_point"`
	Reference  string      `json:"reference"`
	LogicGraph *LogicGraph `json:"logic_graph,omitempty"`
}
type Definition struct {
	Spec           schema.FunctionSpec `json:"spec"`
	Implementation Implementation      `json:"implementation"`
	UnitTests      []UnitTestCase      `json:"unit_tests,omitempty"`
	Revision       int64               `json:"revision"`
	UpdatedAt      string              `json:"updated_at"`
	BindingStatus  string              `json:"binding_status"`
}

type FunctionRunRecord struct {
	RunID      string         `json:"run_id"`
	FunctionID string         `json:"function_id"`
	Version    string         `json:"version"`
	Inputs     map[string]any `json:"inputs"`
	Outputs    map[string]any `json:"outputs"`
	Digest     string         `json:"digest"`
	DurationMS float64        `json:"duration_ms"`
	CreatedAt  string         `json:"created_at"`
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
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS ontology_function_run(namespace VARCHAR(64) NOT NULL,run_id VARCHAR(80) NOT NULL,function_id VARCHAR(192) NOT NULL,version VARCHAR(80) NOT NULL,inputs TEXT NOT NULL,outputs TEXT NOT NULL,digest VARCHAR(96) NOT NULL,duration_ms DOUBLE PRECISION NOT NULL,created_at VARCHAR(48) NOT NULL,PRIMARY KEY(namespace,run_id))`)
	if err != nil {
		return nil, err
	}
	return &Service{db: sqlutil.Wrap(db), model: model}, nil
}

func (s *Service) RawDB() *sql.DB {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Raw()
}

func (s *Service) CurrentModel() *schema.OntologyModel {
	if s == nil || s.model == nil {
		return nil
	}
	return s.model.CurrentModel()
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
	if f.Inputs == nil {
		f.Inputs = []schema.FunctionPort{}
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
	case "aip_logic":
		if err := validateLogicGraph(f, d.Implementation.LogicGraph); err != nil {
			return err
		}
		if err := validateUnitTests(d.UnitTests); err != nil {
			return err
		}
		if scalarPorts(f.Inputs) && scalarPorts(f.Outputs) {
			f.ImplementationRef = "aip-logic://" + f.ID + "@" + f.Version
			d.BindingStatus = "ready"
		}
	case "registered":
	default:
		return bad("未知实现类型")
	}
	return nil
}

func validateUnitTests(cases []UnitTestCase) error {
	if len(cases) > 64 {
		return fmt.Errorf("%w: 单元测试数量最多 64 条", ErrInvalid)
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		id := strings.TrimSpace(tc.ID)
		if id == "" || len(id) > 64 || seen[id] {
			return fmt.Errorf("%w: 单元测试标识无效或重复", ErrInvalid)
		}
		seen[id] = true
		if tc.Inputs == nil || tc.Expected == nil {
			return fmt.Errorf("%w: 单元测试 %s 缺少输入或预期输出", ErrInvalid, id)
		}
	}
	return nil
}

func validateLogicGraph(f *schema.FunctionSpec, g *LogicGraph) error {
	bad := func(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }
	if g == nil || len(g.Blocks) == 0 || len(g.Blocks) > 32 {
		return bad("AIP Logic 必须包含 1–32 个计算块")
	}
	if g.OutputMode != "" && g.OutputMode != "value" && g.OutputMode != "proposed_actions" {
		return bad("AIP Logic 输出模式无效")
	}
	allowedObjects := map[string]bool{}
	for _, rs := range f.AllowedReads {
		allowedObjects[rs.ObjectType] = true
	}
	seenID := map[string]bool{}
	seenOut := map[string]bool{}
	hasQuery := false
	for i := range g.Blocks {
		b := &g.Blocks[i]
		if !namePattern.MatchString(b.ID) || len(b.ID) > 128 || seenID[b.ID] {
			return bad("逻辑块标识无效或重复")
		}
		seenID[b.ID] = true
		if !namePattern.MatchString(b.OutputVar) || len(b.OutputVar) > 128 || seenOut[b.OutputVar] {
			return bad("逻辑块输出变量名无效或重复")
		}
		seenOut[b.OutputVar] = true
		switch b.Kind {
		case "object_query":
			if f.Mode != "ontology_query" || len(f.AllowedReads) == 0 {
				return bad("包含对象查询块的函数必须声明 ontology_query 模式与 allowed_reads 读取上限")
			}
			if strings.TrimSpace(b.EntityType) == "" || !allowedObjects[b.EntityType] {
				return bad("对象查询块的 entity_type 必须在 allowed_reads 白名单内: " + b.EntityType)
			}
			if b.ReturnLimit == 0 {
				b.ReturnLimit = 500
			}
			if b.ReturnLimit < 1 || b.ReturnLimit > 5000 {
				return bad("对象查询块返回上限须为 1–5000 条")
			}
			switch b.Aggregate {
			case "", "first", "count", "sum", "max", "min":
			default:
				return bad("未知对象查询聚合方式: " + b.Aggregate)
			}
			hasQuery = true
		case "ontology_query":
			if f.Mode != "ontology_query" || len(f.AllowedReads) == 0 {
				return bad("包含本体查询块的函数必须声明 ontology_query 模式与 allowed_reads 读取上限")
			}
			if b.ReturnLimit == 0 {
				b.ReturnLimit = 500
			}
			if b.ReturnLimit < 1 || b.ReturnLimit > 5000 {
				return bad("本体查询块返回上限须为 1–5000 条")
			}
			hasQuery = true
		case "call_function":
			if !namePattern.MatchString(b.FunctionRef) || !versionPattern.MatchString(b.FunctionVersion) {
				return bad("调用子函数块必须指定合法的 function_ref 与固定 function_version")
			}
			if b.FunctionRef == f.ID && b.FunctionVersion == f.Version {
				return bad("禁止直接自递归调用同一函数版本")
			}
		case "use_llm":
			if f.Mode == "calculation" || f.Deterministic {
				return bad("确定性纯计算模式禁止包含 Use LLM 推理块")
			}
			if b.EvidenceLimit == 0 {
				b.EvidenceLimit = 20
			}
			if b.EvidenceLimit < 1 || b.EvidenceLimit > 200 || len(b.SystemPrompt) > 8000 {
				return bad("Use LLM 块参数超出安全范围")
			}
		case "decision_rule":
			if b.ThresholdFen < 0 {
				return bad("裁决阈值不能为负数")
			}
		case "expression":
			expr := strings.TrimSpace(b.Expression)
			if expr == "" || len(expr) > 8192 || strings.Count(expr, "(") > 128 {
				return bad("表达式块内容无效或过长")
			}
		case "conditional":
			if strings.TrimSpace(b.ConditionExpr) == "" || strings.TrimSpace(b.ThenExpr) == "" || strings.TrimSpace(b.ElseExpr) == "" {
				return bad("条件分支块必须完整配置 condition_expr、then_expr 与 else_expr")
			}
		case "loop":
			if !namePattern.MatchString(b.OverVar) || !namePattern.MatchString(b.ItemVar) {
				return bad("集合循环块必须指定合法的 over_var 与 item_var")
			}
			switch b.ReduceOp {
			case "count", "sum", "max", "min", "any", "all":
			default:
				return bad("集合循环块 reduce_op 须为 count/sum/max/min/any/all")
			}
		default:
			return bad("未知逻辑块类型: " + b.Kind)
		}
	}
	if f.Mode == "ontology_query" && !hasQuery {
		return bad("ontology_query 模式下的 AIP Logic 至少需包含一个查询块 (object_query 或 ontology_query)")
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

// Publish freezes a ready draft version as an immutable published Function API revision.
func (s *Service) Publish(ctx context.Context, ns string, actor groups.Actor, id, version string) (*Definition, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(version) == "" {
		return nil, fmt.Errorf("%w: 发布需要指定函数标识与版本号", ErrInvalid)
	}
	if actor.ID == "" {
		return nil, groups.ErrForbidden
	}
	current, err := s.Get(ctx, ns, id, version)
	if err != nil {
		return nil, err
	}
	if !actor.Admin && current.Spec.Owner != actor.ID {
		return nil, groups.ErrForbidden
	}
	if current.BindingStatus != "ready" {
		return nil, fmt.Errorf("%w: 函数执行器尚未就绪，不可发布为 API", ErrInvalid)
	}
	if current.Spec.Status == "published" {
		return current, nil
	}
	next := *current
	next.Spec.Status = "published"
	next.Revision = current.Revision + 1
	next.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	payload, err := json.Marshal(next)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`, ns, next.Spec.ID, next.Spec.Version, next.Revision, string(payload))
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &next, nil
}

// Delete removes a draft function version owned by the actor while protecting immutable published versions.
func (s *Service) Delete(ctx context.Context, ns string, actor groups.Actor, id, version string) error {
	id = strings.TrimSpace(id)
	version = strings.TrimSpace(version)
	if id == "" || version == "" {
		return fmt.Errorf("%w: 删除草稿需要指定函数标识与版本号", ErrInvalid)
	}
	if actor.ID == "" {
		return groups.ErrForbidden
	}
	current, err := s.Get(ctx, ns, id, version)
	if err != nil {
		return err
	}
	if !actor.Admin && current.Spec.Owner != actor.ID {
		return groups.ErrForbidden
	}
	if current.Spec.Status == "published" {
		return fmt.Errorf("%w: 已发布的版本化 Function API 不可删除", ErrConflict)
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM ontology_function_revision WHERE namespace=? AND id=? AND version=?`, ns, id, version)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// RecordRun persists a real server-side function evaluation run record.
func (s *Service) RecordRun(ctx context.Context, ns string, rec FunctionRunRecord) (*FunctionRunRecord, error) {
	rec.FunctionID = strings.TrimSpace(rec.FunctionID)
	if rec.FunctionID == "" {
		return nil, fmt.Errorf("%w: 运行记录缺少函数标识", ErrInvalid)
	}
	if strings.TrimSpace(rec.Version) == "" {
		rec.Version = "draft"
	}
	now := time.Now().UTC()
	if strings.TrimSpace(rec.RunID) == "" {
		rec.RunID = fmt.Sprintf("RUN-%d", now.UnixNano())
	}
	if strings.TrimSpace(rec.CreatedAt) == "" {
		rec.CreatedAt = now.Format(time.RFC3339Nano)
	}
	if rec.Inputs == nil {
		rec.Inputs = map[string]any{}
	}
	if rec.Outputs == nil {
		rec.Outputs = map[string]any{}
	}
	inRaw, err := json.Marshal(rec.Inputs)
	if err != nil {
		return nil, err
	}
	outRaw, err := json.Marshal(rec.Outputs)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO ontology_function_run(namespace,run_id,function_id,version,inputs,outputs,digest,duration_ms,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		ns,
		rec.RunID,
		rec.FunctionID,
		rec.Version,
		string(inRaw),
		string(outRaw),
		rec.Digest,
		rec.DurationMS,
		rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// ListRuns returns real persisted execution runs for a function, newest first.
func (s *Service) ListRuns(ctx context.Context, ns, functionID string) ([]FunctionRunRecord, error) {
	functionID = strings.TrimSpace(functionID)
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT run_id,function_id,version,inputs,outputs,digest,duration_ms,created_at FROM ontology_function_run WHERE namespace=? AND function_id=? ORDER BY created_at DESC,run_id DESC LIMIT 50`,
		ns,
		functionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FunctionRunRecord{}
	for rows.Next() {
		var rec FunctionRunRecord
		var inRaw, outRaw string
		if err := rows.Scan(&rec.RunID, &rec.FunctionID, &rec.Version, &inRaw, &outRaw, &rec.Digest, &rec.DurationMS, &rec.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(inRaw), &rec.Inputs)
		_ = json.Unmarshal([]byte(outRaw), &rec.Outputs)
		if rec.Inputs == nil {
			rec.Inputs = map[string]any{}
		}
		if rec.Outputs == nil {
			rec.Outputs = map[string]any{}
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// DeleteRun removes a single persisted function execution run record.
func (s *Service) DeleteRun(ctx context.Context, ns string, actor groups.Actor, functionID, runID string) error {
	if actor.ID == "" {
		return groups.ErrForbidden
	}
	functionID = strings.TrimSpace(functionID)
	runID = strings.TrimSpace(runID)
	if functionID == "" || runID == "" {
		return fmt.Errorf("%w: 删除运行记录需要函数标识与运行号", ErrInvalid)
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM ontology_function_run WHERE namespace=? AND function_id=? AND run_id=?`, ns, functionID, runID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return nil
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
