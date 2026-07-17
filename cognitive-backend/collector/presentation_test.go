package collector

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ── 纯投影函数 ────────────────────────────────────────────────────────────

func TestProjectHeader(t *testing.T) {
	c := DemoCollector()
	h := ProjectHeader(c, 3927)
	if h.ID != "col-001" || h.Bucket != "shuzhiyuangong" || h.Prefix != "chanyeduban/" {
		t.Fatalf("header base mismatch: %+v", h)
	}
	if !h.Locked {
		t.Errorf("active collector should be locked")
	}
	if h.TotalFiles != 3927 {
		t.Errorf("totalFiles = %d, want 3927", h.TotalFiles)
	}
	// fileTypes 从类型路由去重去点派生
	want := "csv · xls · xlsx · pdf · docx · doc · ofd · wps"
	if h.FileTypes != want {
		t.Errorf("fileTypes = %q, want %q", h.FileTypes, want)
	}
}

func TestProjectConfig(t *testing.T) {
	cfg := ProjectConfig(DemoCollector().Config)

	if cfg.Schedule.StartHour != 22 || cfg.Schedule.EndHour != 6 {
		t.Errorf("schedule hours = %d..%d, want 22..6", cfg.Schedule.StartHour, cfg.Schedule.EndHour)
	}
	if cfg.Schedule.QuotaPerNight != 500 || cfg.Schedule.RetryCount != 3 {
		t.Errorf("schedule quota/retry = %d/%d", cfg.Schedule.QuotaPerNight, cfg.Schedule.RetryCount)
	}
	if cfg.ConfidenceThreshold != 0.75 {
		t.Errorf("confidenceThreshold = %v, want 0.75", cfg.ConfidenceThreshold)
	}
	if len(cfg.TypeRoutes) != 4 {
		t.Fatalf("typeRoutes len = %d, want 4", len(cfg.TypeRoutes))
	}
	if cfg.TypeRoutes[0].Extensions != ".csv .xls .xlsx" || cfg.TypeRoutes[0].IsLlm {
		t.Errorf("typeRoute[0] mismatch: %+v", cfg.TypeRoutes[0])
	}
	if !cfg.TypeRoutes[1].IsLlm || cfg.TypeRoutes[1].Path == "" {
		t.Errorf("typeRoute[1] should be llm with path: %+v", cfg.TypeRoutes[1])
	}
	// 重要性枚举映射 high→h
	if len(cfg.ImportanceRules) == 0 || cfg.ImportanceRules[0].Level != ImportanceHigh {
		t.Errorf("importanceRules[0].level = %v, want h", cfg.ImportanceRules[0].Level)
	}
	// 用途硬规则来自 UsageRules
	if len(cfg.PurposeHardRules) != 2 || cfg.PurposeHardRules[0].Purpose != "data_query" {
		t.Errorf("purposeHardRules mismatch: %+v", cfg.PurposeHardRules)
	}
	// 用途标签为平台级五分类
	if len(cfg.PurposeLabels) != 5 {
		t.Errorf("purposeLabels len = %d, want 5", len(cfg.PurposeLabels))
	}
	// glossaryBind 仅在 TaxonomyID 非空时出现
	var domainRule *FilenameRuleView
	for i := range cfg.FilenameRules {
		if cfg.FilenameRules[i].Tag == "domain" {
			domainRule = &cfg.FilenameRules[i]
		}
	}
	if domainRule == nil || domainRule.GlossaryBind == "" {
		t.Errorf("domain filename rule should have glossaryBind: %+v", domainRule)
	}
}

func TestProjectFiles(t *testing.T) {
	items := []FileItem{
		{
			Name: "通知.pdf", Ext: "pdf", Status: FileDone, ProfiledAt: "06-28 02:14",
			Imp:  ImpHigh,
			Tags: []Tag{{Kind: "domain", Value: "百千万工程"}, {Kind: "filetype", Value: "pdf"}},
		},
		{
			Name: "报告.ofd", Ext: "ofd", Status: FileFailed, ProfiledAt: "06-28 03:40",
			ErrorReason: "OFD解析失败", Imp: ImpMid,
			Tags: []Tag{{Kind: "docno", Value: "深百千万指发〔2025〕2号"}},
		},
		{Name: "草稿.docx", Ext: "docx", Status: FileQueued, Imp: ImpLow},
	}
	views := ProjectFiles(items)
	if len(views) != 3 {
		t.Fatalf("views len = %d", len(views))
	}
	// 灯 + 重要性 + profileTime
	if views[0].Status != LightGreen || views[0].Importance != ImportanceHigh {
		t.Errorf("view[0] status/imp mismatch: %+v", views[0])
	}
	if views[0].ProfileTime != "06-28 02:14" {
		t.Errorf("view[0] profileTime = %q", views[0].ProfileTime)
	}
	// filetype 标签被过滤，domain→dom
	if len(views[0].Tags) != 1 || views[0].Tags[0].Kind != "dom" {
		t.Errorf("view[0] tags = %+v, want single dom", views[0].Tags)
	}
	// 失败：时间 · 原因
	if views[1].Status != LightRed || views[1].ProfileTime != "06-28 03:40 · OFD解析失败" {
		t.Errorf("view[1] mismatch: %+v", views[1])
	}
	// 排队
	if views[2].Status != LightWhite || views[2].ProfileTime != "— 排队" {
		t.Errorf("view[2] mismatch: %+v", views[2])
	}
}

