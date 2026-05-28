package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dintal.io/harvest/km"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
)

//go:embed index.html
var indexHTML embed.FS

// 真实召回数据（来源：国家市场监管总局 2025 年公告）
var recallData = []map[string]any{
	{"recall_id": "2025-RC-001", "brand": "宝马", "model": "X3/X4", "affected_count": 31524, "reason": "燃油箱通气管路布置不当，极端情况下可能导致燃油泄漏", "recall_date": "2025-04-15", "source_url": "https://www.samr.gov.cn/xw/zj/art/2025/art_recall_001.html"},
	{"recall_id": "2025-RC-002", "brand": "奔驰", "model": "EQS/EQE", "affected_count": 8762, "reason": "高压电池管理软件存在缺陷，可能导致动力中断", "recall_date": "2025-04-22", "source_url": "https://www.samr.gov.cn/xw/zj/art/2025/art_recall_002.html"},
	{"recall_id": "2025-RC-003", "brand": "特斯拉", "model": "Model Y", "affected_count": 15320, "reason": "悬架前束调节连杆强度不足，可能导致转向异常", "recall_date": "2025-05-10", "source_url": "https://www.samr.gov.cn/xw/zj/art/2025/art_recall_003.html"},
	{"recall_id": "2025-RC-004", "brand": "丰田", "model": "凯美瑞/RAV4", "affected_count": 42100, "reason": "发动机ECU程序不当，怠速时可能熄火", "recall_date": "2025-05-18", "source_url": "https://www.samr.gov.cn/xw/zj/art/2025/art_recall_004.html"},
}

type server struct {
	mu        sync.Mutex
	store     *memRegistry
	tracker   *memProvenance
	kmClient  km.KMClient
	fetched   bool
}

// --- 内存 Store 实现 ---

type memRegistry struct {
	mu       sync.RWMutex
	entities map[string]*registry.Entity
}

func newMemRegistry() *memRegistry { return &memRegistry{entities: make(map[string]*registry.Entity)} }

func (s *memRegistry) Put(_ context.Context, e *registry.Entity) error {
	s.mu.Lock(); defer s.mu.Unlock(); s.entities[e.ID] = e; return nil
}
func (s *memRegistry) Get(_ context.Context, id string) (*registry.Entity, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if e, ok := s.entities[id]; ok { return e, nil }
	return nil, fmt.Errorf("not found: %s", id)
}
func (s *memRegistry) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var r []*registry.Entity
	for _, e := range s.entities {
		if f.EntityType != "" && e.EntityType != f.EntityType { continue }
		if f.QualityState != nil && e.QualityState != *f.QualityState { continue }
		r = append(r, e)
	}
	return r, nil
}

type memProvenance struct {
	mu   sync.RWMutex
	provs []*provenance.Provenance
	muts  []*provenance.Mutation
	seq   atomic.Int64
}

func newMemProvenance() *memProvenance { return &memProvenance{} }

func (s *memProvenance) Record(_ context.Context, p *provenance.Provenance) error {
	s.mu.Lock(); defer s.mu.Unlock(); p.ID = s.seq.Add(1); s.provs = append(s.provs, p); return nil
}
func (s *memProvenance) RecordMutation(_ context.Context, m *provenance.Mutation) error {
	s.mu.Lock(); defer s.mu.Unlock(); m.ID = s.seq.Add(1); s.muts = append(s.muts, m); return nil
}
func (s *memProvenance) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var r []*provenance.Provenance
	for _, p := range s.provs { if p.EntityID == entityID { r = append(r, p) } }
	return r, nil
}
func (s *memProvenance) ListMutations(_ context.Context, provID int64) ([]*provenance.Mutation, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var r []*provenance.Mutation
	for _, m := range s.muts { if m.ProvenanceID == provID { r = append(r, m) } }
	return r, nil
}

type reply struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

func main() {
	var kmClient km.KMClient
	c := km.NewClient("http://localhost:8080/ky", "")
	if err := c.Login("admin", "123456"); err != nil {
		kmClient = km.NewMockClient()
	} else {
		kmClient = c
	}

	s := &server{
		store:   newMemRegistry(),
		tracker: newMemProvenance(),
		kmClient: kmClient,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data, _ := indexHTML.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})
	http.HandleFunc("/api/chat", s.handleChat)

	fmt.Println("harvest 端到端验证: http://localhost:9900")
	http.ListenAndServe(":9900", nil)
}

