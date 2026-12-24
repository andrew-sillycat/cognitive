# Cognitive Solutions

从仓库根目录运行 `make solutions-check` 验证可分发内容。持有本地受限资料时运行 `make solutions-check-local` 做完整核验。完整提取、分析导出和原件由 Git 忽略。福田方案的完整核验需要 Go、Docker、`supabase/postgres:17.6.1.136` 镜像和 Python 的 `psycopg` 3。脚本在本机创建临时 Supabase 实例，校验外键、视图和三份 CSV 的每个字段，退出后销毁临时实例和导出。核验不使用应用数据库凭据，严禁向远端上传原件。华胜方案的证据清单使用相对证据目录的 ../samples/_local/originals/h1-2026.pptx 作为本地原件位置，未复制外部客户文件。

`solutions` 是 Cognitive 平台的声明式领域与行业解决方案内容库。

本工程与 `core/`、`insight/` 平级。以下产品模块均位于 `core/`。

| 工程 | 职责 |
|---|---|
| `solutions` | 领域发布、解决方案声明、依赖锁、流水线/映射/UI 配置与验收样例 |
| `ontology` | Domain DSL、SemanticContract、Solution Manifest 的校验与快照编译 |
| `foundry` / `aip` / `cmd/cognitive` | 扫描目录、解析依赖、环境激活、运行时快照与审计 API |
| `web` | 解决方案目录、依赖影响、启用/升级/回退的管理界面 |

## 为什么独立

解决方案是随交付持续累积的产品内容，不是本体引擎源码、后端服务源码或前端页面源码。把它放进任何一个运行时工程，都会让内容版本被某个实现工程绑架，也无法独立发布和复用。

本仓采用与 Skill 相近的声明式发现方式：后端从配置的 roots 扫描 `solution.yaml`，完成校验、依赖解析和索引。用户不上传、不导入、不复制包；用户只从已发现目录中选择一个版本并激活。

```text
Git 中积累声明
  → 扫描 solution.yaml
  → 校验契约
  → 解析 DomainRelease / 组件依赖
  → 生成 lock 与影响分析
  → 原子激活运行时快照
```

## 目录约定

```text
solutions/
├── catalog.yaml                 # 扫描入口与仓库元数据
├── schemas/                     # 声明契约 Schema
├── domains/                     # 官方可复用领域源码/发布描述
├── solutions/                   # 行业/场景解决方案组合
│   └── <solution-id>/
│       ├── solution.yaml        # 唯一发现入口
│       ├── domains.lock.yaml    # 已验证的领域与契约版本锁
│       ├── overlays/            # 方案级差异，不取得领域资产所有权
│       ├── procedures/          # 版本化业务规程及运行绑定
│       ├── orchestrations/      # 跨工具、人工门禁和 Action 的业务闭环
│       ├── pipelines/           # 管线模板
│       ├── mappings/            # 数据映射模板
│       ├── policies/            # 方案默认策略
│       ├── views/               # 工作台/查询视图声明
│       ├── tools/               # 方案所需工具契约，不保存生产凭据和实现
│       ├── tests/               # 契约与场景验收
│       └── docs/                # 使用与交付说明
└── templates/                   # 不参与扫描的创作模板
```

## 领域与解决方案的边界

- `domains/` 中的 `DomainRelease` 拥有对象、关系、Logic、Policy、Action 等语义资产。
- `solutions/` 只引用一个或多个不可变 `DomainRelease`，再组合 Capability、Procedure、管线、映射、视图、默认策略和验收用例。
- 解决方案不能复制另一个领域的对象，也不能成为语义 owner。
- Procedure 描述业务 SOP；Pipeline 只搬运和加工数据；Orchestration 负责串接工具、Procedure、人工门禁和 Action。
- 工具契约随方案版本化，生产实现由平台 Runtime 绑定；本仓脚本只能作为构建、迁移和回归适配器。
- 客户差异先作为 overlay；形成稳定、通用语义后，再回流到对应领域并发布新版本。

## 声明式装载

Phase 1 只支持本地只读 roots：

1. 扫描：递归查找 `solution.yaml`，忽略 `_` 开头目录和隐藏目录。
2. 校验：校验 Schema、引用闭合、平台兼容和声明白名单。
3. 解析：解析领域发布、语义契约、组件及版本约束，禁止隐式漂移。
4. 锁定：生成或核对 `domains.lock.yaml`，记录版本和内容摘要。
5. 激活：编译不可变运行时快照，并原子切换环境指针。

激活只写环境侧的 `SolutionActivation` 和运行时缓存，不把本仓内容复制进数据库。租户密钥和连接参数禁止进入本仓；涉密实例事实只能作为明确标记的本地受限分析归档（例如解决方案 `samples/extracted/runs/`），不得进入激活快照、公共领域发布或可分发方案包。

## 内容进入方式

本仓是累计型产品资产库，变更通过 Git 评审进入：

- 新方案从 `templates/solution/` 创建；
- 复用现有领域和组件，优先组合而不是复制；
- 校验、场景回归和安全扫描通过后合并；
- 合并后的声明自动被产品构建或开发环境发现；
- 将来如需分发，可把同一目录发布为 Git tag 或 OCI artifact，但运行时契约不变。

## 旧目录迁移

| 旧位置 | 处理 |
|---|---|
| `cognitive-document/50-model-packs/` | 设计样例迁入本仓；文档仓仅保留设计说明和迁移索引 |
| `model_packs/` | 内容迁出；后端保留 catalog/activation 运行时代码 |
| `skill_packs/` | Skill 可继续独立扫描；被解决方案引用时只写 Skill ID 与版本约束 |
| `cognitive-ontology/modelpack/` | 重构为通用声明校验、领域编译和快照构建，不保存方案内容 |
| `cognitive-ontology/testdata/model_packs/` | 仅保留加载器测试夹具 |

## 本地校验

使用标准库校验 YAML、声明引用、DomainRelease 锁摘要和解决方案金标：

```bash
ruby scripts/validate.rb
```
