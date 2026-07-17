package agentops

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client 把事件批次推到 agentops 的 ingestion 端点。
// 失败语义：调用方 fire-and-forget；Client.Ingest 返回 error，由调用方决定是否记 warning。
type Client struct {
	baseURL    string
	authHeader string
	http       *http.Client
}

// NewClient 当 baseURL/publicKey/secretKey 任一为空时返回 nil。
// nil Client 在 AskService 里被识别为 "未配置"，跳过上报。
func NewClient(baseURL, publicKey, secretKey string) *Client {
	if baseURL == "" || publicKey == "" || secretKey == "" {
		return nil
	}
	cred := publicKey + ":" + secretKey
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		authHeader: "Basic " + base64.StdEncoding.EncodeToString([]byte(cred)),
		http:       &http.Client{Timeout: 5 * time.Second},
	}
}

// Ingest 发送一个批次。
// agentops 端点返回 207 + per-event 状态；本方法只负责整体 HTTP 成功与否，不解析 per-event 错误（fire-and-forget）。
func (c *Client) Ingest(ctx context.Context, events []Event) error {
	if c == nil || len(events) == 0 {
		return nil
	}
	payload, err := json.Marshal(Batch{Batch: events})
	if err != nil {
		return fmt.Errorf("agentops marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/public/ingestion", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("agentops new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.authHeader)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("agentops post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("agentops ingest status=%d body=%s", resp.StatusCode, body)
	}
	return nil
}
