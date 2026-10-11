package cognitive

import (
	"dintal.io/harvest/fde/factory"
	"dintal.io/harvest/fde/workspace"
)

type FactorySourceEvidence = factory.FactorySourceEvidence
type FactorySourceEvidenceRequest = factory.FactorySourceEvidenceRequest
type FactorySourceEvidenceExtractRequest = factory.FactorySourceEvidenceExtractRequest
type FactorySourceEvidenceParseRequest = factory.FactorySourceEvidenceParseRequest
type FactorySourceEvidenceService = factory.FactorySourceEvidenceService

func NewFactorySourceEvidenceService(ws *workspace.WorkspaceService) *factory.FactorySourceEvidenceService {
	return factory.NewFactorySourceEvidenceService(ws)
}
