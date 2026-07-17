package collector

// Demo 播种数据。OBS connector（T-026）接入前，供前端契约端点
// （/api/harvest/collector/:id/{header,config}）有一个可投影的采集器。
//
// 注意：这是设计态配置（规则），是真实可投影的事实源；files/dashboard 仍走
// 实时 profile，未接 connector 时为空态——不在此处伪造文件数据。

// DemoCollectorID 演示采集器 ID（对齐前端 mock 的 col-001）。
const DemoCollectorID = "col-001"

// DemoCollector 构造演示采集器（福田数智园工目录），仅含设计态配置。
func DemoCollector() Collector {
	return Collector{
		ID:       DemoCollectorID,
		SourceID: "src-shuzhiyuangong",
		Bucket:   "shuzhiyuangong",
		Prefix:   "chanyeduban/",
		Status:   CollectorActive, // 执行态 → header.locked=true
		Config: CollectConfig{
			TaxonomyBinding: TaxonomyBinding{PrimaryKind: "domain"},
			TypeRoutes: []TypeRoute{
				{Extensions: []string{".csv", ".xls", ".xlsx"}, Handler: HandlerStructured, UseLLM: false},
				{Extensions: []string{".pdf", ".docx", ".doc"}, Handler: HandlerLLM, UseLLM: true},
				{Extensions: []string{".ofd"}, Handler: HandlerOFDConvert, UseLLM: true},
				{Extensions: []string{".wps"}, Handler: HandlerFallback, UseLLM: false},
			},
			NameRules: []NameRule{
				{ID: "nr-dept", Tag: "dept", Pattern: `从发文号前缀/文件名关键词识别机构 + 层级`, TaxonomyID: "dept-root"},
				{ID: "nr-date", Tag: "date", Pattern: `(\d{8})|(\d{4}[-—]\d{4})`},
				{ID: "nr-docno", Tag: "docno", Pattern: `([福粤深]〔\d{4}〕\d+号)`},
				{ID: "nr-domain", Tag: "domain", Pattern: `匹配术语库·领域词典`, TaxonomyID: "domain-root"},
			},
			ImpRules: []ImpRule{
				{Level: ImpHigh, Pattern: "省/市级发文（level = 省 | 市）"},
				{Level: ImpHigh, Pattern: `含发文号（红头文件） /[福粤深]〔\d{4}〕\d+号/`},
				{Level: ImpHigh, Pattern: "年度计划/总结/领导批示"},
				{Level: ImpMid, Pattern: "区级发文 · 周报/月报/实施方案"},
				{Level: ImpLow, Pattern: "征求意见稿/草稿/重复文件/街道内部材料"},
			},
			ExcludeRules: []ExcludeRule{
				{Kind: ExcludeExt, Value: ".tmp .bak .swp .DS_Store Thumbs.db"},
				{Kind: ExcludePrefix, Value: "~$  ._  .~lock"},
				{Kind: ExcludeDir, Value: "__MACOSX/ .git/ node_modules/"},
			},
			LlmProfile: LlmProfileConf{
				Enabled:        true,
				Prompt:         "分析此政务文档：1）识别文档类型（通知/方案/报告/批复）2）提取核心主题与关键词 3）识别涉及部门/领域 4）判断时效性 5）评估知识密度。输出结构化候选，带置信度。",
				ProcessMeta:    true,
				ProcessContent: true,
				ConfidenceThr:  0.75,
				LowConfDest:    "gap",
			},
			UsageRules: []UsageRule{
				{Usage: "data_query", Pattern: "扩展名 = .csv / .xls / .xlsx"},
				{Usage: "archive", Pattern: "重要性 = 低 且 无发文号"},
			},
			Incremental: IncrementalConf{
				OnNew:      NewAutoQueue,
				OnModified: ModifyReprofile,
				OnDeleted:  DeleteMarkSourceDeleted,
			},
			Window: NightWindow{
				Start:      "22:00",
				End:        "06:00",
				QuotaKind:  "file_count",
				QuotaValue: 500,
				MaxRetry:   3,
			},
		},
		ConfigRev: 1,
	}
}
