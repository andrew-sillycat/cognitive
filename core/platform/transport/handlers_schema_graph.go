package transport

import (
	"dintal.io/harvest/foundry/groups"
	"net/http"
	"slices"
	"sort"
)

// Schema Graph projects definitions from the active snapshot. It never queries
// instance storage or infers business links from Group memberships.
type schemaGraphNode struct {
	ID            string   `json:"id"`
	Label         string   `json:"label"`
	Description   string   `json:"description"`
	PropertyCount int      `json:"property_count"`
	PropertyTypes []string `json:"property_types"`
	ValueTypes    []string `json:"value_types,omitempty"`
	Interfaces    []string `json:"interfaces,omitempty"`
	GroupIDs      []string `json:"group_ids"`
}
type schemaGraphEdge struct {
	ID          string `json:"id"`
	Source      string `json:"source"`
	Target      string `json:"target"`
	Label       string `json:"label"`
	Cardinality string `json:"cardinality"`
}

func (s *server) handleSchemaGraph(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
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
	registry := []groups.Group{}
	if s.deps.Groups != nil {
		var err error
		registry, err = s.deps.Groups.List(r.Context(), ns)
		if err != nil {
			groupError(w, err)
			return
		}
	}
	nodes := []schemaGraphNode{}
	edges := []schemaGraphEdge{}
	unresolved := 0
	entityInterfaces := map[string][]string{}
	for _, iface := range m.Interfaces {
		for _, impl := range iface.Implementations {
			if !slices.Contains(entityInterfaces[impl.EntityType], iface.Name) {
				entityInterfaces[impl.EntityType] = append(entityInterfaces[impl.EntityType], iface.Name)
			}
		}
	}
	for id, def := range m.EntityTypes {
		types := map[string]bool{}
		vtypes := map[string]bool{}
		for _, p := range def.Properties {
			types[p.Type] = true
			if p.ValueTypeRef != "" {
				ref := p.ValueTypeRef
				if p.ValueTypeVersion != "" {
					ref += "@" + p.ValueTypeVersion
				}
				vtypes[ref] = true
			}
		}
		for _, p := range def.Features {
			types[p.Type] = true
			if p.ValueTypeRef != "" {
				ref := p.ValueTypeRef
				if p.ValueTypeVersion != "" {
					ref += "@" + p.ValueTypeVersion
				}
				vtypes[ref] = true
			}
		}
		n := schemaGraphNode{ID: id, Label: def.Alias, Description: def.Description, PropertyCount: len(def.Properties) + len(def.Features), PropertyTypes: []string{}, GroupIDs: []string{}}
		for typ := range types {
			n.PropertyTypes = append(n.PropertyTypes, typ)
		}
		sort.Strings(n.PropertyTypes)
		for vt := range vtypes {
			n.ValueTypes = append(n.ValueTypes, vt)
		}
		sort.Strings(n.ValueTypes)
		if ifaces := entityInterfaces[id]; len(ifaces) > 0 {
			n.Interfaces = append([]string{}, ifaces...)
			sort.Strings(n.Interfaces)
		}
		for _, g := range registry {
			if groups.Matches([]groups.Group{g}, []string{g.ID}, groups.AssetRef{Kind: "object_type", ID: id, Version: m.Version}) {
				n.GroupIDs = append(n.GroupIDs, g.ID)
			}
		}
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	for _, rel := range m.Relations {
		_, sourceOK := m.EntityTypes[rel.SourceEntity]
		_, targetOK := m.EntityTypes[rel.TargetEntity]
		if !sourceOK || !targetOK {
			unresolved++
			continue
		}
		label := rel.Alias
		if label == "" {
			label = rel.Type
		}
		edges = append(edges, schemaGraphEdge{ID: rel.Type, Source: rel.SourceEntity, Target: rel.TargetEntity, Label: label, Cardinality: rel.Cardinality})
	}
	sort.Slice(edges, func(i, j int) bool {
		a, b := edges[i], edges[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		return a.Target < b.Target
	})
	gs := []map[string]string{}
	for _, g := range registry {
		gs = append(gs, map[string]string{"id": g.ID, "name": g.Name})
	}
	writeJSON(w, map[string]any{"version": m.Version, "nodes": nodes, "edges": edges, "groups": gs, "unresolved_links": unresolved, "binding_note": "Property Types reflect declared schema types; bound Value Types and Interfaces are projected on each node."})
}
