package transport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/ports"
	"github.com/google/uuid"
)

// handleDatasetImport turns the existing bounded file analyser into an
// immutable Factory dataset profile. CSV/JSON are immediately selectable;
// Excel is retained as parsing until a real spreadsheet parser is configured.
func (s *server) handleDatasetImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DataSupply == nil || s.deps.DatasetRepo == nil {
		http.Error(w, "dataset import is not configured", http.StatusNotImplemented)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "file too large or invalid multipart form", http.StatusRequestEntityTooLarge)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, 10<<20+1))
	if err != nil || len(content) > 10<<20 {
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return
	}
	filename := filepath.Base(header.Filename)
	analysis, err := s.deps.DataSupply.AnalyzeFile(r.Context(), filename, strings.NewReader(string(content)), r.FormValue("name"))
	if err != nil {
		if _, ok := err.(*foundrydatasupply.ImportFormatError); ok {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	dataSourceID := strings.TrimSpace(r.FormValue("data_source_id"))
	if dataSourceID == "" {
		dataSourceID = "ds_local_upload"
	}
	status := domain.StatusParsed
	if strings.EqualFold(analysis.SuggestedType, "Excel") && len(analysis.Fields) == 0 {
		status = domain.StatusParsing
	}
	now := time.Now().UTC()
	dataset := &domain.Dataset{
		ID:           "dataset-" + uuid.NewString(),
		DataSourceID: dataSourceID,
		Name:         analysis.SuggestedName,
		Kind:         domain.KindFile,
		Status:       status,
		RowCount:     analysis.RowCount,
		Rows:         analysis.Rows,
		Revision:     strings.TrimSpace(r.FormValue("revision")),
		SourceMtime:  now.Format(time.RFC3339),
		SourceSize:   int64(len(content)),
		Provenance: domain.Provenance{
			DataSourceID: dataSourceID,
			Kind:         domain.KindFile,
			AcquiredAt:   now.Format(time.RFC3339),
			BlobRef:      "upload://" + filename,
		},
		UpdatedAt: now.Format(time.RFC3339),
	}
	if name := strings.TrimSpace(r.FormValue("name")); name != "" {
		dataset.Name = name
	}
	fields := make([]domain.DatasetField, 0, len(analysis.Fields))
	for _, field := range analysis.Fields {
		fields = append(fields, domain.DatasetField{Name: field.Name, Type: field.Type, Sample: field.Sample})
	}
	dataset.Schema = domain.Schema{Fields: fields}
	if dataset.Revision == "" {
		dataset.Revision = fmt.Sprintf("profile-%d", now.UnixNano())
	}
	digest := sha256.Sum256(content)
	dataset.Digest = "sha256:" + hex.EncodeToString(digest[:])
	if err := s.deps.DatasetRepo.Save(r.Context(), dataset); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSONStatus(w, http.StatusCreated, dataset)
}

// handleDatasetDetail returns one immutable profile snapshot. The endpoint is
// deliberately read-only: ingestion and revision creation remain owned by
// the collector/data-supply pipeline.
func (s *server) handleDatasetDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DatasetRepo == nil {
		http.Error(w, "dataset catalog not configured", http.StatusNotImplemented)
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/cognitive/datasets/"), "/")
	if id == "" || strings.Contains(id, "/") {
		http.Error(w, "dataset id required", http.StatusBadRequest)
		return
	}
	item, err := s.deps.DatasetRepo.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, "dataset not found", http.StatusNotFound)
		return
	}
	// Keep the preview bounded even if a collector stored a larger sample.
	rows := item.Rows
	if len(rows) > 20 {
		rows = rows[:20]
	}
	response := struct {
		ID                  string              `json:"id"`
		DataSourceID        string              `json:"data_source_id"`
		Name                string              `json:"name"`
		Kind                string              `json:"kind"`
		Status              string              `json:"status"`
		RowCount            int                 `json:"row_count"`
		Schema              domain.Schema       `json:"schema"`
		Rows                []map[string]string `json:"rows,omitempty"`
		Provenance          domain.Provenance   `json:"provenance"`
		Revision            string              `json:"revision,omitempty"`
		Digest              string              `json:"digest,omitempty"`
		SourceMtime         string              `json:"source_mtime,omitempty"`
		SourceSize          int64               `json:"source_size,omitempty"`
		EvaluationCaseCount int                 `json:"evaluation_case_count"`
		UsageTags           []string            `json:"usage_tags,omitempty"`
		UpdatedAt           string              `json:"updated_at,omitempty"`
	}{
		ID: item.ID, DataSourceID: item.DataSourceID, Name: item.Name,
		Kind: string(item.Kind), Status: string(item.Status), RowCount: item.RowCount,
		Schema: item.Schema, Rows: rows, Provenance: item.Provenance,
		Revision: item.Revision, Digest: item.Digest, SourceMtime: item.SourceMtime, SourceSize: item.SourceSize, EvaluationCaseCount: datasetEvaluationCaseCount(item.Rows), UsageTags: item.UsageTags,
		UpdatedAt: item.UpdatedAt,
	}
	writeJSON(w, response)
}

