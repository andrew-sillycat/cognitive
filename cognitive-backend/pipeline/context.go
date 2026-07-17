package pipeline

import "context"

// PipelineContext 在算子间传递的运行上下文。
// 租户从认证注入（不来自参数，对齐 MCP AUTH-2）；血缘/盲区出口供 Load 与失败处理用。
type PipelineContext struct {
	TenantID string // 租户，来自认证上下文注入
	RunID    string // 本次运行 ID（血缘）
	TaskID   string // 关联的成图任务 ID
	// BlindSpot 收集失败实例的「知识盲区信号」。
	// 对齐 HTML：失败实例产盲区信号进知识演进，不进冲突中心。
	BlindSpot BlindSpotSink
}

type pipelineCtxKey struct{}

// WithPipeline 注入运行上下文。
func WithPipeline(ctx context.Context, pc PipelineContext) context.Context {
	return context.WithValue(ctx, pipelineCtxKey{}, pc)
}

// PipelineFrom 取运行上下文。
func PipelineFrom(ctx context.Context) (PipelineContext, bool) {
	pc, ok := ctx.Value(pipelineCtxKey{}).(PipelineContext)
	return pc, ok
}

// BlindSpotSignal 是一条知识盲区信号：某行未能落成实例/关系的原因。
type BlindSpotSignal struct {
	Stage  string // 哪个算子产生（通常 load）
	Reason string // 失败原因（缺 PK / 端点实体不存在 / 类型不符…）
	Row    Row    // 出问题的行（脱敏由上层负责）
}

// BlindSpotSink 收集盲区信号。失败不阻断整链，逐行记录后继续。
// 实现把信号导向知识演进（非冲突中心）。
type BlindSpotSink interface {
	Emit(sig BlindSpotSignal)
}

// NoopBlindSpot 丢弃盲区信号（测试/未接知识演进时用）。
type NoopBlindSpot struct{}

func (NoopBlindSpot) Emit(BlindSpotSignal) {}

// SliceBlindSpot 把盲区信号收进切片（测试 / 简单聚合用）。
type SliceBlindSpot struct{ Signals []BlindSpotSignal }

func (s *SliceBlindSpot) Emit(sig BlindSpotSignal) { s.Signals = append(s.Signals, sig) }