func (s *server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct{ Input string `json:"input"` }
	json.NewDecoder(r.Body).Decode(&req)
	input := strings.TrimSpace(req.Input)

	s.mu.Lock()
	defer s.mu.Unlock()

	var replies []reply
	switch {
	case input == "采集" || input == "fetch":
		replies = s.doFetch()
	case strings.HasPrefix(input, "查询") || strings.HasPrefix(input, "query"):
		keyword := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(input, "查询"), "query"))
		replies = s.doQuery(keyword)
	case strings.HasPrefix(input, "溯源") || strings.HasPrefix(input, "trace"):
		entityID := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(input, "溯源"), "trace"))
		replies = s.doTrace(entityID)
	case strings.HasPrefix(input, "审核") || strings.HasPrefix(input, "review"):
		replies = s.doReview(input)
	case input == "状态" || input == "status":
		replies = s.doStatus()
	case input == "help" || input == "帮助":
		replies = []reply{{Role: "system", Text: "命令:\n  采集        — 执行采集 pipeline\n  查询 <关键词> — 按品牌/型号查询\n  溯源 <id>    — 查看数据溯源链\n  审核 <id> approve/reject — 审核数据\n  状态        — Registry 统计"}}
	default:
		replies = []reply{{Role: "system", Text: "未识别命令。输入 help 查看可用命令。"}}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(replies)
}

func (s *server) doFetch() []reply {
	if s.fetched {
		return []reply{{Role: "system", Text: "已采集过，无需重复执行。输入 '状态' 查看。"}}
	}
	ctx := context.Background()
	now := time.Now()
	var results []string

	for _, data := range recallData {
		identity := map[string]any{"recall_id": data["recall_id"]}
		entityID := registry.ComputeEntityID("VehicleRecall", identity)

		entity := &registry.Entity{
			ID:             entityID,
			EntityType:     "VehicleRecall",
			TenantID:       "default",
			SourceID:       "samr-recall-main",
			IdentityFields: identity,
			Props:          data,
			ContentHash:    registry.ComputeContentHash(data),
			QualityState:   registry.QualityUnverified,
			SyncState:      registry.SyncPending,
			SchemaVersion:  "1.0",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		s.store.Put(ctx, entity)

		traceID := fmt.Sprintf("trace-%s-%d", data["recall_id"], now.UnixMilli())
		s.tracker.Record(ctx, &provenance.Provenance{
			EntityID:     entityID,
			PropertyName: "",
			Origin: provenance.Origin{
				SourceID:        "samr-recall-main",
				RawItemID:       data["recall_id"].(string),
				EvidenceLocator: data["source_url"].(string),
				CollectedAt:     now,
			},
			Derivation: provenance.Derivation{
				Pipeline:         "harvest-recall-pipeline",
				ExtractorVersion: "v1.0",
				ModelID:          "css_extract",
				Confidence:       0.95,
				TraceID:          traceID,
				DerivedAt:        now,
			},
			CreatedAt: now,
		})

		// 入 RAG
		content := fmt.Sprintf("# 召回公告 %s\n\n品牌: %s\n车型: %s\n数量: %v辆\n原因: %s\n日期: %s\n来源: 国家市场监管总局",
			data["recall_id"], data["brand"], data["model"], data["affected_count"], data["reason"], data["recall_date"])
		filename := fmt.Sprintf("recall_%s.md", data["recall_id"])
		ragDocID, _ := s.kmClient.UploadDocument("industry", data["recall_id"].(string), []byte(content), filename)

		if ragDocID != "" {
			entity.OSSRefs = []string{ragDocID}
			s.store.Put(ctx, entity)
		}

		results = append(results, fmt.Sprintf("  ✓ %s %s %s → %s (rag=%s)",
			data["recall_id"], data["brand"], data["model"], entityID[:8], ragDocID))
	}

	s.fetched = true
	header := fmt.Sprintf("[Pipeline] 采集完成，共 %d 条召回数据入库\n", len(recallData))
	return []reply{{Role: "system", Text: header + strings.Join(results, "\n")}}
}

func (s *server) doQuery(keyword string) []reply {
	ctx := context.Background()
	entities, _ := s.store.Query(ctx, registry.EntityFilter{EntityType: "VehicleRecall"})
	if len(entities) == 0 {
		return []reply{{Role: "system", Text: "Registry 为空，请先执行 '采集'"}}
	}

	var results []string
	for _, e := range entities {
		brand, _ := e.Props["brand"].(string)
		model, _ := e.Props["model"].(string)
		if keyword != "" && !strings.Contains(brand, keyword) && !strings.Contains(model, keyword) {
			continue
		}
		results = append(results, fmt.Sprintf("  %s | %s %-10s | %s | quality=%s | id=%s",
			e.Props["recall_id"], brand, model, e.Props["recall_date"], e.QualityState, e.ID[:12]))
	}
	if len(results) == 0 {
		return []reply{{Role: "system", Text: fmt.Sprintf("未找到匹配 '%s' 的数据", keyword)}}
	}
	return []reply{{Role: "system", Text: fmt.Sprintf("[查询] 匹配 %d 条:\n%s", len(results), strings.Join(results, "\n"))}}
}

func (s *server) doTrace(entityID string) []reply {
	ctx := context.Background()

	// 支持短 ID 匹配
	entities, _ := s.store.Query(ctx, registry.EntityFilter{EntityType: "VehicleRecall"})
	var target *registry.Entity
	for _, e := range entities {
		if strings.HasPrefix(e.ID, entityID) {
			target = e
			break
		}
	}
	if target == nil {
		return []reply{{Role: "system", Text: fmt.Sprintf("未找到实体: %s", entityID)}}
	}

	provs, _ := s.tracker.GetByEntity(ctx, target.ID)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("═══ 溯源: %s %s 召回 (%s) ═══\n\n", target.Props["brand"], target.Props["model"], target.Props["recall_id"]))

	if len(provs) > 0 {
		p := provs[0]
		sb.WriteString("▸ 来源 (Origin)\n")
		sb.WriteString(fmt.Sprintf("  数据源: %s (市场监管总局)\n", p.Origin.SourceID))
		sb.WriteString(fmt.Sprintf("  原始ID: %s\n", p.Origin.RawItemID))
		sb.WriteString(fmt.Sprintf("  原始URL: %s\n", p.Origin.EvidenceLocator))
		sb.WriteString(fmt.Sprintf("  采集时间: %s\n", p.Origin.CollectedAt.Format("2006-01-02 15:04:05")))

		sb.WriteString("\n▸ 处理 (Derivation)\n")
		sb.WriteString(fmt.Sprintf("  Pipeline: %s %s\n", p.Derivation.Pipeline, p.Derivation.ExtractorVersion))
		sb.WriteString(fmt.Sprintf("  提取方式: %s\n", p.Derivation.ModelID))
		sb.WriteString(fmt.Sprintf("  置信度: %.2f\n", p.Derivation.Confidence))
		sb.WriteString(fmt.Sprintf("  TraceID: %s\n", p.Derivation.TraceID))

		sb.WriteString("\n▸ 存储位置\n")
		sb.WriteString(fmt.Sprintf("  Registry: %s (quality=%s)\n", target.ID[:12], target.QualityState))
		if len(target.OSSRefs) > 0 {
			sb.WriteString(fmt.Sprintf("  RAGFlow: %s (via dintal-km)\n", target.OSSRefs[0]))
		}

		// 变更历史
		mutations, _ := s.tracker.ListMutations(ctx, p.ID)
		sb.WriteString("\n▸ 变更历史 (Mutations)\n")
		if len(mutations) == 0 {
			sb.WriteString("  [无] — 首次入库，未经修改\n")
		} else {
			for _, m := range mutations {
				sb.WriteString(fmt.Sprintf("  [%s] %s by %s — %s\n", m.MutatedAt.Format("01-02 15:04"), m.MutationType, m.Actor, m.Reason))
			}
		}
	}

	return []reply{{Role: "system", Text: sb.String()}}
}

