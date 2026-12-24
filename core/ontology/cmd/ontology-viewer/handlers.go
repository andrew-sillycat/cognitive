package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type indexData struct {
	Model       *schema.OntologyModel
	TypeCount   int
	EntityCount int
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	snap := kernel.Current()
	entities, _ := store.Query(context.Background(), registry.EntityFilter{})
	tmpl.ExecuteTemplate(w, "index.html", indexData{
		Model:       snap.Model,
		TypeCount:   len(snap.Model.EntityTypes),
		EntityCount: len(entities),
	})
}

type typeData struct {
	Name     string
	TypeDef  schema.EntityTypeDef
	PropList []propInfo
}

type propInfo struct {
	Name       string
	Type       string
	Required   bool
	Desc       string
	Validation *schema.ValidationDef
}

func handleType(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/types/")
	snap := kernel.Current()
	td, ok := snap.Model.EntityTypes[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	var props []propInfo
	for pname, pdef := range td.Properties {
		props = append(props, propInfo{Name: pname, Type: pdef.Type, Required: pdef.Required, Desc: pdef.Description, Validation: pdef.Validation})
	}
	tmpl.ExecuteTemplate(w, "type.html", typeData{Name: name, TypeDef: td, PropList: props})
}

func handleEntities(w http.ResponseWriter, r *http.Request) {
	typeName := r.URL.Query().Get("type")
	entities, _ := store.Query(context.Background(), registry.EntityFilter{EntityType: typeName})
	tmpl.ExecuteTemplate(w, "entities.html", map[string]any{"Type": typeName, "Entities": entities})
}

func handleEntity(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/entity/")
	entity, err := store.Get(context.Background(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	provs, _ := provStore.GetByEntity(context.Background(), id)
	tmpl.ExecuteTemplate(w, "entity.html", map[string]any{"Entity": entity, "Provenances": provs})
}

type graphNode struct {
	ID, Label, Group, Shape, Title string
}
type graphEdge struct {
	From, To, Label, Color string
	Dashes                 bool
}

func handleGraph(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	snap := kernel.Current()
	competes, _ := store.Query(ctx, registry.EntityFilter{EntityType: "CompeteRelation"})
	vehicles, _ := store.Query(ctx, registry.EntityFilter{EntityType: "VehicleTrim"})
	dealers, _ := store.Query(ctx, registry.EntityFilter{EntityType: "Dealer"})
	brands, _ := store.Query(ctx, registry.EntityFilter{EntityType: "Brand"})

	var nodes []graphNode
	var edges []graphEdge

	// ===== Schema 层（元模型）=====
	for name, td := range snap.Model.EntityTypes {
		nodes = append(nodes, graphNode{
			ID: "schema:" + name, Label: name,
			Group: "schema", Shape: "box",
			Title: td.Description + " (" + strings.Join(td.IdentityFields, ",") + ")",
		})
	}
	// Schema 层关系：通过属性引用推断（brand 字段指向 Brand 类型）
	schemaRefs := map[string]string{
		"VehicleTrim:brand":            "Brand",
		"Dealer:brand":                 "Brand",
		"Campaign:brand":               "Brand",
		"CompeteRelation:source_model": "VehicleTrim",
		"CompeteRelation:target_model": "VehicleTrim",
	}
	for ref, target := range schemaRefs {
		parts := strings.SplitN(ref, ":", 2)
		edges = append(edges, graphEdge{
			From: "schema:" + parts[0], To: "schema:" + target,
			Label: parts[1], Color: "#6366f1", Dashes: true,
		})
	}

	// ===== Instance 层（实体）=====
	// Brand nodes
	for _, b := range brands {
		name := b.Props["name"].(string)
		nodes = append(nodes, graphNode{ID: "brand:" + name, Label: name, Group: "brand", Shape: "diamond", Title: "品牌"})
	}
	// Vehicle nodes
	vehicleSeen := map[string]bool{}
	for _, v := range vehicles {
		series := v.Props["model_series"].(string)
		brand := v.Props["brand"].(string)
		key := brand + series
		if vehicleSeen[key] {
			continue
		}
		vehicleSeen[key] = true
		nodes = append(nodes, graphNode{ID: "v:" + key, Label: series, Group: "vehicle", Shape: "dot", Title: brand + " " + series})
		edges = append(edges, graphEdge{From: "brand:" + brand, To: "v:" + key, Label: "生产", Color: "#93c5fd", Dashes: false})
	}
	// Dealer nodes
	for _, d := range dealers {
		code := d.Props["dealer_code"].(string)
		name := d.Props["name"].(string)
		brand := d.Props["brand"].(string)
		nodes = append(nodes, graphNode{ID: "d:" + code, Label: name, Group: "dealer", Shape: "triangle", Title: "经销商"})
		edges = append(edges, graphEdge{From: "brand:" + brand, To: "d:" + code, Label: "授权", Color: "#fcd34d", Dashes: false})
	}
	// Compete edges
	for _, c := range competes {
		src := c.Props["source_model"].(string)
		tgt := c.Props["target_model"].(string)
		ctype := c.Props["compete_type"].(string)
		color := "#f87171"
		if ctype == "间接竞品" {
			color = "#fb923c"
		} else if ctype == "潜在替代" {
			color = "#a3a3a3"
		}
		srcID, tgtID := "", ""
		for _, v := range vehicles {
			series := v.Props["model_series"].(string)
			brand := v.Props["brand"].(string)
			if strings.Contains(src, series) {
				srcID = "v:" + brand + series
			}
			if strings.Contains(tgt, series) {
				tgtID = "v:" + brand + series
			}
		}
		if srcID != "" && tgtID != "" {
			edges = append(edges, graphEdge{From: srcID, To: tgtID, Label: ctype, Color: color, Dashes: false})
		}
	}

	tmpl.ExecuteTemplate(w, "graph.html", map[string]any{
		"Nodes": nodes, "Edges": edges, "Competes": competes,
	})
}

// ===== Schema Graph: 元模型关系图 =====

type schemaNode struct {
	ID, Label, Title, Kind string
	Props                  []propInfo
}
type schemaEdge struct {
	From, To, Label, Color string
}

func handleSchemaGraph(w http.ResponseWriter, r *http.Request) {
	var nodes []schemaNode
	var edges []schemaEdge

	// §6.1 EntityType from DB
	etRows, _ := db.Query("SELECT name, COALESCE(alias,''), COALESCE(description,'') FROM entity_type_def")
	if etRows != nil {
		defer etRows.Close()
		for etRows.Next() {
			var name, alias, desc string
			etRows.Scan(&name, &alias, &desc)
			nodes = append(nodes, schemaNode{ID: "et:" + name, Label: name, Title: alias + " — " + desc, Kind: "EntityType"})
		}
	}

	// §6.2 Property from DB (grouped by entity_type)
	propRows, _ := db.Query("SELECT entity_type, COUNT(*) FROM property_def GROUP BY entity_type")
	if propRows != nil {
		defer propRows.Close()
		for propRows.Next() {
			var et string
			var cnt int
			propRows.Scan(&et, &cnt)
			nodes = append(nodes, schemaNode{ID: "prop:" + et, Label: et + " (" + fmt.Sprintf("%d", cnt) + " props)", Title: fmt.Sprintf("%s 的 %d 个属性定义", et, cnt), Kind: "Property"})
			edges = append(edges, schemaEdge{From: "et:" + et, To: "prop:" + et, Label: "has", Color: "#7c3aed"})
		}
	}

	// §6.2 relational properties → edges
	relPropRows, _ := db.Query("SELECT entity_type, name, relates_to FROM property_def WHERE semantic_kind='relational' AND relates_to IS NOT NULL")
	if relPropRows != nil {
		defer relPropRows.Close()
		for relPropRows.Next() {
			var et, pname, relTo string
			relPropRows.Scan(&et, &pname, &relTo)
			edges = append(edges, schemaEdge{From: "prop:" + et, To: "et:" + relTo, Label: pname, Color: "#7c3aed"})
		}
	}

	// §6.3 Relation from DB
	relRows, _ := db.Query("SELECT type, COALESCE(alias,''), source_entity, target_entity, cardinality FROM relation_type_def")
	if relRows != nil {
		defer relRows.Close()
		for relRows.Next() {
			var rtype, alias, src, tgt, card string
			relRows.Scan(&rtype, &alias, &src, &tgt, &card)
			nodes = append(nodes, schemaNode{ID: "rel:" + rtype, Label: rtype, Title: alias + " (" + card + ")", Kind: "Relation"})
			edges = append(edges, schemaEdge{From: "et:" + src, To: "rel:" + rtype, Label: "from", Color: "#10b981"})
			edges = append(edges, schemaEdge{From: "rel:" + rtype, To: "et:" + tgt, Label: "to", Color: "#10b981"})
		}
	}

	// §6.4 Rule from DB
	ruleRows, _ := db.Query("SELECT id, name, rule_type, execution_mode, applies_to FROM rule_def")
	if ruleRows != nil {
		defer ruleRows.Close()
		for ruleRows.Next() {
			var id, name, rtype, mode, applies string
			ruleRows.Scan(&id, &name, &rtype, &mode, &applies)
			nodes = append(nodes, schemaNode{ID: "rule:" + id, Label: name, Title: rtype + " / " + mode, Kind: "Rule"})
			edges = append(edges, schemaEdge{From: "rule:" + id, To: "et:" + applies, Label: "constrains", Color: "#f97316"})
		}
	}

	// §6.7 Action from DB
	actionRows, _ := db.Query("SELECT id, COALESCE(alias,name), COALESCE(description,''), target_entity FROM action_def")
	if actionRows != nil {
		defer actionRows.Close()
		for actionRows.Next() {
			var id, alias, desc, target string
			actionRows.Scan(&id, &alias, &desc, &target)
			nodes = append(nodes, schemaNode{ID: "action:" + id, Label: alias, Title: desc, Kind: "Action"})
			edges = append(edges, schemaEdge{From: "action:" + id, To: "et:" + target, Label: "targets", Color: "#8b5cf6"})
		}
	}

	// §6.8 EventType from DB
	evtRows, _ := db.Query("SELECT name, COALESCE(alias,''), category, COALESCE(related_entities,'[]') FROM event_type_def")
	if evtRows != nil {
		defer evtRows.Close()
		for evtRows.Next() {
			var name, alias, cat string
			var relJSON []byte
			evtRows.Scan(&name, &alias, &cat, &relJSON)
			nodes = append(nodes, schemaNode{ID: "evt:" + name, Label: name, Title: alias + " (" + cat + ")", Kind: "Event"})
			var rels []struct {
				Role       string `json:"role"`
				EntityType string `json:"entity_type"`
			}
			json.Unmarshal(relJSON, &rels)
			for _, re := range rels {
				edges = append(edges, schemaEdge{From: "evt:" + name, To: "et:" + re.EntityType, Label: re.Role, Color: "#ef4444"})
			}
		}
	}

	// §6.9 Interface from DB
	ifaceRows, _ := db.Query("SELECT i.name, COALESCE(i.alias,''), COALESCE(i.description,''), COALESCE(im.entity_type,'') FROM interface_def i LEFT JOIN interface_implementation im ON i.name=im.interface_name")
	if ifaceRows != nil {
		defer ifaceRows.Close()
		seen := map[string]bool{}
		for ifaceRows.Next() {
			var name, alias, desc, implET string
			ifaceRows.Scan(&name, &alias, &desc, &implET)
			if !seen[name] {
				nodes = append(nodes, schemaNode{ID: "iface:" + name, Label: name, Title: alias + " — " + desc, Kind: "Interface"})
				seen[name] = true
			}
			if implET != "" {
				edges = append(edges, schemaEdge{From: "et:" + implET, To: "iface:" + name, Label: "implements", Color: "#14b8a6"})
			}
		}
	}

	// §6.5 Provenance (structural, always present)
	nodes = append(nodes, schemaNode{ID: "prov:schema", Label: "Provenance", Title: "Origin → Derivation → Mutation", Kind: "Provenance"})

	// 版本信息
	var versions []map[string]string
	rows, err := db.Query("SELECT version, domain, ontology_hash, COALESCE(compatible_from,''), loaded_at FROM schema_version ORDER BY loaded_at")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var v, d, h, cf, t string
			rows.Scan(&v, &d, &h, &cf, &t)
			versions = append(versions, map[string]string{"version": v, "domain": d, "hash": h, "compatible_from": cf, "loaded_at": t})
		}
	}

	tmpl.ExecuteTemplate(w, "schema_graph.html", map[string]any{
		"Nodes": nodes, "Edges": edges, "Versions": versions,
	})
}

// ===== Provenance: 溯源追踪 =====

func handleProvenance(w http.ResponseWriter, r *http.Request) {
	entityID := strings.TrimPrefix(r.URL.Path, "/provenance/")
	entity, err := store.Get(context.Background(), entityID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	ctx := r.Context()
	// 获取所有溯源记录
	provs, _ := provStore.GetByEntity(ctx, entityID)

	// 获取关联的 source_registry 信息
	var sources []map[string]string
	for _, p := range provs {
		if p.Origin.SourceID != "" {
			row := sqlutil.QueryRowPostgres(ctx, db, "SELECT id,name,COALESCE(url,''),source_type,trust_level FROM source_registry WHERE id=?", p.Origin.SourceID)
			var id, name, url, stype, trust string
			if row.Scan(&id, &name, &url, &stype, &trust) == nil {
				sources = append(sources, map[string]string{"id": id, "name": name, "url": url, "type": stype, "trust": trust})
			}
		}
	}

	// 获取 mutations
	var mutations []map[string]string
	for _, p := range provs {
		rows, err := sqlutil.QueryPostgres(ctx, db, "SELECT mutation_type,actor,COALESCE(reason,''),mutated_at::text FROM provenance_mutation WHERE provenance_id=? ORDER BY mutated_at", p.ID)
		if err == nil {
			for rows.Next() {
				var mt, actor, reason, t string
				if rows.Scan(&mt, &actor, &reason, &t) == nil {
					mutations = append(mutations, map[string]string{"type": mt, "actor": actor, "reason": reason, "time": t, "property": p.PropertyName})
				}
			}
			rows.Close()
		}
	}

	// 获取关系
	var relations []map[string]string
	rows, err := sqlutil.QueryPostgres(ctx, db, "SELECT relation_type, to_entity_id, COALESCE(run_id,'explicit'), confidence FROM entity_relation WHERE from_entity_id=?", entityID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var rt, toID, dm string
			var conf float64
			if rows.Scan(&rt, &toID, &dm, &conf) == nil {
				relations = append(relations, map[string]string{"type": rt, "to": toID, "mode": dm, "confidence": fmt.Sprintf("%.2f", conf)})
			}
		}
	}

	tmpl.ExecuteTemplate(w, "provenance.html", map[string]any{
		"Entity": entity, "Provenances": provs, "Sources": sources,
		"Mutations": mutations, "Relations": relations,
	})
}
