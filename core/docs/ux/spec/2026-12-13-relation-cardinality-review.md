# 授信尽调样例的关系基数评审

评审日期为 2026-12-13。核对范围是 [授信尽调样例 2.1.0](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L314) 中的 12 条有向关系。

**12 条关系均已声明为有向、多对多（`M:N`）。** 样例覆盖历史全期，按不同对方计数。例如，甲在上年把乙、丙纳入合并范围，丁在本年把乙纳入合并范围。甲对应两家企业，乙先后对应两个并表方。样例据此允许跨期多方，未假定同一期存在两个直接并表方。

源材料未给出基数。表中方向、显示名和数量约束是样例的建模假设，业务负责人需另行确认生产环境的报告期、角色和唯一性要求。

## 页面应让评审人分清三件事

以“融资增信担保”为例。企业甲和押品乙共同为融资 A 增信，甲还为融资 B 提供保证。

| 页面要回答的问题 | 例子与展示建议 |
| --- | --- |
| 谁可以参与？ | **起点类型**显示“企业/机构主体、自然人、抵质押物”，终点类型显示“融资与债务项”。起点允许多种类型称为多态。每条具体担保仍有一个起点和一个终点。 |
| 一方最多能关联多少个不同对方？ | **数量关系**显示“多对多（M:N）”。从甲看“获增信的融资项”有 A 和 B，从 A 反查“增信主体或押品”有甲和乙。只看起点类型数量无法得出这个结论。 |
| 同一对主体的两份担保怎么分开？ | **关系属性**显示“未指定额外的身份属性”。甲为融资 A 签两份担保合同，仍只对应一笔融资。逐笔保留需另定可核实的合同标识，样例没有声明这项属性。 |

基数按起点 → 终点读。`1:N` 允许一个起点关联多个终点，每个终点最多对应一个起点。`N:1` 约束相反，`1:1` 限制两边，`M:N` 允许两边各有多个对方。这四种写法都不能单独说明某条关系必须存在。

