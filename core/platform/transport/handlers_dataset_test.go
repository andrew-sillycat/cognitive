package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/datasupply/ports"
)

func TestDatasetCatalogListsSelectableProfiles(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	dataset, err := domain.NewDataset("ds-contract", "ds_local_upload", "合同样例", domain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.MarkParsed(domain.Schema{Fields: []domain.DatasetField{{Name: "合同金额", Type: "number"}}}, 4)
	dataset.Rows = []map[string]string{
		{"case_id": "case-1", "合同金额": "100", "expected_status": "pass"},
		{"合同金额": "200"},
	}
	dataset.Revision = "profile-abc123"
	dataset.Digest = "sha256:abc123"
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{DatasetRepo: repo})
	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/datasets?status=parsed", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Items []struct {
			ID                  string `json:"id"`
			FieldCount          int    `json:"field_count"`
			Revision            string `json:"revision"`
			Digest              string `json:"digest"`
			EvaluationCaseCount int    `json:"evaluation_case_count"`
		} `json:"items"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 1 || response.Items[0].ID != "ds-contract" || response.Items[0].FieldCount != 1 || response.Items[0].Revision != "profile-abc123" || response.Items[0].Digest != "sha256:abc123" || response.Items[0].EvaluationCaseCount != 1 {
		t.Fatalf("unexpected catalog response: %+v", response)
	}
}

func TestDatasetDetailReturnsImmutableProfileAndBoundedPreview(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	dataset, err := domain.NewDataset("ds-detail", "ds_local_upload", "评测样例", domain.KindFile)
	if err != nil {
		t.Fatal(err)
	}
	dataset.MarkParsed(domain.Schema{Fields: []domain.DatasetField{{Name: "合同金额", Type: "number", MappedTo: "Contract.amount"}}}, 25)
	dataset.Revision = "profile-2"
	dataset.Digest = "sha256:detail"
	for i := 0; i < 25; i++ {
		dataset.Rows = append(dataset.Rows, map[string]string{"合同金额": string(rune('0' + (i % 10)))})
	}
	if err := repo.Save(context.Background(), dataset); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{DatasetRepo: repo})
	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/datasets/ds-detail", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Revision string              `json:"revision"`
		Digest   string              `json:"digest"`
		RowCount int                 `json:"row_count"`
		Rows     []map[string]string `json:"rows"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Revision != "profile-2" || response.Digest != "sha256:detail" || response.RowCount != 25 || len(response.Rows) != 20 {
		t.Fatalf("unexpected dataset detail: %+v", response)
	}
}

func TestDatasetImportCreatesParsedProfile(t *testing.T) {
	repo := infrastructure.NewMemDatasetRepo()
	sources := foundrydatasupply.NewMemDataSupplyStore()
	if err := sources.Create(t.Context(), &foundrydatasupply.DataSourceRecord{ID: "ds_upload", Name: "批次", Category: "file", Type: "upload"}); err != nil {
		t.Fatal(err)
	}
	supply := foundrydatasupply.NewDataSupplyService(sources, nil, nil)
	handler := NewHandler(Deps{DataSupply: supply, DatasetRepo: repo})
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("name", "合同评测批次"); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("data_source_id", "ds_upload"); err != nil {
		t.Fatal(err)
	}
	part, err := form.CreateFormFile("file", "cases.csv")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("id,amount\nA-1,10\nA-2,20\n"))
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/cognitive/datasets/import", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var dataset domain.Dataset
	if err := json.Unmarshal(recorder.Body.Bytes(), &dataset); err != nil {
		t.Fatal(err)
	}
	if dataset.Name != "合同评测批次" || dataset.Status != domain.StatusParsed || dataset.RowCount != 2 || len(dataset.Schema.Fields) != 2 || len(dataset.Rows) != 2 || dataset.Digest == "" || dataset.Revision == "" {
		t.Fatalf("unexpected imported dataset: %+v", dataset)
	}
	items, total, err := repo.List(context.Background(), ports.DatasetQuery{Status: domain.StatusParsed, Page: 1, PageSize: 10})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("catalog after import: total=%d items=%d err=%v", total, len(items), err)
	}
}