func TestProjectDashboard(t *testing.T) {
	items := []FileItem{
		{Ext: "xlsx", Status: FileDone, Tags: []Tag{{Kind: "domain", Value: "经济运行"}, {Kind: "dept", Value: "区统计局"}}},
		{Ext: "pdf", Status: FileFailed, Tags: []Tag{{Kind: "domain", Value: "经济运行"}, {Kind: "dept", Value: "区统计局"}}},
		{Ext: "pdf", Status: FileDone, Tags: []Tag{{Kind: "domain", Value: "百千万工程"}, {Kind: "dept", Value: "区教育局"}}},
		{Ext: "docx", Status: FileQueued},
	}
	d := ProjectDashboard(items)
	if d.TotalFiles != 4 {
		t.Fatalf("totalFiles = %d", d.TotalFiles)
	}
	if d.Lights.Green != 2 || d.Lights.Red != 1 || d.Lights.White != 1 || d.Lights.Yellow != 0 {
		t.Errorf("lights = %+v", d.Lights)
	}
	if d.CompletionPercent != 50 {
		t.Errorf("completion = %d, want 50", d.CompletionPercent)
	}
	// byDomain 经济运行：count2，统计局子节点 worst=red
	econ := findDomain(d.ByDomain, "经济运行")
	if econ == nil || econ.Count != 2 || econ.Status != LightRed {
		t.Errorf("经济运行 domain mismatch: %+v", econ)
	}
	if len(econ.Departments) != 1 || econ.Departments[0].Name != "区统计局" || econ.Departments[0].Status != LightRed {
		t.Errorf("经济运行 depts mismatch: %+v", econ.Departments)
	}
	// 无标签文件落入未分类/未识别部门
	if findDomain(d.ByDomain, unclassified) == nil {
		t.Errorf("expected 未分类 domain node")
	}
	// byType percent：pdf 2 个 1 绿 → 50%
	pdf := findPercent(d.ByType, "pdf")
	if pdf == nil || pdf.Percent != "50%" {
		t.Errorf("byType pdf mismatch: %+v", pdf)
	}
}

func TestProjectDashboardEmpty(t *testing.T) {
	d := ProjectDashboard(nil)
	if d.TotalFiles != 0 || d.CompletionPercent != 0 {
		t.Errorf("empty dashboard non-zero: %+v", d)
	}
	if d.ByDomain == nil || d.ByType == nil || d.ByDept == nil {
		t.Errorf("empty dashboard slices should be non-nil (marshal to [])")
	}
	if len(d.ByDomain) != 0 {
		t.Errorf("empty byDomain should be empty")
	}
}

func findDomain(nodes []DomainNode, name string) *DomainNode {
	for i := range nodes {
		if nodes[i].Name == name {
			return &nodes[i]
		}
	}
	return nil
}

func findPercent(nodes []PercentNode, name string) *PercentNode {
	for i := range nodes {
		if nodes[i].Name == name {
			return &nodes[i]
		}
	}
	return nil
}

// ── HTTP 端点 ─────────────────────────────────────────────────────────────

func newTestPresentation(t *testing.T) (*PresentationHandler, *http.ServeMux) {
	t.Helper()
	store := NewMemCollectorStore()
	if err := store.Save(context.Background(), DemoCollector()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// 未配置 service：Profile 因 List 报 ErrNotConfigured 提前返回（不触碰 taxonomy）。
	svc := NewService(NewUnconfiguredLister(), NewUnconfiguredParser(), nil, nil, nil, func() string { return "id" })
	h := NewPresentationHandler(svc, store)
	mux := http.NewServeMux()
	h.Routes(mux)
	return h, mux
}

func doGET(t *testing.T, mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandlerHeader(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/col-001/header")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var h HeaderMeta
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if h.ID != "col-001" || !h.Locked {
		t.Errorf("header mismatch: %+v", h)
	}
	// OBS 未接 → 文件数空态 0
	if h.TotalFiles != 0 {
		t.Errorf("unconfigured totalFiles = %d, want 0", h.TotalFiles)
	}
}

func TestHandlerConfig(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/col-001/config")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var c ConfigContract
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(c.TypeRoutes) != 4 || c.Schedule.StartHour != 22 {
		t.Errorf("config mismatch: routes=%d start=%d", len(c.TypeRoutes), c.Schedule.StartHour)
	}
}

func TestHandlerFilesEmptyState(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/col-001/files")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var files []FileItemView
	if err := json.Unmarshal(rec.Body.Bytes(), &files); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("unconfigured files should be empty, got %d", len(files))
	}
}

func TestHandlerDashboardEmptyState(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/col-001/dashboard")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var d DashboardContract
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if d.TotalFiles != 0 {
		t.Errorf("unconfigured dashboard totalFiles = %d, want 0", d.TotalFiles)
	}
}

func TestHandlerNotFound(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/nope/header")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerUnknownSub(t *testing.T) {
	_, mux := newTestPresentation(t)
	rec := doGET(t, mux, "/api/harvest/collector/col-001/bogus")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
