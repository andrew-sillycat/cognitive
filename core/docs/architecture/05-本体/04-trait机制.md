# Trait 机制设计规范

> 本文档定义 cognitive 平台的 **Trait 标注机制**，是业务概念(指标/事件/时序/地点)不进元模型的基础。
> Trait 设计哲学、四层正交分层、消费者注册表、与 Palantir Type Classes 的对齐与差异。
> 指标按对象建模的具体实现见 `examples/指标按对象建模.md`（待补）。
> 前端消费 Trait 的 UX 规范见 `40-ux-spec/`（待补）。

## 1. 概述

### 1.1 定位

Trait 机制是 cognitive 平台的**后绑定标注层**,使业务概念无需修改元模型即可扩展。本文档聚焦:

- Trait 的数据结构与语义模型
- 四层元数据的正交分工(Base Type / Trait / Security / Capabilities)
- namespace 清单与消费者注册表
- 加载期校验与运行期降级策略
- 与 Palantir Foundry Type Classes 的设计对齐

**Trait 不是什么:**不是类型系统、不是继承体系、不是执行逻辑、不是 schema 约束。它是一条标注,行为完全由消费方决定。

### 1.2 设计目标

| 目标 | 说明 |
|------|------|
| 开放扩展 | 新增业务概念(如"风险评分")只需打标签 + 写渲染组件,不改元模型 |
| 消费方驱动 | Trait 本身无行为,前端/规则引擎/GIS 组件按标签选择行为 |
| fail-open 降级 | 未知 Trait 降级成默认渲染,不阻断系统运行 |
| 管道继承 | 数据管道打标签自动继承到 Ontology,不重复配置 |
| 可审计性 | 消费者注册表记录"谁消费这个标签",解决隐式契约问题 |
| 安全隔离 | security/compliance 不走 Trait,是独立强类型字段,编译期约束 |

### 1.3 系统架构约束

Trait 机制基于 cognitive 平台的以下架构特征:

- **三元组骨架**:`ObjectDef` / `PropertyDef` / `RelationDef` 是唯一的元模型公民
- **五类设计态资产**:`ObjectType` / `RelationType` / `LogicDef` / `ActionDef` / `EventTypeDef`
- **引擎派发键**:`carrier` / `modality` / `temporality` / `projections` 决定存储与查询计划
- **Palantir 对齐**:参考 Foundry Type Classes 的后绑定标注模式
- **平台不做计算**:"累计同比"是口径说明文本,不是可执行逻辑

---

## 2. 核心概念

### 2.1 Trait 的数据结构

Trait 是一条四元组标注:

```
(target_id, namespace, key, value?)
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `target_id` | string | 对象 / 属性 / 关系的标识 |
| `namespace` | string | 消费方命名空间(kind / format / ui / role) |
| `key` | string | 该命名空间下的具体标签 |
| `value` | string? | 可选参数(字符串或简单 JSON,一层) |

**与 Palantir 的差异:**Palantir 用 `(kind, name)` 二元组,我们加了独立的 `value` 字段,避免点号编码(`event_intent.danger` → `{namespace: "vertex", key: "event_intent", value: "danger"}`)。

### 2.2 四层正交分层

元数据实际有四层,各司其职,不混用:

```
┌─ L1: Base Type（数据怎么存）────────────────────────┐
│ PropertyDef.base_type                              │
│   string / number / date / timestamp / geopoint   │
│ → 强类型,决定存储格式、查询算子、校验规则            │
├────────────────────────────────────────────────────┤
│ L2: Trait（这是什么语义,谁消费它）──────────────────│
│ Trait { namespace, key, value? }                  │
│   kind / format / ui / role / contact / geo       │
│ → 弱类型,后绑定,开放扩展,fail-open                  │
├────────────────────────────────────────────────────┤
│ L3: Dispatch Hints（引擎派发键）────────────────────│
│ PropertyDef 固定字段:                              │
│   carrier: inline/ref/query  ← 值在语义层还是回钻   │
│   modality: text/timeseries  ← 处理管线选择         │
│   temporality: {...}         ← 时间查询计划         │
│   projections: [{...}]       ← 写进哪个物理库       │
│ → 强类型,闭合枚举,引擎必须理解                      │
├────────────────────────────────────────────────────┤
│ L4: Security & Compliance（独立强制）───────────────│
│ PropertyDef 固定字段:                              │
│   security: pii / internal / confidential         │
│   compliance: pipl / gdpr / auditable             │
│ → 后端投影层强制执行,不能被标签绕过                 │
└────────────────────────────────────────────────────┘

