---
title: 从多材料发现 SOP 并沉淀 Procedure
status: Draft
version: v0.1
designed_at: 2026-07-18
last_updated: 2026-07-18
parent: ./README.md
---

# 从多材料发现 SOP 并沉淀 Procedure

## 1. 定位

SOP 发现是知识工程领域的通用能力，不是经济分析专用代码。

它接收文档流水线已经解析并保留定位信息的材料，通过两个模型操作产生带证据的 `ProcedureCandidate`，经人工确认后得到 `ProcedureDefinition(status=draft)`。

```text
文档 / 模板 / 访谈 / 修改记录 / 运行日志
  → extract-sop-evidence（逐材料）
  → 确定性归一、聚类、证据合并
  → synthesize-sop-candidate（跨材料）
  → 确定性校验
  → 人工确认
  → Procedure 草稿
  → ChangeProposal
  → DomainRelease
```

抽取能力不负责 OCR，不直接发布 Procedure，也不能因为模型高置信度绕过人工确认。

## 2. 两个模型操作

| 操作 | 输入 | 输出 | 边界 |
|---|---|---|---|
| `extract-sop-evidence` | 单份 `SourceMaterial` | `SourceExtraction` | 每一步必须携带 locator/quote |
| `synthesize-sop-candidate` | 跨来源 `EvidenceGroup[]` | `Synthesis` | 只能引用已有 evidence ID |

两个操作可以路由到不同模型，但模型不决定是否进入正式 Procedure。

## 3. 确定性部分

以下行为由程序实现，不交给模型：

- source ID 唯一性；
- 步骤名和列表字段归一；
- evidence ID 生成与冲突检查；
- 同步骤的跨材料证据分组；
- `explicit / observed_pattern / inferred` 判定；
- 步骤类型白名单；
- evidence 引用闭合；
- depends_on 引用闭合与循环检测；
- 显式人工门控不得被模型降级为普通步骤；
- 部分审核时的依赖完整性；
- `propose_only → awaiting_confirmation → draft` 状态门禁。

## 4. 代码与声明位置

```text
cognitive-backend/sopdiscovery/
  types.go
  service.go
  model_adapters.go
  service_test.go

cognitive-backend/skill_packs/
  discover-sop-from-evidence.yaml

cognitive-solutions/domains/knowledge-engineering/capabilities/
  discover-sop-from-evidence/
    capability.yaml
    profiles/economic-analysis.yaml
```

代码属于运行时能力内核，声明属于累计型解决方案内容。经济分析只提供 Profile，不复制通用实现。

Skill 使用 `invocation: explicit`，由工作台或任务提交多材料 payload 后调用；不把“抽取 SOP”等自然语言触发词注入普通问答路由，防止缺少材料时误执行。

## 5. 经济分析 Profile

经济分析 Profile 用以下业务词汇帮助模型识别候选步骤：

```text
分析范围
数据就绪
趋势与结构
拉动与拖累
行业—指标—企业归因
原因主张
地区对标
分析卡片
人工确认
报告组装
```

这些词是发现提示，不是硬编码流程。最终步骤必须来自访谈、模板、历史报告、修改记录或运行日志中的证据。

## 6. 沉淀边界

确认后的 Procedure 归属目标领域，例如：

```text
domain://economic-monitoring/procedures/monthly-economic-analysis
```

通用 SOP 发现能力归 `knowledge-engineering`；被发现的“月度经济运行分析规程”归 `economic-monitoring`。能力所有权和业务规程所有权不能混在一起。

## 7. 验收

- [ ] 单份材料抽取失败不会伪造步骤。
- [ ] 所有候选步骤都能回到 source + locator。
- [ ] 模型伪造 evidence ID 会形成阻断诊断。
- [ ] 至少两个独立来源才可形成 observed pattern。
- [ ] inferred 步骤必须显示为待人工确认。
- [ ] 依赖不闭合或存在环时不能进入审核。
- [ ] 人工确认只生成 draft，不直接发布或激活。
- [ ] 正式 Procedure 通过 ChangeProposal 进入对应 DomainRelease。
