# Onto-Model 元模型提取

来源版本：`f53da8094359c0326b59eae6e8101ffb3a2ca9ab`。候选提取，未导入 Cognitive 运行时。

## 代码类型字段

必填/可选仅指 TypeScript 声明，不能推断后端强制校验。

### Entity · 实体

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| alias | `string` | 否 |
| description | `string` | 否 |
| lifecycle | `string[]` | 否 |
| attributes | `Attribute[]` | 否 |
| constraints | `Constraint[]` | 是 |
| tags | `string[]` | 是 |

### Attribute · 属性

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| name | `string` | 否 |
| label | `string` | 否 |
| type | `string` | 否 |
| required | `boolean` | 否 |
| unique | `boolean` | 是 |
| defaultValue | `any` | 是 |
| enumValues | `string[]` | 是 |
| refEntity | `string` | 是 |
| refCardinality | `string` | 是 |

### Constraint · 约束

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| constraintType | `string` | 否 |
| scope | `string` | 否 |
| expression | `string` | 否 |
| violationMessage | `string` | 否 |
| enforcedAt | `string` | 否 |

### Behavior · 行为

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| ownerEntity | `string` | 否 |
| behaviorType | `string` | 否 |
| triggerType | `string` | 否 |
| description | `string` | 是 |
| preconditions | `string[]` | 是 |
| postconditions | `any[]` | 是 |
| appliedRules | `string[]` | 是 |
| requiredPermissions | `string[]` | 是 |
| producedEvents | `Event[]` | 是 |

### Rule · 规则

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| ruleType | `string` | 否 |
| description | `string` | 是 |
| inputParams | `any[]` | 是 |
| outputType | `string` | 是 |
| expression | `string` | 是 |
| version | `string` | 是 |
| reusedBy | `string[]` | 是 |
| violationMessage | `string` | 是 |

### Event · 事件

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| eventId | `string` | 否 |
| eventName | `string` | 否 |
| description | `string` | 是 |
| producerBehaviorRef | `string` | 是 |
| producerEntityRef | `string` | 是 |
| triggerCondition | `string` | 是 |
| payload | `any[]` | 是 |
| subscriberBehaviorRefs | `string[]` | 是 |
| ordering | `string` | 是 |

### UseCase · 场景用例

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| description | `string` | 是 |
| actors | `string[]` | 是 |
| preconditions | `string[]` | 是 |
| postconditions | `string[]` | 是 |
| primaryFlow | `FlowStep[]` | 是 |
| alternativeFlows | `AlternativeFlow[]` | 是 |
| exceptionFlows | `ExceptionFlow[]` | 是 |

### Actor · 主体

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| actorId | `string` | 否 |
| name | `string` | 否 |
| actorType | `string` | 是 |
| attributes | `Record<string, any>` | 是 |
| roles | `string[]` | 是 |

### Role · 角色

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| roleId | `string` | 否 |
| name | `string` | 否 |
| inheritsFrom | `string[]` | 是 |
| permissions | `string[]` | 是 |

### Permission · 权限

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| permissionId | `string` | 否 |
| targetType | `string` | 是 |
| targetRef | `string` | 是 |
| dataScope | `string` | 是 |
| abacCondition | `string` | 是 |

### AlternativeFlow · 备选流程

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| triggerAt | `string` | 否 |
| condition | `string` | 否 |
| steps | `FlowStep[]` | 是 |

### ExceptionFlow · 异常流程

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| id | `string` | 否 |
| name | `string` | 否 |
| triggerAt | `string` | 否 |
| condition | `string` | 否 |
| description | `string` | 否 |

### FlowStep · 流程步骤

| 字段 | 声明类型 | TS 可选 |
|---|---|---|
| stepId | `string` | 否 |
| stepType | `string` | 否 |
| behaviorRef | `string` | 是 |
| description | `string` | 是 |
| nextSteps | `string[]` | 是 |
| waitForEvent | `string` | 是 |
| timeout | `string` | 是 |
| gatewayType | `string` | 是 |
| condition | `string` | 是 |

## 关系

| 来源字段 | 目标类型 |
|---|---|
| Entity.attributes | Attribute |
| Entity.constraints | Constraint |
| Behavior.ownerEntity | Entity |
| Behavior.appliedRules | Rule |
| Behavior.requiredPermissions | Permission |
| Behavior.producedEvents | Event |
| Event.producerBehaviorRef | Behavior |
| Event.subscriberBehaviorRefs | Behavior |
| UseCase.actors | Actor |
| UseCase.primaryFlow | FlowStep |
| UseCase.alternativeFlows | AlternativeFlow |
| UseCase.exceptionFlows | ExceptionFlow |
| FlowStep.behaviorRef | Behavior |
| FlowStep.waitForEvent | Event |
| Actor.roles | Role |
| Role.permissions | Permission |
| Role.inheritsFrom | Role |
| Attribute.refEntity | Entity |

## 冲突与缺口

- Behavior.producedEvents 声明 Event[]，示例实际为事件 ID 字符串数组
- Entity 声明 id/alias/description 必填，聚合内实体示例主要用 alias
- AlternativeFlow/ExceptionFlow 声明 id/triggerAt，示例用 flowId/compensationRef
- Aggregate/rootEntity/internalEntities/masterEntities 存在于示例和文档，缺独立 TS Aggregate 接口
- Rule 文档包含 EVENT_DRIVEN/externalEngine 等扩展，编辑器未完整实现
- 表达式是字符串，没有统一语法和执行语义

