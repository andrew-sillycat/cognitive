package collector

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/datasupply/ports"
	"dintal.io/harvest/platform/jobcenter"
)

type stubLister struct{ files []RawFile }

func (s stubLister) List(context.Context, string, string) ([]RawFile, error) { return s.files, nil }

type stubStructured struct{}

func (stubStructured) Parse(_ context.Context, f RawFile) (ProfileResult, error) {
	return ProfileResult{Schema: domain.Schema{Fields: []domain.DatasetField{{Name: "col1", Type: "string"}}}, RowCount: 10, Confidence: 1.0}, nil
}

type stubLLM struct{ conf float64 }

func (s stubLLM) Profile(_ context.Context, f RawFile, _ LlmProfileConf) (ProfileResult, error) {
	return ProfileResult{Schema: domain.Schema{}, Confidence: s.conf, UsageTags: []string{"knowledge"}}, nil
}

type stubTax struct{}

func (stubTax) Tree(_ context.Context, kind string) (TaxonomyNode, error) {
	if kind == "dept" {
		return TaxonomyNode{ID: "dept", Kind: "dept", Children: []TaxonomyNode{
			{ID: "dept/金融工作局", Name: "金融工作局", Kind: "dept", Aliases: []string{"金融局"}},
		}}, nil
	}
	return TaxonomyNode{ID: kind, Kind: kind}, nil
}

func idGen() func() string {
	var n int64
	return func() string { return fmt.Sprintf("id-%d", atomic.AddInt64(&n, 1)) }
}

func baseConfig() CollectConfig {
	return CollectConfig{
		TypeRoutes: []TypeRoute{
			{Extensions: []string{"csv", "xls"}, Handler: HandlerStructured},
			{Extensions: []string{"pdf", "docx"}, Handler: HandlerLLM, UseLLM: true},
		},
		NameRules:    []NameRule{{Tag: "dept", Pattern: `（(.+?)）`, TaxonomyID: "dept"}},
		ExcludeRules: []ExcludeRule{{Kind: ExcludeExt, Value: ".tmp"}},
		LlmProfile:   LlmProfileConf{Enabled: true, ConfidenceThr: 0.6},
	}
}

// 端到端：结构化文件 profile→done→写 Dataset；排除文件跳过；LLM 文件归一 dept。
func TestProfile_EndToEnd(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	svc := NewService(
		stubLister{files: []RawFile{
			{Name: "统计表.csv", Ext: "csv", Mtime: "2026-06-01"},
			{Name: "（区金融工作局反馈）进展.docx", Ext: "docx", Mtime: "2026-06-02"},
			{Name: "~$temp.tmp", Ext: "tmp"},
		}},
		stubStructured{}, stubLLM{conf: 0.9}, repo, stubTax{}, idGen(),
	)
	col := Collector{ID: "c1", SourceID: "ds_futian", Bucket: "b", Prefix: "chanyeduban/", Config: baseConfig()}
	items, err := svc.Profile(context.Background(), col)
	if err != nil {
		t.Fatal(err)
	}
	if got, e := svc.Latest(col); e != nil || len(got) != len(items) || got[0].DatasetID != items[0].DatasetID {
		t.Fatal("result missing")
	}
	changed := col
	changed.ConfigRev++
	if _, err := svc.Latest(changed); err != ErrNoProfile {
		t.Fatal("stale result after configuration change")
	}
	// .tmp 被排除 → 只剩 2 个
	if len(items) != 2 {
		t.Fatalf("want 2 items (.tmp excluded), got %d", len(items))
	}
	var csv, doc *FileItem
	for i := range items {
		if items[i].Ext == "csv" {
			csv = &items[i]
		} else {
			doc = &items[i]
		}
	}
	if csv.Status != FileDone || csv.DatasetID == "" {
		t.Fatalf("csv should be done with dataset: %+v", csv)
	}
	// docx 经 LLM(0.9>0.6) → done，dept 归一到金融工作局
	if doc.Status != FileDone {
		t.Fatalf("docx should be done: %+v", doc)
	}
	var deptTag *Tag
	for i := range doc.Tags {
		if doc.Tags[i].Kind == "dept" {
			deptTag = &doc.Tags[i]
		}
	}
	if deptTag == nil || deptTag.Value != "金融工作局" {
		t.Fatalf("dept normalize failed: %+v", doc.Tags)
	}
	// LLM 推导用途 knowledge 落到 Dataset
	ds, _ := repo.Get(context.Background(), doc.DatasetID)
	if ds == nil || len(ds.UsageTags) == 0 || ds.UsageTags[0] != "knowledge" {
		t.Fatalf("usage tag not on dataset: %+v", ds)
	}
	if ds.Revision == "" || ds.Digest == "" {
		t.Fatalf("profile snapshot must have immutable revision and digest: %+v", ds)
	}
}

// LLM 低置信 → pending，不落 Dataset。
func TestProfile_LowConfPending(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	svc := NewService(
		stubLister{files: []RawFile{{Name: "模糊.pdf", Ext: "pdf"}}},
		stubStructured{}, stubLLM{conf: 0.3}, repo, stubTax{}, idGen(),
	)
	col := Collector{ID: "c1", SourceID: "ds_x", Config: baseConfig()}
	items, _ := svc.Profile(context.Background(), col)
	if items[0].Status != FilePending {
		t.Fatalf("low conf should be pending, got %s", items[0].Status)
	}
	if items[0].DatasetID != "" {
		t.Fatal("pending should not write dataset")
	}
}

// 接 jobcenter：注册 metadata_harvest，跑一次出 metrics 信封。
func TestRegisterAsJob(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	_ = ports.DatasetQuery{}
	svc := NewService(
		stubLister{files: []RawFile{{Name: "a.csv", Ext: "csv"}}},
		stubStructured{}, stubLLM{conf: 1}, repo, stubTax{}, idGen(),
	)
	jc := jobcenter.NewCenter(jobcenter.NewMemStore(), idGen())
	col := Collector{ID: "c1", SourceID: "ds", Config: baseConfig()}
	err := RegisterAsJob(jc, svc, func(context.Context, string) (Collector, error) { return col, nil })
	if err != nil {
		t.Fatal(err)
	}
	run, err := jc.Trigger(context.Background(), "metadata_harvest", map[string]any{"collector_id": "c1"}, "manual", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != jobcenter.RunDone {
		t.Fatalf("run status = %s", run.Status)
	}
	if run.Metrics["files_total"] != 1 || run.Metrics["done"] != 1 {
		t.Fatalf("metrics envelope wrong: %v", run.Metrics)
	}
}
