# SOP Discovery

`sopdiscovery` 是“从多份证据发现可复用 Procedure”的能力内核。

可加载 Skill 位于 `skill_packs/discover-sop-from-evidence.yaml`，由 SkillEngine 通过 `runtime.handler: sop-discovery` 绑定本包。该 Skill 使用 `invocation: explicit`：调用方必须提交完整材料 payload，不进入普通问答意图匹配。

它不负责 OCR、文件解析或正式发布：

1. 文档流水线先把 PDF、Word、访谈和修改记录变成带定位信息的文本材料。
2. `extract-sop-evidence` 对每份材料独立提取步骤证据。
3. 确定性代码归一名称、合并证据、计算跨来源支持度。
4. `synthesize-sop-candidate` 只基于已有证据组织 Procedure 候选。
5. 代码校验证据引用、步骤类型、依赖闭合、循环和置信度。
6. 人工确认后只生成 `ProcedureDefinition(status=draft)`。
7. 正式发布仍需走 ChangeProposal 和 DomainRelease。

## 两个模型操作

| Operation | 作用 |
|---|---|
| `extract-sop-evidence` | 单材料抽取；必须输出 locator 与 quote |
| `synthesize-sop-candidate` | 跨材料归纳；只能引用已存在 evidence ID |

模型供应商通过 `StructuredModel` 接口注入，因此两个操作可以使用不同模型或路由策略。

## 使用

```go
model := newProviderAdapter()
service := sopdiscovery.NewService(
    sopdiscovery.ModelEvidenceExtractor{Model: model},
    sopdiscovery.ModelProcedureSynthesizer{Model: model},
)

skillEngine.RegisterNativeHandler(
    sopdiscovery.NativeHandlerName,
    sopdiscovery.SkillHandler{Service: service},
)

candidate, err := service.Discover(ctx, sopdiscovery.DiscoverRequest{
    ProcedureID: "monthly-economic-analysis",
    DomainRef:   "domain://economic-monitoring",
    Name:        "月度经济运行分析",
    Sources:     normalizedMaterials,
})
```

`candidate` 永远处于 `awaiting_confirmation`。审核通过后：

```go
definition, err := service.Confirm(candidate, sopdiscovery.ReviewDecision{
    Decision: "approve",
    Reviewer: "economic-analyst",
})
```

返回的 `definition` 仍为草稿，不会自动写入领域或激活运行时。

Skill 调用使用 `ExecuteRequest`，并在 payload 中提交 `procedure_id / domain_ref / name / sources`。旧的单对象 `Execute` 接口保持兼容。

## 确定性门禁

- 同一 source ID 不允许重复；
- 每个步骤必须引用来源证据；
- 模型伪造 evidence ID 会阻断；
- 两个以上独立来源才可判为 `observed_pattern`；
- 单来源且非明确规定的步骤保持 `inferred`；
- 步骤依赖必须闭合且无环；
- 部分审核不能保留一个依赖已驳回步骤的节点；
- 材料内容按不可信证据处理，不能覆盖系统指令。
