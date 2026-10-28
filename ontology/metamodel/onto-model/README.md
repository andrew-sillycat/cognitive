# Onto-Model 独立元模型

提取上游六类模型的定义，与 Cognitive 运行时解耦。来源为 sharptoolbox/Onto-Model，提交 f53da8094359c0326b59eae6e8101ffb3a2ca9ab，MIT 许可见 LICENSE。

- [可读元模型](metamodel.md)：代码声明的完整字段表、关系、冲突，以及规范中的全部 43 张表。
- [结构化 JSON](metamodel.json)：13 个业务/流程类型、94 个字段、18 条候选语义关系、来源定位和文档规范表。它是提取记录，不是可直接强制验证模型的 JSON Schema。
- `extract.py`：在工程内执行 `python3 ontology/metamodel/onto-model/extract.py` 可复现，无额外依赖。

## 六类视角

| 视角 | 核心构件 | Cognitive 映射建议（未实施） |
|---|---|---|
| M1 对象 | Entity、Attribute、Constraint；文档另有 Aggregate、组合、关系、生命周期 | Entity / Feature / Relation / 约束 |
| M2 行为 | Behavior：归属对象、前置条件、规则、权限、后置结果、事件 | Action |
| M3 规则 | Rule：输入参数、表达式、输出、违规提示 | Logic / Policy，需逐项确认语义 |
| ME 事件 | Event：生产者、载荷、订阅者、顺序 | Event |
| M4 场景 | UseCase、FlowStep、AlternativeFlow、ExceptionFlow | Journey 设计输入，不能直接等同持久化执行模型 |
| M5 主体 | Actor、Role、Permission | 主体、责任与权限 |

## 阅读原则

1. JSON 的 classes/properties 逐字段来自 TypeScript 类型；relations 是单独审查后的字段语义解释。
2. document_tables 保留规范内容与行号，包含聚合、关系、状态机、参数和事件驱动规则等更丰富设计。它们没有被无声升级为已实现的代码契约。
3. 合同、开票、收款等只是示例业务，不成为平台元类型；也没有把角色、状态或包含关系误写为类继承。
4. 规范允许伪代码/DSL 表达式，并未定义统一执行语言。当前提取不赋予规则可执行能力。
5. 尚有代码与 YAML 的结构冲突（例如 producedEvents、flowId、实体 alias）。未解决前不生成强约束 schema 或直接替换现有 Cognitive 元模型。

已执行唯一标识、关系端点与来源行号检查；未进行专家审核或运行时映射验证。
