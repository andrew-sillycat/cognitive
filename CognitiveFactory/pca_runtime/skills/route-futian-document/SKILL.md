---
name: route-futian-document
description: 编排福田两办公文拟办的三次模型推理流程。一次抽取全文 WorkItem，一次确认完整主办集合，一次基于已确认主办确认完整协办集合；所有业务知识只从 pca_runtime/data 读取，Skill 内不得保存业务知识副本。
---

# 福田拟办总编排 runtime

> 本 Skill 只负责流程路由、数据依赖、阶段隔离和发布闸门。业务知识属于 `pca_runtime/data/knowledge/`，TBox 语义属于 `pca_runtime/data/ontology/`，阶段契约属于 `pca_runtime/data/schema/`，不得复制到本目录。

## 与 历史版本 的架构差异

历史版本 用「入图资格」承载「已审批」语义，图谱只有 124 个可定责节点（覆盖 6%），
图外 1856 条永远无法定责。实测显示召回不是瓶颈（lead 完整率 100% / co 95%），
真正的问题是候选相关性不能证明当前责任，协办集合缺少独立贡献闭合。

runtime 的两个结构性改变：

1. **运行有效性与运行时证据等级解耦。** 有效职责进入图谱与召回，`是否有效=false`
   的职责被隔离；E1/E2/E3 不再作为职责节点属性，而是在当前 WorkItem 上下文中派生。
2. **L4 改为责任证据编译。** 运行时在裁决前编译每个候选的当前证据、
   权责闭合、角色资格和压制关系，不计算角色分数。

## 数据依赖声明

| 数据 | 来源 | 用途 |
|---|---|---|
| 来文包 | 流程平台 `DocumentPackage` | 主文、附件、文件角色和可见性 |
| 当前办理范围 | 流程平台 `routing_scope` | 限定本次需要办理的事项 |
| 职责知识 | `pca_runtime/data/knowledge/04-职责知识.json` | 职责原文嵌套其职责单元；运行时自动展开并保留证据锚点 |
| 组织元数据 | `pca_runtime/data/knowledge/01-组织实体.json` | 单位身份、词面、集合主体与行政层级事实 |
| 组织关系 | `pca_runtime/data/knowledge/02-组织关系.json` | 市区对口、隶属、成员与属地关系 |
| 概念层 | `pca_runtime/data/knowledge/03-概念词表.json` | 意图、动作、事件和交付物概念 |
| 业务路由规则 | `pca_runtime/data/knowledge/06-业务路由规则.json` | 场景、职责能力与主题召回规则 |
| 系统路由约束 | `pca_runtime/data/knowledge/07-系统路由约束.json` | 证据语言、角色闸门和事实修复约束 |
| 裁决知识卡 | `pca_runtime/data/knowledge/09-裁决知识卡.json` | 事实到召回、推导、禁止推导和 review 边界 |
| TBox 本体 | `pca_runtime/data/ontology/*.json` | 对象、关系、概念和语义边界 |
| L2 阶段契约 | `pca_runtime/data/schema/01-阶段契约.json` | 六个运行阶段的输入输出和本体绑定 |
| L2 结果不变式 | `pca_runtime/data/schema/02-运行结果不变式.json` | RoutingResult、RoleClaim 和发布边界 |
| 关系定义 | `pca_runtime/data/ontology/03-组织与主体关系.json` | 静态图关系与运行时主体关系的语义和边界 |
| 阶段契约 | 各子 Skill `references/contract.md` | 固定输入输出边界 |
| 技术参数 | `../../../data/config/runtime.json` | 阶段顺序、输出预算和上下文体积限制；Skill 只消费，不内嵌配置 |

## 单一事实源

执行前必须满足：

1. `pca_runtime/data/ontology/`、`pca_runtime/data/schema/` 与九份 `pca_runtime/data/knowledge/` 数据齐备，且 runtime 知识隔离测试通过。
2. L3 与 L4 的单位简称必须能对齐 L1 ABox 的组织实体与词面；代码不得自行判断具体单位名。
3. 子 Skill 只能读取父 Skill 传入的阶段知识切片，不得各自重新加载整库。
4. 资格门与占位符准入条件只能来自 L3 策略；Skill 和代码只执行，不保存业务配置。

