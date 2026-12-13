// Build a new disposable SQLite database from the embedded synthetic ledger only.
package main

import (
	"context"
	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlite"
	"embed"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

//go:embed *.csv
var data embed.FS

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func rows(file, header string) [][]string {
	f, err := data.Open(file)
	check(err)
	defer f.Close()
	r, err := csv.NewReader(f).ReadAll()
	check(err)
	if len(r) < 2 || strings.Join(r[0], ",") != header {
		log.Fatal(file)
	}
	return r[1:]
}
func main() {
	ctx := context.Background()
	m, err := loader.LoadYAML("ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	check(err)
	dir, err := os.MkdirTemp("", "credit-demo-")
	check(err)
	db, err := sqlite.Open(ctx, dir+"/demo.sqlite")
	check(err)
	defer db.Close()
	check(sqlite.Migrate(ctx, db))
	store := sqlite.NewRegistryStore(db)
	repo := infrastructure.NewSQLDatasetRepo(db)
	check(repo.Migrate(ctx))
	design, err := ontologydesign.New(ctx, db, "sqlite", snapshot.NewLive(m))
	check(err)
	design.WithRelationCatalog(repo)
	const tenant = "synthetic-credit"
	doc, err := design.Read(ctx, tenant)
	check(err)
	types := map[string]string{}
	for _, row := range rows("objects.csv", "id,type,name") {
		id, t, name := row[0], row[1], row[2]
		keys := m.EntityTypes[t].IdentityFields
		if id == "" || types[id] != "" || len(keys) != 1 || !strings.HasPrefix(name, "样例·") {
			log.Fatal(row)
		}
		types[id] = t
		check(store.Put(ctx, &registry.Entity{ID: id, EntityType: t, TenantID: tenant, SourceID: "objects.csv", IdentityFields: map[string]any{keys[0]: id}, Props: map[string]any{keys[0]: id, "name": name}, LifecycleState: registry.LifecycleActive}))
	}
	edges := rows("relations.csv", "relation,source,target,decision")
	matched := 0
	for _, r := range m.Relations {
		ds, err := domain.NewDataset("demo_"+r.Type, "ds_local_upload", "合成·"+r.Alias, domain.KindFile)
		check(err)
		ds.Status = domain.StatusParsed
		ds.Schema.Fields = []domain.DatasetField{{Name: "source", Type: "string"}, {Name: "target", Type: "string"}}
		for _, row := range edges {
			if row[0] != r.Type {
				continue
			}
			a, b := types[row[1]], types[row[2]]
			if a == "" || b == "" || (a != r.SourceEntity && !slices.Contains(r.SourceTypes, a)) || b != r.TargetEntity || row[3] != "synthetic-approved" {
				log.Fatal(row)
			}
			ds.Rows = append(ds.Rows, map[string]string{"source": row[1], "target": row[2]})
			matched++
		}
		ds.RowCount = len(ds.Rows)
		if ds.RowCount == 0 {
			log.Fatal(r.Type)
		}
		check(repo.Save(ctx, ds))
		doc, err = design.Change(ctx, tenant, "demo", ontologydesign.Change{Base: doc.Base, Revision: doc.Revision, Kind: "relation_source", Action: "update", Key: r.Type, Mapping: &schema.RelationMappingDef{Mode: "join_table", Dataset: ds.ID, SourceField: "source", TargetField: "target"}})
		check(err)
	}
	if matched != len(edges) || len(doc.Relations) != 12 {
		log.Fatal("unexpected model or unknown relationship")
	}
	for _, r := range doc.Relations {
		if r.SourceCheck == nil || r.SourceCheck.Status != "checked" {
			log.Fatal(r.Key)
		}
	}
	raw, err := design.Export(ctx, tenant, doc.Base, doc.Revision)
	check(err)
	check(os.WriteFile(dir+"/ontology.yaml", raw, 0600))
	for i, row := range edges {
		ref := fmt.Sprintf("relations.csv:%d", i+2)
		check(store.PutRelation(ctx, &registry.RelationInstance{ID: ref, TenantID: tenant, RelationType: row[0], FromEntityID: row[1], ToEntityID: row[2], RunID: ref, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive}))
	}
	fmt.Println(dir)
}
