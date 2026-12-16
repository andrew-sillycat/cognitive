# 本体管理

从顶部应用菜单选择「本体管理」，进入 `#/cognitive/ontology/design`。同一租户的建模人员共享当前生效模型的一份草稿。服务按租户与模型内容摘要在 `ontology_design_draft` 中保存最新状态。切换模型基线会切换对应草稿。修订号用来检测并发冲突，不提供历史版本恢复。

## 操作边界

- 可新增、查看、修改和删除对象类型、属性及普通关系。标识创建后固定，主键禁止删除或更改类型和必填设置。多态或重名关系需在完整模型包中编辑。
- 「结构体」展示自定义和平台内置的复合类型。自定义类型至少声明一个字段，可通过 `struct` 或 `struct[]` 和 `struct_ref` 在属性或其他结构体中复用。内置类型只读。被引用的自定义类型保留已有字段及约束，只允许新增可选字段、修改名称和说明。服务拒绝循环引用。场景视图读取生效模型，草稿修改不会直接更新视图。
- 保存前检查引用和模型错误。删除被引用的对象前需先处理依赖。草稿保存、重置和导出不会直接更改生效本体；在线发布走独立的预检（`GET /precheck`）与发布权限边界（`POST /publish`，需 `ontology:publish` / `factory:publish` 或管理员角色），全量门禁通过后原子替换运行时快照并自动延续字段兼容的场景视图。重置会丢弃当前租户在该基线上的全部草稿修改。
- [全局助手](../../aip/copilot/README.md) 可以通过 `draft_entity` 或 `draft_relation` 在服务端读取已保存的定义。未保存的表单内容不会传给助手。会话归个人所有。

## 服务端接口

根路径为 `/api/cognitive/ontology-design`。身份来自服务端认证上下文。OIDC 读取需要 `factory:read`，写入、重置和导出还需要 `factory:write`，兼容 `ontology:read` 和 `ontology:write`。受信任请求头模式由上游负责鉴权和身份头清理。

| 方法与相对路径 | 用途 |
| --- | --- |
| `GET` 根路径 | 获取草稿、变更标记、对象反向引用 `usages`、`can_write`、`can_publish`、`base` 和 `revision` |
| `GET /precheck?base=…&revision=…` | 执行发布前预检，返回变更差异、四项安全与契约门禁、场景视图字段兼容性试算及未扫描外部边界 |
| `POST /publish` | 校验通过且具备发布权限时，原子激活新版本本体并延续当前组织内字段兼容的场景视图 |
| `POST /entities`、`/entities/{owner}/properties`、`/relations`、`/structs` | 新增定义。结构体用 `fields` 传完整字段数组，每项包含 `key`、`type` 及可选的 `struct_ref`、`required`、`description` |
| `POST /graph-templates` | 新增分析模板，提交 `key`、`label` 和完整的 `graph_template` 定义 |
| `PATCH` 或 `DELETE` 上述路径追加 `/{key}` | 修改或删除对应定义 |
| `POST /reset` | 整份草稿恢复到当前生效模型，递增修订号 |
| `GET /export?base=…&revision=…` | 下载当前修订对应的完整 `ontology.yaml` |

写请求用 JSON，含最近一次响应的 `base` 和整数 `revision`，删除和重置也需要这两个字段。编辑时提交完整的可编辑字段，见 [客户端契约](../../web/src/fde/api/ontologyDesign.api.ts)。写入成功后用服务端返回的完整草稿更新页面。遇到 `409` 应重新读取并核对修改，避免自动覆盖他人工作。`422` 会说明违反了哪项约束。

### 关联分析模板

在「关联分析 → 模板 → 管理模板」中编辑模型包的 `graph_reasoning.presets`。例如打开「互保闭环」，点击「股权与实控循环 · 另建模板」，填写标识，选择「更多分析」，试运行后保存草稿。「预检并发布」会同时发布本体共享草稿的其他改动。在线发布切换运行时快照，不回写启动文件。如需重启后保留配置，发布前先导出 YAML，更新部署使用的模型包。

- 分析模板指定算法、关系、适用对象、参数和结果文案。现有算法包括加权溯源、有向环检测和冲击传导。用 `locked_parameters` 固定层级、穿透阈值或环检测关系，服务端会拒绝覆盖固定参数的请求。
- `presentation.placements` 指定入口，`presentation.order` 越小越靠前。工具栏最多显示两个分析模板，其他模板折叠到「更多分析」。对象菜单和详情按对象类型显示。子图模板保存展开方式，可以绑定一个分析模板并在套用后仅分析该子图。冲击传导可放在情景推演区或「更多分析」。
- `POST /api/cognitive/graph-reasoning/preview` 接收 `template` 和可选的 `targetId`。试运行使用当前生效模型中有权读取的数据，要求具备写权限，不修改当前画布和生效模板。仅在草稿中新增的对象和关系需要先发布才能用于试运行。
- 已发布的模板保留标识，可下架再上架。下架发布后，查询接口拒绝执行该模板，已绑定的子图仍可展开。尚未发布的新模板可直接删除。

