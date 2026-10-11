package mcp

import (
	"context"
	"testing"
)

func TestStaticVerifier_OK(t *testing.T) {
	v := NewStaticTokenVerifier("s3cret", "t_futian", "claw")
	auth, err := v.Verify(context.Background(), "s3cret")
	if err != nil {
		t.Fatalf("want ok, got %v", err)
	}
	if auth.TenantID != "t_futian" {
		t.Fatalf("tenant should come from config, got %q", auth.TenantID)
	}
	if auth.Subject != "claw" {
		t.Fatalf("subject = %q", auth.Subject)
	}
}

func TestStaticVerifier_Mismatch(t *testing.T) {
	v := NewStaticTokenVerifier("s3cret", "t_futian", "")
	if _, err := v.Verify(context.Background(), "wrong"); err == nil {
		t.Fatal("mismatch should fail")
	}
}

// AUTH-4：secret 未配 → fail-closed，即便 bearer 也是空（不许空==空穿透）。
func TestStaticVerifier_NoSecret_FailClosed(t *testing.T) {
	v := NewStaticTokenVerifier("", "t_futian", "")
	if _, err := v.Verify(context.Background(), ""); err == nil {
		t.Fatal("empty secret must fail-closed, not allow empty bearer through")
	}
}

// AUTH-4：tenant 未配 → fail-closed，绝不回退 default。
func TestStaticVerifier_NoTenant_FailClosed(t *testing.T) {
	v := NewStaticTokenVerifier("s3cret", "", "")
	if _, err := v.Verify(context.Background(), "s3cret"); err == nil {
		t.Fatal("empty tenant must fail-closed")
	}
}
