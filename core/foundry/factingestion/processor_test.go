package factingestion

import (
	"context"
	"fmt"
	"testing"
	"time"

	"dintal.io/harvest/foundry/supplyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func TestEvidenceScoreDeterministic(t *testing.T) {
	if got := EvidenceScore(nil, "raw_001"); got != 0 {
		t.Fatalf("score without refs = %v", got)
	}
	refs := []supplyruntime.EvidenceRef{{RawItemID: "raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#title"}}}
	if got := EvidenceScore(refs, "raw_001"); got != 1 {
		t.Fatalf("score with full anchors = %v", got)
	}
	mixed := append(refs, supplyruntime.EvidenceRef{RawItemID: "raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html"}})
	if got := EvidenceScore(mixed, "raw_001"); got != 0.5 {
		t.Fatalf("score with partial anchors = %v", got)
	}
	wrongRaw := []supplyruntime.EvidenceRef{{RawItemID: "raw_002", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#title"}}}
	if got := EvidenceScore(wrongRaw, "raw_001"); got != 0 {
		t.Fatalf("score with wrong raw item = %v", got)
	}
}

func TestProcessorReturnsDurableAckAfterLedgerWrite(t *testing.T) {
	ctx := context.Background()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, nil, nil, nil, nil)

	ack, err := processor.Handoff(ctx, testHandoffRequest(0.87))
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	if !ack.Durable || ack.HandoffID == "" {
		t.Fatalf("ack not durable: %#v", ack)
	}
	entries, err := ledger.ListByHandoff(ctx, ack.HandoffID)
	if err != nil || len(entries) != 1 {
		t.Fatalf("ledger not written: entries=%#v err=%v", entries, err)
	}
}

func TestProcessorDoesNotWriteRegistryForRejectedCandidate(t *testing.T) {
	ctx := context.Background()
	registryStore := newFakeRegistry()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, registryStore, nil, nil, nil)
	processor.gate = NewTrustGate(TrustPolicy{SourceTrust: map[string]float64{"samr-recall": 0.95}, AutoVerifyThreshold: 0.85, RejectThreshold: 0.30})
	req := testHandoffRequest(0.20)
	req.Candidates[0].EntityCandidate.EvidenceRefs = nil

	ack, err := processor.Handoff(ctx, req)
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	if len(registryStore.entities) != 0 {
		t.Fatalf("rejected candidate wrote registry: %#v", registryStore.entities)
	}
	entries, _ := ledger.ListByHandoff(ctx, ack.HandoffID)
	if entries[0].CandidateState != CandidateStateRejected {
		t.Fatalf("candidate state = %s", entries[0].CandidateState)
	}
}

func TestProcessorWritesVerifiedEntityAndProvenanceForTrustedCandidate(t *testing.T) {
	ctx := context.Background()
	registryStore := newFakeRegistry()
	tracker := newFakeTracker()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, registryStore, tracker, nil, nil)

	ack, err := processor.Handoff(ctx, testHandoffRequest(0.95))
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	entries, _ := ledger.ListByHandoff(ctx, ack.HandoffID)
	if entries[0].CandidateState != CandidateStateAccepted {
		t.Fatalf("candidate state = %s", entries[0].CandidateState)
	}
	entity := registryStore.entities[entries[0].EntityID]
	if entity == nil || entity.LifecycleState != registry.LifecycleActive {
		t.Fatalf("verified entity not written: %#v", entity)
	}
	provs := tracker.byEntity[entries[0].EntityID]
	if len(provs) != 1 || provs[0].Origin.SourceID != "samr-recall" || provs[0].Derivation.Pipeline != "data_supply_skill" {
		t.Fatalf("provenance not mapped: %#v", provs)
	}
}

func TestProcessorQueuesReviewForUncertainCandidate(t *testing.T) {
	ctx := context.Background()
	reviews := NewMemoryReviewQueue()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, newFakeRegistry(), newFakeTracker(), reviews, nil)

	ack, err := processor.Handoff(ctx, testHandoffRequest(0.50))
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	entries, _ := ledger.ListByHandoff(ctx, ack.HandoffID)
	if entries[0].CandidateState != CandidateStateNeedsReview {
		t.Fatalf("candidate state = %s", entries[0].CandidateState)
	}
	if len(reviews.Tasks) != 1 || reviews.Tasks[0].CandidateID != "cand_001" {
		t.Fatalf("review not queued: %#v", reviews.Tasks)
	}
}

