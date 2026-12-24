package artifact

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/osdk"
)

type TypeScript struct {
	Filename    string `json:"filename"`
	PackageJSON string `json:"packageJson"`
	IndexDTS    string `json:"indexDts"`
	IndexTS     string `json:"indexTs"`
	SHA256      string `json:"sha256"`
	Hash        string `json:"contractHash"`
}

func tsType(kind, ref string) string {
	if item, ok := strings.CutSuffix(kind, "[]"); ok {
		return tsType(item, ref) + "[]"
	}
	switch strings.ToLower(kind) {
	case "integer", "double", "long", "int", "int32", "int64", "float", "float64", "number", "rate_bps", "money_fen":
		return "number"
	case "bool", "boolean":
		return "boolean"
	case "struct":
		return "Structs[" + strconv.Quote(ref) + "]"
	case "date", "timestamp", "string", "text", "decimal", "enum":
		return "string"
	default:
		return "unknown"
	}
}
func field(name, kind, ref string, required bool) string {
	optional := "?"
	if required {
		optional = ""
	}
	return strconv.Quote(name) + optional + ": " + tsType(kind, ref) + "; "
}
func properties(list []osdk.Property) string {
	var out strings.Builder
	for _, prop := range list {
		name := prop.Key
		if name == "" {
			name = prop.Name
		}
		out.WriteString(field(name, prop.Type, prop.Struct, prop.Required))
	}
	return out.String()
}
func base(app osdk.Application) string { return "/api/osdk/v2/ontologies/" + app.Domain }
func SDK(resolved *osdk.ResolvedApplication) TypeScript {
	app, cat := resolved.App, resolved.Catalog
	pkg, _ := json.MarshalIndent(map[string]string{"name": app.Package, "version": "1.0.0", "type": "module", "types": "./index.d.ts", "exports": "./index.ts"}, "", "  ")
	var types strings.Builder
	types.WriteString("export interface Structs {\n")
	for _, key := range slices.Sorted(maps.Keys(cat.Structs)) {
		fmt.Fprintf(&types, "  %q: { ", key)
		fields := cat.Structs[key].Fields
		for _, name := range slices.Sorted(maps.Keys(fields)) {
			prop := fields[name]
			types.WriteString(field(name, prop.Type, prop.StructRef, prop.Required))
		}
		types.WriteString("}\n")
	}
	types.WriteString("}\nexport interface Objects {\n")
	for _, obj := range cat.Objects {
		fmt.Fprintf(&types, "  %q: { %s}\n", obj.Key, properties(obj.Properties))
	}
	types.WriteString("}\nexport interface Queries {\n")
	for _, fn := range cat.Functions {
		fmt.Fprintf(&types, "  %q: { inputs: { %s}; outputs: { %s} }\n", fn.API, properties(fn.Inputs), properties(fn.Outputs))
	}
	types.WriteString("}\nexport interface Rules {\n")
	for _, rule := range cat.Rules {
		fmt.Fprintf(&types, "  %q: { ", rule.ID)
		for _, input := range rule.Inputs {
			types.WriteString(field(input.Name, input.Type, "", input.Required))
		}
		types.WriteString("}\n")
	}
	types.WriteString("}\nexport interface Actions {\n")
	for _, action := range cat.Actions {
		fmt.Fprintf(&types, "  %q: { %s}\n", action.ID, properties(action.Params))
	}
	types.WriteString("}\nexport interface Links {\n")
	for _, obj := range cat.Objects {
		fmt.Fprintf(&types, "  %q: { ", obj.Key)
		for _, link := range cat.Links {
			for _, name := range []string{link.Forward, link.Reverse} {
				if peers, _ := link.Peers(obj.Key, name); len(peers) > 0 {
					quoted := []string{}
					for _, peer := range peers {
						quoted = append(quoted, strconv.Quote(peer))
					}
					fmt.Fprintf(&types, "%q: %s; ", name, strings.Join(quoted, " | "))
				}
			}
		}
		types.WriteString("}\n")
	}
	types.WriteString(`}
export type Row<K extends keyof Objects> = {objectType: K; primaryKey: string; properties: Objects[K]}
export type PageOptions = {pageSize?: number; pageToken?: string}
export type Page<K extends keyof Objects> = {data: Row<K>[]; nextPageToken?: string}
export type ActionResult = {status?: string; valid?: boolean; violations?: string[]; requiresApproval?: boolean; proposalId?: string; idempotencyKey?: string; plannedEdits?: unknown[]}
export type SetFilter = {property: string; operator: 'eq'|'neq'|'gt'|'gte'|'lt'|'lte'|'between'|'in'|'contains'; value: string|number|boolean|(string|number|boolean)[]}
export interface ObjectSet {
  entityType: keyof Objects
  ids?: string[]
  filters?: SetFilter[]
  traversals?: {relationType: string; direction: 'incoming'|'outgoing'; targetType: keyof Objects; filters?: SetFilter[]}[]
  operation?: 'union'|'intersection'|'difference'
  other?: ObjectSet
  sort?: {property: string; direction: 'asc'|'desc'}[]
  projection?: string[]
  groupBy?: string
  metric?: string
  limit?: number
  offset?: number
}
export interface SetResult {
  entityType: keyof Objects
  entities: {primaryKey: string; properties: Record<string, unknown>}[]
  total: number
  groups?: {key: string|boolean|null; count: number; sum: number|null; avg: number|null}[]
  plan: string[]
}
export interface GraphQuery {
  query_type: 'relation_lookup'|'neighborhood'|'graph_traverse'|'evidence_lookup'|'explain'
  target?: {object_ids?: string[]; entity_types?: (keyof Objects)[]; relation_ids?: string[]; relation_types?: string[]; direction?: 'out'|'in'|'both'}
  traversal?: {seeds: {object_ids?: string[]; entity_type?: keyof Objects; filters?: Record<string,unknown>}[]; steps: {relation_type: string; direction: 'out'|'in'|'both'; step_id?: string; target_type?: keyof Objects; filters?: Record<string,unknown>}[]}
  constraints?: {as_of?: string; valid_at?: string; limit?: number; partial_result_policy?: 'require_complete'|'allow_with_warnings'}
  output?: {include_evidence?: boolean; include_explanation?: boolean}
}
export interface EvidenceSummary {
  evidence_id: string; relation_id: string; document_id: string; locator: string; verified: boolean
  source_id?: string; sha256?: string; bound_targets?: string[]
}
export interface GraphResult {
  data_scope?: {origin: 'central'; range: 'authorized_application'}
  objects?: {object_id: string; object_type: keyof Objects}[]
  relations?: {relation_id: string; relation_type: string; from_object_id: string; to_object_id: string; properties?: Record<string,unknown>; exact_properties?: Record<string,string>; evidence_ids?: string[]; evidence_missing?: boolean}[]
  traversal?: {paths: {nodes: {object_id: string; object_type: keyof Objects}[]; relation_ids?: string[]}[]; truncated?: boolean}
  evidence?: EvidenceSummary[]
  explanations?: {relation_id: string; evidence_ids?: string[]}[]
  partial?: boolean
  warnings?: {code: string; message: string}[]
}
export interface Client {
  queryGraph(query: GraphQuery): Promise<GraphResult>
  queryObjectSet(objectSet: ObjectSet): Promise<SetResult>
  metadata(): Promise<unknown>
  fetchOne<K extends keyof Objects>(type: K, primaryKey: string): Promise<Row<K>>
  fetchPage<K extends keyof Objects>(type: K, options?: PageOptions): Promise<Page<K>>
  traverseLink<K extends keyof Links, L extends keyof Links[K] & string>(type: K, primaryKey: string, link: L, options?: PageOptions): Promise<Page<Links[K][L] & keyof Objects>>
  executeQuery<K extends keyof Queries>(apiName: K, parameters: Queries[K]['inputs']): Promise<{outputs: Queries[K]['outputs']}>
  evaluateRule<K extends keyof Rules>(ruleId: K, parameters: Rules[K]): Promise<{matched: boolean; runId: string}>
  applyAction<K extends keyof Actions>(actionId: K, request: {target: {primaryKey: string}; parameters: Actions[K]} & ({mode: 'VALIDATE_ONLY'} | {mode: 'VALIDATE_AND_EXECUTE'; idempotencyKey: string})): Promise<ActionResult>
  getActionRequest(key: string): Promise<ActionResult>
}
`)
	signature := "function createClient({baseUrl, token}: {baseUrl: string; token: string}): Client"
	dts := types.String() + "export declare " + signature + ";\n"
	source := types.String() + "export " + signature + " {\n  const root = baseUrl.replace(/\\/$/, '') + " + strconv.Quote(base(app)) + `;
  const enc = encodeURIComponent;
  function page(options: PageOptions = {}) {
    const query = new URLSearchParams();
    if (options.pageSize !== undefined) query.set('pageSize', String(options.pageSize));
    if (options.pageToken) query.set('pageToken', options.pageToken);
    return '?' + query;
  }
  async function call(path: string, body?: unknown, key?: string) {
    const headers = new Headers({Authorization: 'Bearer ' + token});
    if (body) headers.set('Content-Type', 'application/json');
    if (key) headers.set('Idempotency-Key', key);
    const response = await fetch(root + path, {headers, method: body ? 'POST' : 'GET', body: JSON.stringify(body)});
    const value = await response.json();
    if (!response.ok) throw Object.assign(new Error(value.message), value, {status: response.status});
    return value;
  }
  return {
    metadata: () => call('/metadata'),
    queryGraph: query => call('/graph/query', query),
    queryObjectSet: objectSet => call('/objectSets/query', {objectSet}),
    fetchOne: (type, id) => call('/objects/' + enc(type) + '/' + enc(id)),
    fetchPage: (type, opts) => call('/objects/' + enc(type) + page(opts)),
    traverseLink: (type, id, link, opts) => call('/objects/' + enc(type) + '/' + enc(id) + '/links/' + enc(link) + page(opts)),
    executeQuery: (name, parameters) => call('/queries/' + enc(name) + '/execute', {parameters}),
    evaluateRule: (id, parameters) => call('/rules/' + enc(id) + '/evaluate', {parameters}),
    applyAction: (id, request) => call('/actions/' + enc(id) + '/apply', {target: request.target, parameters: request.parameters, mode: request.mode}, request.mode === 'VALIDATE_AND_EXECUTE' ? request.idempotencyKey : undefined),
    getActionRequest: key => call('/actions/requests/' + enc(key)),
  };
}
`
	return TypeScript{strings.ReplaceAll(strings.TrimPrefix(app.Package, "@"), "/", "-") + ".ts", string(pkg), dts, source, osdk.Digest(source), app.Hash}
}

