package cognitive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// FactoryHTTPActionBinding is an explicit host-owned binding for one Action.
// Credentials and transport policy belong to the injected HTTP client; they
// are never accepted from a candidate payload.
type FactoryHTTPActionBinding struct {
	URL               string
	Method            string
	IdempotencyHeader string
	Headers           map[string]string
	AllowedStatuses   []int
	MaxResponseBytes  int64
}

// FactoryHTTPResourceBindingExecutor is a small adapter for BPM/CRM HTTP
// endpoints. It is intentionally allowlist-based: an Action can only call a
// binding declared by the host, and arbitrary URLs from model output are
// rejected.
type FactoryHTTPResourceBindingExecutor struct {
	Client   *http.Client
	Bindings map[string]FactoryHTTPActionBinding
}

func NewFactoryHTTPResourceBindingExecutor(client *http.Client, bindings map[string]FactoryHTTPActionBinding) *FactoryHTTPResourceBindingExecutor {
	if client == nil {
		client = http.DefaultClient
	}
	cloned := make(map[string]FactoryHTTPActionBinding, len(bindings))
	for actionID, binding := range bindings {
		binding.Headers = cloneFactoryBindingHeaders(binding.Headers)
		binding.AllowedStatuses = append([]int(nil), binding.AllowedStatuses...)
		cloned[strings.TrimSpace(actionID)] = binding
	}
	return &FactoryHTTPResourceBindingExecutor{Client: client, Bindings: cloned}
}

func (e *FactoryHTTPResourceBindingExecutor) Execute(ctx context.Context, record FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) (FactoryRuntimeExecutionReceipt, error) {
	receipt := FactoryRuntimeExecutionReceipt{ActionID: proposal.ActionID, IdempotencyKey: proposal.IdempotencyKey, Attempts: 1, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	binding, ok := e.Bindings[strings.TrimSpace(proposal.ActionID)]
	if !ok {
		receipt.Status = "execution_failed"
		receipt.Error = "action has no host HTTP binding"
		return receipt, fmt.Errorf("action %s has no host HTTP binding", proposal.ActionID)
	}
	target, err := url.Parse(strings.TrimSpace(binding.URL))
	if err != nil || target.Scheme == "" || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		receipt.Status = "execution_failed"
		receipt.Error = "binding URL must be an absolute http(s) URL"
		return receipt, fmt.Errorf("invalid HTTP binding URL for action %s", proposal.ActionID)
	}
	method := strings.ToUpper(strings.TrimSpace(binding.Method))
	if method == "" {
		method = http.MethodPost
	}
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
		receipt.Status = "execution_failed"
		receipt.Error = "binding method is not an allowed action method"
		return receipt, fmt.Errorf("unsupported HTTP action method %s", method)
	}
	body, err := json.Marshal(map[string]any{
		"run_id": record.RunID, "release_id": record.ReleaseID, "action_id": proposal.ActionID,
		"target_object_ref": proposal.TargetObjectRef, "input": record.Input, "actor": record.Actor,
	})
	if err != nil {
		receipt.Status = "execution_failed"
		receipt.Error = err.Error()
		return receipt, err
	}
	request, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
	if err != nil {
		receipt.Status = "execution_failed"
		receipt.Error = err.Error()
		return receipt, err
	}
	request.Header.Set("Content-Type", "application/json")
	for key, value := range binding.Headers {
		request.Header.Set(key, value)
	}
	if key := strings.TrimSpace(binding.IdempotencyHeader); key != "" && proposal.IdempotencyKey != "" {
		request.Header.Set(key, proposal.IdempotencyKey)
	} else if proposal.IdempotencyKey != "" {
		request.Header.Set("Idempotency-Key", proposal.IdempotencyKey)
	}
	response, err := e.Client.Do(request)
	if err != nil {
		receipt.Status = "execution_failed"
		receipt.Error = err.Error()
		return receipt, err
	}
	defer response.Body.Close()
	limit := binding.MaxResponseBytes
	if limit <= 0 || limit > 4*1024*1024 {
		limit = 4 * 1024 * 1024
	}
	responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if readErr != nil {
		receipt.Status = "execution_failed"
		receipt.Error = readErr.Error()
		return receipt, readErr
	}
	if int64(len(responseBody)) > limit {
		receipt.Status = "execution_failed"
		receipt.Error = "binding response exceeded size limit"
		return receipt, fmt.Errorf("HTTP binding response exceeded size limit")
	}
	if !httpStatusAllowed(response.StatusCode, binding.AllowedStatuses) {
		receipt.Status = "execution_failed"
		receipt.Error = fmt.Sprintf("HTTP binding returned status %d", response.StatusCode)
		return receipt, fmt.Errorf("HTTP binding returned status %d", response.StatusCode)
	}
	receipt.Status = "execution_succeeded"
	receipt.ExternalRef = strings.TrimSpace(response.Header.Get("X-External-Ref"))
	if receipt.ExternalRef == "" {
		receipt.ExternalRef = strings.TrimSpace(response.Header.Get("Location"))
	}
	if receipt.ExternalRef == "" && len(responseBody) > 0 {
		var envelope struct {
			ID          string `json:"id"`
			ExternalRef string `json:"external_ref"`
		}
		if json.Unmarshal(responseBody, &envelope) == nil {
			receipt.ExternalRef = strings.TrimSpace(envelope.ExternalRef)
			if receipt.ExternalRef == "" {
				receipt.ExternalRef = strings.TrimSpace(envelope.ID)
			}
		}
	}
	return receipt, nil
}