func TestProcessorStoresEvaluationTraceWhenEvaluationSkillRuns(t *testing.T) {
	ctx := context.Background()
	traces := NewMemoryEvaluationTraceStore()
	processor := testProcessor(NewMemoryCandidateLedger(), newFakeRegistry(), newFakeTracker(), nil, traces)
	processor.evaluator = fakeEvaluator{result: EvaluationResult{Status: "succeeded", Conclusion: EvaluationConclusionVerified, Confidence: 0.91, Reason: "supported"}}

	ack, err := processor.Handoff(ctx, testHandoffRequest(0.95))
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	stored, err := traces.ListByHandoff(ctx, ack.HandoffID)
	if err != nil || len(stored) != 1 {
		t.Fatalf("trace not stored: traces=%#v err=%v", stored, err)
	}
	if stored[0].EvaluationResult.Conclusion != EvaluationConclusionVerified {
		t.Fatalf("evaluation result not stored: %#v", stored[0].EvaluationResult)
	}
}

func TestProcessorHandlesRelationEndpointUnresolvedAsReview(t *testing.T) {
	ctx := context.Background()
	relations := NewMemoryRelationStore()
	reviews := NewMemoryReviewQueue()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, newFakeRegistry(), newFakeTracker(), reviews, nil)
	processor.relations = relations

	req := supplyruntime.HandoffRequest{RunID: "sr_001", TaskID: "task_001", Candidates: []supplyruntime.HandoffCandidate{{RelationCandidate: &supplyruntime.RelationCandidate{CandidateID: "rel_cand_001", RelationType: "VehicleTrimHasRecall", FromCandidateID: "missing_from", ToCandidateID: "missing_to", RawItemID: "raw_001", Confidence: 0.95, Props: map[string]any{"affected_count": 12000}, EvidenceRefs: []supplyruntime.EvidenceRef{{FieldPath: "props.affected_count", RawItemID: "raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#count"}}}}, ProvenanceContext: testProvenance()}}}
	ack, err := processor.Handoff(ctx, req)
	if err != nil {
		t.Fatalf("handoff failed: %v", err)
	}
	entries, _ := ledger.ListByHandoff(ctx, ack.HandoffID)
	if entries[0].CandidateState != CandidateStateNeedsReview || entries[0].DecisionReason != "relation endpoints unresolved" {
		t.Fatalf("relation not marked for review: %#v", entries[0])
	}
	if len(reviews.Tasks) != 1 {
		t.Fatalf("review not queued: %#v", reviews.Tasks)
	}
}

func TestProcessorExistingEntitySameValueDoesNotDuplicateEntity(t *testing.T) {
	ctx := context.Background()
	registryStore := newFakeRegistry()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, registryStore, nil, nil, nil)

	_, err := processor.Handoff(ctx, testHandoffRequest(0.95))
	if err != nil {
		t.Fatalf("first handoff failed: %v", err)
	}
	second, err := processor.Handoff(ctx, testHandoffRequest(0.95))
	if err != nil {
		t.Fatalf("second handoff failed: %v", err)
	}
	entries, _ := ledger.ListByHandoff(ctx, second.HandoffID)
	if entries[0].CandidateState != CandidateStateSuperseded {
		t.Fatalf("duplicate state = %s", entries[0].CandidateState)
	}
	if len(registryStore.entities) != 1 {
		t.Fatalf("duplicate entity written: %#v", registryStore.entities)
	}
}

func TestProcessorExistingEntityDifferentCanonicalValueQueuesReview(t *testing.T) {
	ctx := context.Background()
	registryStore := newFakeRegistry()
	reviews := NewMemoryReviewQueue()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, registryStore, nil, reviews, nil)
	processor.identity = quoteKeyIdentity{}
	if _, err := processor.Handoff(ctx, testPriceHandoffRequest("source-a", 100000)); err != nil {
		t.Fatalf("first handoff failed: %v", err)
	}

	if _, err := processor.Handoff(ctx, testPriceHandoffRequest("source-b", 98000)); err != nil {
		t.Fatalf("second handoff failed: %v", err)
	}
	entries := []CandidateLedgerEntry{}
	for _, entry := range ledger.entries {
		if entry.CandidateID == "cand_source-b_98000" {
			entries = append(entries, entry)
		}
	}
	if len(entries) != 1 || entries[0].CandidateState != CandidateStateNeedsReview || entries[0].DecisionReason != "canonical field conflict" {
		t.Fatalf("canonical conflict not queued: %#v", entries[0])
	}
	if len(reviews.Tasks) != 1 {
		t.Fatalf("review not queued: %#v", reviews.Tasks)
	}
	entity := registryStore.entities[entries[0].EntityID]
	if entity.Props["quoted_price"] != 100000 {
		t.Fatalf("canonical value overwritten: %#v", entity.Props)
	}
}

