package transport

import (
	"net/http"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type objectCapability struct {
	ID              string                            `json:"id"`
	Name            string                            `json:"name"`
	Version         string                            `json:"version"`
	Status          string                            `json:"status"`
	Source          string                            `json:"source"`
	Reasons         []string                          `json:"reasons"`
	Properties      []string                          `json:"properties,omitempty"`
	Links           []string                          `json:"links,omitempty"`
	Transitions     []schema.ActionStateTransitionDef `json:"transitions,omitempty"`
	OntologyVersion string                            `json:"ontology_version,omitempty"`
}

func objectReference(ref, object string) bool {
	return ref == object || strings.HasPrefix(ref, object+".")
}

func (s *server) handleObjectCapabilities(w http.ResponseWriter, r *http.Request, object string) {
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}
	if s.deps.Snapshot == nil || s.deps.Snapshot.CurrentModel() == nil {
		http.Error(w, "ontology snapshot unavailable", 503)
		return
	}
	m := s.deps.Snapshot.CurrentModel()
	if requested := r.URL.Query().Get("ontology_version"); requested != "" && requested != m.Version {
		http.Error(w, "Requested ontology version is not active; historical capability lookup unavailable", 409)
		return
	}
	et, ok := m.EntityTypes[object]
	if !ok {
		http.Error(w, "Object Type not found", 404)
		return
	}
	actions, queries, logics := []objectCapability{}, []objectCapability{}, []objectCapability{}
	actionIDs := map[string]bool{}
	for _, a := range m.Actions {
		reasons := a.ChangeReferences(object)
		transitions := []schema.ActionStateTransitionDef{}
		for _, t := range a.StateTransitions {
			if t.ObjectType == object && t.Property != "" && t.From != "" && t.To != "" {
				transitions = append(transitions, t)
			}
		}
		if len(reasons) == 0 {
			continue
		}
		name := a.Alias
		if name == "" {
			name = a.Name
		}
		if name == "" {
			name = a.ID
		}
		actions = append(actions, objectCapability{ID: a.ID, Name: name, Version: a.Version, Status: a.Status, Source: "ontology_snapshot", Reasons: reasons, Transitions: transitions})
		actionIDs[a.ID] = true
	}
	for _, l := range m.Logic {
		reasons := []string{}
		if l.AppliesTo == object {
			reasons = append(reasons, "applies_to")
		}
		for _, ref := range l.Reads {
			if objectReference(ref, object) {
				reasons = append(reasons, "reads: "+ref)
			}
		}
		for _, ref := range l.Writes {
			if objectReference(ref, object) {
				reasons = append(reasons, "writes: "+ref)
			}
		}
		for _, ref := range l.Governs {
			if actionIDs[ref] {
				reasons = append(reasons, "governs: "+ref)
			}
		}
		for _, a := range m.Actions {
			if actionIDs[a.ID] {
				for _, ref := range a.AppliedLogics {
					if ref.LogicID == l.ID {
						reasons = append(reasons, "applied_logics: "+a.ID)
					}
				}
			}
		}
		if len(reasons) > 0 {
			name := l.Name
			if name == "" {
				name = l.ID
			}
			logics = append(logics, objectCapability{ID: l.ID, Name: name, Version: l.Version, Status: l.Status, Source: "ontology_snapshot", Reasons: reasons})
		}
	}
	addQuery := func(f schema.FunctionSpec, source string) {
		if !functions.ReadsObject(f, object) {
			return
		}
		q := objectCapability{ID: f.ID, Name: f.Name, Version: f.Version, Status: f.Status, Source: source, Reasons: []string{"allowed_reads.object_type"}, OntologyVersion: f.OntologyVersion}
		for _, read := range f.AllowedReads {
			if read.ObjectType == object {
				q.Properties = append(q.Properties, read.Properties...)
				q.Links = append(q.Links, read.Links...)
			}
		}
		queries = append(queries, q)
	}
	for _, f := range m.Functions {
		addQuery(f, "ontology_snapshot")
	}
	registryAvailable := s.deps.Functions != nil
	if registryAvailable {
		definitions, err := s.deps.Functions.List(r.Context(), ns)
		if err != nil {
			functionError(w, err)
			return
		}
		for _, d := range definitions {
			addQuery(d.Spec, "function_registry")
		}
	}
	for _, rows := range [][]objectCapability{actions, queries, logics} {
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if a.ID != b.ID {
				return a.ID < b.ID
			}
			if a.Version != b.Version {
				return a.Version < b.Version
			}
			return a.Source < b.Source
		})
	}
	relations := []map[string]string{}
	for _, rel := range m.Relations {
		if rel.SourceEntity == object || rel.TargetEntity == object {
			relations = append(relations, map[string]string{"id": rel.Type, "name": rel.Alias, "source": rel.SourceEntity, "target": rel.TargetEntity, "cardinality": rel.Cardinality})
		}
	}
	properties := map[string]map[string]string{}
	for id, p := range et.Properties {
		properties[id] = map[string]string{"type": p.Type, "description": p.Description}
	}
	for id, p := range et.Features {
		properties[id] = map[string]string{"type": p.Type, "description": p.Description}
	}
	writeJSON(w, map[string]any{"schema": map[string]any{"name": et.Alias, "description": et.Description, "domain": et.CognitiveDomain, "identity_fields": et.IdentityFields, "properties": properties}, "object_type": object, "ontology_version": m.Version, "states": et.States.Values, "relations": relations, "actions": actions, "queries": queries, "logics": logics, "coverage": map[string]any{"function_registry_available": registryAvailable, "basis": "declared_contracts", "complete": false, "note": "当前本体快照 + 当前 Scope 的 Function 注册库；不包含未声明调用、实例权限或实际运行访问记录。"}})
}
