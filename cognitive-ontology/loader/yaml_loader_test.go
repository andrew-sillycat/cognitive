package loader

import (
	"strings"
	"testing"

	"dintal.io/ontology/schema"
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
		schema.CognitiveDomainManagementArchitecture,
		schema.CognitiveDomainBusinessOperation,
		schema.CognitiveDomainSharedFoundation,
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

func TestParseRejectsUnknownCognitiveDomain(t *testing.T) {
	yaml := strings.Replace(baseOntology, "    identity_fields:", "    cognitive_domain: unknown\n    identity_fields:", 1)
	_, err := Parse([]byte(yaml))
	if err == nil {
		t.Fatal("expected error for unknown cognitive_domain")
	}
	if !strings.Contains(err.Error(), "cognitive_domain") {
		t.Fatalf("error %q does not mention cognitive_domain", err.Error())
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
