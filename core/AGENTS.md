# 产品工程

从 core 运行 Go、pnpm 和部署脚本。服务模块依赖 ontology，保持现有导入方向。产品行为以代码、契约、测试和已采纳的设计为依据。研究方案需另行验证。

产品检查使用 make check。Web 改动可运行 pnpm --filter @dintal/web type-check 和 pnpm build:prod:web。方案读取测试使用仓库内的 ../solutions，勿依赖本机其他仓库。不要将本地配置、运行数据或模型包放入 Git。

新增或变更产品功能时，按 [功能架构设计模板](docs/architecture/10-工程方法/功能架构设计模板.md) 在 `docs/architecture/` 新建或更新对应模块的设计。先核对现有实现，再分别写清 SaaS 页面操作与 AI Skill 的任务、共用业务逻辑、权限和验收。无需开放给助手的功能也要说明理由。区分已实现与拟设计，参考 [关系探索](docs/architecture/业务探索/关系探索/README.md)。

功能交付必须同步更新设计、`testing/specs/` 验收规格、相关测试和[功能台账](docs/engineering/progress/README.md)。更名沿用编号；迁移或下线保留旧行，核对替代入口、旧数据和所有直接依赖者。提交前运行 `make progress-check`，用 `make progress` 查看变化。提交后再核对实际提交号；检查已纳入 `make check`。
