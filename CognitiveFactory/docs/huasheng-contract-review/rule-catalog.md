# 华胜天成合同评审规则目录

来源：附件二《合同评审规则要点》

候选规则总数：**99 条**。规则文件：`runtime/data/industries/huasheng-contract-review/knowledge/rules.json`。

规则当前为候选状态，结果类型包括通过、保留意见、不通过、要求修改、补充材料、转人工和只读展示。

## 销售合同（53 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-SC-001` | 法务 | 重大项目交易结构合理性 | 重大项目交易结构合理 | pass: 通过；reserve: 优化后复核；reject: 不通过 | contract_document、project_record |
| `HS-SC-002` | 法务 | 客户资信综合状态 | 客户不存在触发资信风险的情形，或已接受有效增信措施 | pass: 通过；reserve: 补充增信并复核；reject: 不通过 | enterprise_credit_report、customer_qualification |
| `HS-SC-003` | 法务 | 新设小微客户风险 | 成立不足两年且为小微企业 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-004` | 法务 | 注册资本及实缴风险 | 注册资本小于1000万元且未实缴 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-005` | 法务 | 客户被执行风险 | 存在被执行案件 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-006` | 法务 | 客户失信被执行风险 | 存在失信被执行人情形 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-007` | 法务 | 客户限制高消费风险 | 存在被限制高消费情形 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-008` | 法务 | 客户主体存续状态 | 客户被注销或吊销营业执照 | pass: 正常通过；reserve: 要求增信；reject: 无增信则不通过 | enterprise_credit_report |
| `HS-SC-009` | 法务 | 付款条件清晰可执行 | 付款条件清晰、明确且可执行 | pass: 通过；modify: 不清晰或存在歧义，要求修改 | contract_document |
| `HS-SC-010` | 法务 | 验收款质保款与工程整体解绑 | 验收款、质保款不与整体工程无法控制的条件绑定，或设置最晚支付时间 | pass: 通过；modify: 要求改为单项验收或设置最晚付款时间 | contract_document |
| `HS-SC-011` | 法务 | 我方逾期交付违约金上限 | 我方逾期交付罚则不超过0.5‰/日（原文为每日千分之五） | pass: 通过；modify: 超过阈值，要求降低 | contract_document |
| `HS-SC-012` | 法务 | 客户逾期付款违约金 | 合同设置客户逾期付款违约金 | pass: 通过；modify: 缺失时要求补充，参考0.03%/日 | contract_document |
| `HS-SC-013` | 法务 | 争议解决机构明确 | 明确写出具体法院名称或仲裁委员会名称 | pass: 通过；modify: 约定地点但未明确机构名称，要求修改 | contract_document |
| `HS-SC-014` | 财务BP | 合同类型与业务实质一致 | 合同类型与实际业务模式一致 | pass: 通过；reserve: 通知财务BP线下核实 | contract_document、bpm.order_basic_info |
| `HS-SC-015` | 财务BP | 主体和最终用户信息一致 | 合同、BPM和业务链条主体名称一致 | pass: 通过；reserve: 通知财务BP核实 | contract_document、bpm.order_basic_info |
| `HS-SC-016` | 财务BP | 框架协议关联 | 需要关联框架协议的订单已关联且协议无风险 | pass: 通过；reserve: 未关联或存在风险，通知财务BP核实 | bpm.order_basic_info、contract_document |
| `HS-SC-017` | 财务BP | 提前执行信息完整 | 提前执行信息已填报且与附件一致 | pass: 通过；reserve: 信息存疑或漏填，通知核实 | bpm.order_basic_info、contract_document |
| `HS-SC-018` | 财务BP | 服务期限一致性 | 服务起止日期和系统服务期限一致且合理 | pass: 通过；reserve: 信息不一致或期限不合理，通知核实 | contract_document、bpm.order_basic_info |
| `HS-SC-019` | 财务BP | 销售分成比例合理 | 销售分成比例合理且不存在异常方案 | pass: 通过；reserve: 比例异常，通知核实 | contract_document、bpm.order_basic_info |
| `HS-SC-020` | 财务BP | 成本利润基础数据真实 | 系统成本利润字段与合同原件一致 | pass: 通过；reserve: 信息不符，通知核实 | contract_document、bpm.cost_profit_info |
| `HS-SC-021` | 财务BP | 项目毛利率达到基线 | 项目毛利率达到合同类型和规模对应的集团基线 | pass: 通过；reserve: 低于标准，通知财务BP核实或走特批 | bpm.cost_profit_info、gross_margin_policy |
| `HS-SC-022` | 财务BP | 垫资峰值和周期可接受 | 垫资峰值、周期、资金成本和回款节奏处于可接受范围 | pass: 通过；reserve: 通知财务BP专项评估 | bpm.cost_profit_info、bpm.payment_terms |
| `HS-SC-023` | 财务BP | 大额资金需求与保函可行 | 大额资金需求和保函事项已与资金部同步且项目可行 | pass: 通过；reserve: 通知资金部专项评估 | bpm.cost_profit_info、bpm.payment_terms |
| `HS-SC-024` | 财务BP | 内部技术实施时间匹配业务 | 内部实施时间段与业务实质和架构变动匹配 | pass: 通过；reserve: 通知财务BP核实 | bpm.internal_service_info、contract_document |
| `HS-SC-025` | 财务BP | 内部技术实施架构正确 | 使用跨期架构变动后的正确架构 | pass: 通过；reserve: 架构错误，通知核实调整 | bpm.internal_service_info、contract_document |
| `HS-SC-026` | 财务BP | 内部实施成本合理 | 内部实施成本和直接费用与业务实质相符 | pass: 通过；reserve: 通知财务BP核实 | bpm.internal_service_info、contract_document |
| `HS-SC-027` | 财务BP | 长周期项目验收控制权 | 我方保有必要的验收控制权 | pass: 通过；reserve: 丧失控制权风险，专项研判 | contract_document、acceptance_document |
| `HS-SC-028` | 财务BP | 交付模式和供应商资信 | 交付模式合规且外包供应商无重大信用风险 | pass: 通过；reserve: 通知财务BP深度核查 | contract_document、supplier_qualification、enterprise_credit_report |
| `HS-SC-029` | 财务BP | 商务违约赔付风险 | 违约责任和赔付金额处于可接受范围 | pass: 通过；reserve: 出具专项风险提示 | contract_document |
| `HS-SC-030` | 财务BP | 项目里程碑与回款匹配 | 里程碑、交付文件、收款时间和回款比例匹配 | pass: 通过；reserve: 存在偏差，通知核实 | bpm.payment_terms、contract_document |
| `HS-SC-031` | 财务BP | 系统里程碑与合同一致 | 系统登记的里程碑、时间和交付要求与合同一致 | pass: 通过；reserve: 通知核实调整 | bpm.payment_terms、contract_document |
| `HS-SC-032` | 商务/采购 | 客户要求交期一致 | 系统客户要求发货日期等于合同交期 | pass: 通过；reserve: 存在差异，预警 | bpm.order_basic_info、contract_document |
| `HS-SC-033` | 商务/采购 | 预计货齐时间合理 | 预计货齐时间不早于合同生效日且不晚于合同要求交期 | pass: 通过；reserve: 偏差较大，预警 | bpm.order_basic_info、contract_document |
| `HS-SC-034` | 商务/采购 | 合同保函金额一致 | 系统保函金额等于合同要求 | pass: 通过；reserve: 不一致，预警 | bpm.payment_terms、contract_document |
| `HS-SC-035` | 商务/采购 | 合同保函期限合理 | 保函期限覆盖项目执行要求，且不存在明显过短或过长 | pass: 通过；reserve: 期限异常，预警 | bpm.payment_terms、contract_document |
| `HS-SC-036` | 商务/采购 | 保证金金额和期限一致 | 保证金金额、提交时间和退还时间与合同一致 | pass: 通过；reserve: 不一致，预警 | bpm.payment_terms、contract_document |
| `HS-SC-037` | 商务/采购 | 合同付款里程碑一致 | 系统回款里程碑、金额、比例和付款类型与合同一致 | pass: 通过；reserve: 不一致，预警 | bpm.payment_terms、contract_document |
| `HS-SC-038` | 商务/采购 | 预计回款时间合理 | 预计回款时间晚于合同生效日，并符合里程碑和账期 | pass: 通过；reserve: 偏差较大，预警 | bpm.payment_terms、contract_document |
| `HS-SC-039` | 税务 | 货物销售税率 | 货物销售适用13%税率 | pass: 通过；reject: 非13%，不通过 | contract_document、tax_field |
| `HS-SC-040` | 税务 | 服务销售税率 | 服务销售适用6%税率；原厂或维保服务按企业规则确认 | pass: 通过；reject: 不符合适用税率 | contract_document、tax_field |
| `HS-SC-041` | 税务 | 建筑安装税率 | 建筑安装工程适用9%税率 | pass: 通过；reject: 非9%，不通过 | contract_document、tax_field |
| `HS-SC-042` | 税务 | 设备租赁税率 | 设备经营租赁适用13%税率 | pass: 通过；reject: 非13%，不通过 | contract_document、tax_field |
| `HS-SC-043` | 税务 | 多项义务税率可区分 | 合同多项义务可以单独区分并分别适用税率 | pass: 通过；manual: 无法区分，转人工 | contract_document、tax_field |
| `HS-SC-044` | 资金 | BKB项目利润率 | BKB项目毛利率达到公司要求 | pass: 通过；reserve: 线下解释后复核；reject: 不满足且无批准例外 | bpm.cost_profit_info、gross_margin_policy |
| `HS-SC-045` | 资金 | 小额垫资项目利润率 | 垫资金额小于500万元且毛利率达到要求 | pass: 通过；reject: 毛利率不达标 | bpm.cost_profit_info、gross_margin_policy |
| `HS-SC-046` | 资金 | 大额垫资资金匹配 | 垫资金额大于500万元且已确认资金可匹配 | pass: 通过；reject: 无法匹配资金 | bpm.cost_profit_info、treasury_funding_plan |
| `HS-SC-047` | 核算 | 签发类销售识别 | 简单供货或简单加电测试，无试运行和初终验要求 | pass: classified_signing_sales | contract_document、bpm.order_basic_info |
| `HS-SC-048` | 核算 | 服务类销售识别 | 税率和明确服务期、维护服务内容符合服务类销售 | pass: classified_service_sales | contract_document、bpm.order_basic_info |
| `HS-SC-049` | 核算 | 验收类销售识别 | 税率13%，存在验收、安装、测试或试运行并要求验收报告 | pass: classified_acceptance_sales | contract_document、bpm.order_basic_info |
| `HS-SC-050` | 核算 | 验收类服务销售识别 | 税率6%，存在验收、安装、测试或试运行并要求验收报告 | pass: classified_acceptance_service_sales | contract_document、bpm.order_basic_info |
| `HS-SC-051` | 商务/采购 | 供应商资质和交付能力 | 供应商资质、资金实力和交付能力满足项目要求 | pass: 通过；reserve: 保留意见并补充核查 | supplier_qualification、enterprise_credit_report |
| `HS-SC-052` | 商务/采购 | 采购成本和账期合理 | 采购价格、谈判结果和账期不损害项目毛利及现金流 | pass: 通过；reserve: 保留成本并说明意见 | bpm.cost_profit_info、contract_document |
| `HS-SC-053` | 商务/采购 | 采销清单和保修差异 | 采销清单、货期、税率、保修和服务承诺一致或差异已说明 | pass: 无差异通过；reserve: 差异报告并保留意见 | contract_document、supplier_contract、bpm.supplier_cost_info |

## 采购合同（9 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-PC-001` | 法务 | 采购合同基本要素 | 主体、货物名称和数量、价格、交付、售后、违约责任和司法管辖齐备 | pass: 通过；modify: 缺少要素，要求修改 | contract_document |
| `HS-PC-002` | 法务 | 供应商失信及被执行风险 | 供应商不存在失信被执行或被执行案件 | pass: 通过；reject: 存在风险，不通过 | enterprise_credit_report |
| `HS-PC-003` | 法务 | 软件授权期限 | 软件采购合同明确授权期限 | pass: 通过；modify: 授权期限不明确，要求修改 | contract_document |
| `HS-PC-004` | 法务 | 采购逾期付款违约金上限 | 华胜逾期付款违约金不超过0.03%/日 | pass: 通过；reject: 超过上限，不通过 | contract_document |
| `HS-PC-005` | 采购/项目 | 采购内容与销售订单一致 | 采购内容与销售订单一致 | pass: 通过；reject: 不一致，不通过 | sales_order、purchase_contract |
| `HS-PC-006` | 采购/项目 | 采购付款条款不劣于主合同 | 采购付款条款不劣于销售主合同 | pass: 通过；reserve: 内容一致但条款较差，保留意见 | sales_order、purchase_contract |
| `HS-PC-007` | 采购/项目 | 采购验收材料齐备 | 采购系统和验收系统已上传合同要求的验收文件 | pass: 通过；reserve: 材料不完整，保留意见 | bpm.purchase_management、bpm.acceptance_management |
| `HS-PC-008` | 财务BP | 主合同回款达到要求 | 主合同回款数额达到采购付款前置要求 | pass: 通过；reserve: 回款未达标，保留意见 | bpm.sales_order、bpm.collection_record |
| `HS-PC-009` | 采购/项目 | 采购意见与销售订单审批一致 | 采购合同评审意见与关联销售订单采购意见一致 | pass: 通过；reserve: 不一致，保留意见 | sales_order、purchase_contract |

