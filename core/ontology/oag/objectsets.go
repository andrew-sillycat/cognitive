package oag

import (
	"cmp"
	"slices"
	"strings"

	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlutil"
)

// ObjectSets binds the caller's tenant to active instances of the current model.
// External features must go through the federated plan, never through raw props.
func ObjectSets(db *sqlutil.DB, tenant string, m *schema.OntologyModel) query.Executor {
	catalog := query.Catalog{}
	if m != nil {
		for key, def := range m.EntityTypes {
			t := query.Type{Label: cmp.Or(def.Alias, key), Fields: map[string]string{}, Links: []query.Traversal{}}
			for k, p := range def.Properties {
				if !query.FieldKey.MatchString(k) || p.Scope == "type" || p.Carrier == "ref" || p.BindingRef != "" || p.StructRef != "" {
					continue
				}
				switch strings.ToLower(p.Type) {
				case "int", "int64", "integer", "long", "float", "double", "number", "money_fen", "rate_bps":
					t.Fields[k] = "number"
				case "boolean", "bool":
					t.Fields[k] = "boolean"
				case "string", "text", "enum", "timestamp", "date", "datetime", "uuid", "id", "":
					t.Fields[k] = "string"
				}
			}
			catalog[key] = t
		}
		for _, rel := range m.Relations {
			for _, a := range append(slices.Clone(rel.SourceTypes), rel.SourceEntity) {
				for _, b := range append(slices.Clone(rel.TargetTypes), rel.TargetEntity) {
					x, ok := catalog[a]
					if !ok || rel.Type == "" {
						continue
					}
					if _, ok := catalog[b]; !ok {
						continue
					}
					x.Links = append(x.Links, query.Traversal{RelationType: rel.Type, Direction: "outgoing", TargetType: b})
					catalog[a] = x
					y := catalog[b]
					y.Links = append(y.Links, query.Traversal{RelationType: rel.Type, Direction: "incoming", TargetType: a})
					catalog[b] = y
				}
			}
		}
	}
	return query.Executor{DB: db, Tenant: tenant, Catalog: catalog}
}
