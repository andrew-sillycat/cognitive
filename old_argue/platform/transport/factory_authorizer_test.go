package transport

import (
	"context"
	"strings"
	"testing"

	fderuntime "dintal.io/harvest/fde/runtime"
	"dintal.io/harvest/platform/authn"
)

func TestFactoryPrincipalActionAuthorizerBindsTenantActionAndObject(t *testing.T) {
	authorizer := NewFactoryPrincipalActionAuthorizer()
	record := fderuntime.FactoryRuntimeRunRecord{TenantID: "tenant-a", OrgID: "org-a"}
	proposal := fderuntime.FactoryRuntimeActionProposal{ActionID: "contract-review", TargetObjectRef: "Contract:C-001"}
	ctx := authn.WithPrincipal(context.Background(), authn.Principal{
		Subject: "user-1", TenantID: "tenant-a", OrgID: "org-a",
		ActionScopes: []string{"contract-review:*"}, ObjectScopes: []string{"Contract:C-001"},
	})
	if err := authorizer.Authorize(ctx, "ws-1", record, proposal); err != nil {
		t.Fatalf("matching principal should be allowed: %v", err)
	}

	denied := record
	denied.TenantID = "tenant-b"
	if err := authorizer.Authorize(ctx, "ws-1", denied, proposal); err == nil || !strings.Contains(err.Error(), "tenant/org") {
		t.Fatalf("tenant mismatch should be denied: %v", err)
	}
	denied = record
	proposal.ActionID = "payment"
	if err := authorizer.Authorize(ctx, "ws-1", denied, proposal); err == nil || !strings.Contains(err.Error(), "action payment") {
		t.Fatalf("action scope mismatch should be denied: %v", err)
	}
	proposal.ActionID = "contract-review"
	proposal.TargetObjectRef = "Contract:C-002"
	if err := authorizer.Authorize(ctx, "ws-1", denied, proposal); err == nil || !strings.Contains(err.Error(), "object Contract:C-002") {
		t.Fatalf("object scope mismatch should be denied: %v", err)
	}
}

func TestFactoryPrincipalActionAuthorizerKeepsTrustedHeaderDevelopmentMode(t *testing.T) {
	authorizer := NewFactoryPrincipalActionAuthorizer()
	if err := authorizer.Authorize(context.Background(), "ws-1", fderuntime.FactoryRuntimeRunRecord{}, fderuntime.FactoryRuntimeActionProposal{ActionID: "notify"}); err != nil {
		t.Fatalf("unverified local context should remain compatible: %v", err)
	}
}
