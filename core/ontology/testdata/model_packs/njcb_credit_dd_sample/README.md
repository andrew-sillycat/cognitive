# 授信尽调业务对象样例

本目录的 [ontology.yaml](ontology.yaml) 可独立传给 Cognitive 的 `--model-pack`。它仅用于浏览和编辑业务定义，不含客户、实例、案卷、作业对象、动作或推理规则，不连接来源系统。请在单独的演示库中加载。

来源为 `dintal-harvest/model_packs/njcb-credit-dd/ontology/runtime_pack.json`，领域 `njcb_corporate_credit_dd`，运行包版本 `2.1.0`。源文件 SHA-256 为 `9840e5439853952dedfbc0b1dc2725b33ab2d9b07f61437688f236b36b617f60`。源文件在采样时尚未纳入该仓库的 Git 历史，版本以文件内容为准。

| 对象 | 编码 | 标识字段 | 属性数 |
| --- | --- | --- | ---: |
| 企业/机构主体 | Organization | credit_code | 14 |
| 自然人 | NaturalPerson | id_hash | 4 |
| 融资与债务项 | CreditFacility | facility_id | 8 |
| 抵质押物 | CollateralAsset | asset_cert_no | 8 |
| 业务合同 | BusinessContract | contract_no | 5 |

## 转换范围

- 转换 5 个对象、39 个属性、12 条有向关系、26 个关系属性、2 个接口及 4 个结构体的 26 个子字段。保留身份键、必填标志和明示枚举。证面字段名映射为别名，材料编码和复核提示作为说明，不据此生成取证逻辑或阈值执行规则。
- 8 条多态关系保留联合起点 `source_types`，另 4 条关系用单一 `source_entity`。源文件没有声明关系基数，故保持未指定。接口只记录实现者，未添加虚构的共享字段。实际控制关系保留 `explicit_human_only`，同时标记 `human_only`。
- 保留 `money_fen` 和 `rate_bps` 的分与基点单位。源文件只列出关系属性名，按 `_fen`、`_bps` 后缀及日期、布尔字段名推断类型，其他关系属性使用字符串。基础类型 `code` 映射为 `string`。
- 源结构体 `SourceAnchor` 与平台内置结构同名且字段不同，改名为 `NjcbSourceAnchor` 并同步引用。坐标框按 `int64[]` 表达，保留四元素说明，不强制长度。`PropertyProvenance.verify_state` 缺少枚举选项，暂用字符串。
- 中文对象说明、接口别名、L3 分级与冲突策略 `human_review` 是本示例的适配选择。样例未配置授信作业流程，不宜用作审批或决策系统。

## 复现与校验

在本目录运行。首条命令只检查现成样例，无需另一仓库。重新生成时向 `SOURCE` 传入本地运行包路径。脚本校验文件摘要、静态及加载后的模型、对象和字段数量，再写入 YAML。

```sh
go run sample.go
SOURCE=/path/to/dintal-harvest/model_packs/njcb-credit-dd/ontology/runtime_pack.json
go run sample.go -source "$SOURCE" -check
go run sample.go -source "$SOURCE"
```
