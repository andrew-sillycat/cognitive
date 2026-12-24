package factingestion

import (
	"context"
	"fmt"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/supplyruntime"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type IdentityExtractor interface {
	Extract(entityType string, props map[string]any) map[string]any
}

type FieldPolicyResolver interface {
	Resolve(entityType, fieldPath string) FieldPolicy
}

type AllPropsIdentityExtractor struct{}

func (AllPropsIdentityExtractor) Extract(_ string, props map[string]any) map[string]any {
	out := make(map[string]any, len(props))
	for k, v := range props {
		out[k] = v
	}
	return out
}

type StaticFieldPolicyResolver struct {
	Policies map[string]FieldPolicy
}

func (r StaticFieldPolicyResolver) Resolve(entityType, fieldPath string) FieldPolicy {
	if policy, ok := r.Policies[entityType+"."+fieldPath]; ok {
		return normalizeFieldPolicy(policy)
	}
	if policy, ok := r.Policies[fieldPath]; ok {
		return normalizeFieldPolicy(policy)
	}
	return FieldPolicy{MergeStrategy: FieldMergeCanonical}
}

type Processor struct {
	snapshot     snapshot.Provider
	registry     registry.RegistryStore
	provenance   provenance.Tracker
	relations    RelationStore
	observations ObservationStore
	ledger       CandidateLedger
	traces       EvaluationTraceStore
	reviews      ReviewQueue
	evaluator    EvaluationSkillRunner
	identity     IdentityExtractor
	fields       FieldPolicyResolver
	gate         *TrustGate
	evidence     EvidenceLinker
	now          func() time.Time
}

type ProcessorConfig struct {
	Snapshot     snapshot.Provider
	Registry     registry.RegistryStore
	Provenance   provenance.Tracker
	Relations    RelationStore
	Observations ObservationStore
	Ledger       CandidateLedger
	Traces       EvaluationTraceStore
	Reviews      ReviewQueue
	Evaluator    EvaluationSkillRunner
	Identity     IdentityExtractor
	Fields       FieldPolicyResolver
	TrustGate    *TrustGate
	Evidence     EvidenceLinker
	Now          func() time.Time
}

