package collector

import "testing"

func futianNodes() []ClassNode {
	return []ClassNode{
		{ID: "domain/海洋金融", Name: "海洋金融", Kind: "domain",
			Rule: ClassifyRule{Keywords: []string{"海洋金融", "海洋经济"}, Exclude: []string{"商圈活动"}}},
		{ID: "domain/金融", Name: "金融", Kind: "domain",
			Rule: ClassifyRule{Keywords: []string{"金融业", "持牌机构"}}},
		{ID: "dept/金融工作局", Name: "金融工作局", Kind: "dept", Aliases: []string{"金融局", "金监局"},
			Rule: ClassifyRule{}},
		{ID: "nature/政策", Name: "政策", Kind: "nature",
			Rule: ClassifyRule{Keywords: []string{"通知", "实施方案"}, DocNoPat: `〔\d{4}〕`}},
	}
}

// 档1 关键词命中 + 同义词归一 + 全档1。
func TestClassify_Keyword_Alias(t *testing.T) {
	res := Classify("（区金融工作局反馈）海洋金融业调研提纲.docx", "", futianNodes())
	if res.Pending {
		t.Fatalf("should match, got pending: %s", res.Reason)
	}
	got := map[string]string{}
	for _, m := range res.Matches {
		got[m.Kind] = m.NodeID
	}
	if got["domain"] != "domain/海洋金融" {
		t.Errorf("domain = %s, want 海洋金融", got["domain"])
	}
	if got["dept"] != "dept/金融工作局" { // 别名"金融局"归一? 文件名含"金融工作局"直接命中 name
		t.Errorf("dept = %s, want 金融工作局", got["dept"])
	}
}

// 档1 文号正则 → 政策。
func TestClassify_DocNo(t *testing.T) {
	res := Classify("福府办〔2024〕27号关于xxx的通知.pdf", "福府办〔2024〕27号", futianNodes())
	var hitPolicy bool
	for _, m := range res.Matches {
		if m.NodeID == "nature/政策" {
			hitPolicy = true
		}
	}
	if !hitPolicy {
		t.Fatalf("doc_no should hit 政策, matches=%+v", res.Matches)
	}
}

// 边界:exclude 命中则不归(挡宽匹配)。
func TestClassify_ExcludeBoundary(t *testing.T) {
	// "海洋金融"命中关键词,但同时含"商圈活动"(exclude) → 不归海洋金融
	res := Classify("海洋金融商圈活动通知.docx", "", futianNodes())
	for _, m := range res.Matches {
		if m.NodeID == "domain/海洋金融" {
			t.Fatal("exclude 边界失效:不该归海洋金融")
		}
	}
}

// 0命中 → 待定。
func TestClassify_Pending(t *testing.T) {
	res := Classify("1、智能问答问题与材料.docx", "", futianNodes())
	if !res.Pending {
		t.Fatalf("0命中应待定, got %+v", res.Matches)
	}
}

// 多命中:不允许 multi → 待定;允许 → 双挂。
func TestResolveMulti(t *testing.T) {
	nodes := map[string]ClassNode{
		"a": {ID: "a", Kind: "domain", Rule: ClassifyRule{Multi: false}},
		"b": {ID: "b", Kind: "domain", Rule: ClassifyRule{Multi: false}},
	}
	res := ClassifyResult{Matches: []ClassMatch{{NodeID: "a", Kind: "domain"}, {NodeID: "b", Kind: "domain"}}}
	out := ResolveMulti(res, nodes)
	if !out.Pending {
		t.Fatal("同维多命中且不允许multi → 应待定")
	}

	// 允许 multi → 双挂保留
	nodes["a"] = ClassNode{ID: "a", Kind: "domain", Rule: ClassifyRule{Multi: true}}
	out2 := ResolveMulti(res, nodes)
	if out2.Pending || len(out2.Matches) != 2 {
		t.Fatalf("允许multi应双挂, got %+v", out2)
	}
}
