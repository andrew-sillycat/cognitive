package collector

import "testing"

// D 排除规则。
func TestExcluded(t *testing.T) {
	rules := []ExcludeRule{
		{Kind: ExcludeExt, Value: ".tmp"},
		{Kind: ExcludePrefix, Value: "~$"},
		{Kind: ExcludeDir, Value: "__MACOSX/"},
	}
	cases := map[string]bool{
		"report.tmp":              true,
		"~$草稿.docx":              true,
		"__MACOSX/foo.pdf":        true,
		"正式文件.pdf":             false,
	}
	for name, want := range cases {
		if got := Excluded(name, rules); got != want {
			t.Errorf("Excluded(%q)=%v want %v", name, got, want)
		}
	}
}

// C 重要性。
func TestImportance(t *testing.T) {
	rules := []ImpRule{
		{Pattern: `〔\d+〕|年度计划`, Level: ImpHigh},
		{Pattern: `征求意见稿|草稿`, Level: ImpLow},
	}
	if Importance("福府办〔2024〕27号通知.pdf", rules) != ImpHigh {
		t.Error("发文号应判 high")
	}
	if Importance("服务业方案（征求意见稿）.docx", rules) != ImpLow {
		t.Error("征求意见稿应判 low")
	}
	if Importance("普通文件.docx", rules) != ImpMid {
		t.Error("默认 mid")
	}
}

// B 文件名抽取 + 术语库归一（别名子串）。
func TestExtractTags_Normalize(t *testing.T) {
	trees := map[string]TaxonomyNode{
		"dept": {ID: "dept", Kind: "dept", Children: []TaxonomyNode{
			{ID: "dept/金融工作局", Name: "金融工作局", Kind: "dept", Aliases: []string{"金融局", "金监局"}},
		}},
	}
	rules := []NameRule{
		{Tag: "dept", Pattern: `（(.+?)）`, TaxonomyID: "dept"},
	}
	tags := ExtractTags("（区金融工作局反馈）服务业进展.docx", rules, trees)
	if len(tags) != 1 {
		t.Fatalf("want 1 tag, got %d", len(tags))
	}
	// 原始词"区金融工作局反馈" 含标准词"金融工作局" → 归一
	if tags[0].Value != "金融工作局" || tags[0].TaxonomyID != "dept/金融工作局" {
		t.Fatalf("normalize failed: %+v", tags[0])
	}
}

// F 用途硬规则。
func TestResolveUsageHard(t *testing.T) {
	rules := []UsageRule{
		{Pattern: `制度|流程|组织架构`, Usage: "knowledge"},
		{Pattern: `\.csv$|统计`, Usage: "data_query"},
	}
	if got := ResolveUsageHard("组织架构图.docx", rules); len(got) != 1 || got[0] != "knowledge" {
		t.Fatalf("knowledge route failed: %v", got)
	}
	if got := ResolveUsageHard("无关.pdf", rules); len(got) != 0 {
		t.Fatalf("no-match should be empty (留给LLM): %v", got)
	}
}

// 状态机转移。
func TestCanTransit(t *testing.T) {
	ok := [][2]FileStatus{
		{FileQueued, FileRunning}, {FileRunning, FileDone}, {FileRunning, FilePending},
		{FileRunning, FileFailed}, {FilePending, FileDone}, {FileFailed, FileRunning},
	}
	for _, p := range ok {
		if !CanTransit(p[0], p[1]) {
			t.Errorf("%s→%s should be allowed", p[0], p[1])
		}
	}
	bad := [][2]FileStatus{{FileDone, FileRunning}, {FileQueued, FileDone}, {FileFailed, FileDone}}
	for _, p := range bad {
		if CanTransit(p[0], p[1]) {
			t.Errorf("%s→%s should be rejected", p[0], p[1])
		}
	}
}

// 状态树最差灯聚合：一支有 failed 则整支红。
func TestBuildStatusTree_WorstLight(t *testing.T) {
	root := TaxonomyNode{ID: "dept", Kind: "dept", Children: []TaxonomyNode{
		{ID: "dept/金融工作局", Name: "金融工作局", Kind: "dept"},
		{ID: "dept/教育局", Name: "教育局", Kind: "dept"},
	}}
	files := []FileItem{
		{ID: "f1", Status: FileDone, Tags: []Tag{{Kind: "dept", TaxonomyID: "dept/金融工作局"}}},
		{ID: "f2", Status: FileFailed, Tags: []Tag{{Kind: "dept", TaxonomyID: "dept/金融工作局"}}},
		{ID: "f3", Status: FileDone, Tags: []Tag{{Kind: "dept", TaxonomyID: "dept/教育局"}}},
	}
	tree := BuildStatusTree(root, files, "dept")
	// 金融工作局支有 failed → 红
	var finance, edu StatusNode
	for _, c := range tree.Children {
		if c.TaxonomyID == "dept/金融工作局" {
			finance = c
		}
		if c.TaxonomyID == "dept/教育局" {
			edu = c
		}
	}
	if finance.Light != LightRed {
		t.Errorf("金融工作局有 failed 应红, got %s", finance.Light)
	}
	if edu.Light != LightGreen {
		t.Errorf("教育局全 done 应绿, got %s", edu.Light)
	}
	// 根有一支红 → 根红
	if tree.Light != LightRed {
		t.Errorf("根应聚合为红, got %s", tree.Light)
	}
	if tree.Counts["done"] != 2 || tree.Counts["failed"] != 1 {
		t.Errorf("counts wrong: %v", tree.Counts)
	}
}