┌─ 未来: Capabilities（能力收敛）────────────────────┐
│ 高频 Trait 提升为显式能力配置页面                   │
└────────────────────────────────────────────────────┘
```

**设计原则:L2 与 L3/L4 严格正交,不降级。** `carrier` 不能写进 Trait(引擎不读 `traits` 做派发),`security` 不能走 Trait(拼错会静默失效)。

---

## 3. 用例图

### 3.1 参与者与场景

```
┌─────────────────────────────────────────────────────┐
│ 参与者                                               │
├─────────────────────────────────────────────────────┤
│ • 本体设计师    定义对象时打 Trait                   │
│ • 数据工程师    harvest 阶段给列打 Trait             │
│ • 前端开发      按 Trait 选渲染组件                  │
│ • 规则引擎      按 role Trait 取字段                 │
│ • GIS 组件      按 geo Trait 打点                    │
│ • 时序引擎      按 timeseries Trait 发现对象         │
│ • 后端投影层    读 security 字段强制脱敏(不读 Trait) │
│ • 模型包校验器  扫描未注册 namespace,输出警告        │
└─────────────────────────────────────────────────────┘

参与者: 本体设计师
用例: 定义指标对象
流程:
  1. 创建 Metric ObjectDef,设 object_kind=domain
  2. 添加 Trait {namespace: kind, key: metric}
  3. 添加 Trait {namespace: ui, key: badge}
  4. 属性 label 添加 Trait {namespace: role, key: identity_display}
  5. 属性 metric_code 设 security=[internal]
前置: 已有 ObjectDef schema
后置: 工作台按 kind:metric 筛选,卡片按 role 取标题

参与者: 数据工程师
用例: harvest 阶段打标签
流程:
  1. 读取 sales.csv
  2. 定义 column_traits: {customer_name: [{namespace: role, key: identity_display}]}
  3. 写入 dataframe
前置: harvest 支持 column_traits 参数
后置: Ontology 加载时自动继承到 PropertyDef.Traits

参与者: 前端开发
用例: 渲染对象卡片
流程:
  1. 读取 entity.traits,找 kind namespace
  2. 查 KIND_REGISTRY[kind],获取图标与颜色
  3. 遍历 properties,找 role:identity_display,作为标题
  4. 遍历 properties,找 format:percentage,格式化数值
  5. 检查 ui:metric_trend,加载折线图组件
前置: 四个注册表已建立
后置: 未知 Trait 降级成默认,不报错

参与者: 规则引擎
用例: 计算任务逾期
流程:
  1. 查找 properties 中 role:end_time 的属性
  2. 读取该属性值作为截止时间
  3. 与当前时间比较
  4. 若 role:end_time 不存在,记录错误并终止
前置: LogicDef 配置了逾期判定规则
后置: 拼错 role 会显式报错,不静默判错
```

### 3.2 用例矩阵

| 用例 | 参与者 | 输入 | 输出 | 失败模式 |
|------|-------|------|------|---------|
| 定义带 Trait 的对象 | 本体设计师 | ObjectDef YAML | 加载到 registry | 未注册 namespace 输出警告 |
| harvest 打标签 | 数据工程师 | column_traits dict | PropertyDef.Traits | 无(开放扩展) |
| 渲染对象卡片 | 前端 | entity.traits | 卡片 HTML | 未知 kind 降级成默认图标 |
| 按 role 取字段 | 规则引擎 | LogicDef + entity | 判定结果 | 取不到字段时显式报错 |
| 脱敏 PII | 后端投影层 | PropertyDef.security | 脱敏后值 | security 非枚举值加载期报错 |
| 校验未注册 namespace | 模型包校验器 | 所有 Trait | 警告列表 | 无(警告不阻断) |

---

## 4. 流程图

### 4.1 Trait 生命周期

```mermaid
flowchart TD
    A[harvest 阶段] -->|column_traits| B[dataframe 元数据]
    B --> C[SourceMappingDef]
    D[本体设计师] -->|YAML| E[ObjectDef / PropertyDef]
    C -->|自动继承| E
    E --> F{加载期校验}
    F -->|未注册 namespace| G[输出警告]
    F -->|L3 误用| H[报错:carrier 不能进 Trait]
    F -->|security 非枚举| I[报错:必须是 pii/internal/...]
    F -->|通过| J[加载到 registry]
    J --> K[前端读 Trait]
    J --> L[规则引擎读 Trait]
    J --> M[后端读 security 字段]
    K -->|未知 Trait| N[降级成默认]
    L -->|role 取不到字段| O[显式报错]
    M --> P[强制脱敏]