## 采购付款（19 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-PP-001` | 采购/项目 | 付款条款与采购合同一致 | 付款申请条款与采购合同一致 | pass: 通过；reject: 不一致，不通过 | nc.purchase_contract、payment_request |
| `HS-PP-002` | 项目 | 主要付款条件满足 | 采购合同约定的主要付款条件全部满足 | pass: 通过；reserve: 主要条件满足但少量次要条件未满足；reject: 主要条件未满足 | bpm.sales_order、bpm.purchase_management、bpm.acceptance_management |
| `HS-PP-003` | 财务BP | BKB付款时间不早于回款 | 关联销售合同为BKB且付款时间晚于回款时间 | pass: 通过；reserve: 付款早于回款，财务BP核实 | bpm.collection_record、bpm.payment_plan |
| `HS-PP-004` | 财务BP | 非BKB付款时间人工核实 | 关联销售合同不是BKB | pass: 通过；reserve: 转财务BP线下核实 | bpm.collection_record、bpm.payment_plan |
| `HS-PP-005` | 财务BP | BKB付款比例不超过回款比例 | BKB项目采购付款比例小于或等于销售回款比例 | pass: 通过；reserve: 付款比例高于回款，财务BP核实 | bpm.collection_record、bpm.payment_plan |
| `HS-PP-006` | 财务BP | 非BKB付款比例人工核实 | 关联销售合同不是BKB | pass: 通过；reserve: 转财务BP线下核实 | bpm.collection_record、bpm.payment_plan |
| `HS-PP-007` | 财务BP | 付款与资金计划和毛利匹配 | 付款匹配销售订单资金计划和毛利率要求 | pass: 通过；reserve: 收款延期需评估付款节奏；reject: 存在垫资风险 | bpm.cost_profit_info、bpm.fund_plan |
| `HS-PP-008` | 财务BP | 收付款计划变更已同步 | 收付款计划变化已同步系统并重新计算资金占用和毛利率 | pass: 通过；reserve: 未同步，补全变更流程；reject: 核算数据异常 | bpm.order_basic_info、bpm.cost_profit_info |
| `HS-PP-009` | 财务BP | 客户逾期风险可接受 | 客户信用风险低且无重大累计逾期 | pass: 通过；reserve: 逾期较高，线下评估付款；reject: 重大坏账风险 | bi.overdue_receivable、bpm.collection_record |
| `HS-PP-010` | 资金 | 大额付款纳入资金计划 | 大额或特殊付款已纳入公司资金计划且现金流可承受 | pass: 通过；reserve: 未纳入，统筹评估；reject: 造成现金流紧张 | company.fund_plan |
| `HS-PP-011` | 采购/项目 | 供应商违约已联动扣款 | 供应商违约已评估并落实对应扣款 | pass: 通过；reserve: 未完成评估；reject: 存在应扣未扣 | supplier.breach_document、sales_contract |
| `HS-PP-012` | 资金 | 外币付款汇率风险 | 外币付款已评估并控制汇率风险 | pass: 通过；reserve: 补充汇率风险评估；reject: 重大汇兑损失风险 | payment_request、market.fx_rate |
| `HS-PP-013` | 综合治理 | 特殊付款完成综合评估 | 大额、账期异常、主体存疑或验收瑕疵事项已完成多部门评估 | pass: 通过；reserve: 补充多部门评估；reject: 重大合规风险 | bpm.review_history |
| `HS-PP-014` | 核算 | 采购合同双方盖章 | 非特定原厂合同具有双方完整印章且印章名称与主体一致 | pass: 通过；reserve: 无盖章，保留意见 | purchase_contract_pdf |
| `HS-PP-015` | 核算 | 合同金额和币种一致 | 金额大小写和币种一致 | pass: 通过；reject: 金额大小写或币种不一致 | purchase_contract_pdf |
| `HS-PP-016` | 核算 | 到货入库和发票条件 | 合同约定的到货、入库和进项发票条件满足 | pass: 通过；reserve: 部分条件未满足；reject: 主要条件全部未满足 | purchase_contract、inventory_receipt、invoice_record |
| `HS-PP-017` | 核算 | 背靠背回款条件 | 背靠背条款要求时，销售回款条件已满足 | pass: 通过；reserve: 回款条件未满足，人工复核；reject: 主要回款条件未满足 | purchase_contract、sales_collection_record |
| `HS-PP-018` | 核算 | 预付承诺日期 | 预付款具有有效承诺日期且不早于当前日期 | pass: 通过；reserve: 承诺日期缺失或已过期 | payment_request |
| `HS-PP-019` | 核算 | 结算方式一致 | 付款结算方式与合同约定一致且付款金额不为零 | pass: 通过；reserve: 金额为0或结算方式为中转；reject: 结算方式与合同不一致 | payment_request、purchase_contract |

