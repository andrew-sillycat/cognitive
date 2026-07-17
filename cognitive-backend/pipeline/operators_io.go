package pipeline

import "context"

// ExtractFunc 是「从源拉行集」的注入函数。
// 复用 T-026 采集 connector：装配层把 connector 取数包成本函数注入。
// 这是采集页与入图页的咬合点——采集落 dataset，入图 Extract 从 dataset/connector 读。
type ExtractFunc func(ctx context.Context) (RowSet, error)

// ExtractOp 是 Extract 算子：链起点，从源读行集，不做业务变换。
type ExtractOp struct {
	SourceID string
	Pull     ExtractFunc
}

func (e ExtractOp) Name() string { return "extract:" + e.SourceID }
func (ExtractOp) Kind() OpKind   { return KindExtract }

func (e ExtractOp) Process(ctx context.Context, _ []RowSet) ([]RowSet, error) {
	rs, err := e.Pull(ctx)
	if err != nil {
		return nil, err
	}
	if rs.Source == "" {
		rs.Source = e.SourceID
	}
	return []RowSet{rs}, nil
}

// LoadFunc 是「把一行落成本体实例/关系」的注入函数。
// 复用 factingestion：装配层把 processor.Handoff 包成本函数注入。
// 返回 ok=false + reason 表示该行未能落（产盲区信号，不阻断整链）。
type LoadFunc func(ctx context.Context, row Row) (ok bool, reason string, err error)

// LoadOp 是 Load 算子：链终点，唯一碰身份。按 PK 判实例身份，行→实例；关系按 FK 自动接。
// 失败行产「知识盲区信号」进知识演进（非冲突中心），逐行记录后继续。
type LoadOp struct {
	TargetType string // 目标本体类型（实体或关系）
	Sink       LoadFunc
}

func (LoadOp) Name() string { return "load" }
func (LoadOp) Kind() OpKind { return KindLoad }

func (l LoadOp) Process(ctx context.Context, in []RowSet) ([]RowSet, error) {
	pc, _ := PipelineFrom(ctx)
	loaded := 0
	for _, rs := range in {
		for _, row := range rs.Rows {
			ok, reason, err := l.Sink(ctx, row)
			if err != nil {
				return nil, err
			}
			if !ok {
				// 盲区信号：失败实例进知识演进，不进冲突中心。不阻断整链。
				if pc.BlindSpot != nil {
					pc.BlindSpot.Emit(BlindSpotSignal{Stage: "load", Reason: reason, Row: row})
				}
				continue
			}
			loaded++
		}
	}
	// Load 是终点，返回落图统计行供调用方观测。
	return []RowSet{{Rows: []Row{{"loaded": loaded, "target_type": l.TargetType}}}}, nil
}
