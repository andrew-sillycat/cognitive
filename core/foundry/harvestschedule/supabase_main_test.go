package harvestschedule

import (
	"os"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }
