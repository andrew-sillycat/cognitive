# 企业金额属性的写入与预览

适用于实体上直接声明的 `type: struct`、`struct_ref: Money` 属性。示例采用[标准本体](../../testing/reference-ontology/ontology.yaml)中的注册资本。

## 写入

创建、完整快照更新和提案使用相同的金额值。下例是提案中 `patch_props` 的内容，省略其他提案字段。

```json
{"registered_capital":{"currency":"CNY","amount_fen":5000000000}}
```

币种须为三个大写英文字母，目前只检查格式。分值必须是有符号 64 位范围内的 JSON 整数。零有效，字符串、浮点和指数无效。原文 raw_text 可选，提供时须为字符串。显式 null 暂不支持。不得提交未声明的金额字段。

增量提案省略 registered_capital 时保留旧值。提供时整块替换，省略旧原文即移除。禁止通过 registered_capital.amount_fen 这样的路径单独写入。直接 PUT 仍需提交完整实体快照。创建或更新时缺币种返回 HTTP 422，现有 error 字符串包含 STRUCT_REQUIRED 和 registered_capital.currency。提案在提交和生效时分别检查。提案入库不代表审批已完成。

## 映射预览

在已加载标准本体的服务上，向 `POST /api/cognitive/model/Organization/mappings/preview` 发送以下 JSON。其他实体替换路径中的 Organization。请求最多 1 MiB。row 只包含一条源记录，field_map 只绑定当前金额。该接口调用 [PreviewMoney](../../foundry/factingestion/money_preview.go)，不读取外部连接，不保存映射，不创建提案，也不写入事实。

```json
{
  "domain": "reference",
  "version": "1.0.0",
  "property": "registered_capital",
  "field_map": {
    "ccy": "registered_capital.currency",
    "fen": "registered_capital.amount_fen"
  },
  "row": {"ccy": "CNY", "fen": "5000000000"}
}
```

模型域或版本不一致返回 409，客户端应刷新模型。目标未声明、类型非 Money 或映射跨属性返回 422。请求格式错误返回 400。有效预览请求返回 200，调用方须同时检查 errors 为空和 value 非空。成功预览的分值为十进制字符串。

```json
{"property":"registered_capital","value":{"currency":"CNY","amount_fen":"5000000000"},"errors":[]}
```

缺币种时保留草稿，不提交或清空企业属性。

```json
{"property":"registered_capital","value":null,"errors":[{"code":"STRUCT_REQUIRED","path":"registered_capital.currency","message":"缺少币种，请补充来源。"}]}
```

浏览器不能直接透传预览值或用 Number 中转大整数。前端接入正式写入前需要无损整数编解码。服务器可以从原始 JSON 整数精确读取，无法恢复上游浮点转换已丢失的精度。

## 嵌套结构和关系

实体和关系共用复合值校验。例子中的 leases 是资产的一整组租约。日期使用 YYYY-MM-DD，可同日起止，长期省略 valid_to。

```json
{"leases":[{"lessee":"甲","term":{"valid_from":"2026-01-01"},"rent":{"currency":"CNY","amount_fen":120000}}]}
```

`leases: []` 表示整组清空。不能写入数组下标、单独使用点号更新子字段或传入 null。第二项日期倒挂时返回的错误文本包含 `STRUCT_RANGE leases[1].term.valid_to`，整次写入失败。HTTP 反序列化和数据库回读时，内嵌对象的数字保留为 Go 的 json.Number，让字段校验决定类型。顶层标量和普通数值数组沿用原有 float64 语义。

## 保存映射和回显

来源绑定的 field_map 按源列指定目标路径，例如 `{"ccy":"registered_capital.currency","amt":"registered_capital.amount_fen"}`。本体设计服务在单来源草稿中按属性返回相反方向的 source_fields，例如 `{"currency":"ccy","amount_fen":"amt"}`。保存时需要覆盖必填字段，不能同时映射整值和子路径，也不能将两列写入同一目标。试跑和生产实体映射算子按各自配置的 field_map 从同一行组装。默认按整列映射租约列表，例如 `{"lease_json":"leases"}`，可传数组或序列化的 JSON 数组。

## 多行聚合为 Struct[]

一行代表一份租约时，按资产的完整身份字段分组。来源绑定示例：

```yaml
key: rentals
binds_entity: Asset
descriptor:
  array_property: leases
  array_order_by: lease_id
identity_map:
  asset: asset_id
field_map:
  name: leases.lessee
  start: leases.term.valid_from
  ccy: leases.rent.currency
  amount: leases.rent.amount_fen
```

在映射服务中用 AssembleGroups 读取已保存的配置。管线的 knowledge.entity-map@1 节点单独设置 array_property 和 array_order_by，field_map 中还要写入 asset -> asset_id。试跑只展示样本范围内的租约。生产导入需要上游提供同一来源的完整快照，不能用分页、增量或过滤后的部分租约替换全量。系统无法检测上游漏发的行。

每个绑定聚合一个数组，按组内唯一的非空文本列升序排列。数字序号请补齐位数，例如 01、02、10。候选的 _source_row 按元素顺序保留原始行号。输入行缺少身份、排序键重复、父属性不一致或元素校验失败时，整批不产生可写候选。空批次不清空已有数组，清空请显式提交空数组。

## 实体提案与版本

客户端应把打开编辑器时读取的实体版本放入 expected_seq。0 表示只能新建。省略时服务端在提交复合值提案时读取版本，无法检测打开编辑器到提交之间的变更。审批时数据库按实体版本执行条件写入。即使另一个提案只改了同一实体的其他字段，版本变化也会导致 HTTP 409，需要重新读取后复核。存量无版本复合值提案须重新提交。关系提案和未传版本的直接写入不提供这项保护。

## 多源核验

以下是声明了优先来源 registry、其次 report、容差 0.10 的实体提案片段。

```json
{"expected_seq":1,"truth":{"registered_capital":{"candidates":{"registry":{"currency":"CNY","amount_fen":100,"raw_text":"1元"},"report":{"currency":"CNY","amount_fen":90}}}}}
```

提交时服务端校验各来源并生成 decision，审批时重新核验。若同时传 patch_props 中的注册资本，它必须与选中的整份候选一致。配置多个权威源或要求一致时至少提交两个来源。来源名由调用方提供，权威顺位只限定可选名称，不能证明来源身份。

同币种金额按分比较。相对偏差为差额绝对值除以两金额绝对值中的较大者，两者均为零时相等。priority_with_check 按权威顺位选择，conservative_max 取较高金额并在配置容差时检查偏差。等于阈值可通过，超过阈值或币种不同则拒绝，不自动建冲突工单。exact_consensus 要求语义一致。金额比较忽略原文，采信时保留选中来源的原文。日期区间比较起止值，数组逐项按顺序比较，不合并不同来源的元素。

## 验证范围

运行 `make test-e2e`。 [Money 测试](../../testing/e2e/money_test.go) 使用 HTTP 处理器、SQLite 和提案协调器，覆盖整值替换、非法写入不改版本、超过 JavaScript 安全整数范围的分值回读及审批生效。[复合值测试](../../testing/e2e/struct_test.go)覆盖关系属性和租约数组的金额回读。[预览测试](../../testing/e2e/money_preview_test.go)覆盖单行组装、缺失币种和模型版本不符。[集成测试](../../testing/integration/composite_test.go)覆盖绑定、完整候选审批、旧版本拒绝与 SQLite 并发写入。尚未验证真实 PostgreSQL 实例或浏览器。
