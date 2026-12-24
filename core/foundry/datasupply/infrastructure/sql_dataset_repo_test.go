package infrastructure

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/ports"
)

func TestSQLDatasetRepoPersistsProfileAndSupportsVersionFilters(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewSQLDatasetRepo(db)
	ctx := context.Background()
	if err := repo.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	dataset, err := domain.NewDataset("ds-contract-v1", "source-contract", "合同样例", domain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.MarkParsed(domain.Schema{Fields: []domain.DatasetField{{Name: "合同金额", Type: "number", MappedTo: "Contract.amount"}}}, 2)
	dataset.Revision = "batch-2026-09"
	dataset.Digest = "sha256:abc"
	dataset.Rows = []map[string]string{{"合同金额": "100"}}
	if err := repo.Save(ctx, dataset); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.Get(ctx, dataset.ID)
	if err != nil || loaded == nil || loaded.Revision != dataset.Revision || len(loaded.Rows) != 1 || loaded.Schema.Fields[0].MappedTo != "Contract.amount" {
		t.Fatalf("loaded dataset = %+v, err=%v", loaded, err)
	}
	items, total, err := repo.List(ctx, ports.DatasetQuery{DataSourceID: "source-contract", Status: domain.StatusParsed, Page: 1, PageSize: 10})
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != dataset.ID {
		t.Fatalf("filtered datasets = %+v total=%d err=%v", items, total, err)
	}
	dataset.Revision = "batch-2026-10"
	dataset.Digest = "sha256:def"
	if err := repo.Save(ctx, dataset); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.Get(ctx, dataset.ID)
	if err != nil || updated == nil || updated.Revision != "batch-2026-10" {
		t.Fatalf("updated dataset = %+v, err=%v", updated, err)
	}
}
