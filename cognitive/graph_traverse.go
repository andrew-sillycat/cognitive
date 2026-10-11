package cognitive

import "dintal.io/harvest/aip/graph"

// Compatibility alias. Graph traversal is an AIP graph-consumption primitive.
type GraphTraverseService = graph.TraverseService

func NewGraphTraverseService(client OAGClient) *GraphTraverseService {
	return graph.NewTraverseService(client)
}
