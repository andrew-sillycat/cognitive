package jobcenter

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
)

func seqGen() func() string {
	var n int64
	return func() string { return fmt.Sprintf("id-%d", atomic.AddInt64(&n, 1)) }
}

// 不 hardcode：未注册 job_type 不能调度/触发。
func TestTrigger_UnregisteredRejected(t *testing.T) {
	c := NewCenter(NewMemStore(), seqGen())
	if _, err := c.Trigger(context.Background(), "ghost", nil, "manual", 0, 0); err == nil {
		t.Fatal("unregistered job_type must be rejected")
	}
}

// 注册 + 运行成功，回填统一信封。
func TestTrigger_Success(t *testing.T) {
	c := NewCenter(NewMemStore(), seqGen())
	_ = c.RegisterType(JobTypeDescriptor{JobType: "metadata_harvest", DisplayName: "采集"},
		func(context.Context, map[string]any) (ExecResult, error) {
			return ExecResult{Metrics: map[string]any{"files": 3927}, ProvenanceRef: "run-x"}, nil
		})
	run, err := c.Trigger(context.Background(), "metadata_harvest", nil, "manual", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != RunDone || run.Metrics["files"] != 3927 {
		t.Fatalf("envelope not filled: %+v", run)
	}
	if run.TriggerSource != "manual" {
		t.Fatalf("trigger source = %s", run.TriggerSource)
	}
}

// 失败重试到上限。
func TestTrigger_RetryExhausted(t *testing.T) {
	c := NewCenter(NewMemStore(), seqGen())
	var calls int
	_ = c.RegisterType(JobTypeDescriptor{JobType: "flaky"},
		func(context.Context, map[string]any) (ExecResult, error) {
			calls++
			return ExecResult{}, errors.New("boom")
		})
	run, err := c.Trigger(context.Background(), "flaky", nil, "manual", 2, 0)
	if err == nil {
		t.Fatal("should fail after retries")
	}
	if run.Status != RunFailed {
		t.Fatalf("status = %s", run.Status)
	}
	if calls != 3 { // 1 + 2 retries
		t.Fatalf("want 3 attempts, got %d", calls)
	}
	if run.Retry != 2 {
		t.Fatalf("retry count = %d", run.Retry)
	}
}

// 线性触发链：A 完成 → 触发 triggered 调度 B。
func TestTriggerChain_Linear(t *testing.T) {
	store := NewMemStore()
	c := NewCenter(store, seqGen())
	var bRan bool
	_ = c.RegisterType(JobTypeDescriptor{JobType: "metadata_harvest"},
		func(context.Context, map[string]any) (ExecResult, error) { return ExecResult{}, nil })
	_ = c.RegisterType(JobTypeDescriptor{JobType: "knowledge_ingest"},
		func(context.Context, map[string]any) (ExecResult, error) { bRan = true; return ExecResult{}, nil })

	// B 声明：metadata_harvest 完成后触发
	_, _ = c.CreateSchedule(context.Background(), Schedule{
		JobType: "knowledge_ingest", Mode: ModeTriggered, TriggerOn: "metadata_harvest", Enabled: true,
	})
	// 跑 A
	_, _ = c.Trigger(context.Background(), "metadata_harvest", nil, "manual", 0, 0)
	if !bRan {
		t.Fatal("downstream knowledge_ingest should be triggered by metadata_harvest completion")
	}
	// chain 触发的 run 的 trigger_source 应标记上游
	runs, _ := store.ListRuns(context.Background(), "knowledge_ingest", "")
	if len(runs) != 1 || runs[0].TriggerSource != "chain:metadata_harvest" {
		t.Fatalf("chain trigger source wrong: %+v", runs)
	}
}

// 防自触发回环。
func TestTriggerChain_NoSelfLoop(t *testing.T) {
	store := NewMemStore()
	c := NewCenter(store, seqGen())
	var calls int
	_ = c.RegisterType(JobTypeDescriptor{JobType: "loopy"},
		func(context.Context, map[string]any) (ExecResult, error) { calls++; return ExecResult{}, nil })
	_, _ = c.CreateSchedule(context.Background(), Schedule{
		JobType: "loopy", Mode: ModeTriggered, TriggerOn: "loopy", Enabled: true,
	})
	_, _ = c.Trigger(context.Background(), "loopy", nil, "manual", 0, 0)
	if calls != 1 {
		t.Fatalf("self-loop not prevented, calls=%d", calls)
	}
}