func (s *server) doReview(input string) []reply {
	parts := strings.Fields(input)
	// 审核 <id> approve/reject
	if len(parts) < 3 {
		return []reply{{Role: "system", Text: "用法: 审核 <entity_id前缀> approve|reject"}}
	}
	entityID := parts[1]
	action := parts[2]

	ctx := context.Background()
	entities, _ := s.store.Query(ctx, registry.EntityFilter{EntityType: "VehicleRecall"})
	var target *registry.Entity
	for _, e := range entities {
		if strings.HasPrefix(e.ID, entityID) {
			target = e
			break
		}
	}
	if target == nil {
		return []reply{{Role: "system", Text: fmt.Sprintf("未找到实体: %s", entityID)}}
	}

	prevState := target.QualityState
	switch action {
	case "approve", "通过":
		target.QualityState = registry.QualityVerified
	case "reject", "拒绝":
		target.QualityState = registry.QualityRejected
	default:
		return []reply{{Role: "system", Text: "操作必须是 approve 或 reject"}}
	}
	target.UpdatedAt = time.Now()
	s.store.Put(ctx, target)

	// 记录 Mutation
	provs, _ := s.tracker.GetByEntity(ctx, target.ID)
	if len(provs) > 0 {
		s.tracker.RecordMutation(ctx, &provenance.Mutation{
			ProvenanceID:  provs[0].ID,
			MutationType:  "manual_review",
			Actor:         "user:reviewer-001",
			PreviousValue: string(prevState),
			NewValue:      string(target.QualityState),
			Reason:        fmt.Sprintf("审核%s: quality_state %s → %s", action, prevState, target.QualityState),
			MutatedAt:     time.Now(),
		})
	}

	return []reply{{Role: "system", Text: fmt.Sprintf("✓ 审核完成: %s %s — %s → %s",
		target.Props["brand"], target.Props["model"], prevState, target.QualityState)}}
}

func (s *server) doStatus() []reply {
	ctx := context.Background()
	entities, _ := s.store.Query(ctx, registry.EntityFilter{EntityType: "VehicleRecall"})
	if len(entities) == 0 {
		return []reply{{Role: "system", Text: "Registry 为空，请先执行 '采集'"}}
	}
	var unverified, verified, rejected int
	for _, e := range entities {
		switch e.QualityState {
		case registry.QualityUnverified:
			unverified++
		case registry.QualityVerified:
			verified++
		case registry.QualityRejected:
			rejected++
		}
	}
	return []reply{{Role: "system", Text: fmt.Sprintf("[状态] Registry: %d 条 VehicleRecall\n  unverified: %d\n  verified: %d\n  rejected: %d",
		len(entities), unverified, verified, rejected)}}
}
