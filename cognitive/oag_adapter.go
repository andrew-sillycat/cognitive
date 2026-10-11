package cognitive

import foundryoag "dintal.io/harvest/foundry/oag"

// ServiceOAGClient is kept as a compatibility name for existing service
// wiring. The implementation belongs to Foundry because the graph is a
// read-facing enterprise fact boundary, not a Cognitive service detail.
type ServiceOAGClient = foundryoag.ServiceClient
