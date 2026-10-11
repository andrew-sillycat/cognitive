package cognitive

import (
	"dintal.io/harvest/foundry/catalog"
)

// Rule shelf now belongs to Foundry catalog. These aliases keep the legacy
// HTTP assembly and callers source-compatible while the package boundary is
// migrated away from the transitional cognitive package.
const (
	RuleAssetLogic  = catalog.RuleAssetLogic
	RuleAssetPolicy = catalog.RuleAssetPolicy
	RuleAssetAction = catalog.RuleAssetAction
)

type RuleShelfService = catalog.RuleShelfService
type RuleShelfParams = catalog.RuleShelfParams
type RuleShelfSolutionSource = catalog.RuleShelfSolutionSource
type RuleShelfDomainSource = catalog.RuleShelfDomainSource
type RuleShelfSource = catalog.RuleShelfSource
type RuleShelfSummary = catalog.RuleShelfSummary
type RuleShelfItem = catalog.RuleShelfItem
type RuleShelfResponse = catalog.RuleShelfResponse

func NewRuleShelfService(snapshot SnapshotProvider) *RuleShelfService {
	return catalog.NewRuleShelfService(snapshot)
}