禁止在本 Skill 内新增动作词表、机构名单、主题路由表、场景规则、协办答案或案例专属规则。

## 路由决策树

```text
DocumentPackage
  -> 校验可见输入和 routing_scope
  -> 确定性选择主文与获准附件（不调模型）
  -> 并列装载 TBox、本体实例知识、L2 Schema 与 L3 策略，编译 KnowledgeSlice
  -> LLM 1: $extract-responsibility-evidence（全文一次，输出全部 WorkItem）
  -> 按 WorkItem 重新编译知识切片，召回职责与概念
  -> 编译责任证据台账                      # L4，确定性，不调模型
  -> LLM 2: $adjudicate-routing-responsibility / 主办确认（全部 WorkItem）
  -> 主办集合完整性门禁
  -> LLM 3: $adjudicate-routing-responsibility / 协办确认
            （全部 WorkItem + 已确认主办）
  -> 确定性生成拟办摘要（不调模型）
  -> 一致性校验和人工发布闸
```

## 执行步骤

1. 按来源治理元数据确定性选择主文与获准附件，全部文件必须有决定，不调用模型。
2. 编译抽取知识切片，将全文一次交给 `$extract-responsibility-evidence`，一次返回全部 WorkItem。
3. 对每个已抽取 WorkItem，用抽取结果重新召回 L1 ABox 职责与概念知识，并由 L3 策略筛选候选。
4. 编译 `ResponsibilityEvidenceLedger`：每个候选带命中条件、运行时派生的证据等级、
   运行有效性、布尔资格，以及被压制时的压制来源。
5. 将全部 WorkItem、主办责任证据台账和主责证据一次交给主办确认阶段；它只输出文档级主办集合。
6. 主办集合必须完整确认，且所有原文点名主体已显式处理后，才启动协办确认。
7. 将全部 WorkItem、协办责任证据台账、协同职责证据和已确认主办一次交给协办确认；每条结论仍必须绑定自己的 `work_item_id`。
8. 从最终结构化责任结果确定性生成拟办摘要，不调用模型，也不改变业务状态。
9. 按 [contract.md](references/contract.md) 组装结果，保留每阶段输入输出哈希、知识版本、
   职责 ID、资格依据、推导步骤和证据定位。

## 阶段隔离

- 文件挑选不判断单位。
- 责任抽取不输出最终主办协办。
- **证据编译不产出角色**：只编译证据闭合、资格与压制关系，不决定 lead/co。
- 主办确认一次看全部 WorkItem，用于形成事项级主办集合。
- 协办确认一次看全部 WorkItem 和已确认主办集合，但证据引用必须按 `work_item_id` 隔离。
- 两个阶段都不读取 Gold、历史拟办答案或先例最终角色。
- 摘要生成只引用裁决结果，不重新判断责任。

## 资格门与责任证据台账的定位

L3 的 `boolean_v1` 资格门判断候选是否具备进入角色裁决的最低当前证据；它不产生最终角色。
`ResponsibilityEvidenceLedger` 保留全部候选、证据闭合事实、资格原因和压制关系。
不存在角色分数或数值阈值；角色始终由裁决 Skill 判断。

## 阻断条件

- 未扫描全部文件。
- 知识切片无法生成，或 `pca_runtime/data/` 校验失败。
- 当前事件缺少原文定位。
- 单位无法归一到 L1 ABox 组织实体与词面且影响最终角色。
- 最终单位无法回连当前 WorkItem、职责证据与资格依据。
- 最终角色与逐事件决策不一致。

## 交付

输出 `RoutingResult`。`can_auto_submit` 固定为 `false`；任何不确定项进入人工复核，
不得用空数组或虚构事实伪装成功。候选证据不足或 `是否有效=false` 时必须进入人工复核，
不能把静态职责能力直接写成主办或协办。