## 借款（8 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-LN-001` | 核算 | 借款签约主体一致 | 签约公司为中标通知书中中标单位或合同卖方/乙方 | pass: 通过；reject: 主体不一致 | loan_request、tender_notice、contract_document |
| `HS-LN-002` | 核算 | 资金计划项目和借款金额一致 | 履约保证金或质保金借款金额与合同金额一致 | pass: 通过；reject: 不一致，退回申请人 | loan_request、contract_document |
| `HS-LN-003` | 核算 | 借款币种 | 人民币或合同币种一致；外币需人工确认 | pass: 通过；manual: 外币或币种需人工确认 | loan_request、contract_document |
| `HS-LN-004` | 核算 | 收款账户信息完整 | 合同、招标文件或补充截图提供完整收款单位和账户信息 | pass: 通过；supplement: 缺失时要求补充收款信息 | loan_request、tender_notice、contract_document |
| `HS-LN-005` | 核算 | 付款方式与合同一致 | 合同要求保函时转保函流程；否则允许电汇或网银 | pass: 通过；manual: 其他付款方式转人工；reject: 应走保函流程但未走 | loan_request、contract_document |
| `HS-LN-006` | 核算 | SI垫付保证金回款证据 | SI垫付投标保证金已关联回款单据 | pass: 通过；supplement: 缺少回款单据，要求补充 | loan_request、collection_document |
| `HS-LN-007` | 核算 | 预计还款时间 | 预计还款时间不超过合同要求的最长还款时间 | pass: 通过；reject: 超过合同最长还款时间 | loan_request、contract_document |
| `HS-LN-008` | 核算 | 借款付款条件 | 借款申请满足合同、招标文件及审批要求 | pass: 通过；reject: 不满足，列明具体原因；manual: 系统无法判断，转人工 | loan_request、contract_document、tender_notice |