## 文档规范表

以下保留规范原表，不代表当前代码已经实现。

### 第一章  方案概述与设计哲学 / 1.2  八大本体模型元文件总览（源 L46）

| 编号 | 模型名称 | 核心职责 |
| --- | --- | --- |
| **M1** | 对象模型 Object Model | 定义数据实体、实体属性、实体间的双向关联与参照完整性约束 |
| **M2** | 行为模型 Behavior Model | 定义对象的原子行为方法、触发条件、前置后置约束 |
| **M3** | 规则模型 Rule Model | 定义可复用的解耦业务规则，包括计算规则、验证规则、推导规则 |
| **ME** | 事件模型 Event Model | 定义业务事件、事件生产者、事件订阅者及事件链路关系 |
| **M4** | 场景模型 Scenario Model | 定义业务流程与用例场景，通过对象行为和事件链组装完整业务流 |
| **M5** | 主体模型 Actor Model | 定义系统参与者、角色、权限边界及行为执行授权关系 |
| **M6** | 异常补偿模型 Compensation Model | 定义行为失败的异常分类、补偿策略及Saga协调机制 |
| **M7** | 质量约束模型 Quality Model | 定义非功能性约束，包括性能SLA、可靠性要求、并发策略 |

### 第二章  M1 对象模型 / 2.2  领域对象分类体系（源 L95）

| 对象类型 | 说明 | 标识特征 | 生命周期 |
| --- | --- | --- | --- |
| **聚合根（Aggregate Root）** | 业务完整性的边界，对外暴露的唯一入口，包含子实体和值对象 | 有全局唯一标识 | 有独立生命周期，可独立存在 |
| **实体（Entity）** | 聚合内部的子对象，有标识但不能脱离聚合根独立存在 | 有聚合内唯一标识 | 依赖聚合根生命周期，级联删除 |
| **值对象（Value Object）** | 无标识的不可变对象，通过属性值判断相等性，描述聚合的某个特征 | 无标识，通过值相等 | 依附于聚合根或实体，不可变 |

### 第二章  M1 对象模型 / 2.2  领域对象分类体系 / 2.2.2  聚合识别指南（源 L114）

| 判断维度 | 聚合内（同一聚合） | 聚合间（独立聚合） |
| --- | --- | --- |
| 业务完整性 | 必须同时存在才有业务意义 | 可以独立存在 |
| 生命周期 | 同生共死，级联删除 | 独立生命周期 |
| 事务边界 | 必须在同一事务中修改 | 可以在不同事务中修改 |
| 访问路径 | 只能通过聚合根访问 | 可以直接访问 |
| 引用方式 | 对象引用（组合/聚合） | ID引用（关联） |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.1  聚合根（Aggregate Root）（源 L134）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String / UUID | 聚合根全局唯一标识，建议使用UUID v4 |
| name | String | 聚合根业务名称（中文，需唯一） |
| alias | String | 英文标识符，用于代码映射 |
| description | String | 业务含义说明 |
| aggregateType | Enum | AGGREGATE_ROOT（标识为聚合根） |
| lifecycle | Enum[] | 聚合根生命周期状态列表，如 [草稿, 生效, 注销] |
| attributes | Attribute[] | 聚合根自身属性集合 |
| entities | Entity[] | 聚合内子实体集合（组合关系） |
| valueObjects | ValueObject[] | 聚合内值对象集合 |
| invariants | Invariant[] | 聚合不变性约束（业务规则） |
| tags | String[] | 分类标签，如 [核心域, 支撑域] |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.2  子实体（Entity）（源 L150）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 子实体名称 |
| alias | String | 英文标识符 |
| description | String | 业务含义说明 |
| localId | String | 聚合内唯一标识字段名（如 itemId） |
| attributes | Attribute[] | 子实体属性集合 |
| cardinality | Enum | 与聚合根的基数关系：ONE / ZERO_OR_ONE / ONE_OR_MORE / ZERO_OR_MORE |
| cascadeDelete | Boolean | 是否级联删除（默认true） |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.3  值对象（Value Object）（源 L162）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 值对象名称 |
| alias | String | 英文标识符 |
| description | String | 业务含义说明 |
| attributes | Attribute[] | 值对象属性集合 |
| immutable | Boolean | 是否不可变（默认true） |
| equalityFields | String[] | 用于判断相等性的字段列表 |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.4  属性（Attribute）（源 L173）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 属性名（英文camelCase） |
| label | String | 业务展示名（中文） |
| type | DataType | 基础类型：String / Integer / Decimal / Date / DateTime / Boolean / Enum / Money / ValueObject |
| required | Boolean | 是否必填 |
| unique | Boolean | 是否唯一（仅对聚合根属性有效） |
| defaultValue | Any | 默认值 |
| enumValues | String[] | 当type=Enum时的枚举值列表 |
| valueObjectRef | String | 当type=ValueObject时引用的值对象名称 |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.5  聚合不变性约束（Invariant）（源 L188）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 约束名称 |
| expression | String | 约束表达式，可跨聚合内的子实体和值对象 |
| violationMessage | String | 违反约束时的业务错误消息 |
| enforcedAt | Enum | 执行时机：ON_CREATE / ON_UPDATE / ON_DELETE / ALWAYS |

