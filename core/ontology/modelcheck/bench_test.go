package modelcheck_test

import (
	"path/filepath"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
)

func BenchmarkValidateCreditOntologyModel(b *testing.B) {
	m, err := loader.LoadYAML(filepath.Join("..", "testdata", "model_packs", "njcb_credit_dd_sample", "ontology.yaml"))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rep := modelcheck.ValidateModel(m)
		if rep == nil || rep.Errors != 0 {
			b.Fatalf("expected 0 errors on sample credit ontology, got %+v", rep)
		}
	}
}
