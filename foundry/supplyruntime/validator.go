package supplyruntime

import "fmt"

type ContractValidator struct{}

func (v ContractValidator) Validate(req SkillRunRequest, result SkillRunResult) error {
	if result.RunID == "" {
		return fmt.Errorf("result run_id is required")
	}
	if result.RunID != req.RunID {
		return fmt.Errorf("result run_id mismatch: %s != %s", result.RunID, req.RunID)
	}
	if result.Status != SkillRunSucceeded && result.Status != SkillRunPartial && result.Status != SkillRunFailed {
		return fmt.Errorf("unsupported result status: %s", result.Status)
	}
	if result.Status == SkillRunFailed {
		return nil
	}
	rawItems := map[string]RawItem{}
	for i, item := range result.RawItems {
		if item.RawItemID == "" {
			return fmt.Errorf("raw_items[%d].raw_item_id is required", i)
		}
		if item.MediaType == "" {
			return fmt.Errorf("raw_items[%d].media_type is required", i)
		}
		if item.ArtifactPath == "" {
			return fmt.Errorf("raw_items[%d].artifact_path is required", i)
		}
		if item.ContentHash == "" {
			return fmt.Errorf("raw_items[%d].content_hash is required", i)
		}
		rawItems[item.RawItemID] = item
	}
	for i, cand := range result.EntityCandidates {
		if err := validateEntityCandidate(i, cand, rawItems, req.OutputContract); err != nil {
			return err
		}
	}
	for i, cand := range result.RelationCandidates {
		if err := validateRelationCandidate(i, cand, rawItems, req.OutputContract); err != nil {
			return err
		}
	}
	return nil
}

func validateEntityCandidate(index int, cand EntityCandidate, rawItems map[string]RawItem, contract OutputContract) error {
	prefix := fmt.Sprintf("entity_candidates[%d]", index)
	if cand.CandidateID == "" {
		return fmt.Errorf("%s.candidate_id is required", prefix)
	}
	if cand.EntityType == "" {
		return fmt.Errorf("%s.entity_type is required", prefix)
	}
	if cand.EntityID != "" {
		return fmt.Errorf("%s must not contain final entity_id", prefix)
	}
	if cand.LifecycleState != "" {
		return fmt.Errorf("%s must not contain lifecycle_state", prefix)
	}
	if cand.ReviewDecision != "" {
		return fmt.Errorf("%s must not contain review_decision", prefix)
	}
	return validateCandidateEvidence(prefix, cand.RawItemID, cand.EvidenceRefs, rawItems, contract)
}

func validateRelationCandidate(index int, cand RelationCandidate, rawItems map[string]RawItem, contract OutputContract) error {
	prefix := fmt.Sprintf("relation_candidates[%d]", index)
	if cand.CandidateID == "" {
		return fmt.Errorf("%s.candidate_id is required", prefix)
	}
	if cand.RelationType == "" {
		return fmt.Errorf("%s.relation_type is required", prefix)
	}
	if cand.RelationInstanceID != "" {
		return fmt.Errorf("%s must not contain final relation_instance_id", prefix)
	}
	if cand.LifecycleState != "" {
		return fmt.Errorf("%s must not contain lifecycle_state", prefix)
	}
	if cand.ReviewDecision != "" {
		return fmt.Errorf("%s must not contain review_decision", prefix)
	}
	return validateCandidateEvidence(prefix, cand.RawItemID, cand.EvidenceRefs, rawItems, contract)
}

func validateCandidateEvidence(prefix, rawItemID string, refs []EvidenceRef, rawItems map[string]RawItem, contract OutputContract) error {
	if rawItemID == "" {
		return fmt.Errorf("%s.raw_item_id is required", prefix)
	}
	if _, ok := rawItems[rawItemID]; !ok {
		return fmt.Errorf("%s.raw_item_id references missing raw item: %s", prefix, rawItemID)
	}
	if contract.EvidenceRequiredForCandidate && len(refs) == 0 {
		return fmt.Errorf("%s.evidence_refs is required", prefix)
	}
	for i, ref := range refs {
		if ref.RawItemID == "" {
			return fmt.Errorf("%s.evidence_refs[%d].raw_item_id is required", prefix, i)
		}
		if _, ok := rawItems[ref.RawItemID]; !ok {
			return fmt.Errorf("%s.evidence_refs[%d].raw_item_id references missing raw item: %s", prefix, i, ref.RawItemID)
		}
		if ref.FieldPath == "" {
			return fmt.Errorf("%s.evidence_refs[%d].field_path is required", prefix, i)
		}
		if ref.EvidenceLocation.MediaType == "" {
			return fmt.Errorf("%s.evidence_refs[%d].evidence_location.media_type is required", prefix, i)
		}
		if !hasAnchor(ref.EvidenceLocation) {
			return fmt.Errorf("%s.evidence_refs[%d].evidence_location anchor is required", prefix, i)
		}
	}
	return nil
}

func hasAnchor(loc EvidenceLocation) bool {
	return loc.CSSSelector != "" || loc.JSONPath != "" || loc.PageBBox != "" || loc.TimestampRange != "" || loc.CellRef != "" || len(loc.TextSpan) > 0
}
