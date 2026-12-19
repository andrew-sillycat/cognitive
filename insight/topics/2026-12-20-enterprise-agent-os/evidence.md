# 16 个项目分别解决了企业工作的哪一段

> 研究日期 2026-12-20。架构映射为 `core/docs/architecture/00-纲领/2026-12-20-Cognitive整体产品架构-评审稿.md` v0.3 的 Studio、Workspace、Evolution、Forge 与 Forge Modeler。代码对照 `core/aip/skill/types.go`、`core/ontology/operational/case_guard.go`、`core/ontology/operational/coordinator.go`、`core/aip/logicruntime/runtime.go`。
>
> [回到评审摘要](README.md) · [复现实验，查看观察边界](validation.md)

按工作过程查阅。每个项目先写能从源码、规范或实验确认的事实，再写我们的采用判断。固定链接指向本次下载的提交。读的是与判断有关的主路径、失败分支和测试，未逐行审计全部仓库。许可栏仅定位原文，不代表完成商业授权审查。镜像与源码分列。

## 版本与许可索引

| 编号 | 本机相对目录 | 仓库与固定版本 | 分支与提交 | 许可原文 | 关注点 |
|---|---|---|---|---|---|
| 1 | `continual-ai-company-os` | [continual-ai/company-os](https://github.com/continual-ai/company-os/tree/2439aa7cd7ac72aef4576ed5ee87c6d205367606) | main · `2439aa7cd7ac` | [Apache-2.0](https://github.com/continual-ai/company-os/blob/2439aa7cd7ac72aef4576ed5ee87c6d205367606/LICENSE) | 商机转换与写入失败 |
| 2 | `nocobase` | [nocobase/nocobase](https://github.com/nocobase/nocobase/tree/3dac135e164f9891c6b8919858219ab5f1744cb8) | v3 · `3dac135e164f` | [NocoBase License](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/LICENSE.txt) | 交付时再查参与者权限 |
| 3 | `Node-Features-company-os` | [Node-Features/company-os](https://github.com/Node-Features/company-os/tree/efd7bea282793694e878d755a4639fb206f53e0c) | main · `efd7bea28279` | 本提交未见独立许可 | 独立评估与审批人资格 |
| 4 | `eios` | [entity-core/eios](https://github.com/entity-core/eios/tree/a81602dbe36bbad689cd7610acac22d2b3c62b1d) | main · `a81602dbe36b` | [CC BY 4.0](https://github.com/entity-core/eios/blob/a81602dbe36bbad689cd7610acac22d2b3c62b1d/LICENSE) | 任务完成与问题解决 |
| 5 | `NocoCRM` | [nocobase/NocoCRM](https://github.com/nocobase/NocoCRM/tree/536866ff8593f032fdc946fed0c4d5850472d26f) | main · `536866ff8593` | [NocoBase License](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/LICENSE.txt) | 销售跟进与审批建议 |
| 6 | `bkn-studio` | [openbkn-ai/bkn-studio](https://github.com/openbkn-ai/bkn-studio/tree/f53d1e0e2f1097df21188f4fc54584748e036efb) | main · `f53d1e0e2f10` | [OpenBKN License](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/LICENSE) | 试算、组合主键与行顺序 |
| 7 | `bkn-engineering` | [openbkn-ai/bkn-engineering](https://github.com/openbkn-ai/bkn-engineering/tree/c1422794002d64e0a6b6fef5a8e4641ef06421ce) | main · `c1422794002d` | [Apache-2.0](https://github.com/openbkn-ai/bkn-engineering/blob/c1422794002d64e0a6b6fef5a8e4641ef06421ce/LICENSE) | 业务用例模板与验收 |
| 8 | `paperclip` | [paperclipai/paperclip](https://github.com/paperclipai/paperclip/tree/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d) | master · `dcf997ccaaa2` | [MIT](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/LICENSE) | 执行结果未知时转人工核实 |
| 9 | `Oryh` | [AIE-enginehub/Oryh](https://github.com/AIE-enginehub/Oryh/tree/6d817f4f27ac565df1541c7a6fc3549dc8b461b2) | main · `6d817f4f27ac` | [Apache-2.0](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/LICENSE) | 规则版本与状态差分 |
| 10 | `flowwink` | [magnusfroste/flowwink](https://github.com/magnusfroste/flowwink/tree/d03dc25375416c08395a3b4f76dc013fa9becb7b) | main · `d03dc2537541` | [MIT](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/LICENSE) | 消息中不固化执行结果 |
| 11 | `Sico` | [microsoft/Sico](https://github.com/microsoft/Sico/tree/10b3805cc757ef19731e23f92840a13665e3ce9e) | main · `10b3805cc757` | [MIT](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/LICENSE) | 经验增删、标记与淘汰 |
| 12 | `open-mercato` | [open-mercato/open-mercato](https://github.com/open-mercato/open-mercato/tree/3d263f3a29c47278af43f563e059161875402dc6) | main · `3d263f3a29c4` | [核心 MIT，企业版另计](https://github.com/open-mercato/open-mercato/blob/3d263f3a29c47278af43f563e059161875402dc6/LICENSE) | 批准内容与当前报价比对 |
| 13 | `cezar` | [open-mercato/cezar](https://github.com/open-mercato/cezar/tree/e0f35ff1248555365305b297a859381a03be2292) | main · `e0f35ff12485` | [MIT](https://github.com/open-mercato/cezar/blob/e0f35ff1248555365305b297a859381a03be2292/LICENSE) | 把审查绑定到代码版本 |
| 14 | `common-domain-model` | [finos/common-domain-model](https://github.com/finos/common-domain-model/tree/b923bba2a3f4c83703a3597f6ee22d7c095ae6c6) | master · `b923bba2a3f4` | [Community Specification 1.0](https://github.com/finos/common-domain-model/blob/b923bba2a3f4c83703a3597f6ee22d7c095ae6c6/LICENSE.md) | 领域事件与前后状态 |
| 15 | `rune-dsl` | [finos/rune-dsl](https://github.com/finos/rune-dsl/tree/faaffc50bbce7caa8a0b8252d1407010404d2dbf) | main · `faaffc50bbce` | [Apache-2.0](https://github.com/finos/rune-dsl/blob/faaffc50bbce7caa8a0b8252d1407010404d2dbf/LICENSE) | 生成前置条件和后置条件 |
| 16 | `rattle` | [anthropics/rattle](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56) | main · `3237c1496bb7` | [Apache-2.0](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/LICENSE) | 契约、边界与可信假设 |

**额外产品制品**　NocoBase 把 Core、Studio 和具体业务应用分开介绍。在本次查阅的官方公开渠道未找到对应 Studio CE 的独立源码仓库，另从官方分发渠道归档了 `nocobase/studio-ce` 的 Linux ARM64 镜像，未运行。下文对 Studio 的判断只引用[产品分工](https://docs.nocobase.com/zh-CN/faq/core-and-studio/)和[安装说明](https://docs.nocobase.com/zh-CN/getting-started/quick-install-studio/)，不拿 Core 的代码证明 Studio 内部实现。

## 一、设计业务时，谁写下验收条件

### 07　BKN Engineering ｜ 可直接用作评审材料

[场景用例](https://github.com/openbkn-ai/bkn-engineering/blob/c1422794002d64e0a6b6fef5a8e4641ef06421ce/skills/bkn-requirement/assets/scenario-test-case-template.md#L1-L22)要求业务人员写角色、输入、预期结果、证据和反例。[交接材料](https://github.com/openbkn-ai/bkn-engineering/blob/c1422794002d64e0a6b6fef5a8e4641ef06421ce/skills/bkn-requirement/assets/bkn-creator-handoff-template.md)让下一组人能看见哪些事情已经确认。[建模验收](https://github.com/openbkn-ai/bkn-engineering/blob/c1422794002d64e0a6b6fef5a8e4641ef06421ce/skills/bkn-ontology-builder/assets/final-gate-template.md#L1-L20)把阻断项、未确认项和剩余风险分开，允许给出通过、警告、失败。

**可直接做**　用该模板开第一次业务评审会，分析人先写期望，再让构建者设计实现。以下是按这个方法为 Cognitive 股权穿透写的用例，内容由本轮研究整理。若分发原模板或改编件，随附许可、[NOTICE](https://github.com/openbkn-ai/bkn-engineering/blob/c1422794002d64e0a6b6fef5a8e4641ef06421ce/NOTICE)及变更说明。现有 Cognitive Skill 有自己的输入、页面绑定与发布条件，外部 Markdown 文件不会自动成为可运行技能。

| 谁、什么范围 | 要做什么 | 预期与证据 | 必须挡住的反例 |
|---|---|---|---|
| 有权的调查员，固定测试图、指定目标和层数 | 查林甲对青川制造的权益 | 直接 25%，经青川集团 80% × 60% 得 48%，合计 73%。保留逐边来源、计算范围及截断提示 | 在画布缺中间节点时仍把全库的 73% 当作画布结果，或从比例直接断言法律身份 |
| 只获准看当前案件的经办人 | 把已核实的信息提交为甲案变更建议 | 仅甲案多一条提案，乙案无变化。重复提交有同一业务效果 | 只靠同一厂房定位案件，或把提交当作批准 |

比例来自本地样例图。缺节点、截断和法律身份属于建议增加的业务验收要求，不能由本次正常路径的结果推出。

### 01　Continual Company OS ｜ 借鉴业务动作的失败语义

[Company Model](https://github.com/continual-ai/company-os/blob/2439aa7cd7ac72aef4576ed5ee87c6d205367606/README.md#L101-L116)以对象、关联、接口、查询和操作组织企业应用。[线索转商机](https://github.com/continual-ai/company-os/blob/2439aa7cd7ac72aef4576ed5ee87c6d205367606/apps/company-os/src/modules/sales/server/convert-lead.ts#L12-L49)检查已关联的商机是否还存在，并校验变更版本。[存储测试](https://github.com/continual-ai/company-os/blob/2439aa7cd7ac72aef4576ed5ee87c6d205367606/apps/company-os/src/modules/sales/server/operations-database.test.ts#L54-L86)让事件写入失败，验证失败回滚，也检查重复转换和原商机已删除的情形。这是上游测试的设计，本轮未执行该套件。

**采用判断**　Cognitive 第一个原生 CRM 动作可以沿这三个问题验收。悬空引用究竟允许重建还是转人工，应由销售负责人决定。[部署说明](https://github.com/continual-ai/company-os/blob/2439aa7cd7ac72aef4576ed5ee87c6d205367606/docs/deployment.md#L5-L16)明确披露项目内的宽访问范围，不能据此推断分支机构、客户级隔离已经具备。

### 02　NocoBase Core 与 Studio ｜ 借鉴应用交付与日常运行分开

[官方产品分工](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/README.zh-CN.md#L190-L200)明确已发布的应用独立运行，日常请求无需经过 Studio。按我们的职责划分，该 Studio 的工程协作部分更接近 Forge。Core 的 [运行记录访问](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/packages/plugins/app-plugin-agents/server/core/runs/access.ts#L10-L24)区分参与者、私有运行、主体可见性，[结果交付](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/packages/plugins/app-plugin-agents/server/providers/agents.ts#L615-L640)还有权限检查位置。[评论授权测试](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/packages/plugins/app-plugin-agents/tests/comment-runner-consent.test.ts#L76-L183)覆盖旧授权失效与新评论。实测只调用了参与者判定函数。

**采用判断**　Workspace 要能在构建环境停机时继续处理已发布工作。助手异步返回结果时重查可见范围，历史参与记录不能保证调岗后仍有权限。[社区版条款](https://github.com/nocobase/nocobase/blob/3dac135e164f9891c6b8919858219ab5f1744cb8/LICENSE.txt#L67-L75)对界面标识和部分面向公众的 AI 平台服务有条件，先研究设计，暂不引入源代码。

### 05　NocoCRM ｜ 借鉴岗位协作，收紧审批例外

[审批审阅](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/ai/skills/approval-review/SKILL.md#L23-L27)和[商机跟进](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/ai/skills/opportunity-follow-up/SKILL.md#L133-L137)写有五条相同的标准，折扣示例默认 10%，允许公司规则覆盖。本轮比较了两份实际文件。[上游测试](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/tests/logic/approval-standards.test.ts#L20-L41)用文字一致性防止分歧。[建议](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/server/providers/crm/approval-review.ts#L29-L41)按审批人产生。[审批人选择](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/server/providers/crm/approvals.ts#L209-L233)及[资格处理](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/server/providers/crm/approvals.ts#L262-L277)对没有其他人选的情况保留了自审路径。

**采用判断**　让销售与审批助手引用同一个生效规则版本。把“折扣严格超过 15%”写进销售方案，由服务端执行，两份提示词只解释判断理由。只剩本人时进入例外队列。该选择取决于企业的审批分工。[许可](https://github.com/nocobase/NocoCRM/blob/536866ff8593f032fdc946fed0c4d5850472d26f/LICENSE.txt#L67-L75)也要单独核对。

### 06　BKN Studio ｜ 借鉴试算预览，避免按行号归属结果

[逻辑属性试算](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/src/modules/knowledge-network/services/object-type-logic-property-trial.service.ts#L51-L64)有按下标对应结果并检查数量的路径，数量一致仍可能错序。[显示用行键](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/src/modules/knowledge-network/lib/object-type-instance-identity.ts#L8-L18)连接主键值，[结构化身份](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/src/modules/knowledge-network/lib/object-type-instance-identity.ts#L48-L67)则能保留主键分量。本地调用发现 `(office::north, 42)` 与 `(office, north::42)` 结构不同却得到相同行键。此结果限于该前端函数，不能据此断言服务端串户。

**采用判断**　试算、落库和结果回显都带有类型的对象标识、案件标识和版本，错序时按标识重排，缺失或重复时停止。上游有[模拟开关](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/src/modules/knowledge-network/services/shared/runtime.ts#L55-L59)与[合成试算路径](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/src/modules/knowledge-network/services/object-type-logic-property-trial.service.ts#L87-L114)，本次未采用合成结果，也没有由此推断某个部署正在使用模拟数据。[托管、多租户和 OEM 条款](https://github.com/openbkn-ai/bkn-studio/blob/f53d1e0e2f1097df21188f4fc54584748e036efb/LICENSE#L108-L125)需预先核对。

## 二、办一笔业务时，谁决定、谁执行、谁确认

### 09　ORYH ｜ 现在就能用于离线验收

[发布业务规则](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/app/api/business_rules.py#L668-L736)时处理前一版生效期，[按日查有效版](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/app/api/business_rules.py#L816-L846)会处理同日再次发布。[待处理报价查询](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/app/api/sales.py#L430-L457)能查出已提交、没有开放待办的单据。[价格测试](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/tests/test_price_rules.py#L266-L278)还覆盖折后 49.995 显示为 50、实际低于底价的情况。

**实测**　在隔离数据库发布“折扣超过 15% 需审批”的规则，提交 84,000 元与 85,000 元两张报价，二者均记为已提交，均在无待办清单。主动建立第一张待办后，只剩第二张。给第一张任务显式写入的规则版本仍可读出。这里调用的是业务接口，未调用代理。上游[示例编排](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/tests/test_example_quotation_flow.py#L63-L82)不能证明语言模型会正确分派审批。

**可直接做**　[diff](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/scripts/agent_eval.py#L424-L441)给出创建、更新、删除记录，[state_checks](https://github.com/AIE-enginehub/Oryh/blob/6d817f4f27ac565df1541c7a6fc3549dc8b461b2/scripts/agent_eval.py#L608-L664)检查必改、禁改和具体对象。我们用原函数核对了 Cognitive 两组尽调前后记录，反向预期能发现串案。可用于研究侧回归。通用比较会忽略部分版本时间列，并对文字、数值作宽松比较。办案主键、版本、金额、权限和外部回执要另作精确校验。[结果及脚本](validation.md)

### 12　Open Mercato ｜ 借鉴批准后再比对业务对象

[审批要求来源](https://github.com/open-mercato/open-mercato/blob/3d263f3a29c47278af43f563e059161875402dc6/packages/core/src/modules/sales/lib/publicQuoteTenantScope.ts#L95-L102)限定可信输入。[报价放行判断](https://github.com/open-mercato/open-mercato/blob/3d263f3a29c47278af43f563e059161875402dc6/packages/core/src/modules/sales/lib/publicQuoteTenantScope.ts#L165-L202)重新查审批记录，对照主体、客户、币种、已批金额、运费和当前总额。[测试](https://github.com/open-mercato/open-mercato/blob/3d263f3a29c47278af43f563e059161875402dc6/packages/core/src/modules/sales/lib/__tests__/quoteApprovalRequirement.test.ts#L113-L160)包含仅超出一个最小货币单位的情况。

**采用判断**　这是买方金额上限。卖方折扣恰好可能相反，84,000 元获批后降到 80,000 元，对买方更便宜，对卖方折让却更大。借用重新核对的时机，规则由本企业定义。注明商品、数量、税费、账期和适用方向，改动关键字段重判。[仓库说明](https://github.com/open-mercato/open-mercato/blob/3d263f3a29c47278af43f563e059161875402dc6/README.md#L364-L368)区分核心与企业模块，现阶段只读对照。

### 08　Paperclip ｜ 借鉴批准内容与外部回执分开

[人工决策](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/server/src/services/tool-action-review.ts#L30-L42)与[记住批准的选项](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/server/src/services/tool-action-review.ts#L161-L172)分别处理。[执行入口](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/server/src/services/tool-gateway.ts#L12280-L12304)核对批准时的参数与调用身份，早期未明确允许自动执行的批准不能直接重放。[审批归属测试](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/server/src/__tests__/tool-gateway-action-approvals.test.ts#L450-L466)涉及改派。[中断处理](https://github.com/paperclipai/paperclip/blob/dcf997ccaaa2f917ad99e20bf7f8e0b64ab2491d/server/src/services/tool-review-interruption.ts#L29-L48)会记录失败及 `tool_execution_outcome_unknown`，要求先核对外部系统。

**采用判断**　遇到客户邮件发送后网络断开，明确告诉销售“投递结果待核实”，分给有权限的人查发件回执。确认未投递再处理重发。界面不要从通用的 failed 推出邮件一定没发出。外部系统无法按业务编号查证时，不开放无人值守的重复投递。

### 10　FlowWink ｜ 轻量结果处理函数值得复用

[执行错误提取](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/supabase/functions/_shared/execute/run-outcome.ts#L1-L18)区分传输成功与业务拒绝。[待办结果翻译](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/src/lib/staged-action-outcome.ts#L139-L190)和[持久化处理](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/src/lib/staged-action-outcome.ts#L211-L230)把当前结果与聊天记录分离。直接调用原 TypeScript 函数，验证成功响应中仍可报告业务失败，批准与执行不同，结果中带错误也按失败处理。用例中的持久化结果只留下操作 ID。

**采用判断**　适合拿这组函数做前端适配试验，先核对 Cognitive 的状态定义。查不到一条记录可能是撤权、删除、过期或网络失败，不能一概显示为已过期。清掉结果字段也不等于处理了所有敏感参数。页面和聊天都应按当前权限重读同一回执。

**演化的反例**　[结果回看](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/supabase/functions/_shared/pilot/handlers.ts#L1836-L1894)考虑时间差，但上下文里有 500 条浏览及 50 条线索等查询上限。[负反馈标记](https://github.com/magnusfroste/flowwink/blob/d03dc25375416c08395a3b4f76dc013fa9becb7b/supabase/functions/_shared/pilot/handlers.ts#L1920-L1925)使用内部样本和比例条件。这能提示调查方向，不能据此认定某个技能提高了所有客户的成交率。

## 三、经验如何成为组织的决定

### 03　Node-Features Company OS ｜ 借鉴自报、复核、最终决定分开

[评估编排](https://github.com/Node-Features/company-os/blob/efd7bea282793694e878d755a4639fb206f53e0c/apps/companyd/internal/application/me_evaluation.go#L28-L54)标记自报结果。[评估函数](https://github.com/Node-Features/company-os/blob/efd7bea282793694e878d755a4639fb206f53e0c/apps/companyd/internal/departments/monitoringevaluation/evaluate.go#L12-L46)将样本不足与失败区分开。实跑四项上游 Go 测试通过。该版本以少于 3 个样本和 80% 为内部判断条件，不能移植为授信验收标准。[审批存储](https://github.com/Node-Features/company-os/blob/efd7bea282793694e878d755a4639fb206f53e0c/apps/companyd/internal/adapters/persistence/supabase/pending_repo.go#L99-L129)拒绝申请者自审与非人审批，保留合法审批人后续处理的机会。

**采用判断**　与 NocoCRM 的无人可选例外对照，Cognitive 应在岗位设计时询问“只有一位主管时交给谁”。建议高后果业务冻结自动执行，指定限时代理人或升级处理。[项目阶段说明](https://github.com/Node-Features/company-os/blob/efd7bea282793694e878d755a4639fb206f53e0c/README.md#L539-L546)与仓库许可现状都不支持直接引入为企业底座。未跑数据库审批集成套件。

### 04　EIOS ｜ 可用于管理评审的问题清单

Entity Core / Valto Loikkanen 的规范草案将[建议与决策](https://github.com/entity-core/eios/blob/a81602dbe36bbad689cd7610acac22d2b3c62b1d/spec/eios-1.0-master-documentation.md#L1842-L1854)、[学习与采纳](https://github.com/entity-core/eios/blob/a81602dbe36bbad689cd7610acac22d2b3c62b1d/spec/eios-1.0-master-documentation.md#L2060-L2082)、[工作完成与问题解决](https://github.com/entity-core/eios/blob/a81602dbe36bbad689cd7610acac22d2b3c62b1d/spec/eios-1.0-master-documentation.md#L2180-L2228)分开讨论。它给出描述企业活动的方法，本次未取得可据此验证运行效果的服务。

**采用判断**　Evolution 里要有人回答“谁采纳了建议，何时回看，问题是否复发”。将值班主管排进审批表算执行完成。等待时间下降、退回率没有恶化才有理由继续试用。采纳记录可以关闭，效果仍可处于观察中。只用必要概念，引用或改编规范时按 CC BY 4.0 署名。

### 11　Microsoft Sico ｜ 可单独试用经验变更模块

[经验学习入口](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/core/app/biz/task_runtime/events/subscribers/experience_learning.py#L208-L244)筛选轨迹。[变更集](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/core/app/experiences/playbook/delta.py#L23-L45)支持添加、标记、更新和移除。[淘汰规则](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/core/app/experiences/playbook/model.py#L241-L261)与[应用变更](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/core/app/experiences/playbook/model.py#L388-L421)分开。实跑原模块发现未知标签被丢弃，标为有害的建议在容量未超限时仍保留，缩小容量后才被清退。

**采用判断**　把“回答股权问题时先报计算范围”作为候选经验试验。危险建议需要立即停用，不能等容量满。制度原文、办案证据和批准记录独立保留，不进入经验淘汰池。[路线图](https://github.com/microsoft/Sico/blob/10b3805cc757ef19731e23f92840a13665e3ce9e/README.md#L118-L122)不能当作端到端评估已完成的证明。

## 四、软件需要变化时，如何保住原来的业务约定

### 13　Cezar ｜ 可作为独立研发工具候选

[工程工作流](https://github.com/open-mercato/cezar/blob/e0f35ff1248555365305b297a859381a03be2292/README.md#L198-L214)在独立工作目录中交替进行代理修改与命令检查，供人审阅差异和建立草稿合并请求。[发布审查意见](https://github.com/open-mercato/cezar/blob/e0f35ff1248555365305b297a859381a03be2292/packages/cezar/src/managers/review-publish-receipts.ts#L487-L510)时比对实际代码提交，[版本变化测试](https://github.com/open-mercato/cezar/blob/e0f35ff1248555365305b297a859381a03be2292/packages/cezar/src/managers/review-publish-receipts.test.ts#L282-L300)及[回执不确定测试](https://github.com/open-mercato/cezar/blob/e0f35ff1248555365305b297a859381a03be2292/packages/cezar/src/managers/review-publish-receipts.test.ts#L188-L201)体现了对陈旧结论与重复发布的处理。

**采用判断**　Forge 可以先让工程团队在隔离仓库评估 Cezar，交接业务验收用例编号、代码版本和测试结果。本次没有启动编码代理。代码审查意见已发布、软件已部署、指定渠道规则已生效是三件需要分别举证的事。

### 14　FINOS Common Domain Model ｜ 借鉴事件语义

[业务事件构造](https://github.com/finos/common-domain-model/blob/b923bba2a3f4c83703a3597f6ee22d7c095ae6c6/rosetta-source/src/main/rosetta/event-common-func.rosetta#L2113-L2146)让意图、指令、事件日、生效日与变化后的交易状态出现在同一份描述中。一条指令可能产生多个后续状态。[部分终止示例](https://github.com/finos/common-domain-model/blob/b923bba2a3f4c83703a3597f6ee22d7c095ae6c6/examples/src/test/java/org/finos/cdm/example/functions/CreatePartialTerminationEventTest.java#L150-L174)展示怎样检查交易变化后的数量和付款。

**采用判断**　当财务负责人今天批准下周生效的折扣制度，记录做决定的日期、生效日期、影响哪些单据，以及旧单要不要重批。仅在实际对接相关金融产品时评估采用 CDM 模型。本次没有将衍生品模型扩展为通用 CRM 本体。[历史版本说明](https://github.com/finos/common-domain-model/blob/b923bba2a3f4c83703a3597f6ee22d7c095ae6c6/NOTICE.md)与规范许可一起阅读。

### 15　FINOS Rune DSL ｜ 借鉴生成可检查的函数

[Java 函数生成器](https://github.com/finos/rune-dsl/blob/faaffc50bbce7caa8a0b8252d1407010404d2dbf/rune-lang/src/main/java/com/regnosys/rosetta/generator/java/function/FunctionGenerator.java#L351-L390)按模型生成前置条件、计算、适用的返回对象校验与后置条件。[条件测试](https://github.com/finos/rune-dsl/blob/faaffc50bbce7caa8a0b8252d1407010404d2dbf/rune-integration-tests/src/test/java/com/regnosys/rosetta/generator/java/condition/DataTypeConditionTest.java)展示如何验证生成后的行为。CDM 提供特定领域含义，Rune 负责描述和生成，两者可分开评估。

**采用判断**　Forge Modeler 应允许业务方先给出输入条件、预期结果和不能改变的行为。已有 Java 与 CDM 交付要求时再试工具链。一般销售规则沿用 Cognitive 的 Function 和 Action，避免同时维护两套业务定义。本轮没有编译生成器。

### 16　Anthropic Rattle ｜ 学习独立契约，保留实验边界

[编译器示例](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/src/lib.rt#L24-L37)把解释执行希望得到的文字与编译程序实际应打印的文字联系起来。要让“生成出来的软件符合原意”可以被检验，必须有一份独立表达的原意。[可信假设](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/docs/THREAT_MODEL.md#L7-L30)及[限制](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/docs/THREAT_MODEL.md#L51-L65)说明检查边界，[项目警示](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/README.md#L68-L84)明确不建议生产使用。

**本地验证**　运行 AnTT 判断器的测试目标，86 项通过。另复跑 [Cognitive 规则实验](../../reports/rattle/README.md)，四种写法都可激活，两种错误写法分别在 100、101 露出差异。后一项是 Cognitive 自己的有限输入测试，没有用 Rattle 证明 Cognitive 正确。输出相同的两次运行依然可能读取不同的依赖。

**采用判断**　让业务方先写“严格超过”和“其他入口保持原行为”，交给不同的人或程序检查。保留失败输入和实际读取来源。暂不将 Rattle 接入生产执行或作为可信裁判。

## 五、三个容易做错的设计决定

| 具体决定 | 项目之间的差异 | Cognitive 建议 |
|---|---|---|
| 谁能批准自己的申请 | NocoCRM 在人选耗尽时留例外。Node-Features 的该路径明确拒绝 | 报价超权与尽调封卷保留独立复核。人选不足由业务负责人指定替补，不能由助手自批 |
| 保存哪个版本 | ORYH 按日查规则，同日重发有最新版。Cezar 的审查绑定具体提交。CDM 区分事件日与生效日 | 历史记录保留当时的适用版本与选择依据，执行前复核本人当前资格。两者冲突时暂停并转交 |
| 何时算完成 | FlowWink 区分批准和执行。Paperclip 暴露外部结果未知。EIOS 追问问题是否解决 | 报价审批、发件回执与客户等待时间各有证据。未取得证据就保持待核实，不能用模型口述补齐 |

以上建议限定在本轮对照的业务路径。若后续上游提交、许可文本、目标客户审批政策或部署方式改变，重新核对受影响项。
