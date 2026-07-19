// Package ragflow 是 RAGFlow HTTP API 的薄客户端。
// 它只做 HTTP 往返和 JSON 解码，不含任何业务逻辑；业务 ID 与 RAGFlow ID 的
// 映射由 store.go + binding.go 负责。换 Provider 时只替换本包。
package ragflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 60 * time.Second},
	}
}

type Dataset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ChunkMethod string `json:"chunk_method"`
}

type Document struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	DatasetID string `json:"dataset_id"`
}

type Chunk struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("ragflow: marshal body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ragflow: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ragflow: read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ragflow: %s %s: http %d: %s", method, path, resp.StatusCode, string(payload))
	}
	return payload, nil
}

func decodeCode(payload []byte) error {
	var ar apiResponse
	if err := json.Unmarshal(payload, &ar); err != nil {
		return fmt.Errorf("ragflow: decode response: %w", err)
	}
	if ar.Code != 0 {
		return fmt.Errorf("ragflow: code=%d message=%s", ar.Code, ar.Message)
	}
	return nil
}

func (c *Client) CreateDataset(ctx context.Context, name, chunkMethod string) (Dataset, error) {
	body := map[string]string{"name": name, "chunk_method": chunkMethod}
	payload, err := c.do(ctx, http.MethodPost, "/api/v1/datasets", body)
	if err != nil {
		return Dataset{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Dataset{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var ds Dataset
	if err := json.Unmarshal(ar.Data, &ds); err != nil {
		return Dataset{}, fmt.Errorf("ragflow: decode dataset: %w", err)
	}
	return ds, nil
}

func (c *Client) CreateEmptyDocument(ctx context.Context, datasetID, name string) (Document, error) {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents?type=empty"
	payload, err := c.do(ctx, http.MethodPost, path, map[string]string{"name": name})
	if err != nil {
		return Document{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Document{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var docs []Document
	if err := json.Unmarshal(ar.Data, &docs); err != nil || len(docs) == 0 {
		return Document{}, fmt.Errorf("ragflow: decode document list: %w", err)
	}
	return docs[0], nil
}

type AddChunkRequest struct {
	Content           string   `json:"content"`
	ImportantKeywords []string `json:"important_keywords,omitempty"`
	Questions         []string `json:"questions,omitempty"`
}

func (c *Client) AddChunk(ctx context.Context, datasetID, documentID, content string, keywords []string) (Chunk, error) {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents/" + url.PathEscape(documentID) + "/chunks"
	payload, err := c.do(ctx, http.MethodPost, path, AddChunkRequest{Content: content, ImportantKeywords: keywords})
	if err != nil {
		return Chunk{}, err
	}
	if err := decodeCode(payload); err != nil {
		return Chunk{}, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var wrapper struct {
		Chunk Chunk `json:"chunk"`
	}
	if err := json.Unmarshal(ar.Data, &wrapper); err != nil {
		return Chunk{}, fmt.Errorf("ragflow: decode add-chunk: %w", err)
	}
	return wrapper.Chunk, nil
}

func (c *Client) DeleteChunks(ctx context.Context, datasetID, documentID string, chunkIDs []string, deleteAll bool) error {
	path := "/api/v1/datasets/" + url.PathEscape(datasetID) + "/documents/" + url.PathEscape(documentID) + "/chunks"
	body := map[string]any{}
	if deleteAll {
		body["delete_all"] = true
	} else {
		body["chunk_ids"] = chunkIDs
	}
	payload, err := c.do(ctx, http.MethodDelete, path, body)
	if err != nil {
		return err
	}
	return decodeCode(payload)
}

type RetrievalRequest struct {
	Question            string   `json:"question"`
	DatasetIDs          []string `json:"dataset_ids,omitempty"`
	DocumentIDs         []string `json:"document_ids,omitempty"`
	TopK                int      `json:"top_k,omitempty"`
	SimilarityThreshold float64  `json:"similarity_threshold,omitempty"`
	VectorWeight        float64  `json:"vector_similarity_weight,omitempty"`
	Keyword             bool     `json:"keyword,omitempty"`
}

type RetrievalHit struct {
	ChunkID    string  `json:"id"`
	Content    string  `json:"content"`
	DocumentID string  `json:"document_id"`
	DatasetID  string  `json:"dataset_id"`
	Score      float64 `json:"similarity"`
	DocName    string  `json:"docnm_kwd"`
}

func (c *Client) Retrieval(ctx context.Context, req RetrievalRequest) ([]RetrievalHit, error) {
	payload, err := c.do(ctx, http.MethodPost, "/api/v1/retrieval", req)
	if err != nil {
		return nil, err
	}
	if err := decodeCode(payload); err != nil {
		return nil, err
	}
	var ar apiResponse
	_ = json.Unmarshal(payload, &ar)
	var wrapper struct {
		Chunks []RetrievalHit `json:"chunks"`
	}
	if err := json.Unmarshal(ar.Data, &wrapper); err != nil {
		return nil, fmt.Errorf("ragflow: decode retrieval: %w", err)
	}
	return wrapper.Chunks, nil
}
