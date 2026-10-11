package cognitive

import "dintal.io/harvest/foundry/evidence"

// Compatibility aliases. Evidence belongs to the Foundry semantic/data layer.
type EvidenceStore = evidence.Store
type EvidenceNode = evidence.Node
type EvidenceRef = evidence.Ref
type WriteEvidenceNodeRequest = evidence.WriteNodeRequest
type LinkEvidenceRequest = evidence.LinkRequest
type EvidenceService = evidence.Service

func NewEvidenceService(store EvidenceStore) *EvidenceService {
	return evidence.NewService(store)
}