### 第二章  M1 对象模型 / 2.3  模型元素规范 / 2.3.6  聚合间关联（Aggregate Association）（源 L199）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String | 关联唯一标识 |
| sourceAggregate | AggregateRef | 来源聚合根 |
| targetAggregate | AggregateRef | 目标聚合根 |
| associationType | Enum | REFERENCE（引用）/ DEPENDENCY（依赖） |
| sourceRole | String | 来源端角色名 |
| targetRole | String | 目标端角色名 |
| cardinality | Enum | 基数关系：ONE_TO_ONE / ONE_TO_MANY / MANY_TO_MANY |
| referenceField | String | 存储目标聚合根ID的字段名 |

### ══════════════════════════════════════════════════════════ / 2.5  聚合建模最佳实践 / 2.5.2  聚合拆分时机（源 L475）

| 拆分信号 | 处理方式 |
| --- | --- |
| 子实体有独立生命周期 | 提升为独立聚合根，通过ID引用 |
| 子实体被多个聚合引用 | 提升为独立聚合根 |
| 聚合内部分字段很少一起修改 | 拆分为多个聚合，通过事件保持一致性 |
| 并发冲突频繁 | 缩小聚合边界，减少锁竞争 |

### 订单明细中冗余商品名称 / 2.5.4  聚合根ID设计（源 L501）

| ID类型 | 适用场景 | 示例 |
| --- | --- | --- |
| UUID | 分布式系统，需要客户端生成ID | `550e8400-e29b-41d4-a716-446655440000` |
| 业务编号 | 有业务规则的编号体系 | `ORD-2026-03-0001` |
| 雪花ID | 高并发，需要趋势递增 | `1234567890123456789` |

### 订单明细中冗余商品名称 / 2.6  与数据库实现的映射（源 L513）

| 对象模型 | 数据库映射策略 | 说明 |
| --- | --- | --- |
| 聚合根 | 主表 | 一个聚合根对应一个主表 |
| 子实体（集合） | 从表 | 通过外键关联主表，一对多关系 |
| 子实体（单个） | 主表字段 | 如果字段不多，可以平铺到主表 |
| 值对象 | 主表字段 | 通过字段前缀区分，如 `shipping_address_province` |
| 值对象（复杂） | JSON字段 | 使用数据库的JSON类型存储 |
| 聚合间关联 | 外键字段 | 存储目标聚合根的ID |

### 第三章  M2 行为模型 / 3.2  模型元素规范 / 3.2.1  行为（Behavior）（源 L567）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String | 行为唯一标识，建议格式：{EntityAlias}_{ActionName} |
| name | String | 行为业务名称（中文动宾短语） |
| ownerEntity | EntityRef | 行为所属对象 |
| behaviorType | Enum | COMMAND（指令，改变状态）/ QUERY（查询，只读）/ EVENT_HANDLER（事件响应处理器） |
| triggerType | Enum | USER_ACTION（用户触发）/ SYSTEM（系统定时）/ EVENT（事件订阅）/ EXTERNAL（外部接口调用） |
| preconditions | Condition[] | 前置条件集合，全部满足才可执行 |
| postconditions | StateChange[] | 执行后的状态变更描述 |
| appliedRules | RuleRef[] | 调用的规则模型引用 |
| requiredPermissions | PermissionRef[] | 执行所需权限（引用M5主体模型） |
| producedEvents | Event[] | 执行成功后产生的事件 |
| qualityAnnotation | QoSRef | 质量约束标注（引用M7） |
| compensationRef | CompensationRef | 关联的补偿行为（引用M6） |

### 第三章  M2 行为模型 / 3.2  模型元素规范 / 3.2.3  事件（Event）— 传统内嵌方式（不推荐）（源 L603）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| eventId | String | 事件唯一标识，建议格式：{Entity}.{State}_{Past}，如 Order.PaymentConfirmed |
| eventName | String | 事件业务名称（中文） |
| triggerCondition | String | 触发事件的条件表达式 |
| payload | FieldRef[] | 事件携带的对象字段引用 |
| subscribers | BehaviorRef[] | 已知订阅者（可选，用于文档化） |
| ordering | Enum | 事件顺序语义：AT_LEAST_ONCE / EXACTLY_ONCE / BEST_EFFORT |

### 第四章  M3 规则模型 / 4.2  规则分类体系（源 L691）

| 规则类型 | 说明 | 触发方式 |
| --- | --- | --- |
| 验证规则（Validation Rule） | 判断输入数据是否符合业务要求，返回 true/false，不改变状态 | 被行为调用 |
| 计算规则（Calculation Rule） | 根据输入参数计算并返回结果值，如计算运费、折扣金额 | 被行为调用 |
| 推导规则（Derivation Rule） | 基于已知属性推导出其他属性值，如根据级别推导权限范围 | 被行为调用 |
| 转换规则（Transformation Rule） | 将一种数据格式转换为另一种，适用于外部系统集成场景 | 被行为调用 |
| 风控规则（Risk Rule） | 评估业务风险，返回风险等级或通过/拒绝决策（可接入外部规则引擎） | 被行为调用 |
| **事件驱动规则（Event-Driven Rule）** | **订阅事件，执行条件判断，满足条件时触发新事件** | **事件触发** |