[样例转换说明](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)和[逐条配置](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/sample.go#L53)记录了这些选择。8 条关系用 `source_types` 列出允许的起点类型，4 条用 `source_entity` 指定单一起点类型。12 条都用 `target_entity`，也都没有声明 `identity_props`（区分同一对主体多条记录的属性）。多态关系在当前编辑器中仍为只读。

## 逐条定义与待核实事项

表内“企业”含机构，“融资”指融资与债务项，“押品”指抵质押物。正向名称（`forward_label`）从起点读，反向名称（`reverse_label`）从终点读。端点、字段和材料编号来自定义，未核验材料原件或客户数据。

| 关系与方向 | 正向 / 反向名称 | 基数 | 依据与可能场景 | 业务负责人待确认 |
| --- | --- | --- | --- | --- |
| [股权出资](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L315) `equity_ownership` · 企业或自然人 → 企业 | 被投资企业 / 出资股东 | `M:N` | M03–M05 核对股东、比例与实缴额。一个股东可投多家企业，同一企业可有多名股东。 | 股权变更按基准日看当前持股，还是保留历次出资？如何分期？ |
| [治理任职](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L333) `governance_role` · 自然人 → 企业 | 任职企业 / 任职人员 | `M:N` | `role_title` 与起止日期描述任职。一人可在多家企业任职，一家企业有多位任职人。 | 哪些职务同一时点限一人？兼任和连任按什么区分？ |
| [亲属配偶](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L351) `kinship` · 自然人 → 自然人 | 亲属或配偶 / 亲属或配偶 | `M:N` | `kinship_kind` 同时容纳配偶和其他亲属。两端都可能关联多位亲属。两侧显示名相同，仍保留原有记录方向，避免把父子等称谓倒读。 | 各亲属称谓从哪一方读？配偶是否按有效期另设唯一性检查？ |
| [实际控制](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L365) `actual_control` · 企业或自然人 → 企业 | 实际控制的企业 / 实际控制人 | `M:N` | 定义要求逐人核实共同控制。一个主体也可能控制多家企业。 | 如何记录共同控制成员的依据、生效期和各自的人工确认结果？ |
| [合并报表并表](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L387) `consolidation` · 企业 → 企业 | 纳入合并范围的企业 / 并表方 | `M:N` | M09、M10 要求核对并表范围变动。样例按并表方 → 纳入范围的企业读取，允许同一企业跨期变更并表方。 | 若只看同一期且直接并表方唯一，是否应在该期内另验 `1:N`？样例尚无报告期字段。 |
| [融资债权债务](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L405) `credit_obligation` · 企业或自然人 → 融资 | 参与融资 / 融资参与方 | `M:N` | `party_role` 区分申请人、债务人、债权机构。同一融资可有多个参与方，同一主体可参与多笔融资。 | 哪些角色允许多人？同一主体兼有两个角色时是否分别留存？ |
| [融资增信担保](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L421) `facility_mitigation` · 企业、自然人或押品 → 融资 | 获增信的融资项 / 增信主体或押品 | `M:N` | 定义按融资分项核查增信方式与金额。一笔融资可由多方增信，同一提供方可覆盖多笔融资。 | 同一押品能否跨融资分项？额度共享时按哪份担保文件分摊？ |
| [对外担保](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L442) `external_guarantee` · 企业或自然人 → 企业 | 被担保企业 / 对外担保方 | `M:N` | 定义要求核对互保路径（参考材料含 M45、M46）。担保方可担保多家企业，被担保企业也可接受多方担保。 | 同一对主体之间有多份合同时如何区分？`nature` 中哪类代表反担保？ |
| [押品物权归属](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L460) `asset_ownership` · 企业或自然人 → 押品 | 持有的押品 / 押品权利人 | `M:N` | `ownership_share_bps` 记录共有份额。一项押品可有多名权利人，一名权利人也可有多项押品。 | 哪些押品类别允许共有？份额缺失或权属变更时按哪一日核对？ |
| [押品租赁占用](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L476) `asset_lease` · 企业或自然人 → 押品 | 租用或占用的押品 / 承租人或占用人 | `M:N` | M77、M78 核实占用人和租期。一个租户可租多项押品，一项押品可分租给多人。 | 是否记录分租区域、转租与续租？同一租户多份租约如何区分？ |
| [上下游购销](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L496) `supply_trade` · 企业 → 企业 | 下游客户 / 上游供应商 | `M:N` | `direction` 和 `annual_trade_fen` 记录交易方向和年度金额。一个供应商可有多个客户，客户可有多个供应商。 | 样例按供应商 → 客户读取。如何核对交易方向并区分同一对企业的反向交易和不同年度？ |
| [合同签约方](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml#L514) `contract_party` · 企业或自然人 → 业务合同 | 签署的合同 / 合同签约方 | `M:N` | `contract_role` 标明签约角色。一方可签多份合同，一份合同可有多方。 | 同一角色能否有多个签约方？补充协议有无独立合同编号？ |

## 推理场景验收

以下是拟议验收数据与预期。样例仅含定义，没有客户实例和推理规则。需在独立测试数据上验证，不将预期写成已经发生的业务事实。

| 输入与提问 | 应当得到的结果 | 需要拦住的误判 |
| --- | --- | --- |
| 自然人甲持有 A 公司 60% 股权并任法定代表人，谁实际控制 A？再加入两名经人工核实的共同控制人。 | 初次回答“实际控制待核实”，展示股权和任职依据。人工确认后分别列出两名控制人及认定依据。 | 单凭持股比例或任职自动认定。样例明确要求 `explicit_human_only` 和 `human_only`。 |
| 企业甲为 A、B 两笔融资增信，押品乙也为 A 增信。甲另为企业丙提供对外担保。 | 从甲查到两笔融资，从 A 反查到企业甲和押品乙。查询甲的对外担保仅列丙。 | 只保留第一条关系，或把本笔融资增信计入对外担保。 |
| 押品 A 由甲、乙共有，甲还持有 B，丙租用 A。谁有 A 的物权？ | 反查 A 得到甲、乙各自的份额，正查甲得到 A、B。丙只列为占用人。 | 按起点类型猜权属，或因一份租约遗漏其他权利人。 |
| 同一人先后两次在同一企业任同一职务，如何统计任期和企业数？ | 不同企业数为 1。若需列出两段任期，应先确认并配置角色与任期标识，再验证两条记录能独立保留。 | 把两次任职算成两家企业，或认为选了多对多就能保留两段任期。 |
| 上年甲把乙、丙纳入合并范围，本年丁把乙纳入合并范围。谁曾把乙纳入合并范围？ | 按历史全期反查乙，应列甲、丁。若要查询单期直接并表方，需另补报告期和层级信息。 | 把跨期变更判为同一期冲突，认定两家同时直接并表，或仅根据持股关系推导并表。 |

### 已核实的验证边界

- 用 Python 逐条读取样例端点类型，分别构造甲→A、甲→B、乙→A 三条假设关系。12 组均能匹配端点类型，按不同对方计数，甲的终点数和 A 的起点数均为 2。若业务认可这三条记录同时成立，四种基数中只有多对多能保留全部记录。该检验只比较数量约束，不能证明业务允许这三条记录同时成立。
- [样例离线自检及重新生成比对](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)均通过。5 个对象、12 条有向关系、26 个关系属性，静态检查和加载后检查均为 0 错误、0 警告。脚本还逐条核对基数、方向和两侧名称，按固定源文件生成的 YAML 与样例逐字节相同。
- 从 `core` 执行 `go test ./foundry/ontologydesign ./ontology/registry -run 'TestObjectWizardDraftRoundTrip|TestComputeScopedRelationID_|TestMemstorePutRelation_PreservesMultipleScopedEdges' -count=1`，4 项通过，覆盖样例草稿往返和关系实例标识。另可对照[对公授信样例](../../../ontology/testdata/model_packs/corporate_credit_dd/ontology.yaml#L285)，其中股权持有保留了旧写法 `N:M`，与 `M:N` 同义，并额外用 `as_of_period` 区分不同期次。
- [关系标识测试](../../../ontology/registry/relation_scoped_test.go#L12)验证同一对主体按期间生成不同标识，以及内存存储可保留两期购销记录。[自动标识计算](../../../ontology/registry/relation.go#L79)在未配置区分属性时只使用关系类型和双方标识。样例中不能仅凭已有任期、租期或金额字段承诺逐笔保留。
