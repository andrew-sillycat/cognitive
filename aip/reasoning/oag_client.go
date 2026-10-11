package reasoning

import (
	foundryoag "dintal.io/harvest/foundry/oag"
)

// OAGClient is an alias so reasoning and Foundry share one graph-read
// contract. The graph adapter itself lives in foundry/oag.
type OAGClient = foundryoag.Client

// ServiceOAGClient is retained for source compatibility with existing AIP
// wiring; new code should use foundry/oag.ServiceClient directly.
type ServiceOAGClient = foundryoag.ServiceClient