### 第四章  M3 规则模型 / 4.3  模型元素规范 / 4.3.1  通用规则属性（源 L720）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String | 规则唯一标识，建议格式：RULE-{Domain}-{Seq} |
| name | String | 规则业务名称 |
| ruleType | Enum | VALIDATION / CALCULATION / DERIVATION / TRANSFORMATION / RISK / EVENT_DRIVEN |
| description | String | 规则的业务逻辑说明 |
| inputParams | Param[] | 输入参数定义（名称、类型、来源字段） |
| outputType | DataType | 返回值类型（对于事件驱动规则，可以是 Boolean 或 Event） |
| expression | String | 规则表达式（支持伪代码或DSL，不限定具体语言） |
| reusedBy | BehaviorRef[] | 引用本规则的行为列表（反向追踪） |
| externalEngine | String | 若委托外部规则引擎，填写引擎名称（如 Drools, OPA） |
| version | String | 规则版本，支持规则的独立版本管理 |

### 第四章  M3 规则模型 / 4.3  模型元素规范 / 4.3.2  事件驱动规则专属属性（源 L735）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| triggerType | Enum | EVENT（标识为事件触发型规则） |
| subscribedEvents | EventRef[] | 订阅的事件ID列表，规则监听这些事件 |
| conditionExpression | String | 触发条件表达式，满足条件时才执行规则逻辑 |
| producedEvents | EventRef[] | 规则执行成功后可能产生的事件列表 |
| eventTriggerCondition | String | 触发事件的条件，如 "result == true" 或 "riskLevel == 'HIGH'" |
| executionMode | Enum | SYNC（同步执行）/ ASYNC（异步执行） |
| timeout | Duration | 规则执行超时时间（异步模式） |

### 第四章  M3 规则模型 / 4.3  模型元素规范 / 4.3.3  输入参数（Param）（源 L747）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 参数名称 |
| type | DataType | 参数类型 |
| sourceField | String | 来源字段路径，如 "order.totalAmount" 或 "event.payload.contractId" |
| required | Boolean | 是否必填 |
| description | String | 参数说明 |

### 第五章  ME 事件模型 / 5.2  事件模型的核心关切（源 L1099）

| 关切维度 | 说明 |
| --- | --- |
| 事件定义 | 业务事件的唯一标识、名称、业务含义 |
| 生产者 | 哪个行为或规则触发了该事件（单一生产者原则） |
| 订阅者 | 哪些行为或规则订阅了该事件（支持多个订阅者） |
| 事件载荷 | 事件携带的业务数据字段，供订阅者使用 |
| 顺序语义 | 事件的投递保证级别（至少一次、恰好一次、尽力而为） |
| 事件链构建 | 通过生产者和订阅者引用，构建完整的事件驱动流程链路 |

### 第五章  ME 事件模型 / 5.4  模型元素规范 / 5.4.1  事件（Event）（源 L1172）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| eventId | String | 事件唯一标识，建议格式：{Entity}.{State}_{Past}，如 Order.PaymentConfirmed |
| eventName | String | 事件业务名称（中文） |
| description | String | 事件的业务含义说明 |
| **producerType** | **Enum** | **生产者类型：BEHAVIOR（行为）/ RULE（规则）** |
| **producerBehaviorRef** | **BehaviorRef** | **当producerType=BEHAVIOR时，生产该事件的行为引用** |
| **producerRuleRef** | **RuleRef** | **当producerType=RULE时，生产该事件的规则引用** |
| producerEntityRef | EntityRef | 生产者所属的聚合根引用（用于可视化） |
| triggerCondition | String | 触发事件的条件表达式 |
| payload | PayloadField[] | 事件携带的数据字段列表 |
| **subscribers** | **Subscriber[]** | **订阅者列表（行为或规则）** |
| ordering | Enum | 事件顺序语义：AT_LEAST_ONCE / EXACTLY_ONCE / BEST_EFFORT |
| version | String | 事件版本，支持事件schema的演进 |

### 第五章  ME 事件模型 / 5.4  模型元素规范 / 5.4.2  订阅者（Subscriber）（源 L1189）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| **subscriberType** | **Enum** | **订阅者类型：BEHAVIOR（行为）/ RULE（规则）** |
| **subscriberBehaviorRef** | **BehaviorRef** | **当subscriberType=BEHAVIOR时，订阅该事件的行为引用** |
| **subscriberRuleRef** | **RuleRef** | **当subscriberType=RULE时，订阅该事件的规则引用** |
| subscriberEntityRef | EntityRef | 订阅者所属的聚合根引用（仅行为订阅者有效） |
| priority | Integer | 订阅优先级，数字越小优先级越高（可选） |
| filterCondition | String | 订阅过滤条件，满足条件才触发（可选） |

### 第五章  ME 事件模型 / 5.4  模型元素规范 / 5.4.3  事件载荷字段（PayloadField）（源 L1200）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| name | String | 字段名称 |
| type | DataType | 字段类型：String / Integer / Decimal / Date / DateTime / Boolean / Object |
| required | Boolean | 是否必填 |
| description | String | 字段业务含义 |
| sourceField | String | 来源字段路径，如 "order.orderId" |

