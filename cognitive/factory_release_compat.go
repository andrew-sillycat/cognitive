package cognitive

import (
	"context"

	factory "dintal.io/harvest/fde/factory"
)

// Compatibility aliases. Release manifests, deployment bindings and artifact
// lineage belong to the FDE Factory design-time boundary. Runtime harnesses
// consume these immutable records; the transitional cognitive package keeps
// aliases for existing callers while the HTTP surface is migrated.
type FactoryReleaseRequest = factory.FactoryReleaseRequest
type FactoryDeploymentRequest = factory.FactoryDeploymentRequest
type FactoryDeploymentResponse = factory.FactoryDeploymentResponse
type FactoryRollbackRequest = factory.FactoryRollbackRequest
type FactoryRollbackResponse = factory.FactoryRollbackResponse
type FactoryRuntimeBinding = factory.FactoryRuntimeBinding
type FactoryReleaseResponse = factory.FactoryReleaseResponse
type FactoryReleaseRecord = factory.FactoryReleaseRecord
type FactoryDeploymentRecord = factory.FactoryDeploymentRecord
type FactorySemanticNode = factory.FactorySemanticNode
type FactorySemanticEdge = factory.FactorySemanticEdge
type FactorySemanticProjection = factory.FactorySemanticProjection
type FactoryArtifactRequest = factory.FactoryArtifactRequest
type FactoryArtifactRecord = factory.FactoryArtifactRecord

// FactoryReleaseService keeps the old package-local workspace field required
// by legacy in-package integrations while delegating all release behavior to
// the canonical FDE Factory implementation.
type FactoryReleaseService struct {
	workspace *WorkspaceService
	inner     *factory.FactoryReleaseService
}

func NewFactoryReleaseService(workspace *WorkspaceService, modelPack *ModelPackService) *FactoryReleaseService {
	return &FactoryReleaseService{workspace: workspace, inner: factory.NewFactoryReleaseService(workspace, modelPack)}
}

func (s *FactoryReleaseService) WithSnapshot(snapshot SnapshotProvider) *FactoryReleaseService {
	if s != nil && s.inner != nil {
		s.inner.WithSnapshot(snapshot)
	}
	return s
}

func (s *FactoryReleaseService) WithRepository(repository FactoryRepository) *FactoryReleaseService {
	if s != nil && s.inner != nil {
		s.inner.WithRepository(repository)
	}
	return s
}

func (s *FactoryReleaseService) WithValidationRequired(required bool) *FactoryReleaseService {
	if s != nil && s.inner != nil {
		s.inner.WithValidationRequired(required)
	}
	return s
}

func (s *FactoryReleaseService) WithReviewService(review *FactoryReviewService) *FactoryReleaseService {
	if s != nil && s.inner != nil {
		s.inner.WithReviewService(review)
	}
	return s
}

func (s *FactoryReleaseService) WithReviewRequired(required bool) *FactoryReleaseService {
	if s != nil && s.inner != nil {
		s.inner.WithReviewRequired(required)
	}
	return s
}

func (s *FactoryReleaseService) Release(ctx context.Context, workspaceID string, req FactoryReleaseRequest) (*FactoryReleaseResponse, error) {
	return s.inner.Release(ctx, workspaceID, req)
}

func (s *FactoryReleaseService) ListReleases(ctx context.Context, workspaceID string) ([]FactoryReleaseRecord, error) {
	return s.inner.ListReleases(ctx, workspaceID)
}

func (s *FactoryReleaseService) ListDeployments(ctx context.Context, workspaceID string) ([]FactoryDeploymentRecord, error) {
	return s.inner.ListDeployments(ctx, workspaceID)
}

func (s *FactoryReleaseService) RegisterArtifact(ctx context.Context, workspaceID string, req FactoryArtifactRequest) (*FactoryArtifactRecord, error) {
	return s.inner.RegisterArtifact(ctx, workspaceID, req)
}

func (s *FactoryReleaseService) ListArtifacts(ctx context.Context, workspaceID string) ([]FactoryArtifactRecord, error) {
	return s.inner.ListArtifacts(ctx, workspaceID)
}

func (s *FactoryReleaseService) ProjectSemantic(ctx context.Context, workspaceID string) (*FactorySemanticProjection, error) {
	return s.inner.ProjectSemantic(ctx, workspaceID)
}

func (s *FactoryReleaseService) Deploy(ctx context.Context, workspaceID string, req FactoryDeploymentRequest) (*FactoryDeploymentResponse, error) {
	return s.inner.Deploy(ctx, workspaceID, req)
}

func (s *FactoryReleaseService) Rollback(ctx context.Context, workspaceID string, req FactoryRollbackRequest) (*FactoryRollbackResponse, error) {
	return s.inner.Rollback(ctx, workspaceID, req)
}

func factoryDraftDigest(raw string) string { return factory.DraftDigest(raw) }
