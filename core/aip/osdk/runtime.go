package osdk

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"slices"
	"strings"

	"dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/logicassets"
	scope "dintal.io/harvest/foundry/osdk"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

type Runtime struct {
	Store       *scope.Store
	Reader      *instances.ScopedReader
	Logic       *logicruntime.Runtime
	Operational *operational.Coordinator
	LLM         function.LLMCompleter
	key         [32]byte
}

func (runtime *Runtime) WithLLM(llm function.LLMCompleter) *Runtime {
	if runtime != nil {
		runtime.LLM = llm
	}
	return runtime
}

func New(store *scope.Store, reader *instances.ScopedReader, logic *logicruntime.Runtime, coordinator *operational.Coordinator) *Runtime {
	runtime := &Runtime{Store: store, Reader: reader, Logic: logic, Operational: coordinator}
	rand.Read(runtime.key[:])
	return runtime
}

type Session struct {
	*Runtime
	*scope.ResolvedApplication
	Cred    scope.Credential
	Preview bool
}

func (runtime *Runtime) Open(ctx context.Context, cred scope.Credential, preview bool) (*Session, error) {
	if strings.TrimSpace(cred.Tenant) == "" {
		return nil, scope.Denied
	}
	app, err := runtime.Store.Get(ctx, cred.Namespace, cred.AppID)
	if err != nil {
		return nil, err
	}
	if app.Status != "active" {
		return nil, scope.AppDisabled
	}
	resolved, err := runtime.Store.Resolve(ctx, cred.Namespace, app)
	if err != nil {
		return nil, err
	}
	return &Session{runtime, resolved, cred, preview}, nil
}

type Request struct {
	Graph     *oag.QueryRequest `json:"graph,omitempty"`
	ObjectSet *query.ObjectSet  `json:"objectSet,omitempty"`
	Kind      string            `json:"kind"`
	Object    string            `json:"objectType"`
	ID        string            `json:"primaryKey"`
	Target    string            `json:"targetId"`
	Link      string            `json:"linkName"`
	Size      *int              `json:"pageSize"`
	Token     string            `json:"pageToken"`
	API       string            `json:"apiName"`
	Rule      string            `json:"ruleId"`
	Action    string            `json:"actionId"`
	Params    map[string]any    `json:"parameters"`
	Inputs    map[string]any    `json:"inputs"`
	Mode      string            `json:"mode"`
	Key       string            `json:"-"`
}
type Page struct {
	Data []instances.ScopedObject `json:"data"`
	Next string                   `json:"nextPageToken,omitempty"`
}

func (session *Session) Metadata() any {
	catalog := session.Catalog
	if !session.Cred.Has("objects:read") {
		catalog.Objects = []scope.Object{}
		catalog.Links = []scope.Link{}
		catalog.Interfaces = []scope.Interface{}
		catalog.Structs = nil
	}
	if !session.Cred.Has("queries:execute") {
		catalog.Functions = []scope.Function{}
	}
	if !session.Cred.Has("rules:evaluate") {
		catalog.Rules = []scope.Rule{}
	}
	if !session.Cred.Has("actions:execute") && !session.Cred.Has("actions:validate") {
		catalog.Actions = []scope.Action{}
	}
	return struct {
		scope.Catalog
		Hash  string `json:"contractHash"`
		AppID string `json:"appId"`
	}{catalog, session.App.Hash, session.App.ID}
}

var (
	badCursor  = &scope.Error{Status: 400, Code: "OSDK_INVALID_CURSOR", Message: "分页游标无效"}
	noObject   = &scope.Error{Status: 404, Code: "OSDK_OBJECT_NOT_FOUND", Message: "未找到对象"}
	ruleFailed = &scope.Error{Status: 422, Code: "OSDK_RULE_FAILED", Message: "规则未完成或未返回布尔判定"}
)

