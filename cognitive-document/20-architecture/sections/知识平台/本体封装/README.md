---
title: "本体封装"
parent: dintal-harvest-architecture.md
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-29
last_updated: 2026-05-29
---

# 本体封装

## 目录

- [1. 主旨与边界](#1-主旨与边界)
- [2. 包形态](#2-包形态)
- [3. 目录结构](#3-目录结构)
- [4. manifest 契约](#4-manifest-契约)
- [5. 实体定义](#5-实体定义)
- [6. 关系、规则与动作](#6-关系规则与动作)
- [7. 验收样例与种子数据](#7-验收样例与种子数据)
- [8. ontologyctl 使用指南](#8-ontologyctl-使用指南)
- [9. 三方协议](#9-三方协议)
- [10. 验收标准](#10-验收标准)

---

## 1. 主旨与边界

> [本体封装] 定义了 [本体契约] 在交付层的物理形态：一个解决方案包如何在文件系统中组织、被打包、分发、签名和升级。它是 [本体契约]（DSL）和 [本体引擎]（运行时）之间的可交付契约。

[本体封装] 与 [本体契约]、[本体引擎] 一起构成 OSDK Core 三件套：

| 角色 | 模块 | 关系 |
|---|---|---|
| 规范 | [本体契约] | 定义 EntityType / Property / Relation / Rule / Action 的 DSL 语法和语义。 |
| 封装 | [本体封装] | 定义 DSL 资产如何打包成可分发、可校验、可升级的 model_pack。 |
| 运行时 | [本体引擎] | 加载封装、解释契约、提供写入校验、规则执行、投影生成。 |

核心原则：**包格式不是配置目录约定，而是平台契约。** 任何修改包格式的决定都需要同步评估 [本体引擎] 加载器、[方案市场] 浏览安装流程和 [认知中心] 治理流程的影响。

### 1.1 不做什么

| 不做 | 归属 |
|---|---|
| 定义 DSL 语法 | [本体契约] |
| 解释和加载包内容 | [本体引擎] |
| 包发布、浏览、版本管理 | [方案市场] |
| 租户安装触发 UI | [认知中心] |
| 生成具体的实体定义 | 行业 FDE / 解决方案作者 |

---

## 2. 包形态

一个 model_pack 是一个目录树，根目录命名为 `{name}-v{X.Y.Z}/`。它必须包含：

- `manifest.yaml` — 包元信息和清单
- `ontology/` — 实体、关系、（可选）种子数据
- `rules/` — 业务规则（可选）
- `actions/` — 动作定义（可选）
- `mappings/` — 源类型→本体属性映射模板（可选，横向复用资产）
- `validation/` — 写入准入样例（可选但强烈推荐）

包必须能被打包成单个 tar / zip / OCI artifact，且打包后哈希稳定（同一份内容产出相同的内容寻址哈希）。

### 2.1 三类包

| 类型 | 用途 | 示例 |
|---|---|---|
| `l0_metamodel_pack` | 平台元模型包，定义 DSL 自身能力。极低频。 | `harvest-metamodel-v1.0` |
| `l1_solution_package` | 行业解决方案包，定义某行业的本体资产。 | `enterprise-ba-process-knowledge-v0.1`、`automotive-retail-v1.0` |
| `l2_tenant_increment` | 租户增量包，承载租户在 L1 上的本地化扩展。 | `acme-corp-overrides-v0.3` |

绝大多数 FDE 工作产出 `l1_solution_package`。`l0` 由平台维护；`l2` 由 [本体引擎] 在租户安装流程中自动生成。

---

## 3. 目录结构

下面以真实包 `enterprise-ba-process-knowledge-v0.1` 为参考形态：

```
enterprise-ba-process-knowledge-v0.1/
├── manifest.yaml
├── ontology/
│   ├── entities-process.yaml         # 流程域实体
│   ├── entities-knowledge.yaml       # 知识域实体
│   ├── entities-document.yaml        # 文档域实体
│   ├── entities-people.yaml          # 角色域实体
│   ├── entities-business.yaml        # 业务对象域实体
│   ├── entities-application.yaml     # 应用域实体
│   ├── entities-organization.yaml    # 组织域实体
│   ├── entities-geography.yaml       # 地理基础实体
│   ├── relations.yaml                # 实体间关系
│   └── seed/                         # 主数据种子（可选）
│       └── travel_reimbursement.yaml
├── rules/
│   └── rules.yaml                    # 校验、推理、风险规则
├── actions/
│   └── actions.yaml                  # 业务动作定义
├── mappings/
│   └── source_mapping_templates.yaml # 源类型→本体属性映射模板（可选）
└── validation/
    └── write_admission_samples.yaml  # 写入准入样例
```

### 3.1 文件拆分原则

**单文件不做硬上限**，但建议按业务域拆分实体定义：每个 `entities-{domain}.yaml` 不超过 ~300 行，便于审阅和 PR diff。关系、规则、动作通常单文件足够，超过 500 行再考虑按主题拆分。

### 3.2 命名空间

包内所有标识符（EntityType.name、Relation.type、Rule.id、Action.id）共享同一命名空间，禁止重复。命名空间隔离由 [本体引擎] 在加载时校验。

---

## 4. manifest 契约

`manifest.yaml` 是包的入口和契约。[本体引擎] 加载时先读 manifest，再按 manifest 引用的文件加载内容。

### 4.1 必填字段

```yaml
name: enterprise-ba-process-knowledge       # 包名（kebab-case）
version: "0.1.0"                            # 语义化版本
industry: 企业流程知识管理                   # 行业/领域人类可读名
description: |                              # 多行描述
  基于流程导向 BA-Metamodel 转换的 Harvest L1 测试模型包。
author: DinTal 架构组                       # 作者
model_pack_type: l1_solution_package        # 见第 2 章三类包

requires:                                   # 兼容性声明
  ontology_engine_version: ">=1.0.0"        # 引擎最低版本
  metamodel_epoch: "01"                     # 元模型纪元

cognitive_domains:                          # 包内涉及的认知域
  - management_architecture
  - business_operation
  - shared_foundation

entities:                                   # 实体清单（必须与 ontology/entities-*.yaml 文件实际定义一致）
  - ProcessGroup
  - Process
  - ...

relations_file: ontology/relations.yaml     # 关系定义文件
rules_file: rules/rules.yaml                # 规则文件（可选）
actions_file: actions/actions.yaml          # 动作文件（可选）
mapping_templates_file: mappings/source_mapping_templates.yaml  # 映射模板文件（可选）

seed_data:                                  # 种子数据文件清单（可选）
  - ontology/seed/travel_reimbursement.yaml

validation_samples:                         # 写入准入验证样例（可选）
  - validation/write_admission_samples.yaml

phase1_acceptance:                          # Phase 1 验收清单（可选）
  - 本体引擎能加载实体、关系、规则和动作定义
  - 样例事实能通过写入准入校验
```

### 4.2 字段约束

| 字段 | 约束 |
|---|---|
| `name` | kebab-case，全局唯一（在方案市场内）。 |
| `version` | 严格语义化版本 `MAJOR.MINOR.PATCH`。MAJOR 升级表示破坏性契约变更。 |
| `model_pack_type` | 三选一：`l0_metamodel_pack` / `l1_solution_package` / `l2_tenant_increment`。 |
| `requires.ontology_engine_version` | semver range；引擎自检在加载时执行。 |
| `requires.metamodel_epoch` | 元模型纪元号；跨纪元升级必须显式声明，触发治理引擎评估。 |
| `cognitive_domains` | 仅允许 `management_architecture` / `business_operation` / `shared_foundation`；与 EntityType 内 `cognitive_domain` 字段必须一致。 |
| `entities` | 必须与 `ontology/entities-*.yaml` 内实际声明的 EntityType.name 集合相等。 |

加载时 [本体引擎] 会校验这些约束；任何不一致都会让包被拒绝加载，不会进入 L2 增量层。

---

## 5. 实体定义

`ontology/entities-{domain}.yaml` 内每个实体遵循 [本体契约] DSL：

```yaml
entities:
  - name: Process
    alias: 流程
    description: 端到端业务流程
    cognitive_domain: business_operation
    domain: process
    identity:
      fields: [code]
      strategy: deterministic
    properties:
      - name: code
        type: string
        required: true
        supply: { kind: declared, descriptor: { declared_value: null } }
        carrier: inline
        shape: point
        validation:
          pattern: "^[A-Z][A-Z0-9_]{2,31}$"
      - name: name
        type: string
        required: true
        supply: { kind: declared, descriptor: { declared_value: null } }
        carrier: inline
        shape: point
        display:
          label: 流程名
      - name: lifecycle_stage
        type: enum
        supply: { kind: stateful, descriptor: { state_machine_ref: process_lifecycle } }
        carrier: inline
        shape: point
        validation:
          values: [draft, active, deprecated]
    invariants:
      - lifecycle_stage in [draft, active, deprecated]
    storage_primary: mysql
    schema_version: "1.0"
```

实体定义的语义、字段含义、可选枚举详见 [本体契约]。本章只关心**封装层面的形式约束**：

- 每个 EntityType 必须声明 `cognitive_domain`
- `identity.fields` 必须引用本实体已声明的 `properties`
- `invariants` 表达式只能引用本实体属性或显式声明的关联实体
- `storage_primary` 必须与 [本体引擎] 注册的 storage backend 一致

---

## 6. 关系、规则与动作

### 6.1 relations.yaml

```yaml
relations:
  - type: PROCESS_BELONGS_TO_GROUP
    alias: 流程归属流程组
    source_entity: Process
    target_entity: ProcessGroup
    cardinality: many_to_one
    discovery_mode: explicit
    schema_version: "1.0"
```

约束：`source_entity` 和 `target_entity` 必须是当前包或其依赖包内已声明的 EntityType；跨包引用必须通过 manifest `requires` 显式声明依赖包。

### 6.2 rules.yaml

```yaml
logic:
  - id: process_must_have_owner
    name: 流程必须有责任人
    intent: 每个流程必须声明责任人角色
    logic_type: validation
    resolution: { kind: deterministic }
    applies_to: Process
    trigger_on: on_write
    expression: "owner_role IS NOT NULL"
    on_conflict: deterministic_wins
```

[本体引擎] 在加载时把 `expression` 编译成可裁决的事理；`resolution.kind=deterministic` 表示该事理已稳定到可固化为表达式由引擎直接求值。语法错误会让整个包加载失败。

### 6.3 actions.yaml

```yaml
actions:
  - id: archive_process
    name: 归档流程
    target_entity: Process
    target_scope: single
    skill_ref:
      skill: ProcessArchiveSkill
      version: ">=1.0"
    preconditions:
      - "lifecycle_stage == 'deprecated'"
    effects:
      - "lifecycle_stage = 'archived'"
```

`skill_ref` 由运行底座（DinTalClaw / 其他 Agent runtime）注册的 Skill 系统解析；[本体封装] 不假设具体 runtime。

### 6.4 source_mapping_templates.yaml（映射模板）

映射模板是包随行业知识一起携带的**横向复用资产**：把"这一类源（source archetype）通常怎么映射到本体属性"沉淀成可复用配方。它解决一个真实成本——第一次接某类源（如汽车 DMS → 经销商本体）要 FDE 人工探源 + LLM 建议 + 签字定版，很贵；但同一类源在不同租户长得高度相似，配方应当复用而非每租户从零重做。

```yaml
mapping_templates:
  - template_id: dms_dealer_v1
    source_archetype: automotive_dms        # 源类型/原型——模板的索引键
    target_entity: Dealer                    # 对到哪个本体对象
    field_map:                               # 源字段 → 本体属性配方
      dealer_code:   code
      dealer_city:   city
      dealer_status: lifecycle_stage
    identity_map:                            # 用哪些源字段认领实例
      - dealer_code
    confidence: 0.6                          # 模板成熟度（被多少租户验证过）
    contributed_by:                          # 来源（用于反向沉淀审计）
      origin: platform                       # platform | tenant-contributed
```

字段含义与封装层约束：

| 字段 | 含义 | 约束 |
|---|---|---|
| `source_archetype` | 源类型/原型，模板的检索维度 | **不是本体对象**，不进 `EntityType`；只是模板库的分类键。受控词表，由 [方案市场] 维护 |
| `target_entity` | 模板填充的目标实体类型 | 必须是本包或依赖包内已声明的 EntityType |
| `field_map` | 源字段 → 本体属性的映射配方 | value 必须是 `target_entity` 已声明的 `properties`；**只允许 `supply.kind=sourced` 的属性**（declared/derived/relational/stateful 不经外部供给，见 [本体契约]） |
| `identity_map` | 认领实例用的源字段 | 必须覆盖 `target_entity.identity.fields` |
| `confidence` | 成熟度 0.0–1.0 | 被越多租户验证过越高；安装时仅供 FDE 参考，不影响校验 |
| `contributed_by` | 模板来源 | `platform`（官方预制）或 `tenant-contributed`（从租户实例反向沉淀，见 [采集适配] 回流闭环） |

**模板是配方，不是实例。** 这是与 5.x 实体定义里 `bound_sources` 的关键区别：

| | 出厂建议绑定 `EntityType.bound_sources` | 映射模板 `mapping_templates` |
|---|---|---|
| 装什么 | 标准化源的**出厂直连建议**（这个属性默认从这个 connector 取） | 长尾源类型的**可复用配方**（这一类源通常这么映） |
| 索引方式 | 粘在单个 EntityType 上 | 按 `source_archetype` 索引，跨实体跨租户检索 |
| 性质 | 契约的一部分，跟包出厂、单租户安装即生效 | 横向资产，安装时**复制**成租户自己的绑定实例（沿用 [方案市场] 安装=复制），FDE 微调后定版 |
| 是否会"涨" | 不涨，随契约版本走 | **会涨**：高质量租户实例可反向沉淀为新模板候选，confidence 累积 |

**安装语义：模板不直接生效，只作为 FDE 现场映射的起点。** 安装包时模板被复制下来，FDE 在 [采集适配] setup 流程里据此预填字段映射、按租户实际源微调、签字定版成确定性映射脚本。运行期执行的是租户实例（`source_field_binding`，[采集适配] gap #4），不是模板本身。模板**不进 `quality_state`、不进契约版本治理**——它是包资产，和包里的 Connector / Skill 同级，与"映射不进本体"的铁律（[采集适配]）不冲突：进治理的是本体契约，模板是随包交付的复用资产。

---

## 7. 验收样例与种子数据

### 7.1 validation_samples

写入准入样例是包的可执行测试用例：

```yaml
samples:
  - name: 流程正常写入
    entity_type: Process
    payload:
      code: TR_REIMBURSE
      name: 差旅报销
      lifecycle_stage: active
      owner_role: FinanceManager
    expected: pass

  - name: 缺少 owner_role 应被拒绝
    entity_type: Process
    payload:
      code: TR_NO_OWNER
      name: 无责任人流程
      lifecycle_stage: active
    expected: reject
    expected_violation: process_must_have_owner
```

[本体引擎] 在包发布前的预检（PreflightCheck）阶段会跑全部 samples，任何样例失败都阻止包发布。

### 7.2 seed_data

种子数据是包内的主数据，安装时由 [本体引擎] 自动写入 Registry，`source_id = "model_pack:{name}:{version}"`，`quality_state = verified`。

```yaml
entities:
  - entity_type: Authority
    code: NATIONAL_TAX_BUREAU
    name: 国家税务总局
    type: government
```

种子数据**必须**通过同一套写入准入校验，不享受任何豁免。

---

## 8. ontologyctl 使用指南

`ontologyctl` 是 [本体封装] 的命令行入口，负责验证、安装、列出 model_pack，并可按本体实例名初始化独立 MySQL 实例库。它属于 OSDK Core 的封装层工具，不归 [事实入库] 或 [认知中心] 所有。

### 8.1 包验证

```bash
ontologyctl pack validate /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1 --json
```

该命令只读取包文件，不连接数据库。用于确认 manifest、实体、关系、规则和动作文件能被加载。

### 8.2 初始化本体实例库

每个可独立验证的业务样例应使用独立本体实例库，避免污染默认库。例如汽车销售样例使用 `dintal-car-ontology`：

```bash
ontologyctl instance init \
  --instance dintal-car-ontology \
  --admin-dsn "root:harvest_root@tcp(127.0.0.1:13306)/?parseTime=true" \
  --app-user harvest \
  --app-password harvest_pass \
  --model-pack /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1 \
  --install \
  --seed \
  --json
```

语义边界：

| 参数 | 含义 |
|---|---|
| `--instance` | 本体实例库名，也是验证环境的隔离边界。 |
| `--admin-dsn` | 仅用于创建数据库和授权，不作为运行态 DSN。 |
| `--app-user` / `--app-password` | 运行态访问该实例库的账号。 |
| `--model-pack` | 要安装的本体包目录。 |
| `--install` | 将 L0/L1 本体定义写入 schema store。 |
| `--seed` | 将包内 seed data 写入 Registry，用于首装引导数据。 |

初始化完成后，Harvest、OAG、认知中心都只拿返回的 app DSN 连接该实例库。例如：

```bash
go run ./cmd/cognitive-server \
  --dsn "harvest:harvest_pass@tcp(127.0.0.1:13306)/dintal-car-ontology?parseTime=true" \
  --model-pack /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1
```

### 8.3 包安装与种子数据

如果数据库已经存在，也可以分步执行：

```bash
ontologyctl pack install /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1 \
  --dsn "harvest:harvest_pass@tcp(127.0.0.1:13306)/dintal-car-ontology?parseTime=true" \
  --migrate \
  --json

ontologyctl pack seed /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1 \
  --dsn "harvest:harvest_pass@tcp(127.0.0.1:13306)/dintal-car-ontology?parseTime=true" \
  --json
```

`pack seed` 只用于 model_pack 自带的主数据种子。外部 datasource 的事实数据不得通过 seed 绕过 [事实入库]，必须走候选事实、TrustGate、审核和 provenance 流程。

---

## 9. 三方协议

[本体封装] 是 OSDK Core 三件套的中间层，因此承担三个上下游的协议责任：

| 协议方 | 责任 |
|---|---|
| 包作者（FDE / 解决方案团队） | 按本规范产出包；保证 manifest 与文件内容一致；自测 validation_samples 通过；声明正确的 cognitive_domain 和 metamodel_epoch。 |
| [本体引擎] | 严格按 manifest 加载；拒绝不合规包；不私自补全或推断缺失字段；加载失败给出可定位的错误信息（文件路径 + 行号 + 期望/实际）。 |
| [方案市场] | 在发布流程中触发 [本体引擎] 预检；不允许预检失败的包入市；版本升级时校验 semver 规则。 |

任何一方违反协议都会让包系统失去可信性。例如：
- 包作者篡改 manifest 让 entities 清单与实际文件不一致 → 加载失败
- [本体引擎] 容忍未知字段不报错 → 包升级时旧引擎默默跳过新字段，造成租户行为漂移
- [方案市场] 跳过预检让破损包入市 → 租户安装失败回退困难

### 9.1 包指纹

每个发布版本由 [方案市场] 计算并固化：

```yaml
fingerprint:
  content_hash: sha256:...      # 对包内所有文件按路径排序后的内容哈希
  entity_count: 27
  relation_count: 12
  rule_count: 8
  action_count: 4
  signed_by: dintal-platform     # 平台签名（可选）
```

`content_hash` 是包的内容寻址身份。租户安装时记录该哈希，升级或回滚时按哈希定位历史版本。

---

## 10. 验收标准

### 10.1 包合规性

| 项 | 标准 |
|---|---|
| manifest.yaml 存在且字段齐全 | 必须 |
| entities 清单与 ontology/entities-*.yaml 实际声明一致 | 必须 |
| 所有 EntityType 声明 cognitive_domain | 必须 |
| relations / rules / actions 跨引用闭合 | 必须 |
| validation_samples 全部通过 | 必须（如声明了 samples） |
| metamodel_epoch 与当前引擎兼容 | 必须 |
| seed_data 通过写入准入 | 必须（如声明了 seed） |
| mapping_templates 的 field_map 落在 target_entity 的 sourced 属性、identity_map 覆盖 identity.fields | 必须（如声明了 mapping_templates） |

### 10.2 加载行为

| 场景 | 期望行为 |
|---|---|
| 合规包 | 进入 L2 增量层，可被租户安装 |
| manifest 与文件不一致 | 加载失败，错误指向冲突字段 |
| metamodel_epoch 不兼容 | 加载失败，提示需要升级引擎 |
| 引用未声明的 EntityType | 加载失败，错误指向引用位置 |
| validation_sample 失败 | 加载失败，错误指向失败样例 |

### 10.3 升级行为

| 场景 | 期望行为 |
|---|---|
| PATCH 升级（仅 bug 修复） | 自动应用，无需治理审批 |
| MINOR 升级（结构增量） | 进入 [本体引擎] 治理流程，DataArchitect 审批 |
| MAJOR 升级（破坏性变更） | 触发治理引擎影响评估，需要 ChangePlan 和迁移脚本 |
| 跨 metamodel_epoch | 必须显式确认，禁止自动应用 |

---
