package harvestschedule

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"dintal.io/harvest/platform/jobcenter"
)

func newTestHandler(t *testing.T) (*Handler, *jobcenter.Center, jobcenter.Store) {
	t.Helper()
	jcStore := jobcenter.NewMemStore()
	jc := jobcenter.NewCenter(jcStore, func() string { return "run-x" })
	for _, kind := range []TaskType{TaskTypeMetadataHarvest, TaskTypeSourceProfile} {
		if err := jc.RegisterType(jobcenter.JobTypeDescriptor{JobType: string(kind)}, func(context.Context, map[string]any) (jobcenter.ExecResult, error) {
			return jobcenter.ExecResult{}, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	store := NewMemScheduleStore()
	var seq int
	idGen := func() string {
		seq++
		return "sch-" + strconv.Itoa(seq)
	}
	svc := NewService(store, jc, jcStore, NoopDataSourceInfoProvider{}, idGen)
	return NewHandler(svc, idGen), jc, jcStore
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateListPagination(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	// 建 3 条
	for i := 0; i < 3; i++ {
		rec := doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", SchedulePayload{
			SrcID:    "src-1",
			TaskName: "元数据采集",
			TaskType: TaskTypeMetadataHarvest, CollectorID: "c1",
			Mode:     ModeCron,
			Cron:     "0 0 2 * * ?",
			Incr:     IncrFull,
			Range:    []string{},
			OnFail:   OnFailRetry,
			RetryMax: 3,
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("create %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}

	// list 全量
	rec := doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?offset=0&limit=10", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d", rec.Code)
	}
	var resp ScheduleListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Total != 3 {
		t.Fatalf("total = %d, want 3", resp.Total)
	}
	if len(resp.Items) != 3 {
		t.Fatalf("items = %d, want 3", len(resp.Items))
	}

	// 分页 limit=2
	rec = doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?offset=0&limit=2", nil)
	var p2 ScheduleListResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &p2)
	if len(p2.Items) != 2 || p2.Total != 3 {
		t.Fatalf("page1: items=%d total=%d, want items=2 total=3", len(p2.Items), p2.Total)
	}
	// 第二页
	rec = doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?offset=2&limit=2", nil)
	var p3 ScheduleListResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &p3)
	if len(p3.Items) != 1 || p3.Total != 3 {
		t.Fatalf("page2: items=%d total=%d, want items=1 total=3", len(p3.Items), p3.Total)
	}
}

func TestFilterByModeAndQuery(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	payloads := []SchedulePayload{
		{SrcID: "s1", TaskName: "元数据采集", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeCron, Cron: "0 0 2 * * ?", Incr: IncrFull, Range: []string{}, OnFail: OnFailRetry, RetryMax: 1},
		{SrcID: "s2", TaskName: "数据画像", TaskType: TaskTypeSourceProfile, Mode: ModeManual, Incr: IncrFull, Range: []string{}, OnFail: OnFailSkip, RetryMax: 1},
	}
	for _, p := range payloads {
		rec := doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", p)
		if rec.Code != http.StatusOK {
			t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
		}
	}

	// mode=cron 过滤
	rec := doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?mode=cron", nil)
	var r ScheduleListResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	if r.Total != 1 || r.Items[0].TaskType != TaskTypeMetadataHarvest {
		t.Fatalf("mode=cron: total=%d", r.Total)
	}

	// q=画像 过滤
	rec = doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?q=画像", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	if r.Total != 1 || r.Items[0].TaskName != "数据画像" {
		t.Fatalf("q=画像: total=%d", r.Total)
	}

	// enabled=false 过滤（刚建的都是 enabled=true，应 0 条）
	rec = doJSON(t, mux, http.MethodGet, "/api/harvest/schedules?enabled=false", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	if r.Total != 0 {
		t.Fatalf("enabled=false: total=%d, want 0", r.Total)
	}
}

func TestToggle(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	rec := doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", SchedulePayload{
		SrcID: "s1", TaskName: "t", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeCron, Cron: "0 0 2 * * ?",
		Incr: IncrFull, Range: []string{}, OnFail: OnFailRetry, RetryMax: 1,
	})
	var item ScheduleItem
	_ = json.Unmarshal(rec.Body.Bytes(), &item)
	if !item.Enabled {
		t.Fatalf("new item should be enabled")
	}

	// 暂停
	rec = doJSON(t, mux, http.MethodPost, "/api/harvest/schedules/"+item.ID+"/toggle", TogglePayload{Enabled: false})
	var updated ScheduleItem
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.Enabled {
		t.Fatalf("toggle off failed")
	}
	if updated.NextRun != "— (已暂停)" {
		t.Fatalf("next_run = %q, want 含 已暂停", updated.NextRun)
	}
}

