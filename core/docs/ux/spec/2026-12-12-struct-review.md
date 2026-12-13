# 企业注册资本 Money · Struct 首轮 UX 评审

2026-12-12 · 首轮设计记录

> **已由[第二轮交互评审](2026-12-13-struct-review.md)更新。** 首轮的待定接口、版本 17 示例和清空假设只作历史记录。以 `b09643ba` 为准，子字段金额预览已可联调，Money 不接受 null，租约只能通过显式空数组清空，实体版本按 `expected_seq` 复核。

**建议先做属性选择和就地展开。** 现有定义接口已提供所需字段。两列组装和完整值提交须等服务端契约验证通过。最重要的验收条件是，企业原币种为 USD，删掉来源币种后，页面保留原记录、标出缺口，既不借用 USD，也不发出清空请求。

依据[复合值修改方案 D1 至 D5](../../architecture/05-本体/11-Struct复合值修改方案-评审稿.md)，对照后台独立工作树的 `core/docs/interfaces/struct-money-review.md`（基线 `80d3f13d`）。下方两份预览响应与该稿一致，均为建议接口。本轮只评审同一来源、同一行、同一企业、同一业务时点的单个 Money。单位换算、多来源裁决、DateRange 和 Struct[] 后续另审。

## 1. 页面现状与改动位置

