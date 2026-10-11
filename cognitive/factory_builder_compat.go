package cognitive

import (
	"context"

	factory "dintal.io/harvest/fde/factory"
	"dintal.io/harvest/fde/workspace"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
	"dintal.io/harvest/foundry/snapshot"
)

// Compatibility aliases. Semantic construction and the Factory Copilot are
// FDE design-time services; the root cognitive package only preserves the old
// transport and test API while callers migrate to fde/factory.
type FactorySemanticBuilderChat = factory.FactorySemanticBuilderChat
type FactorySemanticBuilderRequest = factory.FactorySemanticBuilderRequest
type FactorySemanticBuilderEvidence = factory.FactorySemanticBuilderEvidence
type FactorySemanticBuilderCandidate = factory.FactorySemanticBuilderCandidate
type FactorySemanticBuilderResponse = factory.FactorySemanticBuilderResponse
type FactorySemanticBuilderInvocation = factory.FactorySemanticBuilderInvocation
type FactorySemanticBuilderPolicy = factory.FactorySemanticBuilderPolicy

type FactoryCopilotRequest = factory.FactoryCopilotRequest
type FactoryCopilotResponse = factory.FactoryCopilotResponse
type FactoryCopilotTurn = factory.FactoryCopilotTurn

// The wrapper keeps two unexported fields for old in-package tests and legacy
// transport code. New code should depend on fde/factory directly.
type FactorySemanticBuilderService struct {
	workspace *WorkspaceService
	chat      FactorySemanticBuilderChat
	inner     *factory.FactorySemanticBuilderService
}

func (s *FactorySemanticBuilderService) WithDatasetRepo(repo datasupplyports.IDatasetRepository) *FactorySemanticBuilderService {
	if s != nil && s.inner != nil {
		s.inner.WithDatasetRepo(repo)
	}
	return s
}

func (s *FactorySemanticBuilderService) WithPolicy(policy FactorySemanticBuilderPolicy) *FactorySemanticBuilderService {
	if s != nil && s.inner != nil {
		s.inner.WithPolicy(policy)
	}
	return s
}

func (s *FactorySemanticBuilderService) Generate(ctx context.Context, workspaceID string, req FactorySemanticBuilderRequest) (*FactorySemanticBuilderResponse, error) {
	if s == nil || s.inner == nil {
		return nil, context.Canceled
	}
	return s.inner.Generate(ctx, workspaceID, req)
}

type FactoryCopilotService struct {
	workspace *WorkspaceService
	chat      FactorySemanticBuilderChat
	inner     *factory.FactoryCopilotService
}

func (s *FactoryCopilotService) Converse(ctx context.Context, workspaceID string, req FactoryCopilotRequest) (*FactoryCopilotResponse, error) {
	if s == nil || s.inner == nil {
		return nil, context.Canceled
	}
	return s.inner.Converse(ctx, workspaceID, req)
}

func (s *FactoryCopilotService) ListTurns(ctx context.Context, workspaceID string) ([]FactoryCopilotTurn, error) {
	if s == nil || s.inner == nil {
		return nil, context.Canceled
	}
	return s.inner.ListTurns(ctx, workspaceID)
}

func NewFactorySemanticBuilderService(workspaces *WorkspaceService, current snapshot.Provider, chat FactorySemanticBuilderChat) *FactorySemanticBuilderService {
	return &FactorySemanticBuilderService{
		workspace: workspaces,
		chat:      chat,
		inner:     factory.NewFactorySemanticBuilderService((*workspace.WorkspaceService)(workspaces), current, chat),
	}
}

func NewFactoryCopilotService(workspaces *WorkspaceService, current snapshot.Provider, chat FactorySemanticBuilderChat) *FactoryCopilotService {
	return &FactoryCopilotService{
		workspace: workspaces,
		chat:      chat,
		inner:     factory.NewFactoryCopilotService((*workspace.WorkspaceService)(workspaces), current, chat),
	}
}
