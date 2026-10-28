# PCA Context Engine 可运行版本

这是完整运行快照，不是指向 Factory 工作目录的链接。包含 artifact、本体定义、职责知识、Python、Skill/SOP、依赖锁定和 Docker 启动入口。只生成拟办建议，不执行外部分派。当前接口是 **MCP stdio**，不是 HTTP 服务；Docker 不需要映射端口。

## 本机验证和运行

```sh
python3 -I -B bootstrap.py --check
python3 -I -B bootstrap.py --build-index --state-dir /absolute/state/path
python3 -I -B bootstrap.py --state-dir /absolute/state/path --env-path /absolute/credentials/pca.env
```

默认启动 MCP stdio，供 Harness 通过 stdin/stdout 调用；启动前会加载或构建当前版本的 SQLite/Ladybug 索引。`--build-index` 只执行这一步并输出索引状态。`--case /absolute/input/source.json` 可运行单案（会调用模型）；输入、凭证、评测答案都在包外。`--check` 只验证完整性、加载、SQLite 和离线 Graph/FTS 索引，不能证明模型准确率或真实 Harness 联调通过。

## Docker

在本版本目录执行：

```sh
docker build -t pca-context-engine:YOUR_VERSION .
docker run --rm --network none --read-only --tmpfs /tmp pca-context-engine:YOUR_VERSION --check
docker run --rm -i --read-only --tmpfs /tmp \
  --env-file /absolute/credentials/pca.env \
  -v pca-YOUR_VERSION-state:/var/lib/pca pca-context-engine:YOUR_VERSION
```

模型环境配置在包外创建，采用当前迁移运行时的变量：`LLM_PROVIDER=sensenova`、`SENSENOVA_BASE_URL`（兼容 API 的 base URL）、`SENSENOVA_API_KEY`、`SENSENOVA_MODEL`；协办模型可用 `--co-model` 显式指定。不要将密钥写进 Dockerfile、镜像或 Git。向量检索使用 `EMBEDDING_MODEL`，保持模型及维度一致；依赖包含 sqlite-vec，默认仍为已有的 `graph_fts`，不自动改变检索策略。外部模型权重不打包，部署时绑定模型服务。

## 完整性和版本

`runtime-manifest.yaml` 使用 JSON 兼容 YAML，列出全部文件 SHA-256、组件摘要、语义制品摘要、领域运行时摘要和完整包摘要。启动时拒绝增删改文件；可额外传 `--expected-digest` 对照可信发布记录。摘要不是数字签名，不能替代发布仓库权限和镜像签名。

发布包的基线索引位于包内 `indexes/knowledge.sqlite` 和
`indexes/runtime.lbdb`，随版本冻结并纳入完整性校验。启动时将它们复制到
`PCA_STATE_DIR/<package_digest>/` 作为可写工作副本；案例状态库
`cases.sqlite` 也写在这里。A/B 应分别使用独立进程、状态目录及相同的输入/模型配置；不要在同一 Python 进程加载两个版本（旧领域脚本使用模块全局变量）。新版本不直接接管旧实例数据库，迁移/切换需单独验证。

当前包保留领域 runtime 原有目录布局和少量历史元数据，以保持已绑定的领域 SHA 不变；通用 core 与部署入口有各自摘要。历史评测若只绑定领域 SHA，不等于验证了新增完整运行包。Gold、原始评测输入、在线状态、凭证和 Factory 的其他行业数据不在包内。

`.16` 领域客户端仍有历史目录层级假设，因此本版 Docker 固定安装在 `/opt/cognitive/runtime`，不可改为 `/app` 等浅层路径。本机也请放在正常的项目/版本子目录。消除这一历史路径假设应形成新的领域 runtime 修订，不能偷偷改动 `.16` 的绑定内容。`version` 是完整包版本（如 `.16-pkg.1`），`engine_revision` 是领域制品版本（如 `.16`）；部署入口改变也必须生成新的包版本。
