package transport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// TestMoziGlossaryV2_BlindCounterExamples 逐条验杀【墨子】针对术语词典 v2 盲推的 GCE-1 ~ GCE-5 必挂边界反例。
func TestMoziGlossaryV2_BlindCounterExamples(t *testing.T) {
	ctx := context.Background()
	dbFile := filepath.Join(t.TempDir(), "glossary_mozi")

	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit",
		Dictionaries: []schema.DictionaryDef{
			{
				Key:   "ContractType",
				Alias: "合同类型（模型包只读）",
				Entries: []schema.DictEntryDef{
					{Code: "LOAN", Label: "流动资金借款合同", Meaning: "授信主合同"},
					{Code: "GUAR", Label: "最高额保证合同", Meaning: "从属担保合同"},
				},
			},
		},
	}

	openStack := func() (*sql.DB, *glossary.SourceGlossaryService, http.Handler) {
		db, err := testsupabase.Open(t, dbFile)

		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		termStore, err := glossary.NewSupabaseSourceTermStore(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		dictStore, err := glossary.NewSQLDictionaryStore(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		grpSvc, err := groups.NewService(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		svc := glossary.NewSourceGlossaryService(snapshot.Static{Model: model}, termStore, nil, dictStore)
		h := NewHandler(Deps{
			Snapshot:       snapshot.Static{Model: model},
			SourceGlossary: svc,
			Groups:         grpSvc,
		})
		return db, svc, h
	}

	db, svc, h := openStack()
	defer func() {
		if db != nil {
			_ = db.Close()
		}
	}()

	actor := authn.Principal{
		Subject:     "mozi-qa",
		TenantID:    "t1",
		OrgID:       "org1",
		Permissions: []string{"factory:read", "factory:write"},
	}

	doJSON := func(method, path string, body any) *httptest.ResponseRecorder {
		var reader *bytes.Reader
		if body == nil {
			reader = bytes.NewReader(nil)
		} else if rawStr, ok := body.(string); ok {
			reader = bytes.NewReader([]byte(rawStr))
		} else {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = bytes.NewReader(b)
		}
		req := httptest.NewRequest(method, path, reader)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req = req.WithContext(authn.WithPrincipal(req.Context(), actor))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// ── GCE-1: PATCH 三态歧义核爆（缺席 ≠ [] ≠ null ≠ 全空白数组 + 先 trim 再去重再剔自引用） ──
	t.Run("GCE-1_PatchAliasesTriStateAndNormalizationOrder", func(t *testing.T) {
		rec := doJSON(http.MethodPost, "/api/source/glossary/terms", map[string]any{
			"term":    "合同",
			"aliases": []string{"contract", "agreement", "协议"},
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("create T1 failed: %d %s", rec.Code, rec.Body.String())
		}
		var created glossary.SourceTerm
		_ = json.Unmarshal(rec.Body.Bytes(), &created)

		// 步 1: 不传 aliases 键 -> 必须原样保留 3 项且顺序不变
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+created.ID, `{"term":"合同"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step 1 patch failed: %d %s", rec.Code, rec.Body.String())
		}
		got, _ := svc.GetTerm(ctx, created.ID)
		if !reflect.DeepEqual(got.Aliases, []string{"contract", "agreement", "协议"}) {
			t.Fatalf("GCE-1 step 1 failed: absent aliases altered existing slice: %+v", got.Aliases)
		}

		// 步 2: 含空串与纯空白 -> 整体替换为 ["contract"]
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+created.ID, `{"aliases":["", "  ", "contract"]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step 2 patch failed: %d %s", rec.Code, rec.Body.String())
		}
		got, _ = svc.GetTerm(ctx, created.ID)
		if !reflect.DeepEqual(got.Aliases, []string{"contract"}) {
			t.Fatalf("GCE-1 step 2 failed: expected [contract], got %+v", got.Aliases)
		}

		// 步 3: 显式 [] -> 立即清空，下游 LookupSynonym / ListSynonyms 同步消失
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+created.ID, `{"aliases":[]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step 3 patch failed: %d %s", rec.Code, rec.Body.String())
		}
		got, _ = svc.GetTerm(ctx, created.ID)
		if len(got.Aliases) != 0 {
			t.Fatalf("GCE-1 step 3 failed: expected empty aliases, got %+v", got.Aliases)
		}
		if _, hit, _ := svc.LookupSynonym(ctx, "contract"); hit {
			t.Fatal("GCE-1 step 3 failed: LookupSynonym(contract) still hit after clearing aliases")
		}

		// 步 5 & 4: 先设一组顺序刁钻的含空白/重复/自指别名，再测 null 清空
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+created.ID, `{"aliases":[" 合同 ", "协议", "协议 ", "协议"]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step 5 patch failed: %d %s", rec.Code, rec.Body.String())
		}
		got, _ = svc.GetTerm(ctx, created.ID)
		if !reflect.DeepEqual(got.Aliases, []string{"协议"}) {
			t.Fatalf("GCE-1 step 5 failed: expected [协议], got %+v", got.Aliases)
		}

		// 步 4: {"aliases": null} -> 不得 500，不得静默保留旧别名，按清空处理并同步下游
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+created.ID, `{"aliases":null}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("step 4 null patch failed: %d %s", rec.Code, rec.Body.String())
		}
		got, _ = svc.GetTerm(ctx, created.ID)
		if len(got.Aliases) != 0 {
			t.Fatalf("GCE-1 step 4 failed: null aliases retained stale aliases: %+v", got.Aliases)
		}
	})

	// ── GCE-2: 改名碰撞自引用 + 标准词优先消歧 + 重复 DELETE 404 ──
	t.Run("GCE-2_RenameSelfAliasCollisionAndStandardTermPriorityAndDelete404", func(t *testing.T) {
		rec := doJSON(http.MethodPost, "/api/source/glossary/terms", map[string]any{
			"term":    "甲方",
			"aliases": []string{"买方"},
		})
		var t2 glossary.SourceTerm
		_ = json.Unmarshal(rec.Body.Bytes(), &t2)

		// 把标准词改成自己的别名 "买方" -> 自引用别名必须自动剔除
		rec = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+t2.ID, `{"term":"买方"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("rename T2 failed: %d %s", rec.Code, rec.Body.String())
		}
		gotT2, _ := svc.GetTerm(ctx, t2.ID)
		if len(gotT2.Aliases) != 0 {
			t.Fatalf("GCE-2 failed: self-referential alias survived term rename: %+v", gotT2.Aliases)
		}
		syns, _ := svc.ListSynonyms(ctx)
		for _, item := range syns.Items {
			if item.ID == t2.ID {
				t.Fatalf("GCE-2 failed: empty-alias T2 leaked into ListSynonyms: %+v", item)
			}
		}

		// T3 (term=乙方, aliases=[丙方]) vs T4 (term=丙方) -> LookupSynonym("丙方") 必须优先命中标准词 T4
		rec3 := doJSON(http.MethodPost, "/api/source/glossary/terms", map[string]any{"term": "乙方", "aliases": []string{"丙方"}})
		rec4 := doJSON(http.MethodPost, "/api/source/glossary/terms", map[string]any{"term": "丙方"})
		var t3, t4 glossary.SourceTerm
		_ = json.Unmarshal(rec3.Body.Bytes(), &t3)
		_ = json.Unmarshal(rec4.Body.Bytes(), &t4)
		hitSyn, ok, err := svc.LookupSynonym(ctx, "丙方")
		if err != nil || !ok || hitSyn.ID != t4.ID {
			t.Fatalf("GCE-2 failed: LookupSynonym('丙方') must prioritize standard term T4(%s), got %+v (T3=%s)", t4.ID, hitSyn, t3.ID)
		}

		// 第一次 DELETE 200，第二次 DELETE 404，查询尸体全部为空
		del1 := doJSON(http.MethodDelete, "/api/source/glossary/terms/"+t2.ID, nil)
		if del1.Code != http.StatusOK {
			t.Fatalf("first DELETE expected 200, got %d %s", del1.Code, del1.Body.String())
		}
		del2 := doJSON(http.MethodDelete, "/api/source/glossary/terms/"+t2.ID, nil)
		if del2.Code != http.StatusNotFound {
			t.Fatalf("GCE-2 failed: second DELETE expected 404, got %d %s", del2.Code, del2.Body.String())
		}
		if _, hit, _ := svc.LookupSynonym(ctx, "买方"); hit {
			t.Fatal("GCE-2 failed: deleted T2 still returned by LookupSynonym")
		}
		listAfterDel, _ := svc.ListTerms(ctx, glossary.SourceTermFilter{Query: "买方"})
		if len(listAfterDel.Items) != 0 {
			t.Fatalf("GCE-2 failed: deleted T2 still returned by ListTerms: %+v", listAfterDel.Items)
		}
	})

	// ── GCE-3: 四下游接口零延迟一致性 + 重启数据库后持久化不丢 ──
	t.Run("GCE-3_FourDownstreamZeroLatencyConsistencyAndRestartPersistence", func(t *testing.T) {
		rec := doJSON(http.MethodPost, "/api/source/glossary/terms", map[string]any{
			"term":     "服务器",
			"aliases":  []string{"server"},
			"category": "domain/基础设施",
		})
		var t5 glossary.SourceTerm
		_ = json.Unmarshal(rec.Body.Bytes(), &t5)

		if _, hit, _ := svc.LookupSynonym(ctx, "server"); !hit {
			t.Fatal("GCE-3 step 2: LookupSynonym(server) missed immediately after create")
		}
		if lt, _ := svc.ListTerms(ctx, glossary.SourceTermFilter{Query: "SERVER"}); len(lt.Items) != 1 || lt.Items[0].ID != t5.ID {
			t.Fatalf("GCE-3 step 2: case-insensitive ListTerms(SERVER) failed: %+v", lt)
		}
		tax, _ := svc.GetTaxonomy(ctx, "domain")
		if len(tax.Nodes) == 0 || len(tax.Nodes[0].Children) == 0 || !reflect.DeepEqual(tax.Nodes[0].Children[0].Aliases, []string{"server"}) {
			t.Fatalf("GCE-3 step 2: GetTaxonomy did not reflect [server]: %+v", tax)
		}

		// PATCH aliases -> ["host"]，旧词 server 立刻消失，新词 host 立刻命中
		_ = doJSON(http.MethodPatch, "/api/source/glossary/terms/"+t5.ID, `{"aliases":["host"]}`)
		if _, hitOld, _ := svc.LookupSynonym(ctx, "server"); hitOld {
			t.Fatal("GCE-3 step 3: stale alias 'server' still hit")
		}
		if _, hitNew, _ := svc.LookupSynonym(ctx, "host"); !hitNew {
			t.Fatal("GCE-3 step 3: new alias 'host' missed")
		}
		if ltOld, _ := svc.ListTerms(ctx, glossary.SourceTermFilter{Query: "server"}); len(ltOld.Items) != 0 {
			t.Fatalf("GCE-3 step 3: ListTerms(server) returned stale item: %+v", ltOld.Items)
		}

		// 关闭并重开 Supabase 验证真持久化非内存态
		_ = db.Close()
		db, svc, h = openStack()
		reopened, err := svc.GetTerm(ctx, t5.ID)
		if err != nil || !reflect.DeepEqual(reopened.Aliases, []string{"host"}) {
			t.Fatalf("GCE-3 restart failed: aliases lost after DB reopen: %+v, err=%v", reopened, err)
		}

		// DELETE 后四接口全部归零
		_ = doJSON(http.MethodDelete, "/api/source/glossary/terms/"+t5.ID, nil)
		if _, hit, _ := svc.LookupSynonym(ctx, "host"); hit {
			t.Fatal("GCE-3 step 5: deleted T5 alias still hit")
		}
	})

	// ── GCE-4: 模型包只读铁律全家桶 + 混合批量导入原子回滚 ──
	t.Run("GCE-4_ModelPackReadOnlyIroncladAndAtomicImportRejection", func(t *testing.T) {
		if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", map[string]any{"key": "ContractType", "alias": "影子篡改"}); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-4 step 1: expected 400 rejecting model_pack overwrite, got %d %s", r.Code, r.Body.String())
		}
		if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries/ContractType/entries", map[string]any{"code": "EVIL", "label": "篡改"}); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-4 step 2: expected 400 rejecting model_pack entry write, got %d %s", r.Code, r.Body.String())
		}
		if r := doJSON(http.MethodDelete, "/api/source/glossary/dictionaries/ContractType/entries/LOAN", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-4 step 3: expected 400 rejecting model_pack entry delete, got %d %s", r.Code, r.Body.String())
		}
		if r := doJSON(http.MethodDelete, "/api/source/glossary/dictionaries/ContractType", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-4 step 4: expected 400 rejecting model_pack delete, got %d %s", r.Code, r.Body.String())
		}

		// 混合批量导入：含合法工作区码表 W + 非法覆盖模型包 K -> 整单 400 拒绝且 W 绝不能静默落库！
		mixImport := doJSON(http.MethodPost, "/api/source/glossary/dictionaries/import", map[string]any{
			"dictionaries": []map[string]any{
				{"key": "ws_should_not_persist", "alias": "合法伴生码表", "entries": []map[string]string{{"code": "A", "label": "甲"}}},
				{"key": "ContractType", "alias": "恶意覆盖模型包", "entries": []map[string]string{{"code": "X", "label": "邪恶"}}},
			},
		})
		if mixImport.Code != http.StatusBadRequest {
			t.Fatalf("GCE-4 step 5: expected 400 rejecting mixed import, got %d %s", mixImport.Code, mixImport.Body.String())
		}
		if checkW := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ws_should_not_persist", nil); checkW.Code != http.StatusNotFound {
			t.Fatalf("GCE-4 step 5 atomicity broken: companion dictionary W was persisted despite batch failure: %d %s", checkW.Code, checkW.Body.String())
		}

		// 核验 ContractType 毫发无损
		checkK := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ContractType", nil)
		if checkK.Code != http.StatusOK {
			t.Fatalf("ContractType fetch failed: %d", checkK.Code)
		}
		var detail glossary.DictEntryListResponse
		_ = json.Unmarshal(checkK.Body.Bytes(), &detail)
		if detail.Source != "model_pack" || !detail.ReadOnly || len(detail.Entries) != 2 || detail.Entries[0].Code != "LOAN" {
			t.Fatalf("GCE-4 step 6: model_pack ContractType corrupted: %+v", detail)
		}
	})

	// ── GCE-5: 工作区码表边界风暴（regex 端点、大小写影子隔离、伪造 source 防护、删除不复活） ──
	t.Run("GCE-5_WorkspaceDictionaryValidationCaseShadowAndNoZombieResurrection", func(t *testing.T) {
		// A. 非法 key / 空 alias 全部 400
		for _, badKey := range []string{"1abc", "-abc", "_abc", "合同", "a b", "a" + strings.Repeat("x", 64)} {
			if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", map[string]any{"key": badKey, "alias": "测试"}); r.Code != http.StatusBadRequest {
				t.Fatalf("GCE-5A: expected bad key %q to return 400, got %d", badKey, r.Code)
			}
		}
		for _, badAlias := range []string{"", "   "} {
			if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", map[string]any{"key": "valid_key", "alias": badAlias}); r.Code != http.StatusBadRequest {
				t.Fatalf("GCE-5A: expected empty alias %q to return 400, got %d", badAlias, r.Code)
			}
		}
		// 边界合法 key（1 字符与 64 字符）必须放行
		for _, goodKey := range []string{"a", "a" + strings.Repeat("x", 63), "a_b-C9"} {
			if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", map[string]any{"key": goodKey, "alias": "合法码表"}); r.Code != http.StatusCreated {
				t.Fatalf("GCE-5A: expected valid key %q to return 201, got %d %s", goodKey, r.Code, r.Body.String())
			}
		}

		// B. 大小写影子：创建小写 contracttype 不得污染或覆盖大写模型包 ContractType
		if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", map[string]any{
			"key": "contracttype", "alias": "小写工作区码表",
			"entries": []map[string]string{{"code": "WS1", "label": "工作区项"}},
		}); r.Code != http.StatusCreated {
			t.Fatalf("GCE-5B create contracttype failed: %d", r.Code)
		}
		checkModelPack := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ContractType", nil)
		var mpDetail glossary.DictEntryListResponse
		_ = json.Unmarshal(checkModelPack.Body.Bytes(), &mpDetail)
		if !mpDetail.ReadOnly || mpDetail.Source != "model_pack" || len(mpDetail.Entries) != 2 {
			t.Fatalf("GCE-5B failed: lowercase workspace dict shadowed model_pack ContractType: %+v", mpDetail)
		}

		// C. 伪造 source="model_pack", read_only=true 攻击 -> 服务端强制 workspace / read_only=false 且后续可正常写入
		forged := doJSON(http.MethodPost, "/api/source/glossary/dictionaries", `{"key":"ws_ok","alias":"自建码表","source":"model_pack","read_only":true}`)
		if forged.Code != http.StatusCreated {
			t.Fatalf("GCE-5C create ws_ok failed: %d %s", forged.Code, forged.Body.String())
		}
		var item glossary.DictionaryItem
		_ = json.Unmarshal(forged.Body.Bytes(), &item)
		if item.Source != "workspace" || item.ReadOnly {
			t.Fatalf("GCE-5C failed: client forged read_only/model_pack accepted: %+v", item)
		}

		// 空码值/空标签必 400
		if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries/ws_ok/entries", `{"code":"","label":"L"}`); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-5A empty code expected 400, got %d", r.Code)
		}
		if r := doJSON(http.MethodPost, "/api/source/glossary/dictionaries/ws_ok/entries", `{"code":"X","label":"   "}`); r.Code != http.StatusBadRequest {
			t.Fatalf("GCE-5A whitespace label expected 400, got %d", r.Code)
		}

		// D. Upsert 同 code + 删除码值 + 删除码表 + 重启后不复活 + 重建为空
		_ = doJSON(http.MethodPost, "/api/source/glossary/dictionaries/ws_ok/entries", `{"code":"X","label":"L1"}`)
		_ = doJSON(http.MethodPost, "/api/source/glossary/dictionaries/ws_ok/entries", `{"code":"X","label":"L2"}`)
		wsDetailRec := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ws_ok", nil)
		var wsDetail glossary.DictEntryListResponse
		_ = json.Unmarshal(wsDetailRec.Body.Bytes(), &wsDetail)
		if len(wsDetail.Entries) != 1 || wsDetail.Entries[0].Label != "L2" {
			t.Fatalf("GCE-5D upsert failed: expected 1 entry with L2, got %+v", wsDetail.Entries)
		}

		if r := doJSON(http.MethodDelete, "/api/source/glossary/dictionaries/ws_ok/entries/X", nil); r.Code != http.StatusOK {
			t.Fatalf("GCE-5D delete entry failed: %d", r.Code)
		}
		if r := doJSON(http.MethodDelete, "/api/source/glossary/dictionaries/ws_ok", nil); r.Code != http.StatusOK {
			t.Fatalf("GCE-5D delete dict failed: %d", r.Code)
		}
		if r := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ws_ok", nil); r.Code != http.StatusNotFound {
			t.Fatalf("GCE-5D expected 404 after dict delete, got %d", r.Code)
		}

		// 关闭并重开数据库，确认已删码表不复活，重建后 entries 为空（无旧尸体残留）
		_ = db.Close()
		db, svc, h = openStack()
		if r := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ws_ok", nil); r.Code != http.StatusNotFound {
			t.Fatalf("GCE-5D dictionary resurrected after DB reopen: %d", r.Code)
		}
		_ = doJSON(http.MethodPost, "/api/source/glossary/dictionaries", `{"key":"ws_ok","alias":"重建码表"}`)
		recreatedRec := doJSON(http.MethodGet, "/api/source/glossary/dictionaries/ws_ok", nil)
		var recreated glossary.DictEntryListResponse
		_ = json.Unmarshal(recreatedRec.Body.Bytes(), &recreated)
		if len(recreated.Entries) != 0 {
			t.Fatalf("GCE-5D zombie entries resurrected on recreated dictionary: %+v", recreated.Entries)
		}
	})
}
