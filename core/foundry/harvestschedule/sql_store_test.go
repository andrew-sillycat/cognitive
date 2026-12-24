package harvestschedule

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSQLScheduleStorePersistsRichSchedule(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	store, err := NewSQLScheduleStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	want := ScheduleItem{
		ID: "schedule-1", SrcID: "orders", SrcName: "订单库", SrcCat: "db", SrcType: "Supabase",
		Host: "orders.internal:5432", SrcStatus: "ok", TaskName: "元数据采集", TaskType: TaskTypeMetadataHarvest,
		Mode: ModeCron, Enabled: true, Cron: "0 0 2 * * ?", Incr: IncrIncremental, Cursor: "updated_at",
		Range: []string{"orders"}, Profile: true, DriftCheck: true, OnFail: OnFailRetry, RetryMax: 3,
		NextRun: "定时 0 0 2 * * ?", LastRun: "—",
	}
	if err := store.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, want.ID)
	if err != nil || got == nil {
		t.Fatalf("get = %#v, err=%v", got, err)
	}
	if got.TaskName != want.TaskName || got.Range[0] != "orders" || !got.Profile {
		t.Fatalf("persisted item = %#v", got)
	}
	want.TaskName = "画像任务"
	if err := store.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	items, err := store.List(ctx)
	if err != nil || len(items) != 1 || items[0].TaskName != "画像任务" {
		t.Fatalf("list = %#v, err=%v", items, err)
	}
	if err := store.Delete(ctx, want.ID); err != nil {
		t.Fatal(err)
	}
	deleted, err := store.Get(ctx, want.ID)
	if err != nil || deleted != nil {
		t.Fatalf("deleted item = %#v, err=%v", deleted, err)
	}
}
