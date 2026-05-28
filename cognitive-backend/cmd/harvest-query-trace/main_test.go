package main

import "testing"

func TestQueryTraceAddrDefaultsToPort9902(t *testing.T) {
	t.Setenv("HARVEST_QUERY_TRACE_ADDR", "")

	if got := queryTraceAddr(); got != ":9902" {
		t.Fatalf("queryTraceAddr() = %q", got)
	}
}

func TestQueryTraceAddrUsesEnvOverride(t *testing.T) {
	t.Setenv("HARVEST_QUERY_TRACE_ADDR", "127.0.0.1:19902")

	if got := queryTraceAddr(); got != "127.0.0.1:19902" {
		t.Fatalf("queryTraceAddr() = %q", got)
	}
}
