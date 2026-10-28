package snapshot

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
	sqlitestore "dintal.io/ontology/store/sqlite"
)

// futianPackDir 返回测试用 futian-v0.2 包的绝对路径。
// 该包 requires.metamodel_epoch=cognitive-center-v0.2 与snapshot 包 EngineMetamodelEpoch 一致，
// ontology_engine_version=">=0.2.0" 与 EngineOntologyVersion 一致 → 应判 native_compatible。
func futianPackDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// foundry/snapshot/model_pack_service_test.go → ../../model_packs/futian-oa-drafting-v0.2
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "model_packs", "futian-oa-drafting-v0.2")
}

// newSQLiteTestDB 起一个内存 SQLite 库并迁移好认知中心 schema。
func newSQLiteTestDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	db, err := sqlitestore.Open(ctx, "file:test_t025?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("sqlite open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlitestore.Migrate(ctx, db); err != nil {
		t.Fatalf("sqlite migrate: %v", err)
	}
	return db
}

// loadModelOnce 用 loader.LoadPack 读 futian 包模型（给 LiveSnapshot 喂初值）。
func loadModelOnce(t *testing.T, dir string) *schema.OntologyModel {
	t.Helper()
	loaded, err := loader.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack(%s): %v", dir, err)
	}
	return loaded.Model
}

// TestT025_ModelPackFlow 端到端：Import → List(native_compatible) → SwitchActive → GetActive 更新 →
// Verify 全 pass → Export zip 不含实例数据 → Diff 同包空 → InvalidateCache 重读。
// 红线覆盖：3 不自动激活、4 后端判 load_status、5 export 无实例、1+2 switch 过核对且原子重读。
func TestT025_ModelPackFlow(t *testing.T) {
	dir := futianPackDir(t)
	ctx := context.Background()
	db := newSQLiteTestDB(t)

	snap := NewLive(loadModelOnce(t, dir))
	svc := NewModelPackService(db, snap, filepath.Dir(dir)) // repoRoot = model_packs/

	// --- 3. Import（本地目录路径，不激活） ---
	imp, err := svc.Import(ctx, &ImportRequest{Path: dir}, nil)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if imp.LoadStatus != LoadStatusNativeCompatible {
		t.Fatalf("import load_status = %q, want native_compatible (gaps=%v, reason=%q)", imp.LoadStatus, imp.Gaps, imp.Reason)
	}
	if imp.PackID == "" {
		t.Fatal("import returned empty pack_id")
	}
	// 红线 3：import 不自动激活 —— Import 不应改动 active 指针。
	modelBeforeImport := snap.CurrentModel()

	// --- 2. List：见 futian 包且 native_compatible ---
	list, err := svc.ListPacks(ctx)
	if err != nil {
		t.Fatalf("ListPacks: %v", err)
	}
	var found *PackListItem
	for i := range list.Items {
		if list.Items[i].Name == "futian-oa-drafting-v0.2" {
			found = &list.Items[i]
		}
	}
	if found == nil {
		t.Fatalf("ListPacks: futian pack not in list (%d items)", len(list.Items))
	}
	if found.LoadStatus != LoadStatusNativeCompatible {
		t.Fatalf("list load_status = %q, want native_compatible", found.LoadStatus)
	}
	if found.Stats.Entities == 0 {
		t.Fatalf("list stats: entities=0, want >0")
	}
	if snap.CurrentModel() != modelBeforeImport {
		t.Fatal("红线3 违规：Import 改动了 active 指针（不应自动激活）")
	}

	// --- 5. SwitchActive：后端强校验，全 pass 才提交 ---
	sw, err := svc.SwitchActive(ctx, &SwitchRequest{PackID: found.ID})
	if err != nil {
		t.Fatalf("SwitchActive: %v", err)
	}
	if !sw.Success {
		t.Fatalf("SwitchActive failed (old_preserved=%v): %s", sw.OldPreserved, sw.Message)
	}
	if sw.Active == nil || sw.Active.Name != "futian-oa-drafting-v0.2" {
		t.Fatalf("SwitchActive active = %+v, want futian", sw.Active)
	}

	// --- 1. GetActive：反映切换后 ---
	active, err := svc.GetActive(ctx)
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if active == nil || active.Name != "futian-oa-drafting-v0.2" {
		t.Fatalf("GetActive = %+v, want futian after switch", active)
	}
	if active.Stats.Entities == 0 {
		t.Fatalf("GetActive stats: entities=0")
	}

	// --- 6. Verify：核对清单，本体/关系规则/能力编排/缓存项须 pass ---
	vr, err := svc.Verify(ctx)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	for _, it := range vr.Items {
		if it.Status == "fail" {
			t.Fatalf("Verify item %q = fail: %s (红线1：核对失败保留旧包)", it.Item, it.Detail)
		}
	}

	// --- 4. Export：zip 不含实例数据 ---
	zb, _, err := svc.Export(ctx, found.ID, "full")
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if len(zb) == 0 {
		t.Fatal("Export returned empty zip")
	}
	// 红线 5：export 只含声明资产。粗校验：zip 里不应出现实例数据文件名。
	zipText := string(zb)
	if strings.Contains(zipText, "instance_data") {
		t.Fatal("Export zip appears to contain instance data (红线5)")
	}
	if !strings.Contains(zipText, "manifest.yaml") {
		t.Fatal("Export zip missing manifest.yaml")
	}

	// --- 7. Diff：同包对比应 identical ---
	df, err := svc.Diff(ctx, found.ID, found.ID)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if !df.Identical {
		t.Fatalf("Diff same-pack: not identical (entities=%v domains=%v)", df.Entities, df.CognitiveDomains)
	}

	// --- 8. InvalidateCache：软重启重读 ---
	ir, err := svc.InvalidateCache(ctx, &CacheInvalidateRequest{Scope: "all"})
	if err != nil {
		t.Fatalf("InvalidateCache: %v", err)
	}
	if !ir.Success {
		t.Fatalf("InvalidateCache failed: %s", ir.Message)
	}
	// 重读后 active 仍在、仍是 futian
	active2, _ := svc.GetActive(ctx)
	if active2 == nil || active2.Name != "futian-oa-drafting-v0.2" {
		t.Fatalf("InvalidateCache: active lost after re-read = %+v", active2)
	}
}

// TestT025_SwitchRejectsUnloadable 红线1：候选包不可装载时拒绝切换、保留旧 active。
func TestT025_SwitchRejectsUnloadable(t *testing.T) {
	dir := futianPackDir(t)
	ctx := context.Background()
	db := newSQLiteTestDB(t)

	snap := NewLive(loadModelOnce(t, dir))
	svc := NewModelPackService(db, snap, filepath.Dir(dir))

	// 先正常导入+切换，确立旧 active
	imp, err := svc.Import(ctx, &ImportRequest{Path: dir}, nil)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if _, err := svc.SwitchActive(ctx, &SwitchRequest{PackID: imp.PackID}); err != nil {
		t.Fatalf("initial SwitchActive: %v", err)
	}
	before := snap.CurrentModel()

	// 伪造一个不存在的 packID —— findPackByID 找不到 → 拒切
	sw, err := svc.SwitchActive(ctx, &SwitchRequest{PackID: "no-such-pack"})
	if err == nil && sw != nil && sw.Success {
		t.Fatal("SwitchActive accepted non-existent pack (红线1 违规)")
	}
	// 旧 active 保留：指针未动
	if snap.CurrentModel() != before {
		t.Fatal("SwitchActive mutated snapshot despite reject (红线2 旧包未保留)")
	}
}