type Operation struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Method   string   `json:"method"`
	Path     string   `json:"path"`
	TS       string   `json:"typescriptSnippet"`
	Python   string   `json:"pythonSnippet"`
	Curl     string   `json:"curlSnippet"`
	Notes    []string `json:"notes"`
}
type Documentation struct {
	AppID      string      `json:"appId"`
	Package    string      `json:"packageName"`
	Domain     string      `json:"ontologyDomain"`
	Hash       string      `json:"contractHash"`
	Endpoint   string      `json:"mcpEndpoint"`
	Tools      []osdk.Tool `json:"mcpTools"`
	Operations []Operation `json:"operations"`
}

func Docs(resolved *osdk.ResolvedApplication) Documentation {
	app, cat := resolved.App, resolved.Catalog
	docs := Documentation{app.ID, app.Package, app.Domain, app.Hash, "/api/osdk/v2/apps/" + app.ID + "/mcp", resolved.Tools, []Operation{}}
	add := func(id, category, title, route, ts, body string, notes ...string) {
		path := base(app) + route
		method := "GET"
		args, payload := "", ""
		if body != "" {
			method = "POST"
			args = ", json=" + body
			payload = " -H 'Content-Type: application/json' -d '" + body + "'"
		}
		python := `requests.` + strings.ToLower(method) + `(base_url + "` + path + `", headers={"Authorization": "Bearer " + token}` + args + `).json()`
		curl := `curl -X ` + method + ` "$BASE_URL` + path + `" -H "Authorization: Bearer $OSDK_TOKEN"` + payload
		docs.Operations = append(docs.Operations, Operation{id, category, title, method, path, "await client." + ts, python, curl, append([]string{}, notes...)})
	}
	for _, obj := range cat.Objects {
		add(obj.Key, "object", obj.Name, "/objects/"+obj.Key, fmt.Sprintf("fetchPage(%q)", obj.Key), "", "使用 nextPageToken 读取下一页")
	}
	if len(cat.Objects) > 0 {
		key := cat.Objects[0].Key
		add("queryObjectSet", "objectSet", "对象集查询", "/objectSets/query", fmt.Sprintf("queryObjectSet({entityType: %q, limit: 20})", key), fmt.Sprintf(`{"objectSet":{"entityType":%q,"limit":20}}`, key), "需要 objects:read。按 offset 和 limit 分页，统计覆盖全部命中对象。")
	}
	if len(cat.Links) > 0 {
		body := fmt.Sprintf(`{"query_type":"neighborhood","target":{"object_ids":["OBJECT_ID"],"relation_types":[%q]}}`, cat.Links[0].Key)
		add("queryGraph", "link", "关系与逐边证据", "/graph/query", "queryGraph("+body+")", body, "需要 objects:read。查询原件引用或解释需另授 evidence:read。按 relation_id 关联证据，检查 partial 与 verified。")
	}
	for _, link := range cat.Links {
		for _, name := range []string{link.Forward, link.Reverse} {
			for _, obj := range cat.Objects {
				if peers, _ := link.Peers(obj.Key, name); len(peers) > 0 {
					add(obj.Key+"__"+name, "link", link.Name, "/objects/"+obj.Key+"/{primaryKey}/links/"+name, fmt.Sprintf("traverseLink(%q, primaryKey, %q)", obj.Key, name), "", strings.Join(peers, ", "))
				}
			}
		}
	}
	for _, item := range cat.Interfaces {
		add(item.Key, "interface", item.Name, "/metadata", "metadata()", "", strings.Join(item.Implementations, ", "))
	}
	for _, fn := range cat.Functions {
		add(fn.API, "function", fn.Name, "/queries/"+fn.API+"/execute", fmt.Sprintf("executeQuery(%q, parameters)", fn.API), `{"parameters":{}}`, fn.Version)
	}
	for _, rule := range cat.Rules {
		add(rule.ID, "rule", rule.Name, "/rules/"+rule.ID+"/evaluate", fmt.Sprintf("evaluateRule(%q, parameters)", rule.ID), `{"parameters":{}}`, rule.Version)
	}
	for _, action := range cat.Actions {
		add(action.ID, "action", action.Name, "/actions/"+action.ID+"/apply", fmt.Sprintf("applyAction(%q, { mode: 'VALIDATE_ONLY', target: { primaryKey }, parameters })", action.ID), `{"mode":"VALIDATE_ONLY","target":{"primaryKey":"{primaryKey}"},"parameters":{}}`, "提交需 actions:execute 权限与 Idempotency-Key，202 表示待审批")
	}
	return docs
}