func (session *Session) Call(ctx context.Context, req Request) (any, error) {
	if req.Params == nil {
		req.Params = req.Inputs
	}
	if req.ID == "" {
		req.ID = req.Target
	}
	if session.Preview {
		req.Mode = "VALIDATE_ONLY"
		req.Key = ""
	}
	switch req.Kind {
	case "graph_query":
		if req.Graph == nil || session.Preview && req.Graph.WantsEvidence() {
			return nil, scope.Denied
		}
		return session.Store.QueryGraph(ctx, session.ResolvedApplication, session.Cred, *req.Graph)
	case "object_set":
		if !session.Cred.Has("objects:read") || req.ObjectSet == nil {
			return nil, scope.Denied
		}
		reader := session.Store.ObjectSetReader(session.Cred.Tenant, session.ResolvedApplication)
		result, err := reader.Execute(ctx, req.ObjectSet)
		if errors.Is(err, query.ErrInvalid) || errors.Is(err, query.ErrGroups) {
			return nil, scope.Invalid(err.Error())
		}
		return result, err
	case "get_object", "list_objects", "traverse_link":
		if !session.Cred.Has("objects:read") || !slices.Contains(session.App.Objects, req.Object) {
			return nil, scope.Denied
		}
		if req.Kind == "get_object" {
			return session.one(ctx, req.Object, req.ID)
		}
		return session.page(ctx, req)
	case "execute_query":
		if !session.Cred.Has("queries:execute") {
			return nil, scope.Denied
		}
		return session.query(ctx, req.API, req.Params)
	case "evaluate_rule":
		if !session.Cred.Has("rules:evaluate") {
			return nil, scope.Denied
		}
		return session.evaluate(ctx, req.Rule, req.Params, !session.Preview)
	case "validate_action":
		return session.apply(ctx, req)
	case "action_request":
		if !session.Preview && session.Cred.Has("actions:execute") {
			return session.status(ctx, req.Key, "")
		}
	default:
		return nil, scope.Invalid("未知操作")
	}
	return nil, scope.Denied
}
func (session *Session) read(ctx context.Context, sel instances.Selection) ([]instances.ScopedObject, error) {
	sel.Tenant = session.Cred.Tenant
	for _, kind := range sel.Types {
		if !slices.Contains(session.App.Objects, kind) {
			return nil, scope.Denied
		}
	}
	objects, err := session.Reader.Select(ctx, sel)
	if err != nil {
		return nil, err
	}
	for index, obj := range objects {
		filtered := map[string]any{}
		for _, typ := range session.Catalog.Objects {
			if typ.Key == obj.Type {
				for _, prop := range typ.Properties {
					if val, exists := obj.Properties[prop.Key]; exists {
						filtered[prop.Key] = val
					}
				}
				break
			}
		}
		objects[index].Properties = filtered
	}
	return objects, nil
}
func (session *Session) one(ctx context.Context, kind, id string) (*instances.ScopedObject, error) {
	if strings.TrimSpace(id) == "" {
		return nil, scope.Invalid("缺少 primaryKey")
	}
	objects, err := session.read(ctx, instances.Selection{Types: []string{kind}, ID: id, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(objects) == 0 {
		return nil, noObject
	}
	return &objects[0], nil
}
func (session *Session) traversal(kind, id, name string) (instances.Selection, error) {
	for _, link := range session.Catalog.Links {
		peers, reverse := link.Peers(kind, name)
		if len(peers) > 0 {
			members, err := session.Store.LinkReader(session.Cred.Tenant, session.ResolvedApplication)
			if err != nil {
				return instances.Selection{}, err
			}
			return instances.Selection{Executor: members, Types: peers, StartType: kind, StartID: id, Relation: link.Key, Reverse: reverse}, nil
		}
	}
	return instances.Selection{}, scope.Denied
}
func (session *Session) sign(req Request, after string) string {
	mac := hmac.New(sha256.New, session.key[:])
	json.NewEncoder(mac).Encode([]string{session.Cred.Tenant, session.Cred.Namespace, session.App.ID, session.App.Hash, req.Kind, req.Object, req.ID, req.Link, after})
	return base64.RawURLEncoding.EncodeToString([]byte(after)) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func (session *Session) page(ctx context.Context, req Request) (Page, error) {
	size := 25
	if req.Size != nil {
		size = *req.Size
	}
	if size < 1 || size > 100 {
		return Page{}, scope.Invalid("pageSize 应为 1 到 100")
	}
	sel := instances.Selection{Types: []string{req.Object}}
	if req.Kind == "traverse_link" {
		var err error
		sel, err = session.traversal(req.Object, req.ID, req.Link)
		if err != nil {
			return Page{}, err
		}
		if _, err = session.one(ctx, req.Object, req.ID); err != nil {
			return Page{}, err
		}
	}
	if req.Token != "" {
		raw, _, ok := strings.Cut(req.Token, ".")
		decoded, err := base64.RawURLEncoding.DecodeString(raw)
		if !ok || err != nil || len(decoded) == 0 || !hmac.Equal([]byte(session.sign(req, string(decoded))), []byte(req.Token)) {
			return Page{}, badCursor
		}
		sel.After = string(decoded)
	}
	sel.Limit = size + 1
	objects, err := session.read(ctx, sel)
	if err != nil {
		return Page{}, err
	}
	page := Page{Data: objects}
	if len(objects) > size {
		page.Data = objects[:size]
		page.Next = session.sign(req, objects[size-1].ID)
	}
	return page, nil
}
func (session *Session) query(ctx context.Context, id string, params map[string]any) (any, error) {
	for _, fn := range session.Catalog.Functions {
		if fn.API != id {
			continue
		}
		def, err := session.Store.Functions.Get(ctx, session.Cred.Namespace, fn.ID, fn.Version)
		if err != nil || def.Revision != fn.Revision || !scope.Ready(*def) {
			return nil, scope.Stale
		}
		if def.Spec.Mode == "ontology_query" && !session.Cred.Has("objects:read") {
			return nil, scope.Denied
		}
		allowedLinks := make([]string, 0, len(session.Catalog.Links)*2)
		for _, lk := range session.Catalog.Links {
			allowedLinks = append(allowedLinks, lk.Key, lk.Forward)
		}
		evalScope := function.EvalScope{
			TenantID:     session.Cred.Tenant,
			AllowedTypes: slices.Clone(session.App.Objects),
			AllowedLinks: allowedLinks,
			LLM:          session.LLM,
		}
		result, err := function.EvaluateDefinitionWithScope(ctx, session.Store.Functions, session.Cred.Namespace, *def, params, evalScope)
		if err != nil {
			return nil, scope.Invalid("函数参数或输出不符合契约")
		}
		return map[string]any{"apiName": id, "version": fn.Version, "revision": fn.Revision, "outputs": result.Outputs}, nil
	}
	return nil, scope.Denied
}

type Verdict struct {
	ID      string `json:"ruleId"`
	RunID   string `json:"runId"`
	Version string `json:"version"`
	Matched bool   `json:"matched"`
}

func boolean(value any) (bool, bool) {
	if obj, ok := value.(map[string]any); ok {
		value = obj["matched"]
	}
	matched, ok := value.(bool)
	return matched, ok
}
func (session *Session) evaluate(ctx context.Context, id string, params map[string]any, persist bool) (Verdict, error) {
	for _, rule := range session.Catalog.Rules {
		if rule.ID != id {
			continue
		}
		run, err := session.Logic.RunPinned(ctx, session.Cred.Namespace, id, rule.Version, session.Cred.Subject, params, persist)
		if errors.Is(err, logicassets.ErrConflict) || errors.Is(err, sql.ErrNoRows) {
			return Verdict{}, scope.Stale
		}
		if err != nil || run == nil || run.Status != "completed" || run.Version != rule.Version {
			return Verdict{}, ruleFailed
		}
		matched, ok := boolean(run.Output)
		if !ok {
			return Verdict{}, ruleFailed
		}
		return Verdict{id, run.ID, run.Version, matched}, nil
	}
	return Verdict{}, scope.Denied
}
