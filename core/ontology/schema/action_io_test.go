package schema

import "testing"

func TestNormalizeEvalKind(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"显式 llm", "llm", "llm"},
		{"显式 validate", "validate", "validate"},
		{"显式 deterministic", "deterministic", "deterministic"},
		{"空 → deterministic", "", "deterministic"},
		{"非法值 → deterministic", "magic", "deterministic"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			io := &ActionIODef{EvalKind: c.in}
			io.NormalizeEvalKind()
			if io.EvalKind != c.want {
				t.Errorf("EvalKind = %q, want %q", io.EvalKind, c.want)
			}
		})
	}
}

func TestActionIsLLM(t *testing.T) {
	llm := ActionDef{IO: &ActionIODef{EvalKind: ActionEvalLLM}}
	if !llm.IsLLM() {
		t.Error("llm action should report IsLLM=true")
	}
	det := ActionDef{IO: &ActionIODef{EvalKind: ActionEvalDeterministic}}
	if det.IsLLM() {
		t.Error("deterministic action should report IsLLM=false")
	}
	// 无 IO 声明的 action 不是 LLM block（保守）
	none := ActionDef{}
	if none.IsLLM() {
		t.Error("action without IO should report IsLLM=false")
	}
}