### 第五章  ME 事件模型 / 5.5  事件顺序语义说明（源 L1212）

| 顺序语义 | 说明 | 适用场景 |
| --- | --- | --- |
| AT_LEAST_ONCE | 保证事件至少被投递一次，可能重复投递。订阅者需要实现幂等性。 | 大多数业务事件的默认选择，平衡可靠性和性能 |
| EXACTLY_ONCE | 保证事件恰好被投递一次，无重复。需要分布式事务或幂等键支持。 | 金融交易、库存扣减等对精确性要求极高的场景 |
| BEST_EFFORT | 尽力投递，不保证一定送达。性能最优，但可能丢失。 | 日志记录、统计分析等允许少量丢失的场景 |

### ME 事件模型中的订阅关系 / 5.10  事件模型与其他模型的关系（源 L1490）

| 关系 | 说明 |
| --- | --- |
| ME → M2 | 事件引用行为模型中的生产者行为和订阅者行为 |
| M2 → ME | 行为模型中的 `producedEvents` 字段引用事件模型中的事件ID |
| M4 → ME | 场景模型通过事件链编排业务流程，引用事件模型中的事件 |
| M6 → ME | 异常补偿模型中，事件失败可能触发补偿流程 |

### 第六章  M4 场景模型 / 5.1  双层场景体系（源 L1505）

| 层次 | 说明 |
| --- | --- |
| 业务流程（Business Process） | 跨多个业务用例的大粒度流程，描述完整的业务价值链，如"订单履约流程"。由多个业务用例串联或并联组成。 |
| 业务用例（Business Use Case） | 单一业务场景，对应一次完整的用户意图达成，如"客户下单"。由对象行为调用序列和事件链组成。 |

### 第六章  M4 场景模型 / 5.2  事件链编排语义（源 L1516）

| 编排语义 | 说明 |
| --- | --- |
| 顺序（Sequence） | A行为完成后执行B行为 |
| 并行（Parallel / AND-Split） | 同时触发多个行为，全部完成后继续 |
| 聚合等待（AND-Join） | 等待多个事件全部到达后触发下一步 |
| 选择分支（XOR-Split） | 根据条件选择一个分支执行 |
| 事件等待（Event-Based Gateway） | 等待特定事件到来再继续 |
| 超时处理（Timer Event） | 等待超时后触发补偿或替代路径 |

### 第六章  M4 场景模型 / 5.3  模型元素规范 / 5.3.1  业务用例（UseCase）（源 L1531）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String | 用例唯一标识 |
| name | String | 用例名称（动宾短语，如"客户确认支付"） |
| actors | ActorRef[] | 参与的主体（引用M5） |
| primaryFlow | FlowStep[] | 主成功路径步骤列表 |
| alternativeFlows | AltFlow[] | 替代路径（条件分支） |
| exceptionFlows | ExcFlow[] | 异常路径（引用M6） |
| preconditions | String[] | 用例启动前提条件 |
| postconditions | String[] | 用例成功完成后的系统状态 |
| qualityAnnotation | QoSRef | 端到端质量要求（引用M7） |

### 第六章  M4 场景模型 / 5.3  模型元素规范 / 5.3.2  流程步骤（FlowStep）（源 L1545）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| stepId | String | 步骤标识 |
| stepType | Enum | BEHAVIOR_CALL（行为调用）/ EVENT_EMIT（事件发布）/ EVENT_WAIT（事件等待）/ GATEWAY（网关）/ EXTERNAL_CALL（外部调用） |
| behaviorRef | BehaviorRef | 当stepType=BEHAVIOR_CALL时的行为引用 |
| gatewayType | Enum | 当stepType=GATEWAY时：AND_SPLIT / AND_JOIN / XOR_SPLIT / EVENT_GATEWAY |
| condition | String | XOR分支条件表达式 |
| timeout | Duration | 步骤超时时间，超时后触发compensationRef |
| nextSteps | StepRef[] | 后继步骤（支持多个，用于并行和分支） |

### 第六章  M4 场景模型 / 5.3  模型元素规范 / 5.3.3  业务流程（Business Process）（源 L1557）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| id | String | 流程唯一标识 |
| name | String | 流程名称 |
| useCases | UseCaseRef[] | 组成该流程的用例列表 |
| orchestration | FlowStep[] | 用例间的编排步骤（同FlowStep规范） |
| sagaBoundary | SagaRef | 该流程对应的Saga边界（引用M6） |

### 第七章  M5 主体模型 / 6.2  模型层次（源 L1657）

| 层次 | 说明 |
| --- | --- |
| 参与者（Actor） | 与系统交互的主体，分为：人类用户（Human）、系统账户（System）、外部系统（External） |
| 角色（Role） | 权限的集合单元，一个参与者可拥有多个角色，角色支持继承 |
| 权限（Permission） | 对特定对象或行为的操作授权，粒度到行为级别 |
| 权限组（PermissionGroup） | 权限的分组管理，便于批量授予 |
| 外部实体（ExternalEntity） | 外部系统的边界定义，包括接口契约、协议、数据契约 |