### 关系类型定义

草稿返回 `relation_contract: true` 时，新建和更新关系都要有关系标识 `key`、名称 `label`、起点 `source`、终点 `target`、数量关系 `cardinality`、方向 `direction`、正向名称 `forward_label` 和反向名称 `reverse_label`。更新时以路径中的标识为准。数量关系可用 `1:1`、`1:N`、`N:1`、`M:N`，兼容 `N:M`、`1:M`、`M:1` 及英文别名。方向可用 `directed`、`undirected`，也兼容 `bidirectional`。

旧客户端更新时如果省略方向、正向名称或反向名称，服务会保留已有值。传空字符串、空白或 `null` 会返回 `422`。结构锁定的关系可修改名称，不能更改方向。读取旧草稿时缺项保持为空，保存该关系和导出整个草稿前需要补齐。多态、重名关系或涉及结构锁的修复需在完整模型包中完成。

#### 检查旧关系定义

打开「本体管理 → 关系类型」（`#/cognitive/ontology/design?category=relation`）。数量关系按起点到终点读取。例如「人员 → 企业」选择 `N:1`，表示一人最多关联一家企业，一家企业可关联多人。若记录跨期任职，同一人可能先后在多家企业任职，需结合时间范围判断是否采用 `M:N`。不能按起点允许多少种对象或样本里碰巧有几条记录代填。

1. 旧草稿可按「待补数量关系」和「待补定义」定位缺项。可编辑关系在向导补齐。多态关系需修改源模型，用接口或联合类型表达多个合法端点。同一模型中关系标识必须唯一。
2. 单文件模型可将完整 YAML 或 JSON 提交至 `POST /api/cognitive/model/validate` 做只读检查。解析成功会返回 HTTP 200，仍需检查结果中的 `ok`、`errors` 和 `issues`。例如 `relation.cardinality_missing` 表示缺少数量关系，`location` 指出具体关系。多文件模型包按原有加载流程校验。
3. 不完整的定义无法导出、安装或激活。校验失败保留当前生效版本。旧数据库迁移不会自动补业务名称，使用补齐的模型重新同步后，关系定义表会更新数量关系、方向和双向名称。

定义检查只核对模型。已有实例是否违反数量约束，需要另行核对数据。[样例评审](../../docs/ux/spec/2026-12-13-relation-cardinality-review.md)记录了 12 条关系的取值依据和待确认事项。

### 对象类型创建向导

在「本体管理 → 新建对象」中，依次选择数据来源、定义一条记录代表的业务对象、映射属性并指定主键和标题，最后逐条预览。页内入口为 `#/cognitive/ontology/design?add=entity`。对象与结构体的区别在于是否需要独立标识和引用。厂房的当前出租状态可以做成结构体。要逐份跟踪租约时，应使用租约编号区分同一厂房的首期租约和续租协议。

- 载入[尽调示例模型](../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)后，可选「尽调样例」。尝试选择「押品权证号」作为主键，会因两份租约共用一张权证被拦截。改用「租约编号」并将「租约名称」作为标题即可分别查看两份租约。
- CSV 和 JSON 文件通过现有 `/api/cognitive/datasources/analyze-file` 接口送至当前服务器解析。界面最多检查前 100 行的主键空值和重复情况。保存仅提交定义和映射。全量唯一性需要在接入环节检查。
- 暂不绑定来源时，可手工添加属性、引用结构体。草稿保存不导入记录、不自动生成动作、不变更访问策略。当前场景视图仍读取生效模型。

流程参考 [Palantir 创建对象类型](https://www.palantir.com/docs/foundry/object-link-types/create-object-type) 中的数据来源、属性映射、主键与标题设置。Cognitive 使用独立的租户草稿保存机制。

草稿返回 `object_wizard: true` 时，可向 `POST /entities` 一次提交对象、属性、主键、展示标题及可选的来源映射。任一属性校验失败时，整个草稿修订保持不变。旧版只提交主键的请求仍可使用。

```json
{
  "base": "<当前模型摘要>",
  "revision": 0,
  "key": "Lease",
  "label": "租约",
  "data_source": "due_diligence_lease_register",
  "primary_key": "lease_id",
  "primary_display": "title",
  "properties": [
    { "key": "lease_id", "label": "租约编号", "type": "string", "required": true, "source_column": "合同编号" },
    { "key": "title", "label": "租约名称", "type": "text", "source_column": "合同名称" }
  ]
}
```

主键必须指向必填的 `string` 或 `int` 属性。展示标题用于识别一条记录，可选择 `string`、`text` 或 `int`，允许与主键一致。标题和来源映射引用的属性受删除与类型变更保护。结构体仅作为属性类型引用。

`data_source` 是逻辑名称。提供时主键必须映射源列，其余属性可手工补充。源列不可重复。省略数据集和所有 `source_column` 即可只建对象定义。服务保存 `bound_mappings`、`field_map` 与 `identity_map`，不连接数据集、不导入记录，也不校验源数据的主键唯一性。草稿仅回显单一来源的明确映射，绑定描述中的连接配置不回显。
