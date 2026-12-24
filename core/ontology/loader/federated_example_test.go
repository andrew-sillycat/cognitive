package loader

import (
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
)

func TestFederatedObjectExampleRemainsValid(t *testing.T) {
	model, err := LoadYAML(filepath.Join("..", "examples", "federated-object", "ontology.yaml"))
	if err != nil {
		t.Fatalf("load example ontology: %v", err)
	}
	report := modelcheck.ValidateModel(model)
	if report.Errors != 0 {
		t.Fatalf("example ontology has validation errors: %+v", report.Issues)
	}

	catalog, err := LoadStorageBindingCatalog(filepath.Join("..", "examples", "federated-object", "storage-bindings.production.yaml"))
	if err != nil {
		t.Fatalf("load example binding catalog: %v", err)
	}
	if len(catalog.Bindings) != len(model.StorageBindings) {
		t.Fatalf("catalog bindings=%d, embedded snapshot=%d", len(catalog.Bindings), len(model.StorageBindings))
	}
}
