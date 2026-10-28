package fact

import (
	"testing"
	"time"
)

func TestAssertionValidateRejectsInvalidRange(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(-time.Hour)
	err := (Assertion{ID: "f", TenantID: "t", ObjectRef: "o", PropertyRef: "p", ValidFrom: from, ValidTo: &to, Status: "confirmed"}).Validate()
	if err == nil {
		t.Fatal("expected invalid time range")
	}
}
