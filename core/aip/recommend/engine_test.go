package recommend

import (
	"context"
	"testing"
)

// stubProbe 测试用探针：返回预设候选。
type stubProbe struct {
	id     string
	kind   ProbeKind
	by     string
	cands  []Candidate
	err    error
	ranLog *int
}

func (p *stubProbe) ID() string         { return p.id }
func (p *stubProbe) Kind() ProbeKind    { return p.kind }
func (p *stubProbe) ResolvedBy() string { return p.by }
func (p *stubProbe) Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error) {
	if p.ranLog != nil {
		*p.ranLog++
	}
	return p.cands, p.err
}

func testCandidate(name string, conf float64, by string) Candidate {
	return Candidate{Kind: "test", Payload: map[string]any{"name": name}, Confidence: conf, ResolvedBy: by}
}

func TestEngineMergesAndSorts(t *testing.T) {
	eng := NewEngine(nil)
	eng.Register(&Recommender{
		CapabilityID: "test_recommend",
		WriteTarget:  "term_registry",
		Probes: []Probe{
			&stubProbe{id: "p1", kind: ProbeRealtime, by: ResolvedByStructural,
				cands: []Candidate{testCandidate("低分", 0.6, ResolvedByStructural)}},
			&stubProbe{id: "p2", kind: ProbeRealtime, by: ResolvedByAnalogy,
				cands: []Candidate{testCandidate("高分", 0.9, ResolvedByAnalogy)}},
		},
	})

	res, err := eng.Recommend(context.Background(), "test_recommend", &RecommendContext{})
	if err != nil {
		t.Fatalf("Recommend: %v", err)
	}
	if res.WriteTarget != "term_registry" {
		t.Errorf("write_target = %q", res.WriteTarget)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("candidates = %d, want 2", len(res.Candidates))
	}
	// 按 confidence 降序：高分在前
	if candidateName(res.Candidates[0]) != "高分" {
		t.Errorf("first = %q, want 高分 (higher confidence first)", candidateName(res.Candidates[0]))
	}
}

func TestEngineDedupKeepsHigherConfidence(t *testing.T) {
	eng := NewEngine(nil)
	eng.Register(&Recommender{
		CapabilityID: "test_recommend",
		Probes: []Probe{
			&stubProbe{id: "p1", kind: ProbeRealtime, cands: []Candidate{testCandidate("逾期数", 0.6, "structural")}},
			&stubProbe{id: "p2", kind: ProbeRealtime, cands: []Candidate{testCandidate("逾期数", 0.85, "analogy")}},
		},
	})
	res, _ := eng.Recommend(context.Background(), "test_recommend", &RecommendContext{})
	if len(res.Candidates) != 1 {
		t.Fatalf("candidates = %d, want 1 (deduped)", len(res.Candidates))
	}
	if res.Candidates[0].Confidence != 0.85 {
		t.Errorf("confidence = %v, want 0.85 (higher kept)", res.Candidates[0].Confidence)
	}
}

func TestEngineSkipsErroringProbe(t *testing.T) {
	eng := NewEngine(nil)
	eng.Register(&Recommender{
		CapabilityID: "x",
		Probes: []Probe{
			&stubProbe{id: "bad", kind: ProbeRealtime, err: context.Canceled},
			&stubProbe{id: "good", kind: ProbeRealtime, cands: []Candidate{testCandidate("ok", 0.7, "structural")}},
		},
	})
	res, err := eng.Recommend(context.Background(), "x", &RecommendContext{})
	if err != nil {
		t.Fatalf("Recommend should not fail on probe error: %v", err)
	}
	if len(res.Candidates) != 1 {
		t.Errorf("candidates = %d, want 1 (bad probe skipped)", len(res.Candidates))
	}
}

func TestEngineUnknownCapability(t *testing.T) {
	eng := NewEngine(nil)
	_, err := eng.Recommend(context.Background(), "nope", &RecommendContext{})
	if _, ok := err.(*UnknownCapabilityError); !ok {
		t.Errorf("err = %v, want UnknownCapabilityError", err)
	}
}

func TestEngineBatchReadsCacheNotProbe(t *testing.T) {
	ran := 0
	store := NewMemRecommendationStore()
	store.Put("batch1:Task", []Candidate{testCandidate("缓存候选", 0.8, ResolvedByData)})

	eng := NewEngine(nil)
	eng.Register(&Recommender{
		CapabilityID: "x",
		Probes: []Probe{
			&stubProbe{id: "batch1", kind: ProbeBatch, by: ResolvedByData, ranLog: &ran,
				cands: []Candidate{testCandidate("不该出现", 0.99, ResolvedByData)}},
		},
	})
	res, _ := eng.Recommend(context.Background(), "x", &RecommendContext{EntityIDs: []string{"Task"}, Cache: store})

	// batch 探针应读缓存，不执行 Run
	if ran != 0 {
		t.Errorf("batch probe Run executed %d times, want 0 (should read cache)", ran)
	}
	if len(res.Candidates) != 1 || candidateName(res.Candidates[0]) != "缓存候选" {
		t.Errorf("candidates = %+v, want cached 缓存候选", res.Candidates)
	}
}

func TestEngineBatchCacheMissReturnsEmpty(t *testing.T) {
	ran := 0
	eng := NewEngine(nil)
	eng.Register(&Recommender{
		CapabilityID: "x",
		Probes: []Probe{
			&stubProbe{id: "batch1", kind: ProbeBatch, ranLog: &ran,
				cands: []Candidate{testCandidate("x", 0.5, ResolvedByData)}},
		},
	})
	// 有 Cache 但无对应 key → 缓存未命中
	res, _ := eng.Recommend(context.Background(), "x", &RecommendContext{EntityIDs: []string{"Task"}, Cache: NewMemRecommendationStore()})
	if ran != 0 {
		t.Errorf("batch probe should not run on cache miss, ran %d", ran)
	}
	if len(res.Candidates) != 0 {
		t.Errorf("cache miss should yield no candidates, got %d", len(res.Candidates))
	}
}
