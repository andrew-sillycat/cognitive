package cognitive

import (
	"context"

	factory "dintal.io/harvest/fde/factory"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
)

// Compatibility aliases. Design-time validation belongs to FDE Factory;
// these names keep existing clients and tests source-compatible during the
// package migration.
type FactoryValidationRequest = factory.FactoryValidationRequest
type FactoryValidationCase = factory.FactoryValidationCase
type FactoryManualValidationCasesRequest = factory.FactoryManualValidationCasesRequest
type FactoryValidationCaseResult = factory.FactoryValidationCaseResult
type FactoryValidationEvaluation = factory.FactoryValidationEvaluation
type FactoryValidationCheck = factory.FactoryValidationCheck
type FactoryValidationStep = factory.FactoryValidationStep
type FactoryValidationComparison = factory.FactoryValidationComparison
type FactoryValidationResponse = factory.FactoryValidationResponse
type FactoryValidationService = factory.FactoryValidationService

func NewFactoryValidationService(workspace *WorkspaceService, modelPack *ModelPackService) *FactoryValidationService {
	return factory.NewFactoryValidationService(workspace, modelPack)
}

// Kept for package-local callers while dataset adapters move under Foundry.
func factoryValidationCasesFromDataset(ctx context.Context, repo datasupplyports.IDatasetRepository, datasetID string) ([]FactoryValidationCase, error) {
	return factory.ValidationCasesFromDataset(ctx, repo, datasetID)
}

func validateFactoryCandidateReferences(candidates []factory.FactoryReleaseCandidate, snapshot SnapshotProvider) []string {
	return factory.ValidateCandidateReferences(candidates, snapshot)
}
