package cluster

// Spec 是聚类/分类算法的自描述说明,给前端弹窗与编排引用消费。
//
// 三层说明的事实源:
//   - L1 tooltip     → OneLine
//   - L2 弹窗摘要     → Summary(副标题) + Steps(S1-S4) + Notes
//   - L3 完整原理     → Algorithm / Params / Boundaries / UseCases
//
// 算法本体(ByEmbedding/ByRule)与说明(Spec)同在 harvest:算法演进只改此包一处,
// 总览页与行动坊编排只引用 spec 端点,不再前端硬编码。
type Spec struct {
	Kind       string               `json:"kind"`       // db | file
	Name       string               `json:"name"`       // 算法名
	OneLine    string               `json:"one_line"`   // L1 tooltip 一句话
	Summary    string               `json:"summary"`    // L2 弹窗副标题
	Steps      []SpecStep           `json:"steps"`      // L2 弹窗 S1-S4
	Notes      []string             `json:"notes"`      // L2 note
	Algorithm  string               `json:"algorithm"`  // L3 原理
	Params     map[string]ParamSpec `json:"params"`     // L3 可调参数
	Boundaries []string             `json:"boundaries"` // L3 适用边界
	UseCases   []string             `json:"use_cases"`  // L3 复用场景
}

// SpecStep 是弹窗里的一个步骤卡(S1/S2/...),body 支持内联 <b> 加粗。
type SpecStep struct {
	No     string `json:"no"`               // S1 / S2 / S3 / S4
	Body   string `json:"body"`             // 步骤说明(含内联 HTML 加粗)
	Output string `json:"output,omitempty"` // → 产出结构标注,可空
}

// ParamSpec 描述一个可调参数的语义与默认值。
type ParamSpec struct {
	Type    string  `json:"type"`
	Default float64 `json:"default"`
	Desc    string  `json:"desc"`
}

// DBClusterSpec 库表分类画像算法说明。
// 内容与总览页硬编码弹窗(metadata-catalog.html openOvRule('db'))逐字对齐,行为不变。
func DBClusterSpec() Spec {
	return Spec{
		Kind:    "db",
		Name:    "数据库聚类算法",
		OneLine: "库表分类画像算法：表语义+样本数据 → 分类推荐",
		Summary: "库表按 表语义 + 样本数据 双证据匹配 CategoryDef，给分类推荐 + 置信度 + 命中证据。不走字段名命中（字段命名是另一层，不和分类证据混层）。",
		Steps: []SpecStep{
			{No: "S1", Body: "<b>证据采集</b>：读表别名/表名语义，并对前 N 行采样，得到表语义证据 + 样本数据证据。", Output: "table_evidence[]: {field,sample,kw,w}"},
			{No: "S2", Body: "<b>分类匹配</b>：用证据匹配知识建模的 CategoryDef（分类定义），按命中关键词 + 语义相似度打分，给出候选分类 + score。", Output: "cats[]: {name,path,score,evidence}"},
			{No: "S3", Body: "<b>字段/指标推荐</b>：并行产出字段名→中文名、指标推荐（1-3个），独立于分类证据。", Output: "fields_rec[], metrics_rec[]"},
			{No: "S4", Body: "<b>置信度判定</b>：conf≥0.9 自动归入；0.5≤conf<0.9 进待人裁；conf<0.5 进待定盲区。", Output: "verdict: auto/pending/unknown"},
		},
		Notes: []string{
			"证据维度只有 表语义 / 样本数据 两类，不含\"已映射对象\"——元数据中心还没有对象。修正（确认/驳回/改分类）记 changelog 回流知识建模·分类。",
		},
		Algorithm: "规则分类(ByRule)：对每个库表用表语义+样本证据命中 CategoryDef 关键词，命中数×权重归一化为 score；语义相似度可选用 embedding 余弦补充。确定性算法,同输入同输出,不走 LLM。",
		Params: map[string]ParamSpec{
			"auto_threshold":    {Type: "float", Default: 0.9, Desc: "≥ 此值自动归入分类"},
			"pending_threshold": {Type: "float", Default: 0.5, Desc: "≥ 此值进待人裁,否则进待定盲区"},
		},
		Boundaries: []string{
			"分类证据只含表语义/样本数据两维,不含已映射对象(元数据中心阶段无对象)。",
			"字段命名与分类是两层,字段名命中不作为分类证据。",
			"库表量级 O(n) 逐表匹配 CategoryDef,类别数 m 有限,复杂度 O(n·m),量小无压力。",
		},
		UseCases: []string{
			"元数据中心库表分类画像",
			"拟办职责匹配(部门职责→分类)",
		},
	}
}

// FileClusterSpec 文件集聚类算法说明。
// 内容与总览页硬编码弹窗(metadata-catalog.html openOvRule('file'))逐字对齐,行为不变。
func FileClusterSpec() Spec {
	return Spec{
		Kind:    "file",
		Name:    "文件聚类算法",
		OneLine: "文件集聚类算法：LLM 画像 → 同主题聚成文件集 → 统一推荐",
		Summary: "文件先用 LLM 画像产出摘要/文种/页数，再按同主题聚成文件集，集级统一推荐分类——确认一次=确认一批文件。",
		Steps: []SpecStep{
			{No: "S1", Body: "<b>LLM 画像</b>：读文件正文，产出摘要、文种、页数、字数、置信度。结构化文件(csv/xls)不走 LLM。", Output: "file_profile: {summary,type,pages,words,conf}"},
			{No: "S2", Body: "<b>同主题聚类</b>：按摘要关键词 + 文种 + 领域把文件聚成文件集，每集一条统一推荐 + 处理模板。", Output: "fileset: {name,cnt,cat,conf,tpl,feat}"},
			{No: "S3", Body: "<b>集级推荐</b>：以文件集特征(时间/领域/摘要关键词)匹配 CategoryDef，给统一分类 + 置信度。", Output: "cat_rec: {cat,conf,evidence}"},
			{No: "S4", Body: "<b>单文件纠偏</b>：集内个别文件不符合可勾\"不符合\"+填原因剔出，剔出留痕；文件集整体只确认/驳回，不\"改分类\"（聚类结果整体改分类不成立）。", Output: "reject: {file,reason}"},
		},
		Notes: []string{
			"文件集是治理锚点，单文件只在集内抽样展示。conf<0.5 的进\"待定\"集，建议人工指定分类。",
		},
		Algorithm: "语义聚类(ByEmbedding)：文件画像摘要向量化后,O(n²) 余弦相似度贪心归并成文件集,相似度≥threshold 归同集。确定性算法,画像本身走 LLM,聚类本身不走。",
		Params: map[string]ParamSpec{
			"threshold": {Type: "float", Default: 0.85, Desc: "余弦相似度≥此值归为同一文件集"},
		},
		Boundaries: []string{
			"贪心归并 O(n²),文件量级(百~千)无压力;上万文件需换 ANN,当前不引。",
			"文件集整体只确认/驳回,不支持整体改分类(聚类结果改分类不成立)。",
			"结构化文件(csv/xls)不走 LLM 画像,按文种直接归类。",
		},
		UseCases: []string{
			"元数据中心文件集聚类画像",
			"OBS 素材同主题归集",
		},
	}
}

// SpecByKind 按 kind(db|file) 返回对应说明,未知 kind 返回 (zero, false)。
func SpecByKind(kind string) (Spec, bool) {
	switch kind {
	case "db":
		return DBClusterSpec(), true
	case "file":
		return FileClusterSpec(), true
	default:
		return Spec{}, false
	}
}
