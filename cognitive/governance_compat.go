package cognitive

import (
	"context"
	"database/sql"

	"dintal.io/harvest/foundry/governance"
)

// Deprecated compatibility aliases. Metadata governance projections are owned
// by Foundry; new handlers should import foundry/governance directly.
type GovernanceProjectionService = governance.GovernanceProjectionService
type GovernanceClassificationStore = governance.GovernanceClassificationStore
type GovernanceClassificationRun = governance.GovernanceClassificationRun
type GovernanceClassificationDecision = governance.GovernanceClassificationDecision
type GovernanceClassificationRunRequest = governance.GovernanceClassificationRunRequest
type GovernanceClassificationDecisionRequest = governance.GovernanceClassificationDecisionRequest
type MemGovernanceClassificationStore = governance.MemGovernanceClassificationStore
type SQLGovernanceClassificationStore = governance.SQLGovernanceClassificationStore

type GovernanceListResponse = governance.GovernanceListResponse
type GovernanceObjectItem = governance.GovernanceObjectItem
type GovernanceFieldDetailResponse = governance.GovernanceFieldDetailResponse
type GovernanceFieldItem = governance.GovernanceFieldItem
type GovernanceSynonym = governance.GovernanceSynonym
type GovernanceTopVal = governance.GovernanceTopVal
type GovernanceMetricCandidate = governance.GovernanceMetricCandidate
type GovernanceDiscoverMetricsResponse = governance.GovernanceDiscoverMetricsResponse
type GovernanceMetricDecisionResponse = governance.GovernanceMetricDecisionResponse
type GovernanceClassifyStats = governance.GovernanceClassifyStats
type GovernanceGap = governance.GovernanceGap
type GovernanceClassifyReportResponse = governance.GovernanceClassifyReportResponse
type GovernanceClassifyCard = governance.GovernanceClassifyCard
type GovernanceFixRequest = governance.GovernanceFixRequest
type GovernanceFixResponse = governance.GovernanceFixResponse
type BizRecommendChat = governance.BizRecommendChat
type RecommendBizRequest = governance.RecommendBizRequest
type RecommendNamedField = governance.RecommendNamedField
type RecommendCandidate = governance.RecommendCandidate
type RecommendTopVal = governance.RecommendTopVal
type RecommendBizResponse = governance.RecommendBizResponse
type RecommendSuggestion = governance.RecommendSuggestion

const (
	GovernanceClassificationAlgorithm        = governance.GovernanceClassificationAlgorithm
	GovernanceClassificationAlgorithmVersion = governance.GovernanceClassificationAlgorithmVersion
	GovernanceClassificationRunCompleted     = governance.GovernanceClassificationRunCompleted
	GovernanceClassificationRunFailed        = governance.GovernanceClassificationRunFailed
	governanceSynonymSourceGov               = "governance"
	governanceSynonymSourceOntology          = "ontology"
)

func NewGovernanceProjectionService(snapshot SnapshotProvider, store MappingStore, overlays CognitionOverlayStore) *GovernanceProjectionService {
	return governance.NewGovernanceProjectionService(snapshot, store, overlays)
}

func NewMemGovernanceClassificationStore() *MemGovernanceClassificationStore {
	return governance.NewMemGovernanceClassificationStore()
}

func NewSQLGovernanceClassificationStore(ctx context.Context, db *sql.DB, dialect string) (*SQLGovernanceClassificationStore, error) {
	return governance.NewSQLGovernanceClassificationStore(ctx, db, dialect)
}
