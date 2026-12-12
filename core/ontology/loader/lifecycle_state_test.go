package loader

import (
	"strings"
	"testing"
)

// TestParseLifecycleStateDefault 未声明 lifecycle_state 的类型归一为 experimental（保守默认）。
func TestParseLifecycleStateDefault(t *testing.T) {
	model, err := Parse([]byte(baseOntology))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := model.EntityTypes["Brand"].LifecycleState; got != "experimental" {
		t.Fatalf("lifecycle_state = %q, want experimental (默认)", got)
	}
}

// TestParseLifecycleStateExplicit 显式声明的合法 lifecycle_state 保留。
func TestParseLifecycleStateExplicit(t *testing.T) {
	for _, state := range []string{"experimental", "active", "deprecated"} {
		t.Run(state, func(t *testing.T) {
			yaml := strings.Replace(baseOntology, "    identity_fields:", "    lifecycle_state: "+state+"\n    identity_fields:", 1)
			model, err := Parse([]byte(yaml))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := model.EntityTypes["Brand"].LifecycleState; got != state {
				t.Fatalf("lifecycle_state = %q, want %q", got, state)
			}
		})
	}
}

// TestParseLifecycleStateInvalid 非法 lifecycle_state 归一为 experimental（不伪造成熟度）。
func TestParseLifecycleStateInvalid(t *testing.T) {
	yaml := strings.Replace(baseOntology, "    identity_fields:", "    lifecycle_state: garbage\n    identity_fields:", 1)
	model, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := model.EntityTypes["Brand"].LifecycleState; got != "experimental" {
		t.Fatalf("lifecycle_state = %q, want experimental (非法值归一)", got)
	}
}
