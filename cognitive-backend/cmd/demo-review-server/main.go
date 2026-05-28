package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"dintal.io/harvest/review"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/store/mysql"

	_ "github.com/go-sql-driver/mysql"
)

var (
	store   registry.RegistryStore
	tracker provenance.Tracker
	queue   *review.Queue
	trigger *review.Trigger
	vp      *review.VerdictProcessor
)

func main() {
	dsn := envOr("HARVEST_DSN", "harvest:harvest_pass@tcp(127.0.0.1:13306)/dintal_harvest?parseTime=true")
	db, err := sql.Open("mysql", dsn)

	useMem := false
	if err != nil {
		useMem = true
	} else {
		db.SetMaxOpenConns(5)
		if err := db.PingContext(context.Background()); err != nil {
			log.Printf("MySQL unavailable (%v), using in-memory store", err)
			useMem = true
		}
	}

	if !useMem {
		if err := mysql.Migrate(context.Background(), db); err != nil {
			log.Printf("migrate failed (%v), using in-memory store", err)
			useMem = true
		}
	}

	if useMem {
		ms := newMemStore()
		store = ms
		tracker = newMemTracker()
		seedMemData(ms)
	} else {
		store = mysql.NewRegistryStore(db)
		tracker = mysql.NewProvenanceStore(db)
		seedTestData(db)
	}
	queue = review.NewQueue()
	identity := review.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)

	rules := []*review.ReviewRule{
		{EntityType: "VehicleRecall", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "recall-domain", SLAHours: 2, Priority: review.PriorityHigh},
		{EntityType: "VehicleTrim", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "price-domain", SLAHours: 24, Priority: review.PriorityNormal},
		{EntityType: "SubsidyPolicy", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.85}}, SkillTag: "policy-domain", SLAHours: 8, Priority: review.PriorityHigh},
	}
	trigger = review.NewTrigger(rules, queue, assigner)
	vp = review.NewVerdictProcessor(store, tracker, queue)

	// 插入测试数据
	seedTestData(db)

	// HTTP API
	http.HandleFunc("/api/review/queue", handleQueue)
	http.HandleFunc("/api/review/entity/", handleEntity)
	http.HandleFunc("/api/review/verdict", handleVerdict)
	http.HandleFunc("/api/review/stats", handleStats)
	http.HandleFunc("/api/review/seed", handleSeed)

	// 静态文件
	http.Handle("/", http.FileServer(http.Dir("static")))

	port := envOr("PORT", "8082")
	log.Printf("Review server: http://localhost:%s/review-workbench.html", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	state := registry.QualityUnverified
	entities, err := store.Query(ctx, registry.EntityFilter{QualityState: &state, Limit: 50})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	type item struct {
		ID           string         `json:"id"`
		EntityType   string         `json:"entity_type"`
		Props        map[string]any `json:"props"`
		QualityState string         `json:"quality_state"`
		ReviewTask   *review.ReviewTask `json:"review_task,omitempty"`
		Provenance   []*provenance.Provenance `json:"provenance,omitempty"`
	}

	var items []item
	for _, e := range entities {
		prov, _ := tracker.GetByEntity(ctx, e.ID)
		task := queue.Get(e.ID)
		items = append(items, item{
			ID: e.ID, EntityType: e.EntityType, Props: e.Props,
			QualityState: string(e.QualityState), ReviewTask: task, Provenance: prov,
		})
	}
	writeJSON(w, items)
}