func TestStats(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	// 2 cron + 1 manual
	for i := 0; i < 2; i++ {
		_ = doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", SchedulePayload{
			SrcID: "s1", TaskName: "c", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeCron, Cron: "0 0 2 * * ?",
			Incr: IncrFull, Range: []string{}, OnFail: OnFailRetry, RetryMax: 1,
		})
	}
	_ = doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", SchedulePayload{
		SrcID: "s2", TaskName: "m", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeManual,
		Incr: IncrFull, Range: []string{}, OnFail: OnFailRetry, RetryMax: 1,
	})

	rec := doJSON(t, mux, http.MethodGet, "/api/harvest/schedule/stats", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats: %d", rec.Code)
	}
	var st Stats
	_ = json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Sources != 2 {
		t.Errorf("sources = %d, want 2", st.Sources)
	}
	if st.Enabled != 3 {
		t.Errorf("enabled = %d, want 3", st.Enabled)
	}
	if st.Cron != 2 {
		t.Errorf("cron = %d, want 2", st.Cron)
	}
	if st.EventOrManual != 1 {
		t.Errorf("event_or_manual = %d, want 1", st.EventOrManual)
	}
}

func TestObjectsEndpoint(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	rec := doJSON(t, mux, http.MethodGet, "/api/source/datasources/src-1/objects", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("objects: %d", rec.Code)
	}
	var r ObjectsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	// NoopDataSourceInfoProvider 返回空 items，不是 nil
	if r.Items == nil {
		t.Fatalf("items should not be nil")
	}
}

func TestUpdate(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Routes(mux)

	rec := doJSON(t, mux, http.MethodPost, "/api/harvest/schedules", SchedulePayload{
		SrcID: "s1", TaskName: "old", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeCron, Cron: "0 0 2 * * ?",
		Incr: IncrFull, Range: []string{}, OnFail: OnFailRetry, RetryMax: 1,
	})
	var item ScheduleItem
	_ = json.Unmarshal(rec.Body.Bytes(), &item)

	rec = doJSON(t, mux, http.MethodPost, "/api/harvest/schedules/"+item.ID, SchedulePayload{
		SrcID: "s1", TaskName: "new", TaskType: TaskTypeMetadataHarvest, CollectorID: "c1", Mode: ModeCron, Cron: "0 0 3 * * ?",
		Incr: IncrFull, Range: []string{}, OnFail: OnFailSkip, RetryMax: 2,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	var updated ScheduleItem
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.TaskName != "new" || updated.CollectorID != "c1" || updated.RetryMax != 2 {
		t.Fatalf("update not applied: %+v", updated)
	}
	if updated.ID != item.ID {
		t.Fatalf("id changed: %q vs %q", updated.ID, item.ID)
	}
}

func TestMemStoreCRUD(t *testing.T) {
	s := NewMemScheduleStore()
	ctx := context.Background()
	item := ScheduleItem{ID: "x", TaskName: "t", Enabled: true}
	_ = s.Save(ctx, item)
	got, _ := s.Get(ctx, "x")
	if got == nil || got.TaskName != "t" {
		t.Fatalf("get failed")
	}
	all, _ := s.List(ctx)
	if len(all) != 1 {
		t.Fatalf("list len = %d", len(all))
	}
	_ = s.Delete(ctx, "x")
	got2, _ := s.Get(ctx, "x")
	if got2 != nil {
		t.Fatalf("delete failed")
	}
}

func TestScheduleMustTargetCollector(t *testing.T) {
	p := SchedulePayload{SrcID: "s", TaskType: TaskTypeMetadataHarvest, TaskName: "采集", Mode: ModeManual, Incr: IncrFull, OnFail: OnFailSkip}
	if validateSchedulePayload(p) == nil {
		t.Fatal("missing collector accepted")
	}
	p.CollectorID = "c"
	if err := validateSchedulePayload(p); err != nil {
		t.Fatal(err)
	}
	params := buildJobParams(ScheduleItem{SrcID: p.SrcID, CollectorID: p.CollectorID})
	if params["collector_id"] != "c" || params["src_id"] != "s" {
		t.Fatal(params)
	}
	p.Range = []string{"host"}
	if validateSchedulePayload(p) == nil {
		t.Fatal("unsupported partial range accepted")
	}
}

// NoopDataSourceInfoProvider 桩实现，返回空信息与空对象列表。
// 用于数据源元信息接口未就绪前的装配占位。
type NoopDataSourceInfoProvider struct{}

func (NoopDataSourceInfoProvider) Info(_ context.Context, _ string) (DataSourceInfo, error) {
	return DataSourceInfo{Status: "pending"}, nil
}

func (NoopDataSourceInfoProvider) Objects(_ context.Context, _ string) ([]string, error) {
	return []string{}, nil
}

func TestManualScheduleCarriesRunIDIntoReport(t *testing.T) {
	h, _, _ := newTestHandler(t)
	ctx := context.Background()
	item, err := h.svc.Create(ctx, SchedulePayload{SrcID: "src", TaskName: "来源画像", TaskType: TaskTypeSourceProfile, Incr: IncrFull, Mode: ModeManual, OnFail: OnFailSkip})
	if err != nil {
		t.Fatal(err)
	}
	run, err := h.svc.Trigger(ctx, item.ID)
	if err != nil || run.ScheduleID != item.ID {
		t.Fatalf("run: %+v %v", run, err)
	}
	stats, err := h.svc.Stats(ctx)
	if err != nil || stats.Today != 1 {
		t.Fatalf("stats: %+v %v", stats, err)
	}
}