```

### 4.2 消费者决策流程

```mermaid
flowchart TD
    START[收到 entity] --> A{读 kind Trait}
    A -->|找到| B[查 KIND_REGISTRY]
    A -->|未找到| C[兜底:类型名映射]
    B -->|命中| D[用注册的图标/颜色]
    B -->|未命中| E[降级:默认图标]
    C --> E
    D --> F{遍历 properties}
    E --> F
    F --> G{找 role:identity_display}
    G -->|找到| H[作为卡片标题]
    G -->|未找到| I[用 entity.label]
    H --> J{找 format Trait}
    I --> J
    J -->|找到| K[格式化数值]
    J -->|未找到| L[原样输出]
    K --> END[渲染完成]
    L --> END
```

### 4.3 安全强制流程(security 字段,不是 Trait)

```mermaid
flowchart TD
    START[查询请求] --> A[后端投影层]
    A --> B{读 PropertyDef.security}
    B -->|无| C[正常返回]
    B -->|internal| D[业务视图过滤]
    B -->|pii| E{用户有 view_pii 权限?}
    E -->|有| F[返回明文]
    E -->|无| G[返回脱敏值]
    B -->|confidential| H{按角色白名单}
    H -->|在名单| F
    H -->|不在| I[拒绝返回]
    D --> END[响应]
    F --> END
    G --> END
    I --> END
    C --> END
```

---

## 5. namespace 清单与消费者注册

### 5.1 内置 namespace

| namespace | 消费者 | 作用域 | 基数 | 示例 key |
|---|---|---|---|---|
| `kind` | 工作台 / 图谱 | 对象 | 1 | metric / event / party / place / document |
| `format` | 前端渲染 | 属性 | 1 | percentage / currency_cny / amount_wan |
| `ui` | 前端组件 | 三者 | 多 | title / subtitle / hidden / sparkline / badge / timeline |
| `role` | 规则引擎 | 属性 | 多 | start_time / end_time / measure_value / identity_display |
| `contact` | 快捷动作 | 属性 | 1 | email / phone / address |
| `geo` | GIS 组件 | 属性 | 1 | geohash / lat / lon / admin_code |

完整 namespace 清单与消费者契约见 §6 消费者注册表。

### 5.2 为什么需要消费者注册表

Palantir 文档暴露的问题:**标签的语义只存在于消费方代码和文档中,本体侧看不到"谁会消费这个标签"。** 这导致:

- 删除一个 Trait 不知道会影响哪些组件
- 加载期无法判断一个 namespace 是"未实现"还是"拼错了"
- 治理困难:标签泛滥后无法区分活着的和废弃的

**解决方案:消费者注册表(`ontology/consumers.yaml`)明确记录 namespace → 消费者映射。**

## 6. 消费者注册表

### 6.1 注册表结构

```yaml
# ontology/consumers.yaml
consumers:
  - name: 工作台-定义库
    component: cognitive-app/features/ontology/DefinitionLibrary.vue
    consumes:
      - namespace: kind
        keys: [metric, event, party, place, document]
        behavior: 按 kind 筛选列表,选图标与颜色
        
  - name: 工作台-对象卡片
    component: cognitive-app/features/ontology/EntityCard.vue
    consumes:
      - namespace: ui
        keys: [title, subtitle, badge, hidden]
        behavior: 渲染卡片标题、副标题、徽章
      - namespace: format
        keys: [percentage, currency_cny, amount_wan]
        behavior: 格式化属性值
        
  - name: 业务逻辑-Function引擎
    component: cognitive-backend/logic/function_engine.go
    consumes:
      - namespace: role
        keys: [start_time, end_time, measure_value, identity_display]
        behavior: 按角色查找属性,计算逾期/取度量值
        
  - name: GIS组件
    component: cognitive-app/features/map/MapView.vue
    consumes:
      - namespace: geo
        keys: [geohash, lat, lon, admin_code]
        behavior: 在地图上打点或渲染边界面
        
  - name: 快捷动作
    component: cognitive-app/features/ontology/ContactActions.vue
    consumes:
      - namespace: contact
        keys: [email, phone, address]
        behavior: 渲染mailto/tel链接或地图定位
```

### 6.2 校验规则

加载期扫描所有 Trait:
1. 读取 namespace
2. 查 consumers.yaml,检查是否有消费者声明
3. 若无,输出警告(不阻断)

```
WARNING: Trait namespace 'custom_ns' 未在消费者注册表登记
  出现位置: entities.Project.properties.custom_field
  建议: 在 ontology/consumers.yaml 添加消费者声明,或移除此 Trait
