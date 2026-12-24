package objectset

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestSupabaseValidityAndAmounts(t *testing.T) {
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := supabase.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	checkValidityAndAmounts(t, db)
	t.Log("verified", testsupabase.Image)
}
