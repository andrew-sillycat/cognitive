package loader

import (
	"fmt"
	"os"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// LoadStorageBindingCatalog reads a versioned, environment-specific binding
// catalog. Feature/entity closure is validated when the catalog is merged into
// an OntologyModel because the standalone catalog intentionally has no copy of
// business semantics.
func LoadStorageBindingCatalog(path string) (*schema.StorageBindingCatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read storage binding catalog: %w", err)
	}
	return ParseStorageBindingCatalog(data)
}

func ParseStorageBindingCatalog(data []byte) (*schema.StorageBindingCatalog, error) {
	var catalog schema.StorageBindingCatalog
	if err := yaml.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("parse storage binding catalog: %w", err)
	}
	if catalog.Version == "" {
		return nil, fmt.Errorf("storage binding catalog: version is required")
	}
	refs := make(map[string]struct{}, len(catalog.Bindings))
	for index, binding := range catalog.Bindings {
		location := fmt.Sprintf("storage_bindings[%d]", index)
		if binding.Ref == "" || binding.EntityType == "" || binding.Feature == "" || binding.ConnectorRef == "" {
			return nil, fmt.Errorf("%s: ref, entity_type, feature and connector_ref are required", location)
		}
		if _, duplicate := refs[binding.Ref]; duplicate {
			return nil, fmt.Errorf("%s: duplicate ref %q", location, binding.Ref)
		}
		refs[binding.Ref] = struct{}{}
		if err := binding.ValidateDeploymentNeutral(); err != nil {
			return nil, fmt.Errorf("%s: %w", location, err)
		}
	}
	return &catalog, nil
}
