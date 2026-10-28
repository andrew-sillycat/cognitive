# 华胜天成合同评审规则抽取

## 来源

- 文档：`/Users/andredw/workspace/工程项目/华胜天成/华胜天成-定制数智员工产品服务合同-评审.docx`
- 章节：附件二：《合同评审规则要点》
- 抽取时间：2026-10-02
- 状态：候选规则，待业务确认

## 抽取结果

本次将审核点、审批标准、数据来源和结果条件拆成 **99 条候选规则**：

| 评审类型 | 规则数 |
|---|---:|
| 销售合同 | 53 |
| 采购合同 | 9 |
| 采购付款 | 19 |
| 借款 | 8 |
| 保函 | 9 |
| 费用审批 | 1 |
| 合计 | 99 |

其中 98 条为判断规则，1 条为费用审批当前范围内的只读展示规则。

## 规则结构

每条规则包含：

- 稳定规则 ID
- 适用评审类型
- 业务分类
- 输入对象和字段
- 判断条件
- 通过、保留意见、不通过、补充材料或转人工结果
- 证据和数据来源
- 原文定位
- 候选状态

## 建模边界

- 合同、项目、客户、供应商、付款、回款、保函、保证金等是业务对象。
- 评审规则是 Policy，不是对象实例。
- 本次具体合同和审核结果是运行时实例，不进入 TBox。
- BPM 字段、BI 字段、外部企业信息是数据绑定，不进入业务对象定义。
- 六类评审共用 `ContractReviewJourney`，规则按 `review_type` 路由。
- 费用审批当前只读取 BI 数据供 BPM 展示，不执行判断，因此标为 `display_only`。

## 待确认事项

1. “每日千分之五”与百分比显示格式需要统一。
2. 客户信用、毛利率、垫资和资金计划的阈值需要由业务负责人确认。
3. “保留意见”和“转人工”的优先级需要确定。
4. 同一字段存在多个来源时，需要指定权威来源和冲突处理方式。
5. 每条规则需要补充至少一个通过、一个失败或转人工测试案例。
6. 销售合同初审节点需要单独配置允许执行的规则子集。

## 已补充的本体和运行模板

- `runtime/data/industries/huasheng-contract-review/ontology/classes.json`：45 个候选类，覆盖合同、项目、客户、供应商、付款、回款、保函、评审、证据和运行对象。
- `runtime/data/industries/huasheng-contract-review/ontology/relations.json`：40 条候选关系。
- `runtime/data/industries/huasheng-contract-review/ontology/journey_templates.json`：`ContractReviewJourney`，7 个阶段，从 BPM 接收至结果回传。
- `eval/datasets/huasheng_contract_review_rule_cases.json`：14 条冒烟测试案例，覆盖六类评审和关键阈值。

## 验证结果

- JSON 文件格式验证通过。
- 99 条规则的规则 ID 唯一且测试案例均能关联到已抽取规则。
- 40 条关系的 domain/range 均引用已定义的候选类。


附件一的经营分析指标和报告章节已另行抽取，见 `attachment1-operating-analysis-extraction.md`。
