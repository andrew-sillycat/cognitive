package fact

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// DigestAssertions returns a stable digest for a fact set independent of input order.
//
// This is the legacy snapshot wire format ("sha256:<hex>") used by the sqlite
// and mysql stores. Anything new that fingerprints TBox components for
// semantic_blobs must use JCSDigest (jcs.go), which is RFC 8785 and stable
// across hosts.
func DigestAssertions(assertions []Assertion) (string, error) {
	assertions = append([]Assertion(nil), assertions...)
	sort.Slice(assertions, func(i, j int) bool { return assertions[i].ID < assertions[j].ID })
	b, err := json.Marshal(assertions)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func VerifySnapshot(snapshot Snapshot, assertions []Assertion) error {
	digest, err := DigestAssertions(assertions)
	if err != nil {
		return err
	}
	if snapshot.FactDigest == "" || snapshot.FactDigest != digest {
		return fmt.Errorf("snapshot fact digest mismatch: expected %s, got %s", snapshot.FactDigest, digest)
	}
	return nil
}