```

---

## 7. YAML 形态与代码实现

### 7.1 Go 结构定义

```go
// schema/types.go
type PropertyDef struct {
    Type         string
    Carrier      string          // L3: 引擎派发键
    Modality     string
    Temporality  TemporalityDef
    Security     []string        // L4: 独立强制(枚举)
    Compliance   []string
    Traits       []Trait         // L2: 开放标注
    // ...
}

type EntityTypeDef struct {
    ObjectKind   string          // L3: entity/domain/dict
    Projections  []ProjectionDef
    Traits       []Trait         // L2: 开放标注
    // ...
}

type Trait struct {
    Namespace string             // 消费方命名空间
    Key       string             // 标签名
    Value     *string            // 可选参数(字符串或简单 JSON)
}
```

### 7.2 YAML 示例:指标对象

```yaml
entities:
  Metric:
    alias: 指标
    object_kind: domain                 # L3: 受控词表,进推理图
    cognitive_domain: measurement
    traits:
      - namespace: kind
        key: metric                     # L2: 工作台归类
      - namespace: ui
        key: badge
    properties:
      metric_code:
        type: string
        security: [internal]            # L4: 业务视图隐藏
        traits:
          - namespace: ui
            key: hidden
      label:
        type: string
        traits:
          - namespace: role
            key: identity_display       # Function 引擎按角色取值
          - namespace: ui
            key: title
      value:
        type: number
        traits:
          - namespace: role
            key: measure_value
          - namespace: format
            key: percentage_point       # 前端自动加 %
      observed_at:
        type: datetime
        temporality:
          mode: valid_time              # L3: 引擎时间查询计划
        traits:
          - namespace: role
            key: observed_at
```

### 7.3 带参数的 Trait

```yaml
properties:
  severity:
    type: string
    traits:
      - namespace: vertex
        key: event_intent
        value: danger                   # 参数:danger/warning/primary
  temperature:
    type: number
    traits:
      - namespace: vertex
        key: event_value_unit
        value: Celsius
      - namespace: format
        key: decimal
        value: '{"precision": 1}'       # JSON 参数
```

**约束:value 只允许字符串或简单 JSON(一层 object/array),不支持嵌套结构。**

---

## 8. 加载期校验

### 8.1 校验规则

| 规则 | 检查内容 | 失败行为 |
|------|---------|---------|
| R1 | Trait.namespace 是否在消费者注册表 | 警告(不阻断) |
| R2 | L3 字段(carrier/modality)误写入 Trait | 报错,拒绝加载 |
| R3 | Security 字段值是否为枚举(pii/internal/...) | 报错,拒绝加载 |
| R4 | Trait.value 是否超过一层嵌套 | 报错,拒绝加载 |
| R5 | 同一 target 的 Trait 是否有重复(namespace+key相同) | 警告,保留最后一个 |

### 8.2 校验时机

```mermaid
flowchart LR
    A[加载 YAML] --> B[解析 ObjectDef]
    B --> C{校验 R1-R5}
    C -->|R2/R3/R4 失败| D[报错,拒绝加载]
    C -->|R1/R5 失败| E[输出警告,继续]
    C -->|通过| F[写入 registry]
    E --> F
```

### 8.3 实现示例

```go
// ontology/loader.go
func ValidateTraits(entity *EntityTypeDef, consumers *ConsumerRegistry) []error {
    var errs []error
    
    for _, trait := range entity.Traits {
        // R1: 检查 namespace 是否注册
        if !consumers.Has(trait.Namespace) {
            log.Warnf("未注册的 namespace: %s (实体: %s)", trait.Namespace, entity.Key)
        }
        
        // R4: 检查 value 嵌套深度
        if trait.Value != nil {
            if err := validateTraitValue(*trait.Value); err != nil {
                errs = append(errs, fmt.Errorf("Trait value 过于复杂: %w", err))
            }
        }
    }
    
    // R2: 检查是否误将 L3 字段写入 Trait
    if hasMisuseOfDispatchHints(entity.Traits) {
        errs = append(errs, errors.New("carrier/modality 不能作为 Trait,必须是 PropertyDef 固定字段"))
    }
    
    return errs
}
```

---

## 9. 运行期降级策略

### 9.1 前端降级

| 场景 | 降级行为 |
|------|---------|
| kind Trait 未找到 | 用默认图标(□),默认颜色(#7F8C8D) |
| format Trait 未识别 | 原样输出值,不格式化 |
| ui Trait 未识别 | 跳过该 UI 提示,不报错 |
| role Trait 未找到 | 回退到属性名匹配(如 `due_date` → end_time) |

### 9.2 Function 引擎降级

| 场景 | 降级行为 |
|------|---------|
| role Trait 未找到 | 显式报错,记录日志,返回 null |
| 取到字段但类型不匹配 | 尝试类型转换,失败则报错 |

**关键差异:前端 fail-open(降级),Function 引擎 fail-safe(报错)。**

---

## 10. 数据管道继承

### 10.1 harvest 阶段打标

```python
# data_pipelines/harvest_sales.py
df = spark.read.csv("sales.csv")