func handleEntity(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/api/review/entity/"):]
	ctx := r.Context()
	entity, err := store.Get(ctx, id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	prov, _ := tracker.GetByEntity(ctx, id)
	writeJSON(w, map[string]any{"entity": entity, "provenance": prov})
}

func handleVerdict(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	var req struct {
		EntityID       string         `json:"entity_id"`
		Action         string         `json:"action"`
		CorrectedProps map[string]any `json:"corrected_props,omitempty"`
		Reason         string         `json:"reason"`
		Actor          string         `json:"actor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	// 直接操作实体状态（简化版，不经过 queue task）
	ctx := r.Context()
	entity, err := store.Get(ctx, req.EntityID)
	if err != nil {
		http.Error(w, "entity not found", 404)
		return
	}

	switch review.VerdictAction(req.Action) {
	case review.ActionApprove:
		entity.QualityState = registry.QualityVerified
	case review.ActionReject:
		entity.QualityState = registry.QualityRejected
	case review.ActionCorrect:
		for k, v := range req.CorrectedProps {
			entity.Props[k] = v
		}
		entity.QualityState = registry.QualityVerified
	}

	if err := store.Put(ctx, entity); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	tracker.RecordMutation(ctx, &provenance.Mutation{
		MutationType: "manual_review",
		Actor:        "user:" + req.Actor,
		Reason:       req.Reason,
	})

	writeJSON(w, map[string]string{"status": "ok", "quality_state": string(entity.QualityState)})
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	unverified := registry.QualityUnverified
	verified := registry.QualityVerified
	uv, _ := store.Query(ctx, registry.EntityFilter{QualityState: &unverified, Limit: 1000})
	vf, _ := store.Query(ctx, registry.EntityFilter{QualityState: &verified, Limit: 1000})
	writeJSON(w, map[string]int{"pending": len(uv), "verified": len(vf)})
}

func handleSeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	db, _ := sql.Open("mysql", envOr("HARVEST_DSN", "harvest:harvest_pass@tcp(127.0.0.1:13306)/dintal_harvest?parseTime=true"))
	seedTestData(db)
	writeJSON(w, map[string]string{"status": "seeded"})
}

func seedTestData(db *sql.DB) {
	ctx := context.Background()
	seeds := []*registry.Entity{
		{ID: "recall-2025-003", EntityType: "VehicleRecall", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"recall_id": "2025-RC-003", "brand": "长安汽车", "model": "CS75 PLUS", "affected_count": 8200, "reason": "制动系统液压单元", "recall_date": "2025-05-20"}},
		{ID: "recall-2025-004", EntityType: "VehicleRecall", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"recall_id": "2025-RC-004", "brand": "特斯拉", "model": "Model Y", "affected_count": 15320, "reason": "悬架前束调节连杆", "recall_date": "2025-05-22"}},
		{ID: "trim-byd-seal", EntityType: "VehicleTrim", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"brand": "比亚迪", "model_series": "海豹", "year": 2025, "trim_name": "550km 精英型", "guide_price": 18.98}},
		{ID: "trim-tesla-m3", EntityType: "VehicleTrim", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"brand": "特斯拉", "model_series": "Model 3", "year": 2025, "trim_name": "后驱焕新版", "guide_price": 23.19}},
		{ID: "policy-gd-2025", EntityType: "SubsidyPolicy", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"region": "广东省", "policy_name": "2025年新能源汽车置换补贴", "max_amount": "1.5万元", "valid_until": "2025-12-31"}},
	}
	for _, e := range seeds {
		if err := store.Put(ctx, e); err != nil {
			log.Printf("seed put %s: %v", e.ID, err)
		}
		tracker.Record(ctx, &provenance.Provenance{
			EntityID: e.ID,
			Origin: provenance.Origin{
				SourceID:    "samr-recall-main",
				OSSPath:     fmt.Sprintf("obs://harvest/raw/%s.html", e.ID),
				CollectedAt: time.Now(),
			},
			Derivation: provenance.Derivation{
				Pipeline:   "css_extract",
				Confidence: 0.72,
				TraceID:    fmt.Sprintf("trace-%s", e.ID),
				DerivedAt:  time.Now(),
			},
		})
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// --- In-memory fallback implementations ---

type memStore struct {
	mu       sync.RWMutex
	entities map[string]*registry.Entity
}

func newMemStore() *memStore {
	return &memStore{entities: make(map[string]*registry.Entity)}
}

func (m *memStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.entities[id]
	if !ok {
		return nil, fmt.Errorf("not found: %s", id)
	}
	return e, nil
}

func (m *memStore) Put(_ context.Context, e *registry.Entity) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entities[e.ID] = e
	return nil
}

func (m *memStore) FindByIdentity(_ context.Context, _ string, _ map[string]any) (*registry.Entity, error) {
	return nil, nil
}

func (m *memStore) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*registry.Entity
	for _, e := range m.entities {
		if f.QualityState != nil && e.QualityState != *f.QualityState {
			continue
		}
		result = append(result, e)
		if f.Limit > 0 && len(result) >= f.Limit {
			break
		}
	}
	return result, nil
}

func (m *memStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entities, id)
	return nil
}

type memTracker struct {
	mu   sync.Mutex
	prov map[string][]*provenance.Provenance
}

func newMemTracker() *memTracker {
	return &memTracker{prov: make(map[string][]*provenance.Provenance)}
}

func (m *memTracker) Record(_ context.Context, p *provenance.Provenance) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prov[p.EntityID] = append(m.prov[p.EntityID], p)
	return nil
}

func (m *memTracker) RecordMutation(_ context.Context, _ *provenance.Mutation) error {
	return nil
}

func (m *memTracker) GetByEntity(_ context.Context, id string) ([]*provenance.Provenance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.prov[id], nil
}

func (m *memTracker) GetByProperty(_ context.Context, _, _ string) (*provenance.Provenance, error) {
	return nil, nil
}

func (m *memTracker) ListMutations(_ context.Context, _ int64) ([]*provenance.Mutation, error) {
	return nil, nil
}

func seedMemData(ms *memStore) {
	ctx := context.Background()
	seeds := []*registry.Entity{
		{ID: "recall-2025-003", EntityType: "VehicleRecall", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"recall_id": "2025-RC-003", "brand": "长安汽车", "model": "CS75 PLUS", "affected_count": 8200, "reason": "制动系统液压单元", "recall_date": "2025-05-20"}},
		{ID: "recall-2025-004", EntityType: "VehicleRecall", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"recall_id": "2025-RC-004", "brand": "特斯拉", "model": "Model Y", "affected_count": 15320, "reason": "悬架前束调节连杆", "recall_date": "2025-05-22"}},
		{ID: "trim-byd-seal", EntityType: "VehicleTrim", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"brand": "比亚迪", "model_series": "海豹", "year": 2025, "trim_name": "550km 精英型", "guide_price": 18.98}},
		{ID: "trim-tesla-m3", EntityType: "VehicleTrim", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"brand": "特斯拉", "model_series": "Model 3", "year": 2025, "trim_name": "后驱焕新版", "guide_price": 23.19}},
		{ID: "policy-gd-2025", EntityType: "SubsidyPolicy", QualityState: registry.QualityUnverified, SyncState: registry.SyncPending, Props: map[string]any{"region": "广东省", "policy_name": "2025年新能源汽车置换补贴", "max_amount": "1.5万元", "valid_until": "2025-12-31"}},
	}
	for _, e := range seeds {
		ms.Put(ctx, e)
		tracker.Record(ctx, &provenance.Provenance{
			EntityID: e.ID,
			Origin: provenance.Origin{
				SourceID:    "samr-recall-main",
				OSSPath:     fmt.Sprintf("obs://harvest/raw/%s.html", e.ID),
				CollectedAt: time.Now(),
			},
			Derivation: provenance.Derivation{
				Pipeline:   "css_extract",
				Confidence: 0.72,
				TraceID:    fmt.Sprintf("trace-%s", e.ID),
				DerivedAt:  time.Now(),
			},
		})
	}
}
