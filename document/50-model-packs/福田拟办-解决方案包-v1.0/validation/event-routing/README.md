# 真实拟办验证数据集元模型与 Pipeline

## 1. 结论

`EventRouting/验证数据集` 不是一个可直接使用的问答数据集，而是 100 个真实 OA 事项的证据包。每个 UUID 目录是一个 `EvidenceBundle`，包含业务来文、附件、公文表单和流转历程。

数据盘点（2026-07-23）：100 个事项、约 1.3GB；692 OFD、162 PDF、154 DOCX、68 XLSX、53 DOC、28 XLS、26 WPS，另有 ZIP/DWG。590 组 `_1` 与原文件字节完全相同，必须去重。

## 2. 哪些数据能用

| 资产 | 作用 | 可用等级 |
|---|---|---|
| 业务来文 OFD/PDF/DOC(X) | 模型输入、任务和时限证据 | 可用，需正文识别 |
| 附件 XLS(X)/WPS/PDF | 补充业务上下文 | 可用，应与主文分角色 |
| `公文表单.ofd` | 人工拟办意见、批示、时限 | 最核心金标源 |
| `历程信息.ofd` | 处理人、节点、时间、意见 | 路由轨迹金标源 |
| `抄送历程/转办处理表` | 抄送和转办标签 | 条件性金标源 |
| `_1` 副本 | 导出重复件 | 不能作为独立样本 |
| 后续领导批示 | 评价真实流程 | 不得泄漏到拟办模型输入 |

## 3. 元模型

```text
DatasetRelease
  └─ RoutingCase (case_id, split, quality)
       ├─ EvidenceBundle (source bundle)
       │    └─ RawAsset[] (hash, media_type, role, duplicate_of)
       ├─ CaseInput (document + attachments + as_of time)
       ├─ ExpectedDecision (human drafting + route + deadline + anchors)
       └─ EvaluationRun[] (system output + scores + errors)
```

四层必须分开：

1. `RawAsset/EvidenceBundle` 保存原始真实性和来源，不可变。
2. `RoutingCase/CaseInput` 是按“拟办当时可见信息”组装的规范输入。
3. `ExpectedDecision` 只存人工真实结果，字段可以是 unknown，但不能由模型猜测补齐。
4. `EvaluationRun` 是多次运行结果，与金标分存，支持模型/Prompt/知识版本对比。

单 Case 的机器契约见 [case.schema.json](case.schema.json)。

## 4. 生产 Pipeline

Pipeline 契约见 `pipeline/event_routing_validation_dataset.yaml`，固化九个阶段：盘点 -> 去重 -> 角色识别 -> 格式抽取 -> Case 对齐 -> 金标派生 -> 人工复核 -> 防泄漏切分 -> 版本发布。

首批真实抽取可重复执行：

```bash
cd cognitive-document/50-model-packs/福田拟办-解决方案包-v1.0
ruby pipeline/event_routing_dataset_extract.rb \
  ../../../../EventRouting/验证数据集 \
  validation/event-routing/generated 10
```

输出 `generated/cases.jsonl` 和 `generated/report.json`。当前 10 条中 9 条为 `silver`，1 条为 `needs_review`。`silver` 仅表示已从人工表单抽取，不等于已人工核验的 `gold`。

## 5. 评测粒度

不应只评一个文本相似度。至少分层评估：文档理解（任务/时限证据）、职责路由（主办/协办/人员）、流转顺序、拟办文本、真实性与红线。硬约束错误（虚构任务、错人、错时限、泄漏后验信息）应单独计数，不能被文本相似度平均掉。
