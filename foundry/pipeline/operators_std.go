package pipeline

import (
	"context"
	"fmt"
)

// 本文件提供算子的「壳」实现：Map / Join 是确定性算子（声明式配置驱动），
// Extract / LLM / Load 的真实实现分别复用 T-026 采集 / 框架 chatClient / factingestion，
// 由装配层注入函数，这里只定义算子骨架与契约。

// MapOp 是 Map 算子：声明式 field_map，来源字段 → 本体属性，叠加清洗。
// 吃行吐行，不碰身份。AI 预填的 field_map 经人确认后传入。
type MapOp struct {
	FieldMap map[string]string            // 来源字段名 → 本体属性名
	EnumMap  map[string]map[string]string // 属性名 → {来源枚举 → 本体枚举}
}

func (MapOp) Name() string { return "map" }
func (MapOp) Kind() OpKind { return KindMap }

func (m MapOp) Process(_ context.Context, in []RowSet) ([]RowSet, error) {
	out := make([]RowSet, 0, len(in))
	for _, rs := range in {
		mapped := RowSet{Source: rs.Source, Rows: make([]Row, 0, len(rs.Rows))}
		for _, row := range rs.Rows {
			nr := Row{}
			// 透传非确定性算子附带的元信息（confidence/provenance）。
			if v, ok := row[FieldConfidence]; ok {
				nr[FieldConfidence] = v
			}
			if v, ok := row[FieldProvenance]; ok {
				nr[FieldProvenance] = v
			}
			for src, dst := range m.FieldMap {
				val, ok := row[src]
				if !ok {
					continue
				}
				// 枚举清洗
				if em, has := m.EnumMap[dst]; has {
					if mappedVal, hit := em[fmt.Sprint(val)]; hit {
						val = mappedVal
					}
				}
				nr[dst] = val
			}
			mapped.Rows = append(mapped.Rows, nr)
		}
		out = append(out, mapped)
	}
	return out, nil
}

// JoinOp 是 Join 算子：多源按键合并成单一 RowSet —— 唯一汇合点。
// LeftKey/RightKey 接自本体已声明的 PK/FK，此处只声明「哪两个源字段对齐」。
type JoinOp struct {
	LeftKey  string // 第一个 RowSet 的对齐字段
	RightKey string // 后续 RowSet 的对齐字段
}

func (JoinOp) Name() string { return "join" }
func (JoinOp) Kind() OpKind { return KindJoin }

func (j JoinOp) Process(_ context.Context, in []RowSet) ([]RowSet, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("join: no input")
	}
	if len(in) == 1 {
		// 单源：直接透传成单一行集。
		return []RowSet{{Rows: in[0].Rows}}, nil
	}
	// 以第一个为左，按 LeftKey 建索引，其余源按 RightKey 合并字段。
	base := in[0]
	index := map[string]Row{}
	merged := make([]Row, 0, len(base.Rows))
	for _, row := range base.Rows {
		key := fmt.Sprint(row[j.LeftKey])
		clone := Row{}
		for k, v := range row {
			clone[k] = v
		}
		index[key] = clone
		merged = append(merged, clone)
	}
	for _, rs := range in[1:] {
		for _, row := range rs.Rows {
			key := fmt.Sprint(row[j.RightKey])
			if target, ok := index[key]; ok {
				for k, v := range row {
					if k == j.RightKey {
						continue
					}
					target[k] = v
				}
			}
		}
	}
	return []RowSet{{Rows: merged}}, nil
}

// LLMFunc 是「调 LLM 把输入加工成结构化结果」的注入函数。
// harvest 不 import LLM SDK：实现由装配层经框架 chatClient/SkillRunner 注入。
type LLMFunc func(ctx context.Context, row Row) (Row, float64, map[string]any, error)

// LLMOp 是 LLM 算子：吃上游行 → 调 LLM → 吐带 confidence+provenance 的候选行。
// 非确定性，故输出必带元信息，身份仍归 Load。
type LLMOp struct {
	Call LLMFunc
}

func (LLMOp) Name() string { return "llm" }
func (LLMOp) Kind() OpKind { return KindLLM }

func (o LLMOp) Process(ctx context.Context, in []RowSet) ([]RowSet, error) {
	if o.Call == nil {
		return nil, fmt.Errorf("llm: call func not injected")
	}
	out := make([]RowSet, 0, len(in))
	for _, rs := range in {
		res := RowSet{Source: rs.Source, Rows: make([]Row, 0, len(rs.Rows))}
		for _, row := range rs.Rows {
			produced, conf, prov, err := o.Call(ctx, row)
			if err != nil {
				return nil, fmt.Errorf("llm: %w", err)
			}
			if produced == nil {
				produced = Row{}
			}
			produced[FieldConfidence] = conf
			if prov != nil {
				produced[FieldProvenance] = prov
			}
			res.Rows = append(res.Rows, produced)
		}
		out = append(out, res)
	}
	return out, nil
}
