---
id: fact-ingestion-evaluation-prompt-template
parent: 02-数据管道/事实入库
derived_from: 事实入库 §7.6.5
---

## Prompt 模板示例：evidence_sufficiency_checker

```text
你是证据充分性检查器。判断候选的 evidence_ref 是否足以支撑其声称的属性值。

## 候选信息
entity_type: {{entity_type}}
candidate_props:
{{#each candidate_props}}
  {{field_name}}: {{field_value}}
{{/each}}

## 证据引用
{{#each evidence_refs}}
### 字段 {{field_path}}
媒介类型：{{media_type}}
定位：{{evidence_location}}
原文片段：
---
{{evidence_text}}
---
{{/each}}

## 输出格式（严格 JSON）
{
  "dimension": "evidence_sufficiency",
  "conclusion": "verified | rejected | uncertain",
  "confidence": 0.0-1.0,
  "field_verdicts": { ... },
  "reason": "一句话说明"
}
```
