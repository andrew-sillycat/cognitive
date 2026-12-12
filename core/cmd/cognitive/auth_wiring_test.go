package main

import "testing"

func TestLocalBrowserDemoRequiresExplicitOptInAndLoopback(t *testing.T) {
	for _, tc := range []struct {
		mode, addr string
		want       bool
	}{
		{"", "127.0.0.1:9902", false},
		{"trusted_header", "127.0.0.1:9902", false},
		{"oidc", "127.0.0.1:9902", false},
		{"disabled", ":9902", false},
		{"disabled", "0.0.0.0:9902", false},
		{"disabled", "127.0.0.1:9902", true},
		{"off", "[::1]:9902", true},
	} {
		if got := allowLocalBrowserDemo(tc.addr, tc.mode); got != tc.want {
			t.Errorf("mode %q addr %q: %v, want %v", tc.mode, tc.addr, got, tc.want)
		}
	}
}