column_traits = {
    "customer_name": [
        {"namespace": "role", "key": "identity_display"},
        {"namespace": "ui", "key": "title"}
    ],
    "order_date": [
        {"namespace": "role", "key": "start_time"}
    ],
    "amount": [
        {"namespace": "format", "key": "currency_cny"},
        {"namespace": "role", "key": "measure_value"}
    ],
}

output.write_dataframe(df, column_traits=column_traits)
```

### 10.2 Ontology 加载时继承

```go
// ontology/source_mapping.go
func LoadSourceMapping(mappingDef *SourceMappingDef) (*EntityTypeDef, error) {
    entity := &EntityTypeDef{...}
    
    for colName, propDef := range mappingDef.Properties {
        // 从 dataframe 元数据继承 Trait
        if columnMeta := mappingDef.ColumnMetadata[colName]; columnMeta != nil {
            propDef.Traits = append(propDef.Traits, columnMeta.Traits...)
        }
        entity.Properties[colName] = propDef
    }
    
    return entity, nil
}
```

---

## 11. 与 Palantir 的对齐与差异

### 11.1 对齐点

| 设计 | Palantir | cognitive |
|------|----------|-----------|
| 标注结构 | `(kind, name)` 二元组 | `(namespace, key, value?)` 四元组 |
| 失败模式 | fail-open,拼错不报错 | 同 Palantir |
| 作用域 | Property / Link Type / Action Type | 对象 / 属性 / 关系 |
| 管道继承 | `column_typeclasses` | `column_traits` |
| 能力收敛 | Type Class → Capabilities 页面 | 同 Palantir(预留) |
| 消费方驱动 | Object Explorer / Vertex / Quiver | 工作台 / Function 引擎 / 前端 |

### 11.2 差异点

| 维度 | Palantir | cognitive | 理由 |
|------|----------|-----------|------|
| 参数编码 | 点号分隔(`event_intent.danger`) | 独立 `value` 字段 | 避免字符串解析 |
| 访问控制 | Markings 独立子系统 | `PropertyDef.security` 独立字段 | 不走 fail-open 路径 |
| 消费者注册 | 无(隐式契约) | `consumers.yaml` | 解决"谁消费"不可查 |
| 校验 | 加载期无校验 | 加载期警告未注册 namespace | 兼顾开放性与可审计 |

---

## 12. 实施路径

| 阶段 | 后端 | 前端 | 文档 |
|------|------|------|------|
| 1. schema 扩展 | `PropertyDef`/`EntityDef` 加 `Traits` 字段 | - | 本文档评审通过 |
| 2. 加载期校验 | 实现 R1-R5 校验规则 | - | `consumers.yaml` 模板 |
| 3. 管道继承 | harvest 支持 `column_traits` | - | 管道开发指南 |
| 4. 后端投影 | `security` 字段在投影层强制脱敏 | - | 投影层文档 |
| 5. 前端渲染 | - | 建四个注册表 | UX 规范(下一份文档) |
| 6. 存量迁移 | 存量对象补 Trait(可增量) | 兼容无 Trait | 迁移指南 |

**第 1 步之前不动代码。**

---

## 13. 待拍板

| # | 问题 | 备选 | 建议 |
|---|------|------|------|
| 1 | `security`/`compliance` 是独立字段还是 Trait | 独立字段 / Trait | **独立字段** ✓ |
| 2 | `role` 是否走 Trait | Trait / 独立字段 | **Trait** ✓ |
| 3 | Trait.value 复杂度上限 | 字符串 / 简单JSON / 嵌套 | **简单JSON(一层)** ✓ |
| 4 | 消费者注册表是否必需 | 必需 / 可选 | **必需** ✓ |
| 5 | 未注册 namespace 是警告还是报错 | 警告 / 报错 | **警告** ✓ |
| 6 | Shared Property/Interface | 现在实现 / 延后 | **延后** ✓ |

---

**Bottom line:Trait 是后绑定的标注四元组,消费方驱动,fail-open;carrier/modality 等引擎派发键不走 Trait;security/compliance 独立强制,不能被标签绕过。**
