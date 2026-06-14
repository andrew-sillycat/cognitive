package loader

import (
	"strings"
	"testing"
)

const baseOntology = `
version: "1.0"
domain: test
entity_types:
  Brand:
    identity_fields: [name]
    properties:
      name:
        type: string
        required: true
`

func TestParseAcceptsValidCognitiveDomain(t *testing.T) {
	cases := []string{
		"management_architecture",
		"business_operation",
		"shared_foundation",
		"custom_domain", // 任何非空值都应该被 parse 接受，合法性由 loader 对照 manifest 校验
	}
	for _, domain := range cases {
		t.Run(domain, func(t *testing.T) {
			yaml := strings.Replace(baseOntology, "    identity_fields:", "    cognitive_domain: "+domain+"\n    identity_fields:", 1)
			model, err := Parse([]byte(yaml))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := model.EntityTypes["Brand"].CognitiveDomain; got != domain {
				t.Fatalf("cognitive_domain = %q, want %q", got, domain)
			}
		})
	}
}

func TestParseAcceptsUnknownCognitiveDomain(t *testing.T) {
	// cognitive_domain 合法性不再由 parser 校验，由 loader 对照 manifest 校验
	yaml := strings.Replace(baseOntology, "    identity_fields:", "    cognitive_domain: unknown\n    identity_fields:", 1)
	model, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("parse should accept any non-empty cognitive_domain: %v", err)
	}
	if got := model.EntityTypes["Brand"].CognitiveDomain; got != "unknown" {
		t.Fatalf("cognitive_domain = %q, want %q", got, "unknown")
	}
}

func TestParseAllowsEmptyCognitiveDomain(t *testing.T) {
	model, err := Parse([]byte(baseOntology))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := model.EntityTypes["Brand"].CognitiveDomain; got != "" {
		t.Fatalf("cognitive_domain = %q, want empty", got)
	}
}