| 用户操作 | 已有能力 | 本轮建议 |
| --- | --- | --- |
| 建模人员给企业添加注册资本 | [属性编辑器](../../../web/src/fde/components/OntologyDesignEditor.vue#L35)支持选择 `struct` 和 `struct_ref`，已有结构体引用锁定。[对象属性表](../../../web/src/fde/views/OntologyDesignView.vue#L95)点击类型会切换到结构体详情 | 保留「查看定义」跳转，另加行内展开。选中 Money 后直接看字段和约束，保持企业、属性与当前输入不变 |
| 数据人员绑定来源列 | [对象创建向导](../../../web/src/fde/components/ObjectTypeWizard.vue#L85)只对手工添加的属性开放结构体。上传列各占一个属性行，[预览](../../../web/src/fde/components/ObjectTypeWizard.vue#L134)只能回显引用名称 | 在「属性与身份」选两列组成一个复合属性。已有企业从属性行进入同一映射面板，无须重新建企业 |
| 使用者查看和核对值 | [对象浏览器](../../../web/src/fde/views/ObjectExplorerView.vue#L172)按键值展示。[场景视图](../../../web/src/fde/views/SceneViewsView.vue#L248)按叶字段显示，金额格式化未结合币种 | 注册资本先显示完整金额，展开查看分值、币种和允许访问的来源。只有金额可见时只显示分值，不猜币种，不补读未授权字段 |
| 有权限的人员提交变更 | [旧提案表单](../../../web/src/fde/components/operational/OperationalModals.vue#L635)读入 JSON 并提交整组凭证，原[核验作业台入口已重定向](../../../web/src/router/index.ts#L24) | 在对象详情的受控变更操作中对照旧值和完整候选。沿用权限和审批规则，不恢复行业工作台，不让用户手写补丁 |

参考对象为 [Organization](../../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml#L115)，主键为 `credit_code`。该包的注册资本策略列出 M01、M04，[已有来源映射](../../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml#L163)只映射代码和名称。下文两列为联调样本，未配置进该包。页面按类型和字段契约渲染，不依赖材料编号或特定行业包。

## 2. 从定义到提交

### 第一步　在企业内展开属性

在「本体管理 → 对象 → 企业 → 新增属性」选择「结构体 → Money」。保存的是一条 `registered_capital` 属性，类型为 `struct`，引用为 `Money`。已有该属性时直接展开。主键、标题属性和结构体定义不变。

| 展开内容 | 类型 | 提供注册资本时的要求 | 预览来源 |
| --- | --- | --- | --- |
| 币种 `currency` | string | 必填，使用币种代码 | REG_CAP_CUR |
| 金额（分）`amount_fen` | money_fen | 必填，64 位有符号整数 | REG_CAP_FEN |
| 证面原文 `raw_text` | string | 可选 | 本次未提供 |

**注册资本本身可以选填，填了就必须同时有币种和金额。** 「必填」复选框只控制宿主属性。子字段要求由[内置 Money 定义](../../../ontology/schema/verification_metamodel.go#L177)决定。展开按钮可用键盘操作，并报告展开状态。查看定义时可看引用位置，内置类型不提供编辑和删除。

现有 `GET /api/cognitive/ontology-design` 返回对象属性的 `type`、`struct_ref`、`required`。按 `struct_ref` 匹配同一响应的 `structs[].key`，从 [fields、builtin 和 references](../../../foundry/ontologydesign/structs.go#L76)读取字段、只读标志和直接引用。按字段键匹配，不依赖数组顺序，也不用[运行概览的字段名列表](../../../platform/transport/handlers_operational.go#L414)猜测必填性。找不到定义时显示「无法解析 Money，请刷新本体」，禁用该属性的映射与提交。

[保存定义](../../../web/src/fde/api/ontologyDesign.api.ts#L116)沿用草稿的 `base` 和 `revision`。保存不导入记录。缺少来源数据不妨碍单独保存合法的类型定义。生效模型及写入许可未确认前，样本预览不能直接产生业务提案。

### 第二步　选择源行，预览一份完整候选

映射面板左侧固定来源、企业标识和源行，中间逐项绑定，右侧显示组装结果。勾选「组成注册资本」后，两个源列归到同一属性下，不额外生成两条顶层属性。允许撤销分组并保留输入。映射目标分别为 `registered_capital.currency` 与 `registered_capital.amount_fen`。点号只用于映射、读取和报错定位。

同一行的 `REG_CAP_CUR` 为 `CNY`，`REG_CAP_FEN` 为 `5000000000`。后台建议的成功预览为

```json
{"property":"registered_capital","value":{"currency":"CNY","amount_fen":"5000000000"},"errors":[]}
```

右侧显示「人民币 5000 万元」，展开可核对 `CNY` 与 `5000000000 分`。源列单位已经是分，展示换算不改变原始整数。对照区独立显示旧值 USD 和旧原文，提示「本次未提供证面原文，替换后将移除旧原文」。预览合格只允许进入核对，不能代替证据审查。

### 第三步　缺币种时停在源行

保持金额不变，清空同一行的 `REG_CAP_CUR`。后台建议的失败预览为

```json
{"property":"registered_capital","value":null,"errors":[{"code":"STRUCT_REQUIRED","path":"registered_capital.currency","message":"缺少币种，请补充来源。"}]}
```

1. 源行、映射和金额保留。自动展开注册资本，把焦点移到币种来源控件，行内显示「缺少币种，请补充来源。」错误摘要可返回该控件。没有对应控件的错误留在属性行并阻止提交。
2. 源行、映射、对象、模型或版本一变，立即撤销旧候选的提交资格。只接受对应当前输入的最新响应。加载中、超时、错误非空、值为空或结果不完整时均禁用提交，回车也不能触发写入。修正后重新预览。
3. **预览中的 `value: null` 只表示没有候选。** 不生成 `patch_props`，不沿用上次成功结果，不从原值、其他行或默认设置补币种。保留已生效 USD、原证据及企业版本。此处仅提供「返回映射」「重新预览」，首轮不提供主动清空。

### 第四步　核对后提交完整值

页面并排展示当前企业版本、旧值、本次候选、将移除的可选项和本次证据。金额和币种必须由同一次观测支持。按权限查看来源定位，不能自动勾选回读一致。只有目标、权限、版本、证据和完整候选都有效时，才允许用户确认「提交变更提案」。

| 用户意图 | 提案内容与结果 |
| --- | --- |
| 不修改注册资本 | 增量中省略 `registered_capital`，保留原值。若没有其他变化，不创建空提案 |
| 替换注册资本 | `patch_props` 中只放一个顶层 `registered_capital`，内部同时带 `currency` 和 `amount_fen`。只编辑一项也需重新核对整值，省略的旧 `raw_text` 不继承 |
| 预览失败 | 不调用提交接口。禁止发送空对象、单个子字段、点号键或 `registered_capital: null` |
| 主动清空 | 架构稿拟用显式 null 表达，须另有可选性、权限、确认和审计。与预览失败分开处理，本轮不启用 |

创建提案只显示「待审阅」。收到写入回执后按企业标识核对版本和值，区分「已提交」「已生效」「回读待确认」。若企业已从版本 17 变为 18，提示「企业资料已更新，请重新核对」，保留来源，禁止替换版本号自动重试。

## 3. 后端缺口与联调决定

| 待确认项 | 已核实的限制 | 建议接口或放行条件 |
| --- | --- | --- |
| 多列映射 | [设计服务](../../../foundry/ontologydesign/object.go#L44)投影单一来源列，[模型检查](../../../ontology/modelcheck/entity_checks.go#L147)查顶层属性，[管道映射](../../../foundry/pipeline/operators_std.go#L35)直接写目标键 | 复用 `SourceMappingDef.FieldMap`，补子路径解析、存取与回显，按同一行组成嵌套对象。拒绝未知路径、重复目标和父子同时绑定 |
| 只读预览 | [文件分析](../../../foundry/datasupply/data_supply_import.go#L18)提供列和样本。[已有映射预览](../../../foundry/factingestion/ingest_service.go#L462)返回[命中、待审和冲突](../../../foundry/factingestion/ingest_task.go#L71)，没有上述 Money 结果 | 后台决定复用路由或新增接口。明确输入所属模型、对象、属性、源行和映射，返回 `property/value/errors`，不修改草稿或事实。首轮两份响应未上线 |
| 精度与校验 | [JSON 样本解析](../../../foundry/datasupply/data_supply_import.go#L264)和[提案解码](../../../platform/transport/handlers_operational.go#L505)存在通用数字转换风险。[网关](../../../foundry/gateway/object_gateway.go#L504)检查顶层必填和名称，[应用提案](../../../foundry/gateway/proposal_applier.go#L78)按顶层覆盖 | 预览分值用十进制整数字符串，浏览器不经浮点数。正式写入和回读编码待定，不能直接透传预览值。服务端在覆盖前独立校验完整 Money，缺币种返回相同错误路径，拒绝未知字段、非整数、指数和溢出 |
| 版本、证据与回执 | [提案](../../../ontology/operational/types.go#L206)已有 `patch_props`、提案级 `source_anchors` 和应用结果。[实例详情](../../../foundry/instances/types.go#L47)未给出宿主序号。[网关更新](../../../foundry/gateway/object_gateway.go#L324)先比内容、再更新并记录来源 | `expected_seq`、`property_anchor_indices` 是建议字段。补带版本回读、按租户和企业版本原子写入、属性证据快照与提交回执。相同提案可查原回执。不能以草稿修订或视图修订代替企业版本 |

## 4. 联合验收步骤

使用隔离样本，企业初始版本为 17，旧值含 USD、合法分值和旧原文。每项恢复初始状态。记录浏览器网络请求、服务响应、企业版本和值。下表是待实现的验收标准。

| 编号 | 操作 | 通过条件 |
| --- | --- | --- |
| 01 定义 | 选择 Money，收起再展开，保存并刷新草稿 | 只有一个注册资本属性，两个必填子字段、一个可选子字段，内置只读。企业仍为 17 |
| 02 成功 | 绑定同一行两列，预览后确认提交，按授权完成审批并回读 | 预览零写入。提交一次完整候选，旧 USD 和旧原文未混入。成功回读 CNY、5000000000 分、版本 18 和对应证据 |
| 03 缺币种 | 先成功预览，再删币种，模拟旧成功响应晚到，尝试点击和回车 | 定位币种控件，源行和金额可见。提案、更新、清空请求均为 0，原值及版本 17 不变。补回币种重新预览后才可继续 |
| 04 绕过预览 | 服务端测试直接提交只有金额的对象，再试点号键和空对象 | 全部拒绝。缺币种定位到 `registered_capital.currency`。无已接受提案、成功事件或事实变更 |
| 05 精度 | 以 `9007199254740993` 分跑源文件解析、预览、提交、存储和回读，再试 0、浮点、指数和越界整数 | 大整数逐位相等，0 不当作缺失。非法表示和溢出被拒绝 |
| 06 并发 | 两人基于 17 提交，先审批其中一份，再审批另一份并重放第一份 | 只有一次成功更新。另一份重新审阅。重放返回同一回执，版本仍为 18 |

**评审出口**　先对照 02、03、04 确认成功、缺币种和服务端独立拒绝三种行为，再确定实现排期。现有草稿测试只覆盖定义和向导，不能据此宣布业务写入通过。
