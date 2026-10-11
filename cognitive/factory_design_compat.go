package cognitive

import (
	factory "dintal.io/harvest/fde/factory"
	"dintal.io/harvest/fde/workspace"
)

// Compatibility aliases. Project design controls belong to FDE Factory.
type FactoryAgentProfile = factory.FactoryAgentProfile
type FactoryAgentProfileRequest = factory.FactoryAgentProfileRequest
type FactoryAgentProfileService = factory.FactoryAgentProfileService
type FactoryRuntimeFeedbackRequest = factory.FactoryRuntimeFeedbackRequest
type FactoryRuntimeFeedback = factory.FactoryRuntimeFeedback
type FactoryBuildTask = factory.FactoryBuildTask
type FactoryFeedbackService = factory.FactoryFeedbackService
type FactoryReviewActionRequest = factory.FactoryReviewActionRequest
type FactoryReviewEvent = factory.FactoryReviewEvent
type FactoryReviewState = factory.FactoryReviewState
type FactoryReviewService = factory.FactoryReviewService
type FactoryPackImportRequest = factory.FactoryPackImportRequest
type FactoryPackImportResponse = factory.FactoryPackImportResponse
type FactoryPackImportService = factory.FactoryPackImportService
type FactoryPackValidationCase = factory.FactoryPackValidationCase
type FactoryCommitRequest = factory.FactoryCommitRequest
type FactoryCommitRecord = factory.FactoryCommitRecord
type FactoryCommitService = factory.FactoryCommitService
type FactoryDiffItem = factory.FactoryDiffItem
type FactoryDiffResponse = factory.FactoryDiffResponse
type FactoryDiffService = factory.FactoryDiffService
type FactoryMergeRequest = factory.FactoryMergeRequest
type FactoryMergeConflict = factory.FactoryMergeConflict
type FactoryMergeResponse = factory.FactoryMergeResponse
type FactoryMergeService = factory.FactoryMergeService

type FactoryRepositoryCommit = factory.FactoryRepositoryCommit
type FactoryRepositoryCommitResult = factory.FactoryRepositoryCommitResult
type FactoryRepository = factory.FactoryRepository
type GiteaRepositoryConfig = factory.GiteaRepositoryConfig
type FactoryRepositoryStatus = factory.FactoryRepositoryStatus
type FactoryRepositoryDescriptor = factory.FactoryRepositoryDescriptor
type GiteaRepository = factory.GiteaRepository

func NewGiteaRepository(config GiteaRepositoryConfig) (*GiteaRepository, error) {
	return factory.NewGiteaRepository(config)
}
func NewFactoryAgentProfileService(s *workspace.WorkspaceService) *FactoryAgentProfileService {
	return factory.NewFactoryAgentProfileService(s)
}
func NewFactoryFeedbackService(s *workspace.WorkspaceService) *FactoryFeedbackService {
	return factory.NewFactoryFeedbackService(s)
}
func NewFactoryReviewService(s *workspace.WorkspaceService) *FactoryReviewService {
	return factory.NewFactoryReviewService(s)
}
func NewFactoryPackImportService(s *workspace.WorkspaceService, root string) *FactoryPackImportService {
	return factory.NewFactoryPackImportService(s, root)
}
func NewFactoryCommitService(s *workspace.WorkspaceService) *FactoryCommitService {
	return factory.NewFactoryCommitService(s)
}
func NewFactoryDiffService(s *workspace.WorkspaceService) *FactoryDiffService {
	return factory.NewFactoryDiffService(s)
}
func NewFactoryMergeService(s *workspace.WorkspaceService, commits *FactoryCommitService) *FactoryMergeService {
	return factory.NewFactoryMergeService(s, commits)
}

func agentAllowsAction(profile *FactoryAgentProfile, actionID string) bool {
	return factory.AgentAllowsAction(profile, actionID)
}

func agentAllowsObject(profile *FactoryAgentProfile, objectRef string) bool {
	return factory.AgentAllowsObject(profile, objectRef)
}
