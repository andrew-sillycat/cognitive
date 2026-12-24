// Package oag contains the Foundry-owned read adapter for the ontology graph.
//
// The adapter is deliberately query-only: consumers can read the business
// graph through OAG without receiving a registry or storage implementation.
package oag

import (
	"context"
	"fmt"

	ontologyoag "github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

// Client is the minimum read contract consumed by Foundry projections and AIP
// reasoning. It keeps the ontology graph boundary independent from storage.
type Client interface {
	BusinessGraphQuery(context.Context, ontologyoag.QueryRequest) (*ontologyoag.OAGQueryResult, error)
}

// ServiceClient adapts the ontology OAG service to the Foundry read contract.
type ServiceClient struct {
	Service *ontologyoag.Service
}

func (c ServiceClient) BusinessGraphQuery(ctx context.Context, req ontologyoag.QueryRequest) (*ontologyoag.OAGQueryResult, error) {
	if c.Service == nil {
		return nil, fmt.Errorf("oag service is nil")
	}
	result, err := c.Service.Query(ctx, req)
	if err == nil && result != nil {
		result.DataScope = ontologyoag.DataScope{Origin: ontologyoag.OriginCentral, Range: ontologyoag.RangeTenant}
	}
	return result, err
}
