package domain

import "testing"

// 不变量：DataSourceID 恒非空。
func TestNewDataset_SourceRequired(t *testing.T) {
	if _, err := NewDataset("d1", "", "x", KindFile); err != ErrDatasetSourceRequired {
		t.Fatalf("want ErrDatasetSourceRequired, got %v", err)
	}
}

func TestNewDataset_IDRequired(t *testing.T) {
	if _, err := NewDataset("", "ds_local_upload", "x", KindFile); err != ErrDatasetIDRequired {
		t.Fatalf("want ErrDatasetIDRequired, got %v", err)
	}
}

func TestNewDataset_OK(t *testing.T) {
	d, err := NewDataset("d1", "ds_local_upload", "Q2预算.xlsx", KindFile)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != StatusParsing {
		t.Fatalf("new dataset should be parsing, got %s", d.Status)
	}
}

// 不变量：failed 必带 ErrorReason。
func TestMarkFailed_NeedsReason(t *testing.T) {
	d, _ := NewDataset("d1", "ds_local_upload", "x", KindFile)
	if err := d.MarkFailed(""); err != ErrFailedNeedsReason {
		t.Fatalf("empty reason must fail, got %v", err)
	}
	if err := d.MarkFailed("ofd 解析超时"); err != nil {
		t.Fatal(err)
	}
	if d.Status != StatusFailed || d.Schema.ErrorReason == "" {
		t.Fatal("failed must carry reason")
	}
}

func TestMarkParsed(t *testing.T) {
	d, _ := NewDataset("d1", "ds_local_upload", "x", KindFile)
	d.MarkParsed(Schema{Fields: []DatasetField{{Name: "col1", Type: "string"}}}, 100)
	if d.Status != StatusParsed || d.RowCount != 100 || len(d.Schema.Fields) != 1 {
		t.Fatal("parsed not applied")
	}
}

// Validate 拦截 failed 无 reason。
func TestValidate_FailedNoReason(t *testing.T) {
	d := &Dataset{ID: "d1", DataSourceID: "s1", Status: StatusFailed}
	if err := d.Validate(); err != ErrFailedNeedsReason {
		t.Fatalf("want ErrFailedNeedsReason, got %v", err)
	}
}