// handleDatasetCatalog exposes the read-only dataset catalog used by the
// Factory validation context. Dataset creation and ingestion remain owned by
// the data supply/collector APIs; this endpoint only returns selectable
// datasets and their current profile metadata.
func (s *server) handleDatasetCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.DatasetRepo == nil {
		http.Error(w, "dataset catalog not configured", http.StatusNotImplemented)
		return
	}
	page, pageSize := 1, 50
	if value, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && value > 0 {
		page = value
	}
	if value, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil && value > 0 && value <= 200 {
		pageSize = value
	}
	items, total, err := s.deps.DatasetRepo.List(r.Context(), ports.DatasetQuery{
		DataSourceID: r.URL.Query().Get("data_source_id"),
		Kind:         domain.DatasetKind(r.URL.Query().Get("kind")),
		Status:       domain.DatasetStatus(r.URL.Query().Get("status")),
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	response := struct {
		Items []datasetCatalogItem `json:"items"`
		Total int                  `json:"total"`
		Page  int                  `json:"page"`
		Limit int                  `json:"page_size"`
	}{Items: make([]datasetCatalogItem, 0, len(items)), Total: total, Page: page, Limit: pageSize}
	for _, item := range items {
		if item == nil {
			continue
		}
		response.Items = append(response.Items, datasetCatalogItem{
			ID: item.ID, DataSourceID: item.DataSourceID, Name: item.Name,
			Kind: string(item.Kind), Status: string(item.Status), RowCount: item.RowCount,
			FieldCount: len(item.Schema.Fields), SampleCount: len(item.Rows), EvaluationCaseCount: datasetEvaluationCaseCount(item.Rows), Revision: item.Revision, Digest: item.Digest, UpdatedAt: item.UpdatedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response)
}

type datasetCatalogItem struct {
	ID                  string `json:"id"`
	DataSourceID        string `json:"data_source_id"`
	Name                string `json:"name"`
	Kind                string `json:"kind"`
	Status              string `json:"status"`
	RowCount            int    `json:"row_count"`
	FieldCount          int    `json:"field_count"`
	SampleCount         int    `json:"sample_count"`
	EvaluationCaseCount int    `json:"evaluation_case_count"`
	Revision            string `json:"revision,omitempty"`
	Digest              string `json:"digest,omitempty"`
	UpdatedAt           string `json:"updated_at,omitempty"`
}

// datasetEvaluationCaseCount is deliberately convention based. A dataset is
// an ordinary data asset until a row contains an explicit expected answer;
// only those rows are selectable as deterministic evaluation cases.
func datasetEvaluationCaseCount(rows []map[string]string) int {
	count := 0
	for _, row := range rows {
		if row == nil {
			continue
		}
		if strings.TrimSpace(row["expected_status"]) != "" || strings.TrimSpace(row["expected"]) != "" {
			count++
		}
	}
	return count
}
