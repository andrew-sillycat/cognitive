package entityworkbench

import (
	"strings"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	platformerrors "dintal.io/harvest/platform/errors"
	ontologyoag "github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// The entity workbench is a Foundry projection over published ontology and
// source mappings. These aliases keep its dependency surface explicit.
type SnapshotProvider = snapshot.Provider
type OAGClient = foundryoag.Client
type MappingStore = foundrydatasupply.MappingStore
type ValidationError = platformerrors.ValidationError

const (


)

func newAgentDefaultConstraints(tenantID string, limit int) ontologyoag.Constraints {
	return ontologyoag.Constraints{
		TenantID:        tenantID,
		PermissionScope: ontologyoag.ScopeAgentDefault,
		LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
		Limit:           limit,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func relationDiscoveryMode(relation schema.RelationDef) string {
	switch relation.Discovery.Mode {
	case "", "declared", "explicit":
		return "declared"
	default:
		return "learned"
	}
}

func discoveryModeLabel(mode string) string {
	switch mode {
	case "declared":
		return "显式声明"
	case "learned":
		return "推断发现"
	default:
		return mode
	}
}
