package ask

import (
	"context"
	"fmt"
	"log"
	"time"

	"dintal.io/harvest/aip/observability/agentops"
	"dintal.io/harvest/aip/reasoning"
)

// QAIndexRecord 是问答索引一行，后端无关。
// 旧实现直接复用 ontology store/mysql.QAIndexRecord，使 QAIndexWriter 与 mysql 后端耦合；
// 认知中心切 sqlite 后改为本地类型，由各后端装配层（cmd 层薄适配器）在 mysql/sqlite
// 的同名 record 之间翻译。字段与两侧 store 的 QAIndexRecord 逐字一致。
type QAIndexRecord struct {
	TraceID    string
	TenantID   string
	EntityType string
	EntityID   string
	Intent     string
	UserID     string
	OccurredAt time.Time
}

// QAIndexWriter 把问答 trace 与实体的反查关系登记到 ontology 索引表。
// AskService 通过该接口写入，避免直接操作 *sql.DB（保持 harvest -> ontology 单向依赖）。
type QAIndexWriter interface {
	Insert(ctx context.Context, records []QAIndexRecord) error
}

// AskService 是 /api/ask 后端的编排层。
//
// 职责：
//  1. 调用 reasoning.Engine.Ask 拿到 AskResult
//  2. 同步把 trace 涉及的实体写入 qa_entity_index（要立刻可反查）
//  3. 异步把完整 trace 上报到 agentops（fire-and-forget）
//
// agentops 客户端可以为 nil，表示未配置上报；此时只走索引写入。
type AskService struct {
	engine   *reasoning.Engine
	agentops *agentops.Client
	qaIndex  QAIndexWriter
	now      func() time.Time
}

func NewAskService(engine *reasoning.Engine, client *agentops.Client, qaIndex QAIndexWriter) *AskService {
	return &AskService{engine: engine, agentops: client, qaIndex: qaIndex, now: time.Now}
}

type AskRequest struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id,omitempty"`
	Query    string `json:"query"`
}

type AskResponse struct {
	TraceID string                    `json:"trace_id"`
	Answer  reasoning.ReasoningAnswer `json:"answer"`
	Trace   reasoning.ReasoningTrace  `json:"trace"`
}

func (s *AskService) Ask(ctx context.Context, req AskRequest) (*AskResponse, error) {
	if s.engine == nil {
		return nil, fmt.Errorf("ask: reasoning engine is nil")
	}
	if req.Query == "" {
		return nil, fmt.Errorf("ask: query is empty")
	}
	tenantID := req.TenantID
	if tenantID == "" {
		tenantID = "default"
	}

	result, err := s.engine.Ask(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("ask: engine: %w", err)
	}

	if s.qaIndex != nil {
		records := BuildQAIndexRecords(result.Trace, tenantID, req.UserID, s.now())
		if err := s.qaIndex.Insert(ctx, records); err != nil {
			return nil, fmt.Errorf("ask: qa index: %w", err)
		}
	}

	if s.agentops != nil {
		events := agentops.MapReasoningTrace(agentops.MapInput{
			Trace:    result.Trace,
			Answer:   result.Answer,
			TenantID: tenantID,
			UserID:   req.UserID,
		})
		go func(events []agentops.Event) {
			// fire-and-forget: 用独立 ctx，避免 HTTP handler 提前结束 ctx 后 cancel 上报
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.agentops.Ingest(bgCtx, events); err != nil {
				log.Printf("agentops ingest warning: %v", err)
			}
		}(events)
	}

	return &AskResponse{
		TraceID: result.Trace.TraceID,
		Answer:  result.Answer,
		Trace:   result.Trace,
	}, nil
}

func BuildQAIndexRecords(trace reasoning.ReasoningTrace, tenantID, userID string, occurredAt time.Time) []QAIndexRecord {
	if trace.TraceID == "" {
		return nil
	}
	intent := string(trace.Intent.Goal)
	seen := make(map[string]struct{})
	var records []QAIndexRecord
	for _, target := range trace.Intent.TargetObjects {
		if target.EntityType == "" || target.ObjectID == "" {
			continue
		}
		key := target.EntityType + "/" + target.ObjectID
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		records = append(records, QAIndexRecord{
			TraceID:    trace.TraceID,
			TenantID:   tenantID,
			EntityType: target.EntityType,
			EntityID:   target.ObjectID,
			Intent:     intent,
			UserID:     userID,
			OccurredAt: occurredAt,
		})
	}
	return records
}
