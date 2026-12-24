// Package graph contains graph traversal consumers used by AIP.
package graph

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

type QueryClient interface {
	BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error)
}

type TraverseService struct{ oag QueryClient }

func NewTraverseService(client QueryClient) *TraverseService { return &TraverseService{oag: client} }

func (s *TraverseService) Traverse(ctx context.Context, plan oag.TraversalPlan, tenantID string) (*oag.TraversalResult, error) {
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType: oag.QueryGraphTraverse, Traversal: &plan,
		Constraints: oag.Constraints{TenantID: tenantID, PermissionScope: oag.ScopeAgentDefault},
	})
	if err != nil {
		return nil, err
	}
	return result.Traversal, nil
}
