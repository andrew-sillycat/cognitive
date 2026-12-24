package osdk

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"maps"
	"regexp"
	"slices"
	"strings"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Property struct {
	Key      string `json:"key,omitempty"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Struct   string `json:"structRef,omitempty"`
	TermRef  string `json:"termRef,omitempty"`
}
type Object struct {
	Key        string     `json:"key"`
	Name       string     `json:"name"`
	PrimaryKey string     `json:"primaryKey"`
	Properties []Property `json:"properties"`
}
type Link struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Sources     []string `json:"sourceTypes"`
	Targets     []string `json:"targetTypes"`
	Cardinality string   `json:"cardinality"`
	Forward     string   `json:"forwardApi"`
	Reverse     string   `json:"reverseApi"`
}

func (link Link) Peers(start, name string) ([]string, bool) {
	if (name == link.Forward || name == link.Key) && slices.Contains(link.Sources, start) {
		return link.Targets, false
	}
	if name == link.Reverse && slices.Contains(link.Targets, start) {
		return link.Sources, true
	}
	return nil, false
}

type Interface struct {
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Properties      []string `json:"sharedProperties"`
	Implementations []string `json:"implementations"`
}
type Gate struct {
	ID     string `json:"ruleId"`
	Expect bool   `json:"expect"`
}
type Fact struct{ Link, Name, Peer string }
type Action struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Target     string           `json:"targetEntity"`
	Approval   bool             `json:"requiresApproval"`
	Params     []Property       `json:"parameters"`
	Gates      []Gate           `json:"ruleGates"`
	Links      []string         `json:"requiredLinks"`
	Objects    []string         `json:"requiredObjects"`
	Conditions []string         `json:"-"`
	Definition schema.ActionDef `json:"-"`
	Facts      map[string]Fact  `json:"-"`
}
type Function struct {
	Ref
	API     string     `json:"apiName"`
	Name    string     `json:"displayName"`
	Ready   bool       `json:"ready"`
	Inputs  []Property `json:"inputs"`
	Output  string     `json:"outputType"`
	Outputs []Property `json:"outputs"`
}
type Rule struct {
	ID       string                `json:"id"`
	Version  string                `json:"activeVersion"`
	Name     string                `json:"name"`
	Host     string                `json:"hostEntity,omitempty"`
	Category string                `json:"category,omitempty"`
	Inputs   []schema.LogicPortDef `json:"inputs"`
	Joined   []string              `json:"-"`
	Digest   string                `json:"-"`
}
type Catalog struct {
	Domain     string                          `json:"ontologyDomain"`
	Version    string                          `json:"modelVersion"`
	Objects    []Object                        `json:"objectTypes"`
	Links      []Link                          `json:"linkTypes"`
	Interfaces []Interface                     `json:"interfaces"`
	Actions    []Action                        `json:"actionTypes"`
	Functions  []Function                      `json:"functions"`
	Rules      []Rule                          `json:"rules"`
	Structs    map[string]schema.StructTypeDef `json:"structTypes,omitempty"`
}
type Tool struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	ReadOnly    bool   `json:"readOnly"`
	ID          string `json:"-"`
	Link        string `json:"-"`
	Permission  string `json:"-"`
}
type ResolvedApplication struct {
	App     Application
	Catalog Catalog
	Tools   []Tool
}

func Ready(def functions.Definition) bool {
	if def.BindingStatus != "ready" {
		return false
	}
	if def.Spec.Deterministic && def.Spec.Mode == "calculation" && def.Implementation.Kind == "expression" && strings.HasPrefix(def.Spec.ImplementationRef, "expr://") {
		return true
	}
	return def.Implementation.Kind == "aip_logic" && strings.HasPrefix(def.Spec.ImplementationRef, "aip-logic://") && def.Implementation.LogicGraph != nil
}
func ruleInfo(version *logicassets.Version) (Rule, error) {
	var config struct {
		Meta struct {
			Host     string   `json:"hostObject"`
			Joined   []string `json:"joinedRelations"`
			Category string   `json:"logicType"`
		} `json:"ruleLogic"`
	}
	var contract struct {
		Inputs []schema.LogicPortDef `json:"inputs"`
	}
	if err := json.Unmarshal(version.Implementation.Config, &config); err != nil {
		return Rule{}, err
	}
	if err := json.Unmarshal(version.Contract, &contract); err != nil {
		return Rule{}, err
	}
	rule := Rule{ID: version.ID, Version: version.Version, Name: version.Name, Host: config.Meta.Host, Category: config.Meta.Category, Inputs: contract.Inputs, Joined: config.Meta.Joined, Digest: Digest(encoded(version.Definition))}
	return rule, nil
}
func (store *Store) Catalog(ctx context.Context, ns string) (Catalog, error) {
	resolved, err := store.resolve(ctx, ns, Application{}, true)
	if err != nil {
		return Catalog{}, err
	}
	return resolved.Catalog, nil
}
func (store *Store) Resolve(ctx context.Context, ns string, app Application) (*ResolvedApplication, error) {
	return store.resolve(ctx, ns, app, false)
}

func (store *Store) resolve(ctx context.Context, ns string, app Application, all bool) (*ResolvedApplication, error) {
	model := store.Model.CurrentModel()
	catalog := Catalog{Domain: model.Domain, Version: model.Version, Objects: []Object{}, Links: []Link{}, Interfaces: []Interface{}, Actions: []Action{}, Functions: []Function{}, Rules: []Rule{}, Structs: map[string]schema.StructTypeDef{}}
	app.Warnings = nil
	app.ToolNames = []string{}
	app.Functions = slices.Clone(app.Functions)
	missing := []string{}
	if !all && app.Domain != model.Domain {
		missing = append(missing, "ontology:"+app.Domain)
	}
	var includeStruct func(string)
	includeStruct = func(id string) {
		if id == "" {
			return
		}
		if _, ok := catalog.Structs[id]; ok {
			return
		}
		def, ok := model.StructTypes[id]
		if !ok {
			missing = append(missing, "struct:"+id)
			return
		}
		catalog.Structs[id] = def
		for _, field := range def.Fields {
			includeStruct(field.StructRef)
		}
	}
	includeProp := func(prop Property) Property {
		includeStruct(prop.Struct)
		return prop
	}
	selected := func(keys []string, key string) bool { return all || slices.Contains(keys, key) }
	for _, key := range slices.Sorted(maps.Keys(model.EntityTypes)) {
		if !selected(app.Objects, key) {
			continue
		}
		entity := model.EntityTypes[key]
		obj := Object{Key: key, Name: cmp.Or(entity.Alias, key), PrimaryKey: "id", Properties: []Property{}}
		if len(entity.IdentityFields) > 0 {
			obj.PrimaryKey = entity.IdentityFields[0]
		}
		for _, name := range slices.Sorted(maps.Keys(entity.Properties)) {
			prop := entity.Properties[name]
			obj.Properties = append(obj.Properties, includeProp(Property{Key: name, Name: cmp.Or(prop.DisplayLabel, name), Type: prop.Type, Required: prop.Required, Struct: prop.StructRef, TermRef: prop.TermRef}))
		}
		catalog.Objects = append(catalog.Objects, obj)
	}
	impls := map[string][]string{}
	for _, def := range model.Interfaces {
		item := Interface{def.Name, cmp.Or(def.Alias, def.Name), []string{}, []string{}}
		for _, prop := range def.SharedProperties {
			item.Properties = append(item.Properties, prop.Name)
		}
		for _, impl := range def.Implementations {
			impls[def.Name] = append(impls[def.Name], impl.EntityType)
			if selected(app.Objects, impl.EntityType) {
				item.Implementations = append(item.Implementations, impl.EntityType)
			}
		}
		if selected(app.Interfaces, def.Name) {
			catalog.Interfaces = append(catalog.Interfaces, item)
		}
	}
	endpoints := func(single string, types []string) []string {
		out := []string{}
		for _, key := range append([]string{single}, types...) {
			if key == "" {
				continue
			}
			if objects, ok := impls[key]; ok {
				out = append(out, objects...)
			} else {
				out = append(out, key)
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	var links []Link
	for _, rel := range model.Relations {
		link := Link{rel.Type, cmp.Or(rel.Alias, rel.Type), endpoints(rel.SourceEntity, rel.SourceTypes), endpoints(rel.TargetEntity, rel.TargetTypes), rel.Cardinality, cmp.Or(rel.ForwardAPI, rel.Type), cmp.Or(rel.ReverseAPI, rel.Type+"_inverse")}
		links = append(links, link)
		if !selected(app.Links, link.Key) && !slices.Contains(app.Links, link.Forward) {
			continue
		}
		trim := func(keys []string) []string {
			out := []string{}
			for _, key := range keys {
				if selected(app.Objects, key) {
					out = append(out, key)
				}
			}
			if len(out) == 0 {
				missing = append(missing, link.Key+": "+strings.Join(keys, " | "))
			}
			return out
		}
		link.Sources = trim(link.Sources)
		link.Targets = trim(link.Targets)
		if all {
			link.Key = link.Forward
		}
		catalog.Links = append(catalog.Links, link)
	}
	definitions, err := store.Functions.List(ctx, ns)
	if err != nil {
		return nil, err
	}
	for _, def := range definitions {
		spec := def.Spec
		ref := Ref{spec.ID, spec.Version, def.Revision}
		if !all {
			index := slices.IndexFunc(app.Functions, func(pin Ref) bool { return pin.ID == ref.ID && pin.Version == ref.Version })
			if index < 0 {
				continue
			}
			pin := &app.Functions[index]
			if pin.Revision == 0 {
				pin.Revision = ref.Revision
			}
			if pin.Revision != ref.Revision {
				pinned, err := store.Functions.GetRevision(ctx, ns, pin.ID, pin.Version, pin.Revision)
				if errors.Is(err, sql.ErrNoRows) {
					missing = append(missing, "function:"+pin.ID)
					continue
				}
				if err != nil {
					return nil, err
				}
				def = *pinned
				spec = def.Spec
				app.Warnings = append(app.Warnings, "OSDK_CONTRACT_STALE: "+ref.ID)
				ref.Revision = pin.Revision
			}
		}
		ports := func(items []schema.FunctionPort) []Property {
			out := []Property{}
			for _, port := range items {
				out = append(out, includeProp(Property{Name: port.Name, Type: port.Type, Required: port.Required, TermRef: port.TermRef}))
			}
			return out
		}
		item := Function{Ref: ref, API: spec.ID, Name: spec.Name, Ready: Ready(def), Inputs: ports(spec.Inputs), Outputs: ports(spec.Outputs)}
		if len(item.Outputs) > 0 {
			item.Output = item.Outputs[0].Type
		}
		if !item.Ready && !all {
			missing = append(missing, "function:"+item.ID)
		}
		if !all && spec.Mode == "ontology_query" {
			for _, readScope := range spec.AllowedReads {
				if !slices.Contains(app.Objects, readScope.ObjectType) {
					missing = append(missing, "object:"+readScope.ObjectType)
				}
				for _, lk := range readScope.Links {
					hasLink := slices.Contains(app.Links, lk) || slices.ContainsFunc(catalog.Links, func(l Link) bool {
						return l.Key == lk || l.Forward == lk
					})
					if !hasLink {
						missing = append(missing, "link:"+lk)
					}
				}
			}
		}
		catalog.Functions = append(catalog.Functions, item)
	}
	pins := app.Rules
	if all {
		drafts, err := store.Rules.ListDrafts(ctx, ns)
		if err != nil {
			return nil, err
		}
		for _, draft := range drafts {
			pins = append(pins, Ref{ID: draft.ID})
		}
	}
	rules := map[string]Rule{}
	for _, pin := range pins {
		active, err := store.Rules.GetActive(ctx, ns, pin.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if all {
			if err != nil {
				continue
			}
			pin.Version = active.Version
		} else if err != nil || pin.Version != active.Version {
			app.Warnings = append(app.Warnings, "OSDK_CONTRACT_STALE: "+pin.ID+"@"+pin.Version+" → "+active.Version)
		}
		version, err := store.Rules.GetVersion(ctx, ns, pin.ID, pin.Version)
		if errors.Is(err, sql.ErrNoRows) {
			missing = append(missing, "rule:"+pin.ID)
			continue
		}
		if err != nil {
			return nil, err
		}
		if version.Implementation.Kind != "rule" {
			if !all {
				missing = append(missing, "rule:"+pin.ID)
			}
			continue
		}
		item, err := ruleInfo(version)
		if err != nil {
			return nil, err
		}
		rules[item.ID] = item
		catalog.Rules = append(catalog.Rules, item)
	}
	for _, def := range model.Actions {
		if !selected(app.Actions, def.ID) {
			continue
		}
		action, issues := resolveAction(model, def, links, rules)
		missing = append(missing, issues...)
		catalog.Actions = append(catalog.Actions, action)
	}
	resolved := &ResolvedApplication{App: app, Catalog: catalog, Tools: []Tool{}}
	if all {
		return resolved, nil
	}
	missing = append(missing, resolved.validate()...)
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, &Error{Status: 422, Code: "OSDK_CLOSURE_INVALID", Message: "授权范围缺少依赖或存在命名冲突", Missing: slices.Compact(missing)}
	}
	contracts := []any{catalog}
	for _, obj := range catalog.Objects {
		entity := model.EntityTypes[obj.Key]
		contracts = append(contracts, entity.IdentityFields, entity.Properties)
	}
	for _, def := range model.Interfaces {
		if selected(app.Interfaces, def.Name) {
			contracts = append(contracts, def.SharedProperties)
			for _, impl := range def.Implementations {
				if selected(app.Objects, impl.EntityType) {
					contracts = append(contracts, impl)
				}
			}
		}
	}
	for _, action := range catalog.Actions {
		contracts = append(contracts, action.Definition, action.Facts)
	}
	for _, rule := range catalog.Rules {
		contracts = append(contracts, rule.Digest)
	}
	resolved.App.Hash = "sha256:" + Digest(encoded(contracts))
	return resolved, nil
}

var gatePattern = regexp.MustCompile(`^(!)?\s*([A-Za-z_][A-Za-z_0-9]*)\s*(?:==\s*(true|false))?$`)

func resolveAction(model *schema.OntologyModel, def schema.ActionDef, links []Link, rules map[string]Rule) (Action, []string) {
	action := Action{ID: def.ID, Name: cmp.Or(def.Alias, def.Name, def.ID), Target: def.TargetEntity, Approval: def.Governance.RequiresApproval || model.Governance != nil && model.Governance.RiskTier == schema.RiskTierHighRiskDecision, Definition: def, Params: []Property{}, Gates: []Gate{}, Links: []string{}, Objects: []string{def.TargetEntity}, Facts: map[string]Fact{}}
	for _, param := range def.Parameters {
		action.Params = append(action.Params, Property{Name: param.Name, Type: param.Type, Required: param.Required})
	}
	applied := map[string]bool{}
	for _, ref := range def.AppliedLogics {
		applied[ref.LogicID] = true
	}
	for _, text := range def.Preconditions {
		match := gatePattern.FindStringSubmatch(strings.TrimSpace(text))
		if match != nil && (strings.HasPrefix(match[2], "RULE_") || rules[match[2]].ID != "" || applied[match[2]]) && !(match[1] != "" && match[3] != "") {
			action.Gates = append(action.Gates, Gate{match[2], match[1] == "" && match[3] != "false"})
			delete(applied, match[2])
		} else {
			action.Conditions = append(action.Conditions, text)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(applied)) {
		action.Gates = append(action.Gates, Gate{id, true})
	}
	var issues []string
	for _, gate := range action.Gates {
		rule, ok := rules[gate.ID]
		if !ok {
			issues = append(issues, "rule:"+gate.ID)
			continue
		}
		for _, input := range rule.Inputs {
			if _, local := model.EntityTypes[action.Target].Properties[input.Name]; local {
				continue
			}
			var candidates []Fact
			for _, link := range links {
				if len(rule.Joined) > 0 && !slices.Contains(rule.Joined, link.Key) && !slices.Contains(rule.Joined, link.Forward) {
					continue
				}
				for _, name := range []string{link.Forward, link.Reverse} {
					peers, _ := link.Peers(action.Target, name)
					for _, peer := range peers {
						if rule.Host != "" && rule.Host != action.Target && peer != rule.Host {
							continue
						}
						if _, found := model.EntityTypes[peer].Properties[input.Name]; found {
							candidates = append(candidates, Fact{link.Key, name, peer})
						}
					}
				}
			}
			if len(candidates) != 1 {
				issues = append(issues, gate.ID+":"+input.Name)
				continue
			}
			fact := candidates[0]
			action.Facts[gate.ID+":"+input.Name] = fact
			if !slices.Contains(action.Objects, fact.Peer) {
				action.Objects = append(action.Objects, fact.Peer)
			}
			if !slices.Contains(action.Links, fact.Link) {
				action.Links = append(action.Links, fact.Link)
			}
		}
	}
	return action, issues
}

// Restrict predicates and intermediate hops as well as the returned columns.
func (s *Store) ObjectSetReader(tenant string, app *ResolvedApplication) query.Executor {
	return s.scopedReader(tenant, app, s.Model.CurrentModel())
}

// LinkReader uses the same model revision for application grants and graph
// visibility. A publication during the request cannot mix two catalogs.
func (s *Store) LinkReader(tenant string, app *ResolvedApplication) (query.Executor, error) {
	model := s.Model.CurrentModel()
	if model == nil || app == nil || model.Domain != app.Catalog.Domain || model.Version != app.Catalog.Version {
		return query.Executor{}, Stale
	}
	reader := s.scopedReader(tenant, app, model)
	reader.Catalog = oag.GraphCatalog(model, tenant, reader.Catalog)
	return reader, nil
}

func (s *Store) scopedReader(tenant string, app *ResolvedApplication, model *schema.OntologyModel) query.Executor {
	reader := oag.ObjectSets(s.db, tenant, model)
	allowed := query.Catalog{}
	for _, obj := range app.Catalog.Objects {
		t, ok := reader.Catalog[obj.Key]
		if !ok || !slices.Contains(app.App.Objects, obj.Key) {
			continue
		}
		for key := range t.Fields {
			if !slices.ContainsFunc(obj.Properties, func(p Property) bool { return p.Key == key }) {
				delete(t.Fields, key)
			}
		}
		t.Links = slices.DeleteFunc(t.Links, func(h query.Traversal) bool {
			return !slices.ContainsFunc(app.Catalog.Links, func(l Link) bool { return l.Key == h.RelationType })
		})
		allowed[obj.Key] = t
	}
	reader.Catalog = allowed
	return reader
}

// QueryGraph pins the model for the full read. Apply the same application
// catalog as ObjectSet at every hop, including intermediate nodes.
func (s *Store) QueryGraph(ctx context.Context, app *ResolvedApplication, cred Credential, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	if app == nil || app.App.ID != cred.AppID || cred.Tenant == "" || !cred.Has("objects:read") || len(app.Catalog.Links) == 0 || req.WantsEvidence() && !cred.Has("evidence:read") {
		return nil, Denied
	}
	model := s.Model.CurrentModel()
	if model == nil || model.Domain != app.Catalog.Domain || model.Version != app.Catalog.Version {
		return nil, Stale
	}
	c := &req.Constraints
	if c.TenantID != "" && c.TenantID != cred.Tenant || c.PermissionScope != "" && c.PermissionScope != oag.ScopeAgentDefault {
		return nil, Denied
	}
	c.TenantID = cred.Tenant
	c.PermissionScope = oag.ScopeAgentDefault
	grant := s.scopedReader(cred.Tenant, app, model).Catalog
	reg := supabase.NewRegistryStore(s.db.Raw())
	out, err := oag.NewService(model, reg, reg).QueryApplicationGraph(ctx, grant, req)
	if err == nil && out != nil {
		out.DataScope = oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeApplication}
	}
	var problem *oag.QueryError
	if errors.As(err, &problem) {
		switch problem.Code {
		case oag.ErrPermissionDenied:
			return nil, Denied
		case oag.ErrReleaseMismatch:
			return nil, Stale
		case oag.ErrRegistryUnavailable:
			return nil, err
		default:
			return nil, Invalid(problem.Message)
		}
	}
	return out, err
}
