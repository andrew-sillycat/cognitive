# Cognitive 产品工程

以下命令和路径以 `core/` 为工作目录。参见[仓库入口](../README.md)、[方案目录](../solutions/)和[研究目录](../insight/)。

[场景视图](foundry/sceneview/README.md)（`#/cognitive/scene-views`）已接入[授信尽调小本体](ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)。可用同一笔合成押品体验租赁核查、估值复核、结构体字段选择及全局助手核对。[全站视觉方案](docs/ux/spec/2026-12-12-cognitive-visual-system.md)附交互样稿。

[本体管理](web/src/fde/views/OntologyDesignView.vue)（`#/cognitive/ontology/design`）支持人工维护实体、属性和关系草稿。[全局助手](aip/copilot/README.md)由 Cognitive 服务端提供，只读查询无需模型，配置 OpenAI 兼容模型后可对话。两者均可独立于 DeepSeek Harness 运行。参见[工程计划](docs/engineering/2026-12-12-llm-capability-and-kernel-plan.md)和[可选 Agent 扩展验证](tools/deepseek-harness/README.md)。

代码仓目标结构与迁移边界见
[`Cognitive 代码仓重构设计`](docs/engineering/2026-09-29-cognitive-repository-redesign.md)。

一个源码仓库、两个 Go module。服务代码已按 `platform / foundry / aip / fde / cmd/cognitive` 组织，不再把 `backend` 当成业务边界。

- `ontology/`：`dintal.io/ontology`，元模型、语义断言、查询、溯源与存储适配契约。
- Go 服务：core 根模块 `dintal.io/harvest`，按 `platform / foundry / aip / fde` 组织，入口为 `cmd/cognitive`。依赖方向始终为业务层 → ontology。
- `model_packs/`：共享模型包；领域运行资源与代码目录分离。
- `deploy/`：Go 服务镜像及迁移记录。
- `go.work`：本地与 CI 使用同一工作区。
- `web/`、`packages/`：Vue 前端工作台与共享前端包，由 pnpm workspace 管理。
- `doc-providers/`：文档提取器；`tools/`：独立建模及辅助工具。
- `docs/`：统一文档入口，包含架构、接口、交互、文章与工程记录，见[文档导航](docs/README.md)。
- `old_argue/`：隔离的历史代码，不属于当前构建。

其他已有项目与研究文档本次保留，不进入服务镜像。旧构建产物和旧 Python Dockerfile 已移入同级 `../../cognitive-old/migration-2026-09-21/`。

## 开发

需要 Go 1.25+、Python 3（文档提取器测试）和 make。首次构建需要联网下载 Go 依赖。

```sh
make build           # bin/cognitive-server
make test            # 两个模块全部测试
make vet
make check           # vet + test + build
make run ARGS='--store=sqlite'
```

`make run` 从仓库根目录启动 `cmd/cognitive`，资源路径统一相对仓库根解析。MySQL、LLM、身份服务等按业务需要配置；本次不改变业务运行模式。

根模块的 `replace => ./ontology` 支持 `GOWORK=off` 独立测试；`go.work` 仅用于本地同时加载两个模块。根目录用 `make test`，它显式排除解决方案资产中的第三方 `node_modules`。

企业本体的定义和事实共享同一套语义断言：`ontology/fact.Statement`（兼容名为 `Assertion`）。TBox/ABox、图引用、时态、来源和证据是断言的不同字段，不再建立独立的 definition 存储。

## 部署

```sh
make image
# 本地 SQLite 验证，数据持久化到 volume：
docker run --rm -p 9902:9902 -v cognitive-data:/data cognitive:local
```

镜像只包含一个 Go 服务、模型/技能/算子声明和 Python 文档提取器。Python 仅供按需子进程调用，无 Python Web 服务。生产环境按需挂载配置到 `/app/config.yaml`；镜像不复制现有配置、数据库或凭证。OCR、MinerU 等外部能力仍需另行配置。

原有 MySQL/Keycloak 等依赖环境仍可通过 `docker compose -f docker-compose.yml` 管理，未自动启动。

## 迁移与历史

第一阶段目录迁移记录见 `docs/engineering/2026-10-10-repository-layout-review-for-claude.md`；历史移动清单见 `deploy/migration-2026-09-21.json`。当前本地改造接续 `../../cognitive-old` 中的 Git 历史，不改写旧归档。当前 `model_packs/` 是模型包实体目录。Go module 路径保持，领域包 import 已按职责目录组织。

## Onto-Model 建模工具（可选）

`make onto-model-setup` 安装并构建，`make onto-model` 启动 http://127.0.0.1:9903 。Journey 设计页提供入口。`make onto-model-test` 验证保存与引用查询。

工具保留上游 MIT 许可，目前使用独立的六类 YAML 模型，尚未映射或发布到 Cognitive 运行时。详见 [集成说明](tools/onto-model/INTEGRATION.md)。

## 目录导航

以当前磁盘目录为准，完整归属与整理记录见 [仓库目录说明](docs/engineering/repository-layout.md)。文章与分享已迁至工作区的行业资产，见[访问说明](docs/articles/README.md)，可独立浏览的 HTML 原型位于 `docs/ux/prototypes/`。
