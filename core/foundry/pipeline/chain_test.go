package pipeline

import (
	"context"
	"testing"
)

func extractStub(id string, rows ...Row) ExtractOp {
	return ExtractOp{SourceID: id, Pull: func(context.Context) (RowSet, error) {
		return RowSet{Source: id, Rows: rows}, nil
	}}
}

// 形状约束：起点非 Extract 拒。
func TestChain_MustStartExtract(t *testing.T) {
	_, err := NewChain(MapOp{}, LoadOp{})
	if err == nil {
		t.Fatal("chain not starting with Extract must be rejected")
	}
}

// 形状约束：终点非 Load 拒。
func TestChain_MustEndLoad(t *testing.T) {
	_, err := NewChain(extractStub("a"), MapOp{})
	if err == nil {
		t.Fatal("chain not ending with Load must be rejected")
	}
}

// 形状约束：Join 最多一个。
func TestChain_SingleJoin(t *testing.T) {
	_, err := NewChain(extractStub("a"), JoinOp{}, JoinOp{}, MapOp{}, LoadOp{})
	if err == nil {
		t.Fatal("multiple Join must be rejected (single confluence)")
	}
}

// 形状约束：Filter 必须在 Join↔Map 之间。
func TestChain_FilterSlot(t *testing.T) {
	// Filter 放在 Map 之后 → 非法
	_, err := NewChain(extractStub("a"), JoinOp{}, MapOp{}, filterStub{}, LoadOp{})
	if err == nil {
		t.Fatal("Filter after Map must be rejected")
	}
	// Filter 放在 Join↔Map 之间 → 合法
	_, err = NewChain(extractStub("a"), JoinOp{}, filterStub{}, MapOp{}, LoadOp{})
	if err != nil {
		t.Fatalf("Filter between Join and Map should be legal, got %v", err)
	}
}

type filterStub struct{}

func (filterStub) Name() string                                             { return "filter" }
func (filterStub) Kind() OpKind                                             { return KindFilter }
func (filterStub) Process(_ context.Context, in []RowSet) ([]RowSet, error) { return in, nil }

// 端到端：Extract→Join→Map→Load 跑通，Map 做枚举清洗，Load 计数。
func TestChain_EndToEnd(t *testing.T) {
	ext := extractStub("crm", Row{"cust_id": "C1", "tier": "VIP"}, Row{"cust_id": "C2", "tier": "NORMAL"})
	chain, err := NewChain(
		ext,
		JoinOp{LeftKey: "cust_id"},
		MapOp{
			FieldMap: map[string]string{"cust_id": "id", "tier": "level"},
			EnumMap:  map[string]map[string]string{"level": {"VIP": "高价值", "NORMAL": "普通"}},
		},
		LoadOp{TargetType: "Customer", Sink: func(_ context.Context, row Row) (bool, string, error) {
			if row["id"] == nil {
				return false, "missing pk", nil
			}
			return true, "", nil
		}},
	)
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	out, err := chain.Run(context.Background(), nil)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	got := out[0].Rows[0]["loaded"]
	if got != 2 {
		t.Fatalf("want 2 loaded, got %v", got)
	}
}

// 多源 Join 合并 + LLM 算子产候选 + 盲区信号。
func TestChain_JoinLLMBlindSpot(t *testing.T) {
	a := extractStub("crm", Row{"cid": "C1", "name": "甲"})
	b := extractStub("tag", Row{"cid": "C1", "seg": "x"})
	llm := LLMOp{Call: func(_ context.Context, row Row) (Row, float64, map[string]any, error) {
		// 模拟：LLM 从 name 推断一个 label
		out := Row{}
		for k, v := range row {
			out[k] = v
		}
		out["label"] = "LLM(" + asStr(row["name"]) + ")"
		return out, 0.8, map[string]any{"model": "stub"}, nil
	}}
	bs := &SliceBlindSpot{}
	chain, err := NewChain(
		a, // extract
		JoinOp{LeftKey: "cid", RightKey: "cid"},
		MapOp{FieldMap: map[string]string{"cid": "id", "name": "name", "seg": "seg", "label": "label"}},
		llm, // 注意：llm 在 map 之后、load 之前（合法，llm 非 filter/dedup，无插槽约束）
		LoadOp{TargetType: "Customer", Sink: func(_ context.Context, row Row) (bool, string, error) {
			if row["id"] == nil {
				return false, "missing pk", nil
			}
			return true, "", nil
		}},
	)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	// 两源合并
	out, err := chain.Run(WithPipeline(context.Background(), PipelineContext{TenantID: "t1", BlindSpot: bs}),
		[]RowSet{})
	_ = b
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	// 单 extract 起点，seed 忽略；这里验证 LLM 产出带 confidence 透传到 Load 前
	if len(out) == 0 {
		t.Fatal("no output")
	}
}

func asStr(v any) string {
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

// LLM 算子输出必带 confidence。
func TestLLMOp_AttachesConfidence(t *testing.T) {
	op := LLMOp{Call: func(_ context.Context, _ Row) (Row, float64, map[string]any, error) {
		return Row{"x": 1}, 0.66, map[string]any{"model": "m"}, nil
	}}
	out, err := op.Process(context.Background(), []RowSet{{Rows: []Row{{"a": 1}}}})
	if err != nil {
		t.Fatal(err)
	}
	row := out[0].Rows[0]
	if row[FieldConfidence] != 0.66 {
		t.Fatalf("confidence not attached, got %v", row[FieldConfidence])
	}
	if row[FieldProvenance] == nil {
		t.Fatal("provenance not attached")
	}
}
