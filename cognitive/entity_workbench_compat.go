package cognitive

import (
	"context"
	"database/sql"

	"dintal.io/harvest/foundry/entityworkbench"
	ontologyoag "dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
)

// Entity workbench projections and object authoring belong to Foundry. Keep
// aliases at the old import path while HTTP wiring and downstream clients
// migrate to foundry/entityworkbench.
type EntityWorkbenchService = entityworkbench.EntityWorkbenchService
type EntitySummaryResponse = entityworkbench.EntitySummaryResponse
type EntitySummaryCounts = entityworkbench.EntitySummaryCounts
type SummaryRelation = entityworkbench.SummaryRelation
type SummaryGap = entityworkbench.SummaryGap
type EntityWorkbenchHeader = entityworkbench.EntityWorkbenchHeader
type CognitionCard = entityworkbench.CognitionCard
type ExpertBlock = entityworkbench.ExpertBlock
type CognitionListResponse = entityworkbench.CognitionListResponse
type WorkbenchRelation = entityworkbench.WorkbenchRelation
type RelationPropView = entityworkbench.RelationPropView
type RelationListResponse = entityworkbench.RelationListResponse
type WorkbenchLogic = entityworkbench.WorkbenchLogic
type LogicListResponse = entityworkbench.LogicListResponse
type WorkbenchAction = entityworkbench.WorkbenchAction
type ActionListResponse = entityworkbench.ActionListResponse
type WorkbenchSource = entityworkbench.WorkbenchSource
type SourceGap = entityworkbench.SourceGap
type SourceListResponse = entityworkbench.SourceListResponse
type CreateCognitionRequest = entityworkbench.CreateCognitionRequest
type CreateCognitionResponse = entityworkbench.CreateCognitionResponse
type CreateSourceRequest = entityworkbench.CreateSourceRequest
type SourceSchedule = entityworkbench.SourceSchedule
type CreateSourceResponse = entityworkbench.CreateSourceResponse
type PatchCognitionRequest = entityworkbench.PatchCognitionRequest
type PatchCognitionResponse = entityworkbench.PatchCognitionResponse
type PropertyAnnotationResponse = entityworkbench.PropertyAnnotationResponse
type PatchEntityTypeRequest = entityworkbench.PatchEntityTypeRequest
type PatchEntityTypeResponse = entityworkbench.PatchEntityTypeResponse
type SuggestMetadataRequest = entityworkbench.SuggestMetadataRequest
type SuggestMetadataResponse = entityworkbench.SuggestMetadataResponse

type CognitionOverlay = entityworkbench.CognitionOverlay
type CognitionOverlayStore = entityworkbench.CognitionOverlayStore
type EntityTypeOverlay = entityworkbench.EntityTypeOverlay
type EntityTypeOverlayStore = entityworkbench.EntityTypeOverlayStore
type CognitionProposal = entityworkbench.CognitionProposal
type CognitionProposalStore = entityworkbench.CognitionProposalStore
type MemOverlayStore = entityworkbench.MemOverlayStore
type MemEntityTypeOverlayStore = entityworkbench.MemEntityTypeOverlayStore
type MemProposalStore = entityworkbench.MemProposalStore

type EntityWorkbenchProjection = entityworkbench.EntityWorkbenchProjection
type ProjectionProfile = entityworkbench.ProjectionProfile
type ProjectionSemantic = entityworkbench.ProjectionSemantic
type ProjectionCognitionGroup = entityworkbench.ProjectionCognitionGroup
type CognitionAttr = entityworkbench.CognitionAttr
type ProjectionTemporality = entityworkbench.ProjectionTemporality
type ProjectionFeature = entityworkbench.ProjectionFeature
type ProjectionStorageBinding = entityworkbench.ProjectionStorageBinding
type ProjectionObjectView = entityworkbench.ProjectionObjectView
type ProjectionAction = entityworkbench.ProjectionAction
type SourceNode = entityworkbench.SourceNode
type ProjectionRelation = entityworkbench.ProjectionRelation
type ProjectionRule = entityworkbench.ProjectionRule
type ProjectionIntentHints = entityworkbench.ProjectionIntentHints

type CreateEntityTypeRequest = entityworkbench.CreateEntityTypeRequest
type ObjectPrimaryKeyDef = entityworkbench.ObjectPrimaryKeyDef
type IdentityFieldDef = entityworkbench.IdentityFieldDef
type SourceMappingInput = entityworkbench.SourceMappingInput
type IdentityMapDef = entityworkbench.IdentityMapDef
type ScheduleDef = entityworkbench.ScheduleDef
type AssetBindingInput = entityworkbench.AssetBindingInput
type AssetSubPropInput = entityworkbench.AssetSubPropInput
type CognitionInput = entityworkbench.CognitionInput
type CreateEntityTypeResponse = entityworkbench.CreateEntityTypeResponse
type EntityTypeProposal = entityworkbench.EntityTypeProposal
type EntityTypeProposalStore = entityworkbench.EntityTypeProposalStore
type ValidateEntityTypeResponse = entityworkbench.ValidateEntityTypeResponse
type MemEntityTypeProposalStore = entityworkbench.MemEntityTypeProposalStore
type SQLEntityTypeProposalStore = entityworkbench.SQLEntityTypeProposalStore

func NewEntityWorkbenchService(snapshot SnapshotProvider, oag OAGClient, store MappingStore, overlays CognitionOverlayStore, proposals CognitionProposalStore) *EntityWorkbenchService {
	return entityworkbench.NewEntityWorkbenchService(snapshot, oag, store, overlays, proposals)
}

func NewMemOverlayStore() *MemOverlayStore { return entityworkbench.NewMemOverlayStore() }
func NewMemEntityTypeOverlayStore() *MemEntityTypeOverlayStore {
	return entityworkbench.NewMemEntityTypeOverlayStore()
}
func NewMemProposalStore() *MemProposalStore { return entityworkbench.NewMemProposalStore() }
func NewMemEntityTypeProposalStore() *MemEntityTypeProposalStore {
	return entityworkbench.NewMemEntityTypeProposalStore()
}
func NewSQLEntityTypeProposalStore(ctx context.Context, db *sql.DB, dialect string) (*SQLEntityTypeProposalStore, error) {
	return entityworkbench.NewSQLEntityTypeProposalStore(ctx, db, dialect)
}

func countRelationsForEntity(relations []schema.RelationDef, entityType string) int {
	return entityworkbench.CountRelationsForEntity(relations, entityType)
}

func buildCoveredByMap(bindings []*schema.SourceMappingDef) map[string][]string {
	return entityworkbench.BuildCoveredByMap(bindings)
}

func deriveWorkbenchHealth(et schema.EntityTypeDef, bindings []*schema.SourceMappingDef) (int, string) {
	return entityworkbench.DeriveWorkbenchHealth(et, bindings)
}

func effectiveSupplyKind(kind string) string {
	return entityworkbench.EffectiveSupplyKind(kind)
}

func newWorkbenchOAGRequest(entityType string) ontologyoag.QueryRequest {
	return entityworkbench.NewWorkbenchOAGRequest(entityType)
}
