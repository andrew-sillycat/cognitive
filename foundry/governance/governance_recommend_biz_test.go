package governance

import (
	"context"
	"testing"
)

type fakeBizChat struct {
	reply string
	err   error
	gotQ  string
}

func (f *fakeBizChat) Chat(_ context.Context, query string) (string, error) {
	f.gotQ = query
	return f.reply, f.err
}

func newRecommendReq() RecommendBizRequest {
	npct := 2
	uc := 1500
	return RecommendBizRequest{
		EntityID:  "enterprise",
		EntityBiz: "企业",
		NamedFields: []RecommendNamedField{
			{Name: "reg_capital", Biz: "注册资本"},
		},
		Candidates: []RecommendCandidate{
			{Name: "credit_code", Type: "string", TopVals: []RecommendTopVal{{V: "91440300...", Pct: 10}}, NullPct: &npct, UniqueCount: &uc},
			{Name: "estab_date", Type: "date"},
		},
	}
}

func TestRecommendBizNilChatEmpty(t *testing.T) {
	svc := NewGovernanceProjectionService(nil, nil, nil) // 未接 chat
	resp, err := svc.RecommendBiz(context.Background(), newRecommendReq())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if resp == nil || resp.Suggestions == nil {
		t.Fatalf("suggestions should be non-nil (marshal to [])")
	}
	if len(resp.Suggestions) != 0 {
		t.Errorf("nil chat should yield empty suggestions, got %d", len(resp.Suggestions))
	}
}

func TestRecommendBizNoCandidates(t *testing.T) {
	chat := &fakeBizChat{reply: `[{"name":"x","biz":"y","confidence":0.9}]`}
	svc := NewGovernanceProjectionService(nil, nil, nil).WithChat(chat)
	req := newRecommendReq()
	req.Candidates = nil
	resp, _ := svc.RecommendBiz(context.Background(), req)
	if len(resp.Suggestions) != 0 {
		t.Errorf("no candidates → empty, got %d", len(resp.Suggestions))
	}
	if chat.gotQ != "" {
		t.Errorf("should not call chat when no candidates")
	}
}

func TestRecommendBizMatchesAndDropsUnknown(t *testing.T) {
	// LLM 回一条合法(credit_code) + 一条不在候选里(ghost) + 一条非法置信度(estab_date conf>1)
	chat := &fakeBizChat{reply: "```json\n" + `[
	  {"name":"credit_code","biz":"统一社会信用代码","confidence":0.95,"reason":"18位编码"},
	  {"name":"ghost","biz":"幽灵字段","confidence":0.9},
	  {"name":"estab_date","biz":"成立日期","confidence":1.7}
	]` + "\n```"}
	svc := NewGovernanceProjectionService(nil, nil, nil).WithChat(chat)

	resp, err := svc.RecommendBiz(context.Background(), newRecommendReq())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(resp.Suggestions) != 1 {
		t.Fatalf("want 1 valid suggestion (ghost dropped: 不在候选; estab_date dropped: 置信度非法), got %d: %+v", len(resp.Suggestions), resp.Suggestions)
	}
	s := resp.Suggestions[0]
	if s.Name != "credit_code" || s.Biz != "统一社会信用代码" || s.Confidence != 0.95 {
		t.Errorf("suggestion mismatch: %+v", s)
	}
	// prompt 应带上对象业务名与候选字段
	if chat.gotQ == "" {
		t.Error("chat prompt should be built")
	}
}

func TestRecommendBizLLMErrorDegrades(t *testing.T) {
	chat := &fakeBizChat{err: context.DeadlineExceeded}
	svc := NewGovernanceProjectionService(nil, nil, nil).WithChat(chat)
	resp, err := svc.RecommendBiz(context.Background(), newRecommendReq())
	if err != nil {
		t.Fatalf("LLM error should degrade, not error: %v", err)
	}
	if len(resp.Suggestions) != 0 {
		t.Errorf("LLM error → empty, got %d", len(resp.Suggestions))
	}
}