func TestProcessorObservationFieldDoesNotOverwriteEntity(t *testing.T) {
	ctx := context.Background()
	registryStore := newFakeRegistry()
	observations := NewMemoryObservationStore()
	ledger := NewMemoryCandidateLedger()
	processor := testProcessor(ledger, registryStore, nil, nil, nil)
	processor.identity = quoteKeyIdentity{}
	processor.observations = observations
	processor.fields = StaticFieldPolicyResolver{Policies: map[string]FieldPolicy{"quoted_price": {MergeStrategy: FieldMergeObservation, MaxObservations: 5}}}
	if _, err := processor.Handoff(ctx, testPriceHandoffRequest("source-a", 100000)); err != nil {
		t.Fatalf("first handoff failed: %v", err)
	}
	if _, err := processor.Handoff(ctx, testPriceHandoffRequest("source-b", 98000)); err != nil {
		t.Fatalf("second handoff failed: %v", err)
	}
	entityID := registry.ComputeEntityID("VehicleQuote", map[string]any{"quote_key": "model-city"})
	entity := registryStore.entities[entityID]
	if entity.Props["quoted_price"] != 100000 {
		t.Fatalf("registry quote overwritten: %#v", entity.Props)
	}
	obs, _ := observations.ListByEntity(ctx, entityID, "quoted_price")
	if len(obs) != 1 || obs[0].SourceID != "source-b" || obs[0].Value != 98000 {
		t.Fatalf("observation not stored: %#v", obs)
	}
}

func TestObservationStoreReplacesSameSource(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryObservationStore()
	policy := FieldPolicy{MergeStrategy: FieldMergeObservation, MaxObservations: 5}
	if err := store.Append(ctx, FieldObservation{EntityID: "ent_1", FieldPath: "quoted_price", SourceID: "source-a", Value: 100000, TrustScore: 0.9, CreatedAt: fixedNow()}, policy); err != nil {
		t.Fatalf("append failed: %v", err)
	}
	if err := store.Append(ctx, FieldObservation{EntityID: "ent_1", FieldPath: "quoted_price", SourceID: "source-a", Value: 98000, TrustScore: 0.8, CreatedAt: fixedNow().Add(time.Minute)}, policy); err != nil {
		t.Fatalf("append failed: %v", err)
	}
	obs, _ := store.ListByEntity(ctx, "ent_1", "quoted_price")
	if len(obs) != 1 || obs[0].Value != 98000 {
		t.Fatalf("same source not replaced: %#v", obs)
	}
}

func TestObservationStoreKeepsAtMostFivePerField(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryObservationStore()
	policy := FieldPolicy{MergeStrategy: FieldMergeObservation, MaxObservations: 5}
	for i := 0; i < 6; i++ {
		if err := store.Append(ctx, FieldObservation{EntityID: "ent_1", FieldPath: "quoted_price", SourceID: fmt.Sprintf("source-%d", i), Value: i, TrustScore: float64(i), CreatedAt: fixedNow().Add(time.Duration(i) * time.Minute)}, policy); err != nil {
			t.Fatalf("append failed: %v", err)
		}
	}
	obs, _ := store.ListByEntity(ctx, "ent_1", "quoted_price")
	if len(obs) != 5 {
		t.Fatalf("observation count = %d", len(obs))
	}
	for _, item := range obs {
		if item.SourceID == "source-0" {
			t.Fatalf("lowest trust observation retained: %#v", obs)
		}
	}
}

func testProcessor(ledger CandidateLedger, reg registry.RegistryStore, tracker provenance.Tracker, reviews ReviewQueue, traces EvaluationTraceStore) *Processor {
	return NewProcessor(ProcessorConfig{Registry: reg, Provenance: tracker, Ledger: ledger, Reviews: reviews, Traces: traces, TrustGate: NewTrustGate(TrustPolicy{SourceTrust: map[string]float64{"samr-recall": 0.95, "source-a": 0.95, "source-b": 0.95}, AutoVerifyThreshold: 0.85, RejectThreshold: 0.30}), Now: fixedNow})
}

