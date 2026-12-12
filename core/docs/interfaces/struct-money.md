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

## 验证范围

运行 `make test-e2e`。 [Money 测试](../../testing/e2e/money_test.go) 使用 HTTP 处理器、SQLite 和提案协调器，覆盖整值替换、非法写入不改版本、超过 JavaScript 安全整数范围的分值回读及审批生效。[复合值测试](../../testing/e2e/struct_test.go)覆盖关系属性和租约数组的金额回读。[预览测试](../../testing/e2e/money_preview_test.go)覆盖单行组装、缺失币种和模型版本不符。尚未覆盖真实 PostgreSQL 实例、浏览器或并发版本冲突。
