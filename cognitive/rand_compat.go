package cognitive

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// randHex remains only for legacy cognitive services that have not yet moved.
func randHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