### 第七章  M5 主体模型 / 6.3  模型元素规范 / 6.3.1  参与者（Actor）（源 L1671）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| actorId | String | 主体唯一标识 |
| actorType | Enum | HUMAN / SYSTEM / EXTERNAL |
| roles | RoleRef[] | 拥有的角色列表 |
| attributes | Map | 主体属性（用于ABAC条件评估，如 department, level） |
| externalContract | Contract | 当actorType=EXTERNAL时的接口契约定义 |
| └─ protocol | Enum | 接口协议：REST / SOAP / MQ / gRPC / SFTP |
| └─ dataFormat | Enum | 数据格式：JSON / XML / CSV / Binary |
| └─ authMethod | Enum | 认证方式：API_KEY / OAuth2 / mTLS / NONE |
| └─ timeoutMs | Integer | 调用超时限制（毫秒） |
| └─ retryPolicy | RetryRef | 重试策略引用（引用M6） |

### 第七章  M5 主体模型 / 6.3  模型元素规范 / 6.3.2  角色（Role）（源 L1686）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| roleId | String | 角色唯一标识 |
| name | String | 角色名称 |
| inheritsFrom | RoleRef[] | 继承的父角色（支持多继承） |
| permissions | PermissionRef[] | 直接授予的权限列表 |
| permissionGroups | GroupRef[] | 授予的权限组 |

### 第七章  M5 主体模型 / 6.3  模型元素规范 / 6.3.3  权限（Permission）（源 L1696）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| permissionId | String | 权限标识，建议格式：PERM-{Domain}-{Action} |
| targetType | Enum | 授权目标类型：BEHAVIOR（行为）/ ENTITY（实体数据） |
| targetRef | Ref | 授权目标引用 |
| dataScope | Enum | 数据范围：ALL / OWN / DEPT / CUSTOM |
| abacCondition | String | ABAC条件表达式，如 `actor.dept == resource.dept` |

### 第八章  M6 异常补偿模型 / 7.2  异常分类体系（源 L1771）

| 异常类型 | 处理策略 |
| --- | --- |
| 业务异常（BusinessException） | 违反业务规则导致的可预期失败，如库存不足、余额不足。处理策略：直接终止并返回业务错误，通常不需要补偿。 |
| 技术异常（TechnicalException） | 系统层面的临时故障，如网络超时、数据库不可用。处理策略：重试 + 幂等保护。 |
| 业务冲突（ConflictException） | 并发操作导致的业务状态冲突，如超卖。处理策略：乐观锁冲突检测 + 重试或拒绝。 |
| 补偿失败（CompensationFailure） | 补偿操作本身失败，需人工介入。处理策略：触发人工处理流程 + 告警。 |

### 第八章  M6 异常补偿模型 / 7.3  Saga 协调模型（源 L1784）

| 概念 | 说明 |
| --- | --- |
| Saga定义 | 一组需要保持最终一致性的行为序列，每个步骤都有对应的补偿步骤 |
| 编排模式（Orchestration） | 由集中的Saga协调器（场景模型中定义）控制执行顺序和补偿触发 |
| 补偿顺序 | 逆序执行补偿，即最后执行的步骤最先补偿（LIFO） |
| 幂等性要求 | 所有补偿行为必须声明幂等性，支持多次安全执行 |

### 第八章  M6 异常补偿模型 / 7.4  模型元素规范（源 L1795）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| compensationId | String | 补偿定义唯一标识 |
| targetBehavior | BehaviorRef | 被补偿的目标行为 |
| compensationBehavior | BehaviorRef | 执行补偿的行为引用（也在M2中定义） |
| exceptionTypes | Enum[] | 触发此补偿的异常类型列表 |
| retryPolicy.maxRetries | Integer | 最大重试次数（用于TechnicalException） |
| retryPolicy.backoffType | Enum | 退避策略：FIXED / EXPONENTIAL / JITTER |
| retryPolicy.initialDelayMs | Integer | 初始重试延迟（毫秒） |
| fallback | Enum | 重试耗尽后的兜底策略：MANUAL_PROCESS / DEAD_LETTER / REJECT |
| idempotencyKey | String | 幂等键构成字段表达式，确保补偿操作安全重复执行 |
| sagaRef | SagaRef | 所属Saga范围引用 |

### 第九章  M7 质量约束模型 / 8.2  质量维度框架（源 L1871）

| 质量维度 | 关键指标 |
| --- | --- |
| 性能（Performance） | 响应时间SLA、吞吐量要求、最大并发数 |
| 可靠性（Reliability） | 可用性目标（SLA %）、故障恢复时间（RTO/RPO） |
| 一致性（Consistency） | 数据一致性级别：强一致 / 最终一致 / 读自写一致 |
| 并发安全（Concurrency） | 并发冲突处理策略：乐观锁 / 悲观锁 / 无锁队列 |
| 可审计（Auditability） | 是否需要操作日志、变更历史追踪 |
| 幂等性（Idempotency） | 接口是否需要幂等保护及幂等键设计 |

### 第九章  M7 质量约束模型 / 8.3  模型元素规范（QoS Annotation）（源 L1884）

