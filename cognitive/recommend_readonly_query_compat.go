package cognitive

import (
	recommend "dintal.io/harvest/aip/recommend"
	foundryoag "dintal.io/harvest/foundry/oag"
)

func NewOAGReadOnlyQuery(oagClient foundryoag.Client, tenantID string) recommend.ReadOnlyQuery {
	return recommend.NewOAGReadOnlyQuery(oagClient, tenantID)
}
