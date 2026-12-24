# Cognitive

一个 Git 仓库，三个工程。产品代码沿用原来的 Go 模块名。日常开发从对应子目录开始，跨工程检查使用根目录 Makefile。

|工程|内容|入口|
|---|---|---|
|[core](core/README.md)|产品服务、本体、Web、工具、正式文档|[产品文档](core/docs/README.md)|
|[solutions](solutions/README.md)|领域定义、版本锁、方案清单、验收样例|[目录清单](solutions/catalog.yaml)|
|[insight](insight/README.md)|外部研究、技术专题、证据和设计建议|[Palantir 图册](insight/competitors/palantir/index.html)|

## 运行环境

Cognitive 和尽调中心用 Supabase 保存事实，Claw 单机使用 SQLite，两端共用对象集和图查询接口，原生 CypherLite 负责可重建的图投影。桌面代理只访问中心 API，不会在断网后接管业务写入。中心启动前由后端配置 `SUPABASE_DB_URL` 和原生构建环境，见[存储与验收规范](core/docs/architecture/technical/supabase-cypherlite.md)。测试由 Docker 创建隔离服务，不连接业务库。

## 从仓库根目录运行

|命令|用途|
|---|---|
|`make build`、`make run`|在 core 构建和启动服务，产物位于 core/bin|
|`make check`|产品布局、测试规格、功能台账、脚本与 Web 单测、Go 静态检查、平台测试与构建；行业验收另跑|
|`make progress`、`make progress-check`|生成离线进度看板、检查[功能台账](core/docs/engineering/progress/README.md)与变更登记|
|[分层测试](core/testing/README.md)|`make test-unit`、`make test-contract`、`make test-integration`、`make test-e2e`|
|`make test-industry`、`make test-localpack`|单独验收行业方案和开发机安装的模型包|
|`make web`、`make web-check`、`make web-build`|启动前端、检查 Web 类型、构建生产包|
|`make eval-supabase`|时态、精确金额和五道确定性业务评测|
|`make solutions-check`|用 Ruby 和 Python 检查方案清单、工具和转换测试|
|`make solutions-check-local`|额外核验本地受限样本、完整提取和临时 Supabase 重建结果|
|`make insight-check`|运行研究案例，使用合成数据|
|`make image`|仅以 core 为构建上下文，需本地模型包|

`make check` 和进度看板需要完整 Git 历史及前端依赖，首次安装用 `cd core && pnpm install --frozen-lockfile`。直接运行 Go、pnpm、开发脚本或 Compose 时先进入 core。Compose 默认项目名仍为 cognitive，以便沿用原有数据卷。

## 迁移后的路径

- 原产品根目录对应 `core/`，包括 `go.work`、`config.yaml`、`model_packs/`、`var/` 和前端工作区。原 `platform/` 现为 `core/platform/`。
- 原相邻的 cognitive-solutions 内容已并入 `solutions/`。其中 `domains/` 保存可复用领域，`solutions/` 子目录保存具体行业方案。运行服务默认从 core 读取 `../solutions`。自定义目录通过 `COGNITIVE_SOLUTIONS_ROOT` 指定。容器需要使用方案时，将方案目录只读挂载到 /solutions 或指定其他挂载点并设置该环境变量。
- 原 `docs/research/` 对应 `insight/`。研究图册所需的截图也在该工程内。历史文档可能保留当时使用的路径。
- 开发工具中旧的工作目录请切换为 core。正在运行的开发进程需要从新的工作目录重新启动。
