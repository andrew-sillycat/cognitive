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
- 8 条多态关系保留联合起点 `source_types`，另 4 条关系用单一 `source_entity`。源文件没有声明基数。样例按历史全期统计不同对方，逐条补入多对多（`M:N`）和正反向显示名。接口只记录实现者，未添加虚构的共享字段。实际控制关系保留 `explicit_human_only`，同时标记 `human_only`。
- 保留 `money_fen` 和 `rate_bps` 的分与基点单位。源文件只列出关系属性名，按 `_fen`、`_bps` 后缀及日期、布尔字段名推断类型，其他关系属性使用字符串。基础类型 `code` 映射为 `string`。
- 源结构体 `SourceAnchor` 与平台内置结构同名且字段不同，改名为 `NjcbSourceAnchor` 并同步引用。坐标框按 `int64[]` 表达，保留四元素说明，不强制长度。`PropertyProvenance.verify_state` 缺少枚举选项，暂用字符串。
- 中文对象说明、接口别名、L3 分级与冲突策略 `human_review` 是本示例的适配选择。样例未配置授信作业流程，不宜用作审批或决策系统。

## 关系的时间范围

样例假设并表方指向被纳入合并范围的企业。同一并表方可纳入多家企业，一家企业也可在不同报告期先后由不同主体并表。这个跨期假设不表示同一报告期可以有多个直接并表方。上下游购销按供应商指向客户读取。具体方向、显示名与待核实事项见[逐条评审](../../../../docs/ux/spec/2026-12-13-relation-cardinality-review.md)。

基数只限制不同对方的数量。样例未给关系配置 `identity_props`，无法仅凭 `M:N` 区分同一对主体的多段任期、多份合同或多期并表记录。

## 复现与校验

从 `core` 运行以下命令。首条命令离线检查现成样例，包括模型、对象和字段数量，以及每条关系的方向、基数和双向名称。后两条命令使用原始运行包的绝对路径，先校验源文件摘要。`-check` 逐字节比对，只有最后一条命令会改写 YAML。

```sh
go -C ontology/testdata/model_packs/njcb_credit_dd_sample run sample.go
SOURCE=/path/to/dintal-harvest/model_packs/njcb-credit-dd/ontology/runtime_pack.json
go -C ontology/testdata/model_packs/njcb_credit_dd_sample run sample.go -source "$SOURCE" -check
go -C ontology/testdata/model_packs/njcb_credit_dd_sample run sample.go -source "$SOURCE"
```
