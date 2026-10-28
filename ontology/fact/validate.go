package fact

import (
	"fmt"
	"strings"
)

var validStatuses = map[string]bool{
	"confirmed": true, "unknown": true, "conflict": true, "stale": true,
	"hypothesis": true, "access_denied": true, "superseded": true,
}

func (a Assertion) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return fmt.Errorf("fact id is required")
	}
	if strings.TrimSpace(a.TenantID) == "" {
		return fmt.Errorf("fact tenant_id is required")
	}
	if a.Layer != "" && a.Layer != LayerTBox && a.Layer != LayerABox {
		return fmt.Errorf("fact layer %q is invalid", a.Layer)
	}
	if strings.TrimSpace(a.ObjectRef) == "" {
		return fmt.Errorf("fact object_ref is required")
	}
	if strings.TrimSpace(a.PropertyRef) == "" {
		return fmt.Errorf("fact property_ref is required")
	}
	if a.ValueKind != "" && a.ValueKind != ValueRef && a.ValueKind != ValueLiteral && a.ValueKind != ValueJSON {
		return fmt.Errorf("fact value_kind %q is invalid", a.ValueKind)
	}
	if a.ValidFrom.IsZero() {
		return fmt.Errorf("fact valid_from is required")
	}
	if a.ValidTo != nil && !a.ValidTo.After(a.ValidFrom) {
		return fmt.Errorf("fact valid_to must be after valid_from")
	}
	if a.Status == "" {
		return fmt.Errorf("fact status is required")
	}
	if !validStatuses[a.Status] {
		return fmt.Errorf("fact status %q is invalid", a.Status)
	}
	if a.SupersedesID == a.ID && a.SupersedesID != "" {
		return fmt.Errorf("fact cannot supersede itself")
	}
	return nil
}

func (s Snapshot) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("snapshot id is required")
	}
	if strings.TrimSpace(s.TenantID) == "" {
		return fmt.Errorf("snapshot tenant_id is required")
	}
	if s.RecordedAt.IsZero() {
		return fmt.Errorf("snapshot recorded_at is required")
	}
	return nil
}