func testHandoffRequest(confidence float64) supplyruntime.HandoffRequest {
	cand := supplyruntime.EntityCandidate{CandidateID: "cand_001", EntityType: "VehicleRecall", Props: map[string]any{"title": "某车型召回公告"}, Confidence: confidence, RawItemID: "raw_001", EvidenceRefs: []supplyruntime.EvidenceRef{{FieldPath: "props.title", RawItemID: "raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#title"}}}}
	return supplyruntime.HandoffRequest{RunID: "sr_001", TaskID: "task_001", Candidates: []supplyruntime.HandoffCandidate{{EntityCandidate: &cand, ProvenanceContext: testProvenance()}}}
}

func testProvenance() supplyruntime.ProvenanceContext {
	return supplyruntime.ProvenanceContext{Origin: supplyruntime.ProvenanceOrigin{SourceID: "samr-recall", RawItemID: "raw_001", OSSPath: "obs://bucket/raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#title"}, CollectedAt: fixedNow()}, Derivation: supplyruntime.ProvenanceDerivation{Pipeline: "data_supply_skill", ExtractorVersion: "auto_retail.samr_recall_collect@1.2.0", Confidence: 0.87, TraceID: "sr_001", DerivedAt: fixedNow()}}
}

func testPriceHandoffRequest(sourceID string, price int) supplyruntime.HandoffRequest {
	cand := supplyruntime.EntityCandidate{CandidateID: "cand_" + sourceID + "_" + fmt.Sprint(price), EntityType: "VehicleQuote", Props: map[string]any{"quote_key": "model-city", "quoted_price": price}, Confidence: 0.95, RawItemID: "raw_001", EvidenceRefs: []supplyruntime.EvidenceRef{{FieldPath: "props.quoted_price", RawItemID: "raw_001", EvidenceLocation: supplyruntime.EvidenceLocation{MediaType: "html", CSSSelector: "#price"}}}}
	prov := testProvenance()
	prov.Origin.SourceID = sourceID
	return supplyruntime.HandoffRequest{RunID: "sr_001", TaskID: "task_001", Candidates: []supplyruntime.HandoffCandidate{{EntityCandidate: &cand, ProvenanceContext: prov}}}
}

func fixedNow() time.Time {
	return time.Date(2026, 5, 27, 9, 0, 0, 0, time.UTC)
}

type quoteKeyIdentity struct{}

func (quoteKeyIdentity) Extract(_ string, props map[string]any) map[string]any {
	return map[string]any{"quote_key": props["quote_key"]}
}

type fakeEvaluator struct {
	result EvaluationResult
}

func (e fakeEvaluator) Evaluate(_ context.Context, req EvaluationRequest) (EvaluationResult, error) {
	result := e.result
	result.CandidateID = candidateID(req.Candidate)
	return result, nil
}

type fakeRegistry struct {
	entities map[string]*registry.Entity
}

func newFakeRegistry() *fakeRegistry {
	return &fakeRegistry{entities: map[string]*registry.Entity{}}
}

func (s *fakeRegistry) Get(_ context.Context, id string) (*registry.Entity, error) {
	entity := s.entities[id]
	if entity == nil {
		return nil, fmt.Errorf("not found")
	}
	return entity, nil
}

func (s *fakeRegistry) Put(_ context.Context, entity *registry.Entity) error {
	copy := *entity
	s.entities[entity.ID] = &copy
	return nil
}

func (s *fakeRegistry) FindByIdentity(_ context.Context, entityType string, identity map[string]any) (*registry.Entity, error) {
	id := registry.ComputeEntityID(entityType, identity)
	entity := s.entities[id]
	if entity == nil {
		return nil, fmt.Errorf("not found")
	}
	return entity, nil
}

func (s *fakeRegistry) Query(context.Context, registry.EntityFilter) ([]*registry.Entity, error) {
	return nil, nil
}

func (s *fakeRegistry) Delete(context.Context, string) error {
	return nil
}

type fakeTracker struct {
	byEntity map[string][]*provenance.Provenance
}

func newFakeTracker() *fakeTracker {
	return &fakeTracker{byEntity: map[string][]*provenance.Provenance{}}
}

func (t *fakeTracker) Record(_ context.Context, p *provenance.Provenance) error {
	copy := *p
	t.byEntity[p.EntityID] = append(t.byEntity[p.EntityID], &copy)
	return nil
}

func (t *fakeTracker) RecordMutation(context.Context, *provenance.Mutation) error {
	return nil
}

func (t *fakeTracker) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	return t.byEntity[entityID], nil
}

func (t *fakeTracker) GetByProperty(context.Context, string, string) (*provenance.Provenance, error) {
	return nil, nil
}

func (t *fakeTracker) ListMutations(context.Context, int64) ([]*provenance.Mutation, error) {
	return nil, nil
}
