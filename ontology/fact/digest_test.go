package fact

import "testing"

func TestDigestAssertionsIsStable(t *testing.T) {
	input := []Assertion{{ID: "b", TenantID: "t", ObjectRef: "o", PropertyRef: "p", Status: "confirmed"}, {ID: "a", TenantID: "t", ObjectRef: "o", PropertyRef: "p", Status: "confirmed"}}
	left, err := DigestAssertions(input)
	if err != nil {
		t.Fatal(err)
	}
	right, err := DigestAssertions([]Assertion{input[1], input[0]})
	if err != nil {
		t.Fatal(err)
	}
	if left == "" || left != right {
		t.Fatalf("unstable digest: %q %q", left, right)
	}
}

func TestVerifySnapshotDetectsDrift(t *testing.T) {
	assertions := []Assertion{{ID: "a", TenantID: "t", ObjectRef: "o", PropertyRef: "p", Status: "confirmed"}}
	digest, err := DigestAssertions(assertions)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifySnapshot(Snapshot{FactDigest: digest}, assertions); err != nil {
		t.Fatal(err)
	}
	assertions[0].Status = "stale"
	if err := VerifySnapshot(Snapshot{FactDigest: digest}, assertions); err == nil {
		t.Fatal("expected digest mismatch")
	}
}
