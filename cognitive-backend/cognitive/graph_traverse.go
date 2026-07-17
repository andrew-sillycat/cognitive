package cognitive

import (
	"context"

	"dintal.io/ontology/oag"
)

// GraphTraverseService 多跳图谱遍历服务。
type GraphTraverseService struct {
	oag OAGClient
}

func NewGraphTraverseService(oag OAGClient) *GraphTraverseService {
	return &GraphTraverseService{oag: oag}
}

// Traverse 执行声明式多跳遍历。
func (s *GraphTraverseService) Traverse(ctx context.Context, plan oag.TraversalPlan, tenantID string) (*oag.TraversalResult, error) {
	req := oag.QueryRequest{
		QueryType: oag.QueryGraphTraverse,
		Traversal: &plan,
		Constraints: oag.Constraints{
			TenantID:        tenantID,
			PermissionScope: oag.ScopeAgentDefault,
		},
	}

	result, err := s.oag.BusinessGraphQuery(ctx, req)
	if err != nil {
		return nil, err
	}
	return result.Traversal, nil
}