| 属性名 | 类型 | 说明 |
| --- | --- | --- |
| qaId | String | 质量约束标注唯一标识 |
| appliesTo | Ref[] | 标注目标：行为引用或场景用例引用 |
| performance.maxResponseMs | Integer | 最大响应时间（毫秒） |
| performance.targetTps | Integer | 目标吞吐量（每秒事务数） |
| performance.maxConcurrency | Integer | 最大并发执行数 |
| reliability.availabilityTarget | String | 可用性目标，如 "99.9%" |
| reliability.rtoMinutes | Integer | 恢复时间目标（分钟） |
| reliability.rpoMinutes | Integer | 恢复点目标（分钟） |
| consistency.level | Enum | STRONG / EVENTUAL / READ_YOUR_WRITES |
| concurrency.strategy | Enum | OPTIMISTIC_LOCK / PESSIMISTIC_LOCK / QUEUE_SERIALIZE |
| auditRequired | Boolean | 是否需要操作审计日志 |
| idempotencyRequired | Boolean | 是否需要幂等性保护 |

### 第十章  传统需求覆盖度分析 / 10.1  与传统需求工程的映射（源 L1948）

| 传统需求维度 | 本框架覆盖 | 承载模型 |
| --- | --- | --- |
| 数据需求 / 概念模型 | ✅ 完整覆盖 | M1 对象模型 |
| 功能需求（细粒度） | ✅ 完整覆盖 | M2 行为模型 |
| 业务规则 | ✅ 完整覆盖 | M3 规则模型 |
| 事件 / 消息需求 | ✅ 完整覆盖 | ME 事件模型 |
| 业务流程 / 用例 | ✅ 完整覆盖 | M4 场景模型 |
| 访问控制 / 权限 | ✅ 完整覆盖 | M5 主体模型 |
| 异常处理 / 补偿 | ✅ 完整覆盖 | M6 异常补偿模型 |
| 非功能性需求（NFR） | ✅ 完整覆盖 | M7 质量约束模型 |
| 外部系统集成 | ✅ 完整覆盖 | M5 ExternalEntity + M2 EXTERNAL_CALL |
| 事件驱动流程 | ✅ 完整覆盖 | ME 事件模型 + M4 事件链编排 |
| 参照完整性约束 | ✅ 完整覆盖 | M1 ReferentialConstraint |
| 并发冲突处理 | ✅ 完整覆盖 | M6 ConflictException + M7 并发策略 |
| 异步处理需求 | ✅ 完整覆盖 | ME 事件模型（事件订阅机制） |
| 消息顺序保证 | ✅ 完整覆盖 | ME 事件模型（ordering字段） |
| UI交互（明确排除） | ⭕ 框架外 | 不在本方案范围内 |

### 第十一章  实施指南与最佳实践 / 11.1  建模顺序推荐（源 L1999）

| 阶段 | 建模对象 | 说明 |
| --- | --- | --- |
| ① | M1 对象模型 | 从业务词汇表开始，识别核心实体、属性和关联，先不考虑行为 |
| ② | M5 主体模型（Actor部分） | 识别系统参与者和角色，此时只定义角色，权限后续补充 |
| ③ | M3 规则模型 | 梳理独立于具体行为的业务规则，可以和业务专家协作完成 |
| ④ | M2 行为模型 | 为每个对象定义行为，引用规则，定义产生的事件ID引用 |
| ⑤ | ME 事件模型 | 定义事件的完整信息，包括生产者、订阅者、载荷，构建事件链 |
| ⑥ | M5 主体模型（权限部分） | 为行为绑定权限，定义外部实体接口契约 |
| ⑦ | M6 异常补偿模型 | 为关键行为定义补偿策略，识别Saga边界 |
| ⑧ | M4 场景模型 | 组装业务用例和流程，包含正常路径和异常分支，引用事件链 |
| ⑨ | M7 质量约束模型 | 为关键行为和场景标注NFR，与架构团队对齐 |

### 第十一章  实施指南与最佳实践 / 11.4  工具链建议（源 L2104）

| 工具场景 | 建议方案 |
| --- | --- |
| 模型编辑 | VS Code + YAML插件 + 自定义JSON Schema校验，保证模型文件的结构合规性 |
| 可视化 | 将YAML解析后生成PlantUML或Mermaid图表，可集成到CI/CD流水线自动生成文档。特别是事件链的可视化，可以清晰展示事件驱动流程 |
| 一致性检查 | 编写校验脚本：检查行为模型中的entityRef是否都存在于对象模型中；检查事件模型中的producerBehaviorRef和subscriberBehaviorRefs是否都存在于行为模型中 |
| 代码生成 | 基于模型元文件生成：实体类骨架、接口签名、事件常量、事件载荷DTO类、权限枚举等 |
| 变更影响分析 | 当M1实体变更时，自动分析影响的M2行为、M3规则、ME事件、M4场景；当事件载荷变更时，分析影响的所有订阅者 |
| 模型验证CI | 每次PR合并前运行模型一致性检查，防止引用悬空（dangling reference）；特别检查事件链的完整性 |
| 事件链追踪 | 开发工具支持从任意行为追踪其产生的事件链路，以及从任意事件追踪其生产者和所有订阅者 |

### 第十一章  实施指南与最佳实践 / 11.5  与实现层的映射建议（源 L2120）

