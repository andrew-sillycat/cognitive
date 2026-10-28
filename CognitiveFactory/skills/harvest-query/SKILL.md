---
name: harvest-query
description: 自然语言查询汽车零售数据，返回结构化答案 + 溯源
trigger: 用户提出关于汽车价格、配置、品牌的问题
---

# harvest-query 技能

## 触发条件

用户输入包含以下意图之一：
- 价格查询（"XX多少钱"、"XX售价"、"XX指导价"）
- 配置查询（"XX有什么配置"、"XX参数"）
- 列表查询（"XX有哪些车型"、"XX品牌"）
- 对比查询（"XX和YY对比"、"XX vs YY"）

## 执行流程

1. 调用 `harvest.query.execute` 传入用户原始问题
2. 解析返回结果中的 entities + provenance
3. 格式化输出：
   - 主答案（价格/配置/列表）
   - 溯源信息（来源名称、采集时间、置信度）
   - 如有 gap，提示数据缺口

## 输出格式

```
[答案内容]

📋 数据来源: [source_name]
⏰ 采集时间: [collected_at]
🎯 置信度: [confidence]%
```

## 注意事项

- 只返回 quality_state 为 verified 或 unverified 的数据
- rejected 数据不可见，不在结果中出现
- 如果查询无结果，说明数据缺口并建议采集
