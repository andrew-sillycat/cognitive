//go:build localpack

package snapshot

import (
	"path/filepath"
	"testing"
)

func TestLocalFutianPack(t *testing.T) {
	dir, err := filepath.Abs("../../model_packs/futian-oa-drafting-v0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("flow", func(t *testing.T) { checkPackFlow(t, dir) })
	t.Run("reject", func(t *testing.T) { checkRejectedSwitch(t, dir) })
}
