# 12　Sayari 接口与界面互证

2026-12-13 · 授信尽调 / 企业身份与受益所有人 · 独立复核[第 11 篇教程拆解](11-Sayari教程视频逐条拆解.md) · 公开资料，未登录租户、未调用付费接口。

**客户经理能否据此写下「截至 2024 年 3 月 31 日，该股东持股 75%」？** 不能。Sayari 的[受益所有人响应示例](https://documentation.sayari.com/api/api-reference/traversal/ubo)里，2019 年采集的同一条材料同时出现 75%–100% 和数字 75。2024 年 3 月 31 日那条材料没有填比例。把最近一次看见股东关系的日期配上旧比例，会把两份材料拼成一句没有原件支持的结论。

**要做的决定**　产品与架构负责人要判断外部股权路径能否自动填入授信底稿。以客户经理逐份核对登记原件为基线，建议先试验展示路径和出处，保留人工认定。风险是错认控制人，代价是需要多看原件。下文给出可以改变这项建议的测试。

## 一、复核范围与证据

以下材料均于 2026-12-13 复核。A 说明公开接口约定及其样例，B 说明厂商如何解释数据，C 只说明录制当时可见的界面。三者不互相替代。

| 证据簇 | 版本与一手出处 | 能查到什么 |
|---|---|---|
| E-ENT-06 · A | API v1 [Get Entity](https://documentation.sayari.com/api/api-reference/entity/get-entity)、[Ubo](https://documentation.sayari.com/api/api-reference/traversal/ubo)、[Search Record GET](https://documentation.sayari.com/api/api-reference/search/search-record-get) | 字段、查询默认值、官方返回样例。样例无法证明全部数据的生成规则 |
| E-ENT-07 · B | 官方在线版 [Entity Resolution](https://documentation.sayari.com/sayari-library/entity-resolution/entity-resolution)、[Data Model](https://documentation.sayari.com/sayari-library/data-model/data-model)、[Attributes](https://documentation.sayari.com/sayari-library/ontology/attributes)、[Flat File Schema](https://documentation.sayari.com/bulk-data/bulk-data/flat-file-format) | 归并策略、属性字典、批量文件说明。批量文件与 API 字段须分开读 |
| E-ENT-03 · C | 约 2020–2021 年的 Graph 界面，重看视频 06 四宫格（`06-intro-graph/sheet.jpg`）和视频 09 四宫格（`09-advanced-search/sheet.jpg`） | 筛选项在哪个页签、候选对照、分析师记录来源。未看到筛选菜单展开或审批过程 |

## 二、把一条股东关系拆回逐份材料

**事实 · E-ENT-06**　进入 [GET /v1/ubo/:id](https://documentation.sayari.com/api/api-reference/traversal/ubo) 的 200 响应示例，定位 `data[0].path[0].relationships.has_shareholder`。下表字段都从该对象开始读。UBO 指最终受益所有人，接口返回的是查找这类人的路径。

| 位置 | 官方示例里的值 | 可复核的事实 |
|---|---|---|
| `values[0].acquisition_date` 和 `values[0].record` | 2019-06-10，记录号以 `/06517802/1560176240192` 结尾 | 对应一条具体材料的采集日 |
| `values[0].attributes.position[].value` | `Owns 75-100% of shares`、`Owns 75-100% of voting rights`，另列任免董事权 | 股份、表决权、任免权是不同陈述 |
| `values[0].attributes.shares[0].percentage` | `75` | 同一条材料中同时有区间文本和单个数字 |
| `values` 最后一项 | `acquisition_date` 为 2024-03-31，`attributes` 为 `{}` | 该项没有提供新比例 |
| `last_observed` | 2024-03-31 | 日期挂在关系上。样例没有给数字 75 标注这个日期 |

**事实 · E-ENT-07**　[Shares 字典](https://documentation.sayari.com/sayari-library/ontology/attributes)将股数 `num_shares`、金额 `monetary_value`、币种 `currency`、比例 `percentage`、股份类型 `type` 都列为可选。另有截至日 `date`、起日 `from_date`、止日 `to_date`。[批量文件的 Shares Table (Relationship)](https://documentation.sayari.com/bulk-data/bulk-data/flat-file-format)明确区分所有权起止日和截至日。金额缺少币种或分母时，不能据此换算持股比例。

**推断 · D**　样例里的 75 恰与区间下界一致，可能方便按下界筛选。**替代解释**是上游另有独立数值，或演示样例只展示了部分字段。仍缺原始申报及转换规则。应撤回「系统始终只保留区间」的推论，也不能反过来断言系统一律取下界。

## 三、逐项复核旧教程的另外四个判断

### 1　观测时间与生效时间

**事实 · E-ENT-06**　[Get Entity 的 RelationshipData 字段表](https://documentation.sayari.com/api/api-reference/entity/get-entity.md)在 `relationships.data[]` 下并列 `first_observed`、`last_observed`、`start_date`、`end_date`、`former`，均为可选字段。[Ubo 的 TraversalRelationshipData](https://documentation.sayari.com/api/api-reference/traversal/ubo.md)列出 `last_observed`、`start_date`、`end_date`、`former`，此处未列 `first_observed`。两处返回结构不同。[记录检索样例](https://documentation.sayari.com/api/api-reference/search/search-record-get)还区分 `data[].publication_date` 与 `data[].acquisition_date`，分别是 2009-03-10 和 2023-10-18。

**解释与待核**　可将前两项标为首次、末次观测。公开字段表未说明如何选择发布日期、采集日或其他日期，也没有授权把末次观测当作终止日。通知上显示的时间同样不足以认定股权发生变更的时刻。待用起止日明确且延迟发布的记录验证。

### 2　疑似同一主体会不会影响穿透

**事实 · E-ENT-07 / E-ENT-06**　厂商在[实体解析说明](https://documentation.sayari.com/sayari-library/entity-resolution/entity-resolution)和[数据模型实例](https://documentation.sayari.com/sayari-library/data-model/data-model)中区分两步。高置信的多份记录可以归入同一主体。证据还不足以归并时，可把不同实体列为疑似同一主体（Possibly Same As，简称 PSA）。[Get Entity](https://documentation.sayari.com/api/api-reference/entity/get-entity)列出 `psa_count`，其 `possibly_same_as` 返回属性已标为弃用。[Ubo](https://documentation.sayari.com/api/api-reference/traversal/ubo)默认允许继续探索疑似同一主体的关系。

**解释与待核**　视频 06 右下角（`06-intro-graph/sheet.jpg`）的逐字段对照能证明候选可见，不能证明所有归并都由人审批。查询开关 `psa` 控制是否沿候选继续查，无法据此推定租户能调匹配阈值。仍缺设置页或明确的阈值参数。

### 3　Structure Level 能否说明母公司层数

**事实 · E-ENT-03 / E-ENT-06**　视频 06 第 4 帧（`06-intro-graph/frame-04.jpg`）选中的是 `390 Records`，同屏有 `Structure Level` 和 `UNSTRUCTURED RECORD`。视频 09 右上角（`09-advanced-search/sheet.jpg`）还出现了 `STRUCTURED RECORD`。旧版筛选项没有展开。

**推断 · D**　它更可能筛选记录的结构化程度。按企业层数筛选是另一种解释，现有画面不能证实。需要打开同版下拉菜单，或取得同版帮助文本。先撤回「该项就是离最终控制人的跳数」这一判断。

**可单独核实的深度**　[Ubo 查询参数](https://documentation.sayari.com/api/api-reference/traversal/ubo)中 `min_depth` 默认 1、`max_depth` 默认 4，`limit` 默认 10、最大 50。4 是默认搜索深度，50 是返回数限制。文档未在这里说明深度硬上限。默认关系还包括合伙、子公司和分支机构等。即使设置了正的 `min_shares`，`include_unknown_shares` 默认仍为真，比例未知的关系也可能参与穿透。查询结果须连同参数、分页和 `partial_results` 一起审阅，不能据一次未命中断言没有受益人。

### 4　谁写了分析师记录，谁能复核

**事实 · E-ENT-03 / E-ENT-06**　视频 09 右上角（`09-advanced-search/sheet.jpg`）在记录列表中并列显示西班牙商业登记公报和 `Sayari Intel (Analyst-generated sanctions networks)`，后者标为结构化名单记录，采集于 2020-11-18。[记录检索样例](https://documentation.sayari.com/api/api-reference/search/search-record-get)返回 `data[].source`、`record_url` 和 `source_url`，该样例取自美国证券申报文件。

**解释与待核**　可确认当时能检索厂商分析师制作的材料。厂商可能把编辑部维护的名单作为独立来源收录。没有该条记录的详情、审批日志或权限说明，不能推定客户经理能把判断直接写回公共图谱，或分析师意见与登记原件具备相同证明力。

## 四、给授信工作台的试验

**建议 · E**　先把外部路径放在待核材料里。展示每条关系的来源、原文口径、观测日期和查询条件。出现区间与数字并存，或路径依赖 PSA 时，提示客户经理复核。代价是多一次核对，也可能增加无效提醒。

**验证 · 未执行，补充 [V01、V06、V08](../data/验证实验设计.md)**　固定同一批已核实的三层股权链，包含跨登记处的同一人和同名异人。保持数据快照、深度、关系类型、比例条件和分页一致，只改变 `psa=false/true`。比较新增的正确受益人、误认人数、每案复核时间。另将第二节样例作为固定回归用例，检查系统能否拒绝生成「2024 年确认持股 75%」，同时保留原文区间及来源。

**可推翻建议的新反例**　如果开启 PSA 后新增路径全部来自同名异人，没有增加任何正确受益人，还延长了复核时间，就撤回默认展示 PSA 扩展路径的建议，改为调查员按需展开。这个反例是预设判据，尚未观察到实验结果。

[返回综合研究报告](../综合研究报告.md) · [研究协议](../专题/00-研究协议与证据口径.md) · [教程逐条拆解](11-Sayari教程视频逐条拆解.md)
