package cognitive

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type flakyFactoryBinding struct{ calls int }

func (f *flakyFactoryBinding) Execute(_ context.Context, _ FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) (FactoryRuntimeExecutionReceipt, error) {
	f.calls++
	if f.calls < 3 {
		return FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, Status: "execution_failed", Error: "temporary upstream failure"}, errors.New("temporary upstream failure")
	}
	return FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, Status: "execution_succeeded", ExternalRef: "bpm:task-1"}, nil
}

func TestRetryingFactoryResourceBindingExecutorUsesBoundedRetries(t *testing.T) {
	inner := &flakyFactoryBinding{}
	executor := NewRetryingFactoryResourceBindingExecutor(inner, FactoryResourceBindingRetryPolicy{MaxAttempts: 3})
	receipt, err := executor.Execute(context.Background(), FactoryRuntimeRunRecord{}, FactoryRuntimeActionProposal{ActionID: "notify", IdempotencyKey: "run:1:notify"})
	if err != nil || receipt.Status != "execution_succeeded" || receipt.Attempts != 3 || inner.calls != 3 {
		t.Fatalf("retry receipt=%+v err=%v calls=%d", receipt, err, inner.calls)
	}
}

func TestRetryingFactoryResourceBindingExecutorStopsAtLimit(t *testing.T) {
	inner := &flakyFactoryBinding{}
	executor := NewRetryingFactoryResourceBindingExecutor(inner, FactoryResourceBindingRetryPolicy{MaxAttempts: 2})
	receipt, err := executor.Execute(context.Background(), FactoryRuntimeRunRecord{}, FactoryRuntimeActionProposal{ActionID: "notify"})
	if err == nil || receipt.Status != "execution_failed" || receipt.Attempts != 2 || inner.calls != 2 {
		t.Fatalf("bounded retry receipt=%+v err=%v calls=%d", receipt, err, inner.calls)
	}
}

func TestFactoryHTTPResourceBindingExecutorSendsAllowlistedActionAndReceipt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Idempotency-Key") != "run:1:notify" || r.Header.Get("Authorization") != "Bearer host-token" {
			t.Fatalf("binding request headers/method: method=%s idempotency=%q auth=%q", r.Method, r.Header.Get("Idempotency-Key"), r.Header.Get("Authorization"))
		}
		w.Header().Set("X-External-Ref", "bpm:task-77")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"id":"ignored"}`))
	}))
	defer server.Close()
	executor := NewFactoryHTTPResourceBindingExecutor(server.Client(), map[string]FactoryHTTPActionBinding{
		"notify": {URL: server.URL, Method: "POST", Headers: map[string]string{"Authorization": "Bearer host-token"}, AllowedStatuses: []int{http.StatusAccepted}},
	})
	receipt, err := executor.Execute(context.Background(), FactoryRuntimeRunRecord{RunID: "run-1", ReleaseID: "release-1", Input: "合同 C-001", Actor: "reviewer"}, FactoryRuntimeActionProposal{ActionID: "notify", IdempotencyKey: "run:1:notify", TargetObjectRef: "contract:C-001"})
	if err != nil || receipt.Status != "execution_succeeded" || receipt.ExternalRef != "bpm:task-77" {
		t.Fatalf("HTTP binding receipt=%+v err=%v", receipt, err)
	}
}

func TestFactoryHTTPResourceBindingExecutorRejectsUnboundAction(t *testing.T) {
	executor := NewFactoryHTTPResourceBindingExecutor(nil, map[string]FactoryHTTPActionBinding{"notify": {URL: "http://127.0.0.1:1"}})
	receipt, err := executor.Execute(context.Background(), FactoryRuntimeRunRecord{}, FactoryRuntimeActionProposal{ActionID: "unknown", IdempotencyKey: "k"})
	if err == nil || receipt.Status != "execution_failed" || !strings.Contains(receipt.Error, "no host HTTP binding") {
		t.Fatalf("unknown action must fail closed: receipt=%+v err=%v", receipt, err)
	}
}
