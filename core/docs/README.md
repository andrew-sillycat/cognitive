# Cognitive 文档

**工程进度**　[功能台账与变更登记规范](engineering/progress/README.md) · [台账数据](engineering/progress/ledger.json) · `make progress` 生成离线功能树、依赖图和变更记录。

**功能架构**　[各应用设计覆盖情况](architecture/README.md#产品功能架构) · [架构决策记录](adr/README.md) · [关系探索评审稿](architecture/业务探索/关系探索/README.md) · [页面技能与全局助手](architecture/09-方案运行时/08-页面技能与全局助手.md) · [后续功能设计模板](architecture/10-工程方法/功能架构设计模板.md)

**当前工程计划**　[本体管理、全局助手与模型能力治理](engineering/2026-12-12-llm-capability-and-kernel-plan.md) · [Copilot 服务接口](../aip/copilot/README.md) · [Palantir AIP 接入与评测调研](../../insight/reports/2026-12-12-Palantir-LLM接入与能力治理.md)

本目录维护工程设计与历史记录。文章与研究分别在行业资产和 insight 中维护；运行资源位于仓库根目录 `model_packs/`。

| 分类 | 内容与入口 |
| --- | --- |
| [原则](principles/) | 稳定设计原则 |
| [架构](architecture/README.md) | 总体架构、领域设计、元模型与技术实现 |
| [接口](interfaces/README.md) | API、协议与接口契约 |
| [交互](ux/) | 交互规格、HTML 原型；原型位于 `prototypes/` |
| [研究](../../insight/) | `competitors/` 竞品、`topics/` 专题、`reports/` 调研报告 |
| [文章迁移说明](articles/README.md) | 行业资产中的文章、演示材料及配图，含历史版本入口 |
| [工程](engineering/) | 开发整改、实施计划、审查与验证记录 |
| [交接](handoff/) | 项目交接与 `multi-window/` 协作协议 |
| [素材](assets/) | 跨文档共享图片 |
| [归档](archive/) | 历史资料、备份及原导航记录 |

架构目录中的 `archive/previous-layout/` 保留原 `docs/architecture/` 的完整资料。两份同名架构总纲内容不同，已分别保留；历史内容需结合日期与当前实现判断适用性。

迁移明细与源码目录归属见[仓库目录说明](engineering/repository-layout.md)。
