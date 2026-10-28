// Package agentops 把 reasoning.ReasoningTrace 上报到 dintal-agentops（Langfuse v3）。
//
// 协议：POST /api/public/ingestion，HTTP Basic auth（publicKey:secretKey）。
// 单次上报包含若干离散事件：trace-create / observation-create / score-create。
// 客户端 fire-and-forget——网络/解析失败只记 warning，不阻塞 Q&A 主链路。
package agentops

import (
	"time"
)

// Event 是发到 /api/public/ingestion 批次中的单条事件。
// 与 Langfuse ingestion API 的 BatchItem 形态保持一致：每条事件含 id/timestamp/type/body。
type Event struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Body      any       `json:"body"`
}

// TraceBody 对应 trace-create 事件 body —— 一次问答的根记录。
type TraceBody struct {
	ID          string         `json:"id"`
	Timestamp   time.Time      `json:"timestamp"`
	Name        string         `json:"name,omitempty"`
	UserID      string         `json:"userId,omitempty"`
	SessionID   string         `json:"sessionId,omitempty"`
	Input       any            `json:"input,omitempty"`
	Output      any            `json:"output,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Tags        []string       `json:"tags,omitempty"`
	Environment string         `json:"environment,omitempty"`
}

// ObservationBody 对应 observation-create 事件 body —— 一个 plan step / tool call / 规则求值。
type ObservationBody struct {
	ID                  string         `json:"id"`
	TraceID             string         `json:"traceId"`
	ParentObservationID string         `json:"parentObservationId,omitempty"`
	Type                string         `json:"type"` // SPAN / EVENT / GENERATION
	Name                string         `json:"name,omitempty"`
	StartTime           time.Time      `json:"startTime,omitempty"`
	EndTime             *time.Time     `json:"endTime,omitempty"`
	Input               any            `json:"input,omitempty"`
	Output              any            `json:"output,omitempty"`
	Metadata            map[string]any `json:"metadata,omitempty"`
	Level               string         `json:"level,omitempty"` // DEBUG / DEFAULT / WARNING / ERROR
	StatusMessage       string         `json:"statusMessage,omitempty"`
}

// ScoreBody 对应 score-create 事件 body。我们用它表达 Confidence。
type ScoreBody struct {
	ID       string  `json:"id"`
	TraceID  string  `json:"traceId"`
	Name     string  `json:"name"`
	Value    float64 `json:"value"`
	DataType string  `json:"dataType"` // NUMERIC / CATEGORICAL / BOOLEAN
	Comment  string  `json:"comment,omitempty"`
}

// Batch 是 ingestion 端点的请求体根。
type Batch struct {
	Batch    []Event        `json:"batch"`
	Metadata map[string]any `json:"metadata,omitempty"`
}
