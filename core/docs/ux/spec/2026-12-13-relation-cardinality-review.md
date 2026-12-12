# 授信尽调样例的关系基数评审

评审日期为 2026-12-13。核对范围是 [授信尽调样例 2.1.0](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L314) 中的 12 条有向关系。

**当前基数均应显示“未声明”。** 按现有关系覆盖的业务范围，建议先按多对多（页面统一显示 `M:N`，兼容模型中的 `N:M`）评审，逐条由业务负责人确认。并表需优先确认方向、层级和报告期。建议值仅供讨论，不预选、不回填，也不据此限制查询结果。

## 页面应让评审人分清三件事

以“融资增信担保”为例。企业甲和押品乙共同为融资 A 增信，甲还为融资 B 提供保证。

| 页面要回答的问题 | 例子与展示建议 |
| --- | --- |
| 谁可以参与？ | **起点类型**显示“企业/机构主体、自然人、抵质押物”，终点类型显示“融资与债务项”。起点允许多种类型称为多态。每条具体担保仍有一个起点和一个终点。 |
| 一方最多能关联多少个不同对方？ | **当前基数**显示“未声明”。甲对应两笔融资，A 对应两个提供方，所以此案例支持“建议多对多，待确认”。只看起点类型数量无法得出这个结论。 |
| 同一对主体的两份担保怎么分开？ | **关系属性**显示“未指定额外的身份属性”。甲为融资 A 签两份担保合同，仍只对应一笔融资。逐笔保留需另定可核实的合同标识，样例没有声明这项属性。 |

基数按起点 → 终点读。`1:N` 允许一个起点关联多个终点，每个终点最多对应一个起点。`N:1` 约束相反，`1:1` 限制两边，`M:N` 允许两边各有多个对方。这四种写法都不能单独说明某条关系必须存在。

