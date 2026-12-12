# 仓库目录说明

更新于 2026-12-12。源码沿用原有模块和 import 路径。下表以 `core/` 为起点。方案位于[solutions](../../../solutions/)，研究资料位于[insight](../../../insight/)。

| 目录 | 用途 |
| --- | --- |
| `cmd/cognitive`、`cmd/sync-ducha` | 主服务及同步命令入口 |
| `ontology` | 独立 Go module：本体、语义断言与存储契约 |
| `platform` | 共享基础设施与传输 |
| `foundry` | 数据接入、本体事实、证据、版本与发布 |
| `aip` | 推理、Logic、Journey、检索与能力消费 |
| `fde` | 项目调研、候选语义、变更审查与交付 |
| `internal` | 内部演示与集成代码 |
| `web`、`packages` | 前端工作台与共享包 |
| `tools`、`doc-providers` | 辅助工具及文档提取器 |
| `deploy`、`scripts` | 部署及工程维护脚本 |
| `model_packs` | 本地模型包实体目录，供运行时与镜像使用；暂不上传 GitHub |
| `skill_packs`、`operator_packs` | 技能及算子声明 |
| `docs` | 产品工程、文章与历史文档 |
| `assets`、`artifacts` | 现有应用资源与产出 |
| `old_argue` | 隔离历史代码，不进入当前工作区与镜像 |

## 文档迁移

| 原目录 | 当前目录 |
| --- | --- |
| `document/10-principles` | `docs/principles` |
| `document/20-architecture` | `docs/architecture` |
| 原 `docs/architecture` | `docs/architecture/archive/previous-layout` |
| `document/30-interface` | `docs/interfaces` |
| `document/40-ux-spec` | `docs/ux`（`bak*` 移至 `docs/archive/ux`） |
| `document/50-model-packs` | 根目录 `model_packs`，替换符号链接 |
| `document/60-competitor` | `insight/competitors` |
| `document/70-research` | `insight/topics` |
| `document/90-调研报告` | `insight/reports` |
| `document/80-articles` | `docs/articles` |
| `document/00-picture` | `docs/assets` |
| `document/90-windows` | `docs/handoff/multi-window` |
| `document/integration-plan.md` | `docs/articles/ontology-aip-integration-plan.md` |
| `document/归档.zip` | `docs/archive/归档.zip` |
| 根目录研究文章、HTML 原型 | `docs/articles/workspace-notes`、`docs/ux/prototypes` |
| 原 `docs/` 根目录工程记录 | `docs/engineering` |
| 原 `docs/legacy` | `docs/archive/legacy` |
| 原 `docs/superpowers` | `docs/engineering/superpowers` |

中间目录名 `research/` 已移除，研究内容在 `insight/`。文章与调研的 `_deckbuild` 工作材料保存在 `docs/archive/deckbuild/`；图像和演示稿随内容保留。

## 同步状态

`CognitiveFactory/` 和 `cognitive-solutions/` 在本次整理前就已不在磁盘中；其 2,841 个既有删除记录仍未提交。本文档整改没有恢复或新增这些删除。当前尚未提交或推送。

## 保留的历史异常

`model_packs/ducha/ducha` 原本就是指向旧本机绝对路径的失效符号链接；本轮保留原样，未将其改成自引用链接。使用的模型包实体位于其父目录 `model_packs/ducha/`。
