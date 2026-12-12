package km

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// KMClient dintal-km HTTP 客户端接口
type KMClient interface {
	UploadDocument(kbID, title string, content []byte, filename string) (docID string, err error)
	GetParseStatus(docID string) (status int, progress int, err error)
	Retrieval(question, kbID string, topK int) ([]RetrievalChunk, error)
}

// RetrievalChunk RAG 检索结果
type RetrievalChunk struct {
	Content string  `json:"content"`
	DocName string  `json:"doc_name"`
	DocID   string  `json:"doc_id"`
	Score   float64 `json:"score"`
	ChunkID string  `json:"chunk_id"`
}

// Client dintal-km HTTP 实现
type Client struct {
	BaseURL string
	RagURL  string // de-ragkw 地址，如 http://localhost:9380
	Token   string
	HTTP    *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		RagURL:  "http://localhost:9380",
		Token:   token,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// Login 通过 mLogin 接口获取 JWT token（无需验证码）
func (c *Client) Login(username, password string) error {
	payload, _ := json.Marshal(map[string]string{"username": username, "password": password})
	resp, err := c.HTTP.Post(c.BaseURL+"/sys/mLogin", "application/json", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Success bool `json:"success"`
		Result  struct {
			Token string `json:"token"`
		} `json:"result"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}
	if !result.Success {
		return fmt.Errorf("login failed: %s", result.Message)
	}
	c.Token = result.Result.Token
	return nil
}

// Ping 检查 dintal-km 是否可达
func (c *Client) Ping() error {
	req, _ := http.NewRequest("GET", c.BaseURL+"/sys/health", nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// UploadDocument 上传文档到 dintal-km（个人知识库）
func (c *Client) UploadDocument(kbID, title string, content []byte, filename string) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	fw.Write(content)
	w.WriteField("organizationId", "")
	w.Close()

	req, _ := http.NewRequest("POST", c.BaseURL+"/KM/kmDoc/uploadDoc", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Access-Token", c.Token)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Success bool   `json:"success"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if !result.Success {
		return "", fmt.Errorf("km error: %s", result.Message)
	}
	return fmt.Sprintf("km-doc-uploaded(%s)", filename), nil
}

// GetParseStatus 查询文档解析状态
func (c *Client) GetParseStatus(docID string) (int, int, error) {
	req, _ := http.NewRequest("GET", c.BaseURL+"/KM/kmDoc/parseStatus?docId="+docID, nil)
	req.Header.Set("X-Access-Token", c.Token)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Code   int `json:"code"`
		Result struct {
			RagStatus int `json:"ragStatus"`
			Progress  int `json:"progress"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, 0, err
	}
	return result.Result.RagStatus, result.Result.Progress, nil
}

// Retrieval 调用 de-ragkw 语义检索
func (c *Client) Retrieval(question, kbID string, topK int) ([]RetrievalChunk, error) {
	payload, _ := json.Marshal(map[string]any{
		"question":                 question,
		"kb_id":                    kbID,
		"top_k":                    topK,
		"similarity_threshold":     0.2,
		"vector_similarity_weight": 0.3,
	})
	req, _ := http.NewRequest("POST", c.RagURL+"/v1/de/retrieval_v2", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("retrieval request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Code int `json:"code"`
		Data struct {
			Chunks []struct {
				Content    string  `json:"content_with_weight"`
				DocName    string  `json:"docnm_kwd"`
				DocID      string  `json:"doc_id"`
				ChunkID    string  `json:"chunk_id"`
				Similarity float64 `json:"similarity"`
			} `json:"chunks"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse retrieval response: %w", err)
	}

	chunks := make([]RetrievalChunk, len(result.Data.Chunks))
	for i, c := range result.Data.Chunks {
		chunks[i] = RetrievalChunk{Content: c.Content, DocName: c.DocName, DocID: c.DocID, ChunkID: c.ChunkID, Score: c.Similarity}
	}
	return chunks, nil
}