## 保函（9 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-GF-001` | 资金 | 500万以内银行模板保函 | 保函金额不超过500万元且使用银行模板 | pass: 通过；manual: 其他情况进入专项判断 | guarantee_request、guarantee_template |
| `HS-GF-002` | 资金 | 500万以上提前报备 | 保函金额超过500万元、使用银行模板且已提前报备 | pass: 通过；reject: 未提前报备，不通过 | guarantee_request、treasury_pre_registration |
| `HS-GF-003` | 资金 | 客户模板银行可承做性 | 客户模板已提前沟通银行并确认可承做 | pass: 通过；manual: 未确认银行额度、期限或争议条款 | guarantee_template、bank_confirmation |
| `HS-GF-004` | 核算 | 保函签约公司 | 保函签约公司与合同卖方/乙方一致 | pass: 通过；reject: 主体不一致 | guarantee_request、contract_document |
| `HS-GF-005` | 核算 | 保函性质和金额 | 保函性质和金额与合同条款一致 | pass: 通过；reject: 不一致，不通过 | guarantee_request、contract_document |
| `HS-GF-006` | 核算 | 保函受益人 | 受益人与合同或三方约定一致 | pass: 通过；manual: 合同未明确，转人工 | guarantee_request、contract_document |
| `HS-GF-007` | 核算 | 保函期限 | 保函期限按合同要求；合同未要求时标记默认判断 | pass: 通过；manual: 条款不足以判断，转人工 | guarantee_request、contract_document |
| `HS-GF-008` | 核算 | 合同是否要求保函 | 合同要求开具保函且申请与合同一致 | pass: 通过；manual: 合同未要求开具保函，转人工确认 | contract_document、guarantee_request |
| `HS-GF-009` | 核算 | 保函付款条件 | 保函相关付款条件满足；质保保函具有验收报告 | pass: 通过；reject: 条件不满足；manual: 系统无法判断，转人工 | guarantee_request、contract_document、acceptance_document |

## 费用审批（1 条）

| ID | 分类 | 规则 | 判断条件 | 结果 | 证据来源 |
|---|---|---|---|---|---|
| `HS-EX-001` | 数据展示 | 费用审批经营数据展示 | 获取并展示个人及所属部门业绩、预算和年度费用分类数据，不进行统计、分析或评审判断 | display: 回传BPM展示；manual: 字段缺失时补充数据 | bpm.expense_request、bi.management_report |

