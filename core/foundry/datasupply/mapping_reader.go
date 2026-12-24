package datasupply

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// MappingReader is the smallest本体映射 dependency needed by the data-source
// workbench. DataSupply reads mappings to report coverage; it does not own
// mapping validation or persistence.
type MappingReader interface {
	ListMappings(context.Context, string) ([]*schema.SourceMappingDef, error)
}
