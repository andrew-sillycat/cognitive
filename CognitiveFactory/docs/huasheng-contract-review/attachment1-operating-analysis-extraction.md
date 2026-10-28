# 华胜天成固定经营分析框架抽取

## 来源

- 文档：`/Users/andredw/workspace/工程项目/华胜天成/华胜天成-定制数智员工产品服务合同-评审.docx`
- 章节：附件一：《固定经营分析内容框架》
- 状态：候选元数据，待业务确认

## 抽取结果

附件一被拆成：

- **81 个指标定义**：原始指标、派生指标、预测指标、属性、状态、信号和排名指标；
- **17 个报告章节**：8 个固定经营章节、3 个资金分析章节、6 个费用分析章节；
- **31 个分析方法**：预算达成、同比环比、排名、趋势、结构、异常、下钻、预测、集中度等；
- 每个章节包含作用域、指标、分析方法、输出内容和动态展开触发条件。

## 固定与动态边界

### 固定

- 集团、BG、BU 的经营覆盖范围；
- 合同额、收入、净利润等核心指标；
- 预算达成、同比、环比、排名等分析方法；
- 报告章节和必备结论类型；
- 红黄绿灯、证据引用和数据校验要求。

### 动态

- 本期异常的 BG、BU、项目和客户；
- 报告页数和页面展开深度；
- 本期重点主题；
- 具体风险原因和改善建议；
- 是否追加人效、供应商、费用、行业事件等专项分析。

## 运行方式

`OperatingReviewJourney` 使用报告章节定义生成本期 `ReportPlan`：

```text
同步数据
→ 计算指标
→ 执行分析方法
→ 识别异常和触发条件
→ 规划本期页面
→ 逐页生成
→ 数据与证据校验
→ 人工审核
→ 发布 PPT/HTML
```

附件一中的每一行是 `ReportSectionDefinition`，不是独立 Journey。

## 数据源要求

初步识别的数据源包括：

- BI：合同额、收入、利润、现金流、费用、预算；
- BPM：合同、项目、付款、回款计划、审批量；
- HR：负责人、人数、薪酬、编制；
- 项目系统：项目进度和里程碑；
- 费用系统：报销、供应商费用、维修费用；
- 租赁或物业系统：租赁收入、面积、免租期、维修和能耗。

## 文件位置

- `runtime/data/industries/huasheng-contract-review/ontology/metrics.json`
- `runtime/data/industries/huasheng-contract-review/ontology/report_sections.json`
- `runtime/data/industries/huasheng-contract-review/ontology/analysis_methods.json`
