# bak1017 历史归档

## 决策

2026-10-17 按用户要求，将冲突、重复、过时的 UX 方案移至本目录。它们保留历史判断和局部交互线索，不再作为当前产品基线。现行入口见 [V3](../../../ux/PRODUCT-UX-MAP-V3.md)。归档不表示对应后端问题已修复，也不改动生产代码与路由。

本次归档的原始文件保留原字节内容，SHA-256 与移动前一致；未批量删除。`baseline/` 额外保存本轮重写的原索引、首页、导航、定义库及关键参考文档的完整快照，包含启动时已有本地修改。

## 候选

| 原路径 | 归档原因 |
|---|---|
| [PRODUCT-UX-MAP.md](PRODUCT-UX-MAP.md) | V1 三中心与六工作台导航已退役；保留历史决策，不再指导建设。 |
| [PRODUCT-UX-MAP-V2.md](PRODUCT-UX-MAP-V2.md) | V2 整体快照归档；其版本与治理红线由 V3 继承，原地址保留迁移说明。 |
| [prd.md](prd.md) | 大而全旧 PRD 混合三中心、生产运行、Keycloak 与过期实现状态；有效机制分拆复用。 |
| [gpt-goals.md](gpt-goals.md) | 单一行业任务提示含固定数量和旧页面目标，不能作为全平台 UX 规则。 |
| [conversation-shell.html](conversation-shell.html) | 单一对话外壳原型与双入口决策冲突；卡片、侧板交互在新规范中复用。 |
| [cognitive.html](cognitive.html) | 旧孪生首页混合元模型、业务定义与客户场景，不适合作为默认首页。 |
| [ontology-three-centers-onepager.html](ontology-three-centers-onepager.html) | 三中心旧架构示意已被替代。 |
| [knowledge-modeling.html](knowledge-modeling.html) | 混合元模型、实例和治理助手，范围过载；定义库与事实图谱分别保留。 |
| [entity-workbench-old.html](entity-workbench-old.html) | 对象编辑器旧版重复；完整能力以 entity-workbench.html 与对象联邦规格为参考。 |
| [business-map-capability.html](business-map-capability.html) | 继续引入 Capability 装配层，当前无须增加此通用抽象。 |
| [capability-orchestration.html](capability-orchestration.html) | 已暂缓的业务编排，存在 Phase 1/2 混杂，不作为当前设计态入口。 |
| [capability-orchestration-builder.html](capability-orchestration-builder.html) | 人工任务、等待事件和执行编排依赖未确定运行时底座；仅保留历史参考。 |
| [business-scenarios.html](business-scenarios.html) | 客户场景重复目录含固定覆盖率与提问量，不能用作真实工作首页。 |
| [ability-library.html](ability-library.html) | 重复技术资源目录，混有静态连接状态与 Capability 假设；复用统一资源目录。 |
| [knowledge-pack.html](knowledge-pack.html) | 个人草稿与组织发布混排，且包含旧 Capability 包装；以分层资产和晋升机制替代。 |
| [scenario-publish.html](scenario-publish.html) | 场景、共享晋升、方案安装与发布混合；改由 ChangeSet/Release/晋升分别承接。 |
| [domain-modeling.html](domain-modeling.html) | 仅有兼容跳转，无独立交互价值；领域约束保留在 domain-modeling-spec.md。 |
| [knowledge-governance.html](knowledge-governance.html) | 仅有旧审查入口跳转，审查能力由独立变更审查规范与现有候选页承接。 |
| [data-catalog.html](data-catalog.html) | 仅有目录兼容跳转，元数据能力保留在 metadata-catalog.html。 |
| [spec/企业本体-PRD-20260724.md](spec/企业本体-PRD-20260724.md) | 历史实现状态与认证假设过时；对象、关系、确定性编辑器由现行专门规格继承。 |
| [spec/业务资源-PRD-20260724.md](spec/业务资源-PRD-20260724.md) | 供给/取用双入口与较新的按资源组织方案冲突；保留统一资源能力和生命周期规格。 |
| [spec/业务编排-PRD-20260724.md](spec/业务编排-PRD-20260724.md) | 对应暂缓的编排运行能力，不纳入本轮资产设计入口。 |
| [verify-ux-authenticity.mjs](verify-ux-authenticity.mjs) | 历史检查器强绑定退役导航且要求移除上下文门禁；原始脚本及基线失败完整留档，新检查验证整理后的文件与链接。 |
| [verify-logic-intent-contract.mjs](verify-logic-intent-contract.mjs) | 与现有评测页不匹配，基线报 intentRevision is not defined；留档为后续恢复有意义测试的线索。 |
| [bak/fix-body.py](bak/fix-body.py) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/fix-pointer.py](bak/fix-pointer.py) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/fix-topo.py](bak/fix-topo.py) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/knowledge-modeling-collab.html](bak/knowledge-modeling-collab.html) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/metric-card.html](bak/metric-card.html) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/upgrade-canvas.py](bak/upgrade-canvas.py) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [bak/认知中心-页面功能-superseded.md](bak/认知中心-页面功能-superseded.md) | 既有历史备份统一归入 bak1017，保持原内容。 |
| [spec/conversation-first/01-shell-and-ia.md](spec/conversation-first/01-shell-and-ia.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/02-cards.md](spec/conversation-first/02-cards.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/03-capabilities-and-embedded-views.md](spec/conversation-first/03-capabilities-and-embedded-views.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/04-submission-and-acceptance.md](spec/conversation-first/04-submission-and-acceptance.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/05-data-and-facts.md](spec/conversation-first/05-data-and-facts.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/06-whatif-and-replay.md](spec/conversation-first/06-whatif-and-replay.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/07-delivery-and-runtime.md](spec/conversation-first/07-delivery-and-runtime.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/08-governance.md](spec/conversation-first/08-governance.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/09-roles-and-journeys.md](spec/conversation-first/09-roles-and-journeys.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/10-gaps-and-phasing.md](spec/conversation-first/10-gaps-and-phasing.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [spec/conversation-first/README.md](spec/conversation-first/README.md) | 整套单一对话外壳设计归档，避免旧入口规则继续生效；02、04–08 的可复用机制已适配到 spec/shared-mechanisms/。 |
| [ai-exhibition-hall.html](ai-exhibition-hall.html) | 旧独立洞察入口与专门对话构建重复；上下文与证据交互由 AI 设计及来源页承接。 |

## 实现任务

需要复用时只提取局部机制，与 V3 和当前代码重新核对；不得恢复旧入口规则。归档 HTML、旧校验器与 Markdown 内部的相对链接保留原语境，未承诺独立可运行。可从本目录直接查原文；当前可导航的参考原型从 [新目录](../../../ux/index.html) 进入。

旧真实性检查基线失败 2 项；旧 Intent 检查报 `intentRevision is not defined`。这些历史问题保留为待复核线索，不通过删除断言或归档来宣布通过。仍有意义的 Logic 负向边界检查保留在上级。