func cloneFactoryBindingHeaders(values map[string]string) map[string]string {
	if len(values) == 0 {
		return nil
	}
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}

func httpStatusAllowed(status int, allowed []int) bool {
	if len(allowed) == 0 {
		return status >= 200 && status < 300
	}
	for _, candidate := range allowed {
		if status == candidate {
			return true
		}
	}
	return false
}

// FactoryResourceBindingRetryPolicy keeps external delivery behavior at the
// ResourceBinding boundary. The runtime ledger still records one final
// receipt, while the adapter can retry a transient BPM/CRM/MCP failure using
// the proposal's idempotency key.
type FactoryResourceBindingRetryPolicy struct {
	MaxAttempts int
	Timeout     time.Duration
	Backoff     time.Duration
}

type retryingFactoryResourceBindingExecutor struct {
	inner  FactoryResourceBindingExecutor
	policy FactoryResourceBindingRetryPolicy
}

func NewRetryingFactoryResourceBindingExecutor(inner FactoryResourceBindingExecutor, policy FactoryResourceBindingRetryPolicy) FactoryResourceBindingExecutor {
	if policy.MaxAttempts < 1 {
		policy.MaxAttempts = 1
	}
	if policy.MaxAttempts > 5 {
		policy.MaxAttempts = 5
	}
	if policy.Backoff < 0 {
		policy.Backoff = 0
	}
	return &retryingFactoryResourceBindingExecutor{inner: inner, policy: policy}
}

func (e *retryingFactoryResourceBindingExecutor) Execute(ctx context.Context, record FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) (FactoryRuntimeExecutionReceipt, error) {
	if e == nil || e.inner == nil {
		return FactoryRuntimeExecutionReceipt{Status: "execution_failed", Error: "resource binding executor not configured"}, fmt.Errorf("resource binding executor not configured")
	}
	var lastReceipt FactoryRuntimeExecutionReceipt
	var lastErr error
	for attempt := 1; attempt <= e.policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return lastReceipt, err
		}
		attemptCtx := ctx
		cancel := func() {}
		if e.policy.Timeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, e.policy.Timeout)
		}
		receipt, err := e.inner.Execute(attemptCtx, record, proposal)
		cancel()
		receipt.Attempts = attempt
		lastReceipt, lastErr = receipt, err
		if err == nil && receipt.Status != "execution_failed" {
			return receipt, nil
		}
		if attempt == e.policy.MaxAttempts {
			break
		}
		if e.policy.Backoff > 0 {
			select {
			case <-time.After(e.policy.Backoff):
			case <-ctx.Done():
				return lastReceipt, ctx.Err()
			}
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("resource binding execution failed after %d attempts", lastReceipt.Attempts)
	}
	return lastReceipt, lastErr
}
