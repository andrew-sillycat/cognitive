package main

import (
	"context"

	aipask "dintal.io/harvest/aip/ask"
	instances "dintal.io/harvest/foundry/instances"
)

// noopQAIndexWriter / noopTimelineStore — SQLite 后端下对功能留痕/时间线存储的软禁用占位。
//
// T-025 八端点不依赖 Ask 留痕 / 实例时间线；SQLite 本地测试时这些表（含 NOW() 方言的
// event store 等）写路径会失败，故以 noop 实现满足 aipask/instances 接口、保持 Deps 可装配、
// 进程可启动。读返回空，写丢弃。生产 PostgreSQL 路径走真实 store，不经此实现。
type noopQAIndexWriter struct{}

func (noopQAIndexWriter) Insert(_ context.Context, _ []aipask.QAIndexRecord) error { return nil }

type noopTimelineStore struct{}

func (noopTimelineStore) QueryTimelineEvents(_ context.Context, _ instances.TimelineEventQuery) ([]instances.TimelineEventRecord, int, error) {
	return nil, 0, nil
}
