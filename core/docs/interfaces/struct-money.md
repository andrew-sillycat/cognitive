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

[PreviewMoney](../../foundry/factingestion/money_preview.go) 是内部只读函数，尚未开放 HTTP 路由。调用方提供同一条源记录和已选绑定，目标列分别为 registered_capital.currency 与 registered_capital.amount_fen。源列可提供整数字符串。成功预览的分值是十进制字符串。

```json
{"property":"registered_capital","value":{"currency":"CNY","amount_fen":"5000000000"},"errors":[]}
```

缺币种时保留草稿，不提交或清空企业属性。

```json
{"property":"registered_capital","value":null,"errors":[{"code":"STRUCT_REQUIRED","path":"registered_capital.currency","message":"缺少币种，请补充来源。"}]}
```

浏览器不能直接透传预览值或用 Number 中转大整数。前端接入正式写入前需要无损整数编解码。服务器可以从原始 JSON 整数精确读取，无法恢复上游浮点转换已丢失的精度。

## 验证范围

运行 `make test-e2e`。 [Money 测试](../../testing/e2e/money_test.go) 使用 HTTP 处理器、SQLite 和提案协调器，覆盖整值替换、非法写入不改版本、超过 JavaScript 安全整数范围的分值回读及审批生效。尚未覆盖真实 PostgreSQL 实例、浏览器、并发版本冲突、关系属性或数组中的嵌套金额。