[样例转换说明](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)和[生成逻辑](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/sample.go#L154)明确保留未声明的基数。8 条关系用 `source_types` 列出允许的起点类型，4 条用 `source_entity` 指定单一起点类型。12 条都用 `target_entity`，也都没有声明 `identity_props`（区分同一对主体多条记录的属性）。[关系元模型](../../../ontology/schema/meta_registry_defs.go#L196)将基数列为必填，“未声明”仅用于呈现样例保留的空值。

## 逐条建议

表内“企业”含机构，“融资”指融资与债务项，“押品”指抵质押物。关系名链接到样例原文。端点、字段和材料编号来自定义。允许多方参与的例子是用于检验建议的假设，未核验材料原件或客户数据。

| 关系与方向 | 建议基数 | 依据与可能场景 | 业务负责人待确认 |
| --- | --- | --- | --- |
| [股权出资](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L315) `equity_ownership` · 企业或自然人 → 企业 | `M:N` | M03–M05 核对股东、比例与实缴额。一个股东可投多家企业，同一企业可有多名股东。 | 股权变更按基准日看当前持股，还是保留历次出资？如何分期？ |
| [治理任职](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L330) `governance_role` · 自然人 → 企业 | `M:N` | `role_title` 与起止日期描述任职。一人可在多家企业任职，一家企业有多位任职人。 | 哪些职务同一时点限一人？兼任和连任按什么区分？ |
| [亲属配偶](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L345) `kinship` · 自然人 → 自然人 | `M:N` | `kinship_kind` 同时容纳配偶和其他亲属。两端都可能关联多位亲属。 | 各亲属称谓从哪一方读？配偶是否按有效期另设唯一性检查？ |
| [实际控制](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L356) `actual_control` · 企业或自然人 → 企业 | `M:N` | 定义要求逐人核实共同控制。一个主体也可能控制多家企业。 | 如何记录共同控制成员的依据、生效期和各自的人工确认结果？ |
| [合并报表并表](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L375) `consolidation` · 企业 → 企业 | 暂按 `M:N` | M09、M10 要求核对并表范围变动。若包含多层合并，一家企业可能进入多套合并报表，一套报表也可覆盖多家企业。 | 是否仅记同一期唯一直接并表方？若是，母→子可用 `1:N`，子→母可用 `N:1`。样例未指定两端角色或期间字段。 |
| [融资债权债务](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L390) `credit_obligation` · 企业或自然人 → 融资 | `M:N` | `party_role` 区分申请人、债务人、债权机构。同一融资可有多个参与方，同一主体可参与多笔融资。 | 哪些角色允许多人？同一主体兼有两个角色时是否分别留存？ |
| [融资增信担保](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L403) `facility_mitigation` · 企业、自然人或押品 → 融资 | `M:N` | 定义按融资分项核查增信方式与金额。一笔融资可由多方增信，同一提供方可覆盖多笔融资。 | 同一押品能否跨融资分项？额度共享时按哪份担保文件分摊？ |
| [对外担保](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L421) `external_guarantee` · 企业或自然人 → 企业 | `M:N` | 定义要求核对互保路径（参考材料含 M45、M46）。担保方可担保多家企业，被担保企业也可接受多方担保。 | 同一对主体之间有多份合同时如何区分？`nature` 中哪类代表反担保？ |
| [押品物权归属](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L436) `asset_ownership` · 企业或自然人 → 押品 | `M:N` | `ownership_share_bps` 记录共有份额。一项押品可有多名权利人，一名权利人也可有多项押品。 | 哪些押品类别允许共有？份额缺失或权属变更时按哪一日核对？ |
| [押品租赁占用](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L449) `asset_lease` · 企业或自然人 → 押品 | `M:N` | M77、M78 核实占用人和租期。一个租户可租多项押品，一项押品可分租给多人。 | 是否记录分租区域、转租与续租？同一租户多份租约如何区分？ |
| [上下游购销](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L466) `supply_trade` · 企业 → 企业 | `M:N` | `direction` 和 `annual_trade_fen` 记录交易方向和年度金额。一个供应商可有多个客户，客户可有多个供应商。 | 边从谁指向谁？同一对企业双向交易、不同年度如何分开统计？ |
| [合同签约方](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L481) `contract_party` · 企业或自然人 → 业务合同 | `M:N` | `contract_role` 标明签约角色。一方可签多份合同，一份合同可有多方。 | 同一角色能否有多个签约方？补充协议有无独立合同编号？ |

## 推理场景验收

以下是拟议验收数据与预期。样例仅含定义，没有客户实例和推理规则。需在独立测试数据上验证，不将预期写成已经发生的业务事实。

| 输入与提问 | 应当得到的结果 | 需要拦住的误判 |
| --- | --- | --- |
| 自然人甲持有 A 公司 60% 股权并任法定代表人，谁实际控制 A？再加入两名经人工核实的共同控制人。 | 初次回答“实际控制待核实”，展示股权和任职依据。人工确认后分别列出两名控制人及认定依据。 | 单凭持股比例或任职自动认定。样例明确要求 `explicit_human_only` 和 `human_only`。 |
| 企业甲为 A、B 两笔融资增信，押品乙也为 A 增信。甲另为企业丙提供对外担保。 | 从甲查到两笔融资，从 A 反查到企业甲和押品乙。查询甲的对外担保仅列丙。 | 只保留第一条关系，或把本笔融资增信计入对外担保。 |
| 押品 A 由甲、乙共有，甲还持有 B，丙租用 A。谁有 A 的物权？ | 反查 A 得到甲、乙各自的份额，正查甲得到 A、B。丙只列为占用人。 | 按起点类型猜权属，或因一份租约遗漏其他权利人。 |
| 同一人先后两次在同一企业任同一职务，如何统计任期和企业数？ | 不同企业数为 1。若需列出两段任期，应先确认并配置角色与任期标识，再验证两条记录能独立保留。 | 把两次任职算成两家企业，或认为选了多对多就能保留两段任期。 |
| 假设采用母→子、同一期、唯一直接并表方。甲把乙和丙纳入合并范围，丁也把乙纳入同一期合并范围。 | 甲对应两个子公司符合 `1:N`。乙对应甲、丁两家直接并表方，应列出两条来源供复核。换报告期或改为多层范围后重新判断。 | 自动丢弃一条报送，跨期报冲突，或仅根据持股关系推导并表。 |

### 已核实的验证边界

- 用 Python 逐条读取样例端点类型，分别构造甲→A、甲→B、乙→A 三条假设关系。12 组均能匹配端点类型，按不同对方计数，甲的终点数和 A 的起点数均为 2。若业务认可这三条记录同时成立，四种基数中只有多对多能保留全部记录。该检验只比较数量约束，不能证明业务允许这三条记录同时成立。
- 在样例目录执行 `go run sample.go` 通过，返回 5 个对象、12 条关系、26 个关系属性，模型检查 0 错误、0 警告。这项检查验证样例能否加载及其定义是否通过静态检查。
- 从 `core` 执行 `go test ./ontology/modelcheck ./ontology/registry -run 'TestValidateBytes_CreditDDPhase1CleanModel|TestComputeScopedRelationID_|TestMemstorePutRelation_PreservesMultipleScopedEdges' -count=1`，4 项通过。[独立授信测试模型](../../../ontology/modelcheck/verification_checks_test.go#L183)对股权、任职、实际控制、融资增信、对外担保使用了 `N:M`，可作为比较依据。
- [关系标识测试](../../../ontology/registry/relation_scoped_test.go#L12)验证同一对主体按期间生成不同标识，以及内存存储可保留两期购销记录。[自动标识计算](../../../ontology/registry/relation.go#L79)在未配置区分属性时只使用关系类型和双方标识。样例中不能仅凭已有任期、租期或金额字段承诺逐笔保留。