func NewProcessor(cfg ProcessorConfig) *Processor {
	if cfg.Ledger == nil {
		cfg.Ledger = NewMemoryCandidateLedger()
	}
	if cfg.Traces == nil {
		cfg.Traces = NewMemoryEvaluationTraceStore()
	}
	if cfg.Reviews == nil {
		cfg.Reviews = NewMemoryReviewQueue()
	}
	if cfg.Relations == nil {
		cfg.Relations = NewMemoryRelationStore()
	}
	if cfg.Observations == nil {
		cfg.Observations = NewMemoryObservationStore()
	}
	if cfg.Evaluator == nil {
		cfg.Evaluator = NoopEvaluationSkillRunner{}
	}
	if cfg.Identity == nil {
		cfg.Identity = AllPropsIdentityExtractor{}
	}
	if cfg.Fields == nil {
		cfg.Fields = StaticFieldPolicyResolver{}
	}
	if cfg.TrustGate == nil {
		cfg.TrustGate = NewTrustGate(TrustPolicy{})
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Processor{snapshot: cfg.Snapshot, registry: cfg.Registry, provenance: cfg.Provenance, relations: cfg.Relations, observations: cfg.Observations, ledger: cfg.Ledger, traces: cfg.Traces, reviews: cfg.Reviews, evaluator: cfg.Evaluator, identity: cfg.Identity, fields: cfg.Fields, gate: cfg.TrustGate, evidence: cfg.Evidence, now: cfg.Now}
}

func (p *Processor) Handoff(ctx context.Context, req supplyruntime.HandoffRequest) (supplyruntime.HandoffAck, error) {
	if req.RunID == "" {
		return supplyruntime.HandoffAck{}, fmt.Errorf("run_id is required")
	}
	handoffID := fmt.Sprintf("fi_%s_%d", req.RunID, p.now().UnixNano())
	resolved := map[string]string{}
	for _, cand := range req.Candidates {
		if cand.EntityCandidate != nil {
			entityID, err := p.processEntity(ctx, handoffID, req, *cand.EntityCandidate, cand.ProvenanceContext)
			if err != nil {
				return supplyruntime.HandoffAck{}, err
			}
			if entityID != "" {
				resolved[cand.EntityCandidate.CandidateID] = entityID
			}
			continue
		}
		if cand.RelationCandidate != nil {
			if err := p.processRelation(ctx, handoffID, req, *cand.RelationCandidate, cand.ProvenanceContext, resolved); err != nil {
				return supplyruntime.HandoffAck{}, err
			}
			continue
		}
		entry := p.baseEntry(handoffID, req, CandidateTypeEntity, "", "", "", "")
		entry.CandidateState = CandidateStateRejected
		entry.DecisionReason = "handoff candidate must contain entity_candidate or relation_candidate"
		if err := p.ledger.Save(ctx, entry); err != nil {
			return supplyruntime.HandoffAck{}, err
		}
	}
	return supplyruntime.HandoffAck{Durable: true, HandoffID: handoffID}, nil
}

func (p *Processor) processEntity(ctx context.Context, handoffID string, req supplyruntime.HandoffRequest, cand supplyruntime.EntityCandidate, prov supplyruntime.ProvenanceContext) (string, error) {
	now := p.now()
	entry := p.baseEntry(handoffID, req, CandidateTypeEntity, cand.CandidateID, cand.EntityType, "", cand.RawItemID)
	if cand.CandidateID == "" || cand.EntityType == "" {
		entry.CandidateState = CandidateStateRejected
		entry.DecisionReason = "candidate_id and entity_type are required"
		return "", p.ledger.Save(ctx, entry)
	}
	evidenceScore := EvidenceScore(cand.EvidenceRefs, cand.RawItemID)
	gate := p.gate.Decide(TrustGateInput{SourceID: prov.Origin.SourceID, ExtractionConfidence: cand.Confidence, EvidenceScore: evidenceScore})
	evalResult, evalErr := p.evaluator.Evaluate(ctx, EvaluationRequest{HandoffID: handoffID, RunID: req.RunID, TaskID: req.TaskID, Candidate: supplyruntime.HandoffCandidate{EntityCandidate: &cand, ProvenanceContext: prov}})
	identity := p.identity.Extract(cand.EntityType, cand.Props)
	entityID := registry.ComputeEntityID(cand.EntityType, identity)
	entry.EntityID = entityID
	entry.EvidenceScore = evidenceScore
	entry.TrustScore = gate.TrustScore
	entry.DecisionMethod = DecisionMethodTrustGate
	entry.DecisionReason = gate.Reason

	if evalErr != nil {
		gate.Decision = TrustGateDecisionNeedsReview
		gate.LifecycleState = registry.LifecycleExperimental
		entry.DecisionReason = fmt.Sprintf("evaluation skill failed: %v", evalErr)
	}
	if gate.Decision == TrustGateDecisionRejected {
		entry.CandidateState = CandidateStateRejected
		if err := p.ledger.Save(ctx, entry); err != nil {
			return "", err
		}
		return "", p.saveTrace(ctx, handoffID, req, cand.CandidateID, evidenceScore, evalResult, gate, entry)
	}

	quality := registry.LifecycleExperimental
	entry.CandidateState = CandidateStateNeedsReview
	if gate.Decision == TrustGateDecisionAccepted {
		quality = registry.LifecycleActive
		entry.CandidateState = CandidateStateAccepted
	}
	entity := &registry.Entity{ID: entityID, EntityType: cand.EntityType, IdentityFields: identity, Props: cloneMap(cand.Props), ContentHash: registry.ComputeContentHash(cand.Props), LifecycleState: quality, SyncState: registry.SyncPending, SourceID: prov.Origin.SourceID, CreatedAt: now, UpdatedAt: now}
	if p.registry != nil {
		if schema.IsReservedOperationalTypeName(cand.EntityType) {
			return "", operational.ErrOperationalObjectInDomainGate
		}
		if p.snapshot != nil && p.snapshot.CurrentModel() != nil && p.snapshot.CurrentModel().RequiresProposalWriteGate() {
			return "", operational.ErrProposalWriteGateRequired
		}
		if existing, err := p.registry.FindByIdentity(ctx, cand.EntityType, identity); err == nil && existing != nil {
			if existing.ContentHash == entity.ContentHash {
				entry.CandidateState = CandidateStateSuperseded
				entry.DecisionMethod = DecisionMethodDuplicateSkip
				entry.DecisionReason = "duplicate entity content"
			} else if handled, err := p.handleExistingEntity(ctx, handoffID, req, existing, cand, prov, entry, gate, evalResult); handled || err != nil {
				return entityID, err
			}
		} else if err := p.registry.Put(ctx, entity); err != nil {
			return "", fmt.Errorf("write entity: %w", err)
		}
	}
	if p.provenance != nil && entry.CandidateState != CandidateStateSuperseded {
		mapped, err := MapProvenance(entityID, "", prov, now)
		if err != nil {
			return "", err
		}
		if err := p.provenance.Record(ctx, mapped); err != nil {
			return "", fmt.Errorf("record provenance: %w", err)
		}
	}
	if p.evidence != nil && entry.CandidateState != CandidateStateSuperseded && prov.Origin.OSSPath != "" {
		chunkIdx := deriveChunkIndex(prov.Origin.EvidenceLocation.TextSpan)
		nodeID, err := p.evidence.CreateNode(ctx, &EvidenceNodeInput{
			DefID:      deriveDefID(prov.Origin.EvidenceLocation.MediaType),
			SourceURI:  prov.Origin.OSSPath,
			ChunkIndex: chunkIdx,
		})
		if err == nil && nodeID != "" {
			_ = p.evidence.LinkToEntity(ctx, cand.EntityType, entityID, nodeID, cand.Confidence)
		}
	}
	if gate.Decision == TrustGateDecisionNeedsReview {
		if err := p.enqueueReview(ctx, handoffID, req, entry, gate.Reason); err != nil {
			return "", err
		}
	}
	if err := p.ledger.Save(ctx, entry); err != nil {
		return "", err
	}
	return entityID, p.saveTrace(ctx, handoffID, req, cand.CandidateID, evidenceScore, evalResult, gate, entry)
}

func (p *Processor) handleExistingEntity(ctx context.Context, handoffID string, req supplyruntime.HandoffRequest, existing *registry.Entity, cand supplyruntime.EntityCandidate, prov supplyruntime.ProvenanceContext, entry CandidateLedgerEntry, gate TrustGateResult, evalResult EvaluationResult) (bool, error) {
	for field, value := range cand.Props {
		existingValue, ok := existing.Props[field]
		if ok && existingValue == value {
			continue
		}
		policy := p.fields.Resolve(cand.EntityType, field)
		if policy.MergeStrategy != FieldMergeObservation {
			entry.CandidateState = CandidateStateNeedsReview
			entry.DecisionReason = "canonical field conflict"
			if err := p.enqueueReview(ctx, handoffID, req, entry, entry.DecisionReason); err != nil {
				return true, err
			}
			if err := p.ledger.Save(ctx, entry); err != nil {
				return true, err
			}
			return true, p.saveTrace(ctx, handoffID, req, cand.CandidateID, entry.EvidenceScore, evalResult, gate, entry)
		}
		if err := p.observations.Append(ctx, FieldObservation{EntityID: existing.ID, EntityType: cand.EntityType, FieldPath: field, Value: value, SourceID: prov.Origin.SourceID, RawItemID: cand.RawItemID, EvidenceScore: entry.EvidenceScore, TrustScore: entry.TrustScore, CollectedAt: prov.Origin.CollectedAt, CreatedAt: p.now()}, policy); err != nil {
			return true, err
		}
	}
	if err := p.ledger.Save(ctx, entry); err != nil {
		return true, err
	}
	return true, p.saveTrace(ctx, handoffID, req, cand.CandidateID, entry.EvidenceScore, EvaluationResult{}, gate, entry)
}

func (p *Processor) processRelation(ctx context.Context, handoffID string, req supplyruntime.HandoffRequest, cand supplyruntime.RelationCandidate, prov supplyruntime.ProvenanceContext, resolved map[string]string) error {
	entry := p.baseEntry(handoffID, req, CandidateTypeRelation, cand.CandidateID, "", cand.RelationType, cand.RawItemID)
	evidenceScore := EvidenceScore(cand.EvidenceRefs, cand.RawItemID)
	gate := p.gate.Decide(TrustGateInput{SourceID: prov.Origin.SourceID, ExtractionConfidence: cand.Confidence, EvidenceScore: evidenceScore})
	evalResult, evalErr := p.evaluator.Evaluate(ctx, EvaluationRequest{HandoffID: handoffID, RunID: req.RunID, TaskID: req.TaskID, Candidate: supplyruntime.HandoffCandidate{RelationCandidate: &cand, ProvenanceContext: prov}})
	entry.EvidenceScore = evidenceScore
	entry.TrustScore = gate.TrustScore
	entry.DecisionMethod = DecisionMethodTrustGate
	entry.DecisionReason = gate.Reason
	fromID, fromOK := resolved[cand.FromCandidateID]
	toID, toOK := resolved[cand.ToCandidateID]
	if !fromOK || !toOK || evalErr != nil || gate.Decision == TrustGateDecisionRejected {
		entry.CandidateState = CandidateStateNeedsReview
		if gate.Decision == TrustGateDecisionRejected {
			entry.CandidateState = CandidateStateRejected
		}
		if !fromOK || !toOK {
			entry.DecisionReason = "relation endpoints unresolved"
		}
		if evalErr != nil {
			entry.DecisionReason = fmt.Sprintf("evaluation skill failed: %v", evalErr)
		}
		if err := p.ledger.Save(ctx, entry); err != nil {
			return err
		}
		if entry.CandidateState == CandidateStateNeedsReview {
			if err := p.enqueueReview(ctx, handoffID, req, entry, entry.DecisionReason); err != nil {
				return err
			}
		}
		return p.saveTrace(ctx, handoffID, req, cand.CandidateID, evidenceScore, evalResult, gate, entry)
	}
	relationID := fmt.Sprintf("rel_%s_%s_%s", cand.RelationType, fromID, toID)
	entry.RelationInstanceID = relationID
	entry.CandidateState = CandidateStateNeedsReview
	quality := registry.LifecycleExperimental
	if gate.Decision == TrustGateDecisionAccepted {
		entry.CandidateState = CandidateStateAccepted
		quality = registry.LifecycleActive
	}
	if err := p.relations.Upsert(ctx, RelationInstance{InstanceID: relationID, RelationType: cand.RelationType, FromEntityID: fromID, ToEntityID: toID, Props: cloneMap(cand.Props), LifecycleState: quality, CreatedAt: p.now(), UpdatedAt: p.now()}); err != nil {
		return err
	}
	if gate.Decision == TrustGateDecisionNeedsReview {
		if err := p.enqueueReview(ctx, handoffID, req, entry, gate.Reason); err != nil {
			return err
		}
	}
	if err := p.ledger.Save(ctx, entry); err != nil {
		return err
	}
	return p.saveTrace(ctx, handoffID, req, cand.CandidateID, evidenceScore, evalResult, gate, entry)
}

func (p *Processor) baseEntry(handoffID string, req supplyruntime.HandoffRequest, candidateType CandidateType, candidateID, entityType, relationType, rawItemID string) CandidateLedgerEntry {
	now := p.now()
	return CandidateLedgerEntry{HandoffID: handoffID, RunID: req.RunID, TaskID: req.TaskID, CandidateID: candidateID, CandidateType: candidateType, EntityType: entityType, RelationType: relationType, RawItemID: rawItemID, CandidateState: CandidateStateReceived, CreatedAt: now, UpdatedAt: now}
}

func (p *Processor) saveTrace(ctx context.Context, handoffID string, req supplyruntime.HandoffRequest, candidateID string, evidenceScore float64, eval EvaluationResult, gate TrustGateResult, entry CandidateLedgerEntry) error {
	return p.traces.Save(ctx, EvaluationTrace{TraceID: fmt.Sprintf("eval_%s_%d", candidateID, p.now().UnixNano()), HandoffID: handoffID, RunID: req.RunID, CandidateID: candidateID, EvidenceScore: evidenceScore, EvaluationResult: eval, TrustGateDecision: gate.Decision, TrustScore: gate.TrustScore, EntityID: entry.EntityID, RelationID: entry.RelationInstanceID, FinalState: entry.CandidateState, Reason: entry.DecisionReason, CreatedAt: p.now()})
}

func (p *Processor) enqueueReview(ctx context.Context, handoffID string, req supplyruntime.HandoffRequest, entry CandidateLedgerEntry, reason string) error {
	return p.reviews.Enqueue(ctx, ReviewTask{TaskID: fmt.Sprintf("rev_%s", entry.CandidateID), HandoffID: handoffID, RunID: req.RunID, CandidateID: entry.CandidateID, CandidateType: entry.CandidateType, EntityID: entry.EntityID, RelationID: entry.RelationInstanceID, Reason: reason, Priority: "normal", CreatedAt: p.now()})
}

func normalizeFieldPolicy(policy FieldPolicy) FieldPolicy {
	if policy.MergeStrategy == "" {
		policy.MergeStrategy = FieldMergeCanonical
	}
	if policy.MergeStrategy == FieldMergeObservation && policy.MaxObservations <= 0 {
		policy.MaxObservations = 5
	}
	return policy
}

func candidateID(c supplyruntime.HandoffCandidate) string {
	if c.EntityCandidate != nil {
		return c.EntityCandidate.CandidateID
	}
	if c.RelationCandidate != nil {
		return c.RelationCandidate.CandidateID
	}
	return ""
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