| 本体模型元素 | 实现层对应 |
| --- | --- |
| M1 聚合根 | DDD Aggregate Root / JPA Entity（主表） / Domain Model |
| M1 子实体 | JPA Entity（从表，外键关联） / Embedded Entity |
| M1 值对象 | Value Object / Embeddable / JSON字段 |
| M1 聚合不变性 | Domain Service / Aggregate Method / Validation Logic |
| M1 聚合间关联 | 外键字段（存储目标聚合根ID） / Repository查询 |
| M2 行为（COMMAND） | Application Service Method / Use Case Handler / Aggregate Method |
| M2 行为（QUERY） | Query Service / Repository Query Method / CQRS Query Handler |
| M2 行为（EVENT_HANDLER） | Event Listener / Message Consumer |
| ME 事件 | Domain Event Class / Message Topic / Event Schema |
| ME 事件载荷 | Event DTO / Message Payload Class |
| ME 生产者行为 | Event Publisher / Message Producer |
| ME 订阅者行为 | Event Subscriber / Message Consumer / Event Handler |
| ME 事件链 | Event-Driven Architecture / Message Queue / Event Bus |
| M3 规则 | Domain Service / Policy Object / Rule Engine Rule |
| M4 场景（流程） | Saga Orchestrator / Process Manager / Workflow Engine |
| M5 主体模型 | Spring Security / Casbin / OPA Policy |
| M6 异常补偿 | Saga Compensating Transaction / Dead Letter Queue |
| M7 质量标注 | SLA监控指标 / 限流配置 / 锁策略配置 |

### 附录  术语对照表（源 L2161）

| 术语 | 定义 |
| --- | --- |
| 本体（Ontology） | 对某个领域中概念及其关系的形式化表达，借鉴自知识工程和OWL规范 |
| 聚合（Aggregate） | DDD中的核心概念，是业务完整性的边界，由聚合根、子实体和值对象组成 |
| 聚合根（Aggregate Root） | 聚合的唯一入口，对外暴露的访问点，负责维护聚合内的业务不变性 |
| 子实体（Entity） | 聚合内部有标识的对象，依赖聚合根生命周期，不能独立存在 |
| 值对象（Value Object） | 无标识的不可变对象，通过属性值判断相等性，描述聚合的某个特征 |
| 聚合不变性（Invariant） | 聚合内必须始终满足的业务规则，由聚合根负责维护 |
| 原子行为（Atomic Behavior） | 不可再分的最小行为单元，只操作单一对象，产生确定性副作用 |
| 事件（Event） | 业务状态变更的通知消息，由生产者行为触发，被订阅者行为消费 |
| 事件链（Event Chain） | 由行为产生事件、事件触发新行为形成的异步处理链路 |
| 生产者（Producer） | 触发事件的行为，每个事件有且仅有一个生产者 |
| 订阅者（Subscriber） | 消费事件的行为，一个事件可以有多个订阅者 |
| 事件载荷（Event Payload） | 事件携带的业务数据字段，供订阅者使用 |
| 事件顺序语义（Event Ordering） | 事件投递的保证级别：至少一次、恰好一次、尽力而为 |
| EDA（Event-Driven Architecture） | 事件驱动架构，通过消息事件实现组件间的松耦合 |
| Saga模式 | 分布式事务的补偿模式，将长事务分解为一系列本地事务，每步有对应补偿 |
| RBAC | 基于角色的访问控制（Role-Based Access Control） |
| ABAC | 基于属性的访问控制（Attribute-Based Access Control），比RBAC更细粒度 |
| NFR（Non-Functional Requirement） | 非功能性需求，包括性能、可靠性、安全性、可维护性等 |
| QoS Annotation | 质量服务标注，将NFR以标注形式绑定到功能元素上 |
| 幂等性（Idempotency） | 操作执行一次与执行多次产生相同结果的特性，分布式系统的关键要求 |
| 幂等键（Idempotency Key） | 用于保证操作幂等性的唯一标识，通常由业务字段组合而成 |
| RTO（Recovery Time Objective） | 恢复时间目标，系统故障后允许的最长恢复时间 |
| RPO（Recovery Point Objective） | 恢复点目标，系统故障后允许的最大数据丢失时间窗口 |
| AND-Join | 流程编排中等待多个并行分支全部完成的聚合节点 |
| XOR-Split | 流程编排中根据条件选择唯一一个分支执行的网关节点 |
| Dead Letter | 无法处理的消息被放入死信队列，等待人工干预或后续处理 |
| LIFO | 后进先出（Last In First Out），Saga补偿的默认执行顺序 |
| Dangling Reference | 悬空引用，模型中引用了不存在的目标，需通过CI校验防止 |
| OWL | 网络本体语言（Web Ontology Language），W3C标准的语义本体描述语言 |
| 消息中间件（Message Broker） | 实现事件传递的基础设施，如Kafka、RabbitMQ、Pulsar |
| 事件总线（Event Bus） | 应用内的事件分发机制，支持发布-订阅模式 |
| 事件溯源（Event Sourcing） | 将所有状态变更存储为事件序列，而非仅存储当前状态 |
| 数据冗余（Data Redundancy） | 在聚合内复制其他聚合的关键信息，避免跨聚合查询 |
| 最终一致性（Eventual Consistency） | 分布式系统中，数据在一段时间后达到一致状态 |
| 事务边界（Transaction Boundary） | 一个事务的范围，在DDD中通常是一个聚合根 |
