---
name: harvest-review
description: 数据质量审核流程，支持批量审核和单条审核
trigger: 用户要求审核数据、查看审核队列、通过或拒绝数据
---

# harvest-review 技能

## 触发条件

- "查看待审核数据"
- "审核通过 XX"
- "拒绝 XX"
- "审核队列"

## 执行流程

1. 调用 `harvest.review.read` 获取审核队列
2. 展示待审核数据（含 provenance 摘要）
3. 等待用户决策（verify / reject）
4. 调用 `harvest.review.verdict` 提交结论
5. 确认状态变更

## 审核展示格式

```
📋 待审核 #[序号]
类型: [entity_type]
内容: [brand] [model] - ¥[guide_price]
来源: [source_name] | 置信度: [confidence]%
采集: [collected_at]

操作: [通过] [拒绝]
```

## 注意事项

- 拒绝时必须填写 reason
- 审核结论记录到 ProvenanceMutation
- 批量审核时按 entity_type 分组
