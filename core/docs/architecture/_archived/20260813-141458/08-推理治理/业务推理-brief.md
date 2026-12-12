# 业务推理 · Agent Brief

## 定位
推理引擎 = Intent + Plan + OAG Query + Rule Eval + Answer。消费 OAG，不生产事实。

## 主链路
```
用户问题 → Intent Extraction → Reasoning Plan → business_graph_query → Rule Eval → Answer Assembly → 回答 + 证据引用
```

## 硬约束
- **OAG-only**：只能通过 `business_graph_query` 获取事实，禁止直连 Registry / GraphStore / RAG / Warehouse
- **规则优先**：能由本体规则和确定性查询解决的问题，不调用 LLM
- **不写事实**：不写 Entity / RelationInstance / quality_state
- **不裁决**：发现冲突标注 conflict，不仲裁
- **证据标注**：不确定事实必须显式标注，不包装成确定结论
- **动作外置**：需要采集/审核/写入时输出 ActionRequest，不直接执行

## 输出
- `ReasoningAnswer` — 结论 + 置信度 + 证据引用
- `GapSignal` — 缺失事实/字段/权限，必须带 `evidence_of_absence`
- `ActionRequest` — 建议下一步（采集/审核/订阅）
- `ReasoningTrace` — 推理过程记录（不写 FactProvenance）

## 三层意图路由
L1 规则匹配 → L2 Embedding → L3 LLM 提取。LLM 只提取 Intent，不直接回答事实。

## 与其他模块的接口
- 消费 [06-事实消费] 的 OAG `business_graph_query`
- 产出 GapSignal → [04-采集适配] 或 [09-认知中心] 判断是否补采
- 产出 ReasoningTrace → [08-溯源治理] 供回放
- 不越界：不做冲突仲裁（归 [05-事实入库]）、不改 quality_state、不写 Registry
