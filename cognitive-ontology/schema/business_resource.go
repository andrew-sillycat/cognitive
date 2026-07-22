package schema

import (
	"fmt"
	"strings"
)

const (
	BusinessResourceTypeData  = "data"
	BusinessResourceTypeAPI   = "api"
	BusinessResourceTypeMCP   = "mcp"
	BusinessResourceTypeTool  = "tool"
	BusinessResourceTypeSkill = "skill"

	BusinessResourceStatusDraft      = "draft"
	BusinessResourceStatusActive     = "active"
	BusinessResourceStatusDeprecated = "deprecated"
	BusinessResourceStatusBlocked    = "blocked"

	BusinessResourceStageRegister = "register"
	BusinessResourceStageAcquire  = "acquire"
	BusinessResourceStageParse    = "parse"
	BusinessResourceStageOrganize = "organize"
	BusinessResourceStageClassify = "classify"
	BusinessResourceStageSupply   = "supply"

	BusinessResourceAccessPublic     = "public"
	BusinessResourceAccessInternal   = "internal"
	BusinessResourceAccessRestricted = "restricted"
)

// BusinessResourceDef declares a governed resource that can be discovered,
// authorized and supplied. It is directory metadata, not a business EntityType.
// Runtime endpoints and credentials remain in connector/runtime registries.
type BusinessResourceDef struct {
	ID                string                    `yaml:"id" json:"id"`
	Name              string                    `yaml:"name" json:"name"`
	Description       string                    `yaml:"description,omitempty" json:"description,omitempty"`
	Type              string                    `yaml:"type" json:"type"`
	ResourceRef       string                    `yaml:"resource_ref" json:"resource_ref"`
	Version           string                    `yaml:"version" json:"version"`
	Status            string                    `yaml:"status" json:"status"`
	LifecycleStage    string                    `yaml:"lifecycle_stage" json:"lifecycle_stage"`
	OwnerRef          string                    `yaml:"owner_ref" json:"owner_ref"`
	Access            BusinessResourceAccessDef `yaml:"access" json:"access"`
	ConnectorRef      string                    `yaml:"connector_ref,omitempty" json:"connector_ref,omitempty"`
	ImplementationRef string                    `yaml:"implementation_ref,omitempty" json:"implementation_ref,omitempty"`
	CapabilityRefs    []string                  `yaml:"capability_refs,omitempty" json:"capability_refs,omitempty"`
	Metadata          map[string]string         `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

type BusinessResourceAccessDef struct {
	Mode  string   `yaml:"mode" json:"mode"`
	Roles []string `yaml:"roles,omitempty" json:"roles,omitempty"`
}

// ValidateDeploymentNeutral rejects configuration that belongs in a runtime
// connector or secret manager rather than an ontology release.
func (r BusinessResourceDef) ValidateDeploymentNeutral() error {
	if err := validateBusinessResourceLogicalRef("resource_ref", r.ResourceRef); err != nil {
		return err
	}
	if err := validateBusinessResourceLogicalRef("owner_ref", r.OwnerRef); err != nil {
		return err
	}
	if strings.Contains(r.ConnectorRef, "://") {
		return fmt.Errorf("connector_ref must be a logical name, not an endpoint URI")
	}
	if err := validateBusinessResourceLogicalRef("implementation_ref", r.ImplementationRef); err != nil {
		return err
	}
	for key, value := range r.Metadata {
		if isRuntimeConfigurationKey(key) {
			return fmt.Errorf("metadata key %q contains runtime endpoint or credential material", key)
		}
		if hasRuntimeEndpointScheme(value) {
			return fmt.Errorf("metadata value for %q contains a runtime endpoint", key)
		}
	}
	return nil
}

func validateBusinessResourceLogicalRef(field, value string) error {
	if value == "" {
		return nil
	}
	if strings.ContainsAny(value, "\r\n\t ") {
		return fmt.Errorf("%s must be a compact logical reference", field)
	}
	if hasRuntimeEndpointScheme(value) {
		return fmt.Errorf("%s must be a logical reference, not a runtime endpoint", field)
	}
	return nil
}

func hasRuntimeEndpointScheme(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, prefix := range []string{
		"http://", "https://", "ws://", "wss://", "mysql://", "postgres://",
		"postgresql://", "redis://", "mongodb://", "jdbc:",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func isRuntimeConfigurationKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), ".", "_"))
	for _, component := range strings.Split(normalized, "_") {
		switch component {
		case "endpoint", "url", "host", "hostname", "dsn", "user", "username",
			"password", "passwd", "token", "secret", "credential", "credentials",
			"apikey":
			return true
		}
	}
	return false
}