var template = regexp.MustCompile(`\{(\w+)\}`)

func OpenAPI(resolved *osdk.ResolvedApplication) map[string]any {
	app := resolved.App
	paths := map[string]any{}
	add := func(method, path, title string) {
		params := []any{}
		for _, match := range template.FindAllStringSubmatch(path, -1) {
			params = append(params, map[string]any{"name": match[1], "in": "path", "required": true, "schema": map[string]string{"type": "string"}})
		}
		responses := map[string]any{"200": map[string]string{"description": "OK"}, "default": map[string]string{"description": "OSDK error"}}
		operation := map[string]any{"summary": title, "responses": responses}
		if method == "POST" {
			operation["requestBody"] = map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": map[string]string{"type": "object"}}}}
		}
		if strings.HasSuffix(path, "/apply") {
			params = append(params, map[string]any{"name": "Idempotency-Key", "in": "header", "schema": map[string]string{"type": "string"}})
			responses["202"] = map[string]string{"description": "PENDING_APPROVAL"}
		}
		if strings.Contains(path, "/objects/") && !strings.HasSuffix(path, "{primaryKey}") {
			params = append(params, map[string]any{"name": "pageSize", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "default": 25}}, map[string]any{"name": "pageToken", "in": "query", "schema": map[string]string{"type": "string"}})
		}
		operation["parameters"] = params
		paths[path] = map[string]any{strings.ToLower(method): operation}
	}
	add("GET", base(app)+"/metadata", "应用元数据")
	for _, op := range Docs(resolved).Operations {
		if op.Category != "interface" {
			add(op.Method, op.Path, op.Title)
		}
		if op.Category == "object" {
			add("GET", op.Path+"/{primaryKey}", op.Title)
		}
	}
	if len(app.Actions) > 0 {
		add("GET", base(app)+"/actions/requests/{idempotencyKey}", "查询审批状态")
	}
	return map[string]any{"openapi": "3.1.0", "info": map[string]string{"title": app.Package, "version": resolved.Catalog.Version}, "paths": paths, "security": []any{map[string]any{"bearerAuth": []string{}}}, "components": map[string]any{"securitySchemes": map[string]any{"bearerAuth": map[string]string{"type": "http", "scheme": "bearer"}}}, "x-contract-hash": app.Hash}
}
