package reasoning

import (
	"context"
	"fmt"

	"dintal.io/ontology/oag"
)

type OAGClient interface {
	BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error)
}

type ServiceOAGClient struct {
	Service *oag.Service
}

func (c ServiceOAGClient) BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	if c.Service == nil {
		return nil, fmt.Errorf("oag service is nil")
	}
	return c.Service.Query(ctx, req)
}
