# 12　nCino 深读：把"贷款作业"做成一套可编排的字段系统

2026-12-13 · E-NC-02 / 03 / 04 · 事实 A（两套 API 契约）＋ B（10-K、官方文档）＋ C（7 张界面图）｜推断 D｜建议 E｜验证 V11

一句话：nCino 不是"更聪明的尽调工具"，而是**把银行的贷款作业流程变成可配置的字段与状态机**；它对受益所有人的真正贡献不在判断，而在把"不透明度"做成机器可读的三个字段。

> 前置：[06 案头卡](06-nCino.md)（年审沿用材料的单点问题）、[00 研究协议](../专题/00-研究协议与证据口径.md)（四层口径）、[07 六视角矩阵](../专题/07-六视角研究矩阵.md)（nCino 行已上调）、[01 Sayari](01-Sayari.md)（对照：判定层强）。

**为什么补这篇。** 06 号卡只靠一篇 Emprise Bank 案例，答的是"年审能不能沿用材料"这一个问题；对"它长什么样、怎么建模、能不能抄"三个问题没有证据。本轮换了入口：营销站 `www.ncino.com` 依旧 25 秒超时、`web_fetch` 被 robots 明确拒绝，但**开发者文档站 `developer.ncino.com` 与 `docs.fullcircl.com` 完全可达**（提供 `llms.txt` 索引与 `.md` 原文），SEC EDGAR 也取到了 FY2026 10-K。证据等级因此从"一篇案例"升到 A+B+C。

## 一、公司事实（B：10-K，FY2026 截至 2026-01-31）

| 项 | 数值 | 备注 |
|---|---|---|
| 总收入 | FY2024 $476.5M → FY2025 $540.7M → FY2026 $594.8M | CAGR 11.7% |
| 订阅收入 | $409.5M → $469.2M → $523.1M | CAGR 13.0%，占 FY2026 收入 88% |
| 净利润 | $(42.3)M → $(37.9)M → **+$5.2M** | FY2026 首次转正 |
| 客户数 | **2,700+**（FY2026 末） | 社区银行起家，2014 上探企业级，2017 出海 |
| 无机收入 | FY2026 含 $17.3M | FullCircl 前三季度 + Sandbox Banking（2025-02-07 起并表） |
| 销售人力 | 美国 185 + 海外 131 | 企业级客户靠 Accenture / Deloitte / PwC 交付 |

两句最值钱的原文：**①"Fundamental elements of the nCino Platform are built on Salesforce"**，AWS 只当云基础设施层——对象模型、权限、审计都继承 Salesforce 元数据；**②七年买了七家**：SimpleNexus（按揭 POS）、DocFox（开户）、FullCircl（企业数据与合规）、ILT、Visible Equity（分析）、FinSuite、Sandbox Banking（集成）。后文很多"能力"其实是**买来的第二套系统**，不是长出来的。

## 二、产品地图：一个作业面 + 两个买来的能力面

```
nCino Platform（Salesforce 上的作业面）
├─ 商业 / 小企业 / 消费贷：Opportunity → 授信 → 文档 → 放款 → 存续
├─ Mortgage（SimpleNexus）：借款人端申请 → 材料 → 放款
├─ 开户（DocFox）
└─ 集成层（Sandbox Banking / Integration Self Service）
        ↑ 配置化接入第三方：VOI/VOA、征信、行业数据

参考数据与合规面：FullCircl（原 DueDil）
   company / officer / ownership / UBO / PEP·Sanctions / credit report / monitoring

抵押电子档案面：nCino eVault
   eNote + MERS eRegistry + transaction + audit log + webhook
```

三面各有自己的 API 与鉴权：eVault 用 OAuth2 + per-org auth code；FullCircl 用 `X-AUTH-TOKEN` API Key，**base URL 还挂在 `duedil.io/v4`**——收购痕迹直接留在域名上。这是给我们的第一条警示：**能力靠买，接口就会分裂**。

## 三、界面证据：7 张图，每张只证明一件事

![贷款详情页](../data/evidence/ncino/screenshots/02-loan-detail-cre.png)

**贷款详情（`Port City Coffee - CRE Purchase`，700×470）。** 一级导航 Home / Charter / Opportunities / Leads / Relationships / Documents / Deposits / Treasury Service / Loans / Reports / Dashboard；二级页签 Loan Details / Covenants / Forms / Approvals / Decision History；正中一条阶段条，右侧 `Loan Amount $2,200,000.00`、`Expected Close Date 12/3/2020`；下方 **Loan Stage History** 用堆叠柱按天显示各阶段停留时长。

证明：作业对象是**贷款（Loan）而非企业**，页面骨架是"阶段 + 表单 + 审批 + 时间"。与我方"以授信本体当状态中枢"是两种世界观——它按**流程节点**组织，我方按**业务对象**组织。（第三方评测站收录的 2020 年前后界面，非现版。）

![关系仪表盘](../data/evidence/ncino/screenshots/03-relationship-dashboard.png)

**关系仪表盘（684×521）。** `Banking Advisory Summary` + `Relationship Risk Status`；右侧三张指标卡：`Loan Delinquency 35 day overdue`、`Covenants 2 of 4`、`Relationship Financial Indicators`（`Debt Service Coverage Ratio 1.23`、`Liquidity 2.1`）；左下 `Industry Insights` 浮层给行业风险分（Overall 7.1 High / Structural 2.5 Low / Growth 5.3 Medium / Sensitivity 8.0 High）。

证明：它的"风险"是**指标卡 + 外部行业分**，不是"证据链 + 陷阱检测"。DSCR 1.23 直接上屏，没有口径与算法说明——**这正是我方定点算子与事实引用要补的位**。

![贷后监控](../data/evidence/ncino/screenshots/04-credit-monitoring-industry.png)

**贷后监控（554×413）。** `Credit Monitoring` 页签内嵌第三方行业情报，左面板给 MACS 行业码、风险总分、四维子分与 Key Takeaways。

证明：外部数据是**嵌进作业页的第三方卡片**。对比 Sayari"把第三方源标成 `3rd Party Data` 并进同一张关系图"，nCino 是"**把别人的结论贴到我的页面上**"。

![集成自助配置](../data/evidence/ncino/screenshots/05-integration-self-service.png)

**集成自助配置（2148×1234）。** `Settings → Integration Self Service`，列表按类型给出 `Desktop Underwriter`（Enabled）、`Loan Product Advisor`（Enabled）、`Core Logic`（Disabled），右上 `+ Add`；提示"Integrations apply to all regions, branches, and loan officers unless overridden"。

证明：第三方能力是**按机构 / 区域 / 分支机构 / 信贷员四级作用域配置**的——接入不写代码，配置即上线。

![借款人端](../data/evidence/ncino/screenshots/06-borrower-assets-liabilities.png)

**借款人端（1604×774）。** `Assets & Liabilities` 步骤"Help us understand your finances"，一键连接银行账户或手工录入，连接结果回写到贷款文件。

证明：客户侧数据采集是**流程内嵌**的（borrower-permissioned），拿到的是一手账户数据——比"买第三方报告"更接近我方的流水管道。

![eVault API 配置](../data/evidence/ncino/screenshots/01-evault-api-settings.png)

**eVault API 配置（1899×770）。** `Settings → API Integrations`，选定集成后显示 `Client ID`、`Client secret`（隐藏 + 重置），下方按 **Org（Staging / Production / Demo）逐行给 `Enabled` 开关与 `Auth code`**。

证明：**多机构隔离是产品级设计**——一个 Client ID 对多个 Org，每 Org 一个授权码、一份端点白名单。这是多租户银行系统里最容易被低估的一层。

![定价情景](../data/evidence/ncino/screenshots/07-pricing-raroc.png)

**定价情景（1420×1320，产品页营销资产）。** `Fixed P&I Scenario with 2%`，输出 `RAROC 16.89%`、`Net Interest Income $73,879.53`。

证明：它把**定价与资本回报**做进了作业流（RAROC 是银行内部资本回报口径）。这块我方没有，属"可以不做但要承认"的能力。

## 四、六视角：三强三弱

### 4.1　元模型：三层互不相通的对象宇宙

| 层 | 对象 | 证据 |
|---|---|---|
| 作业层 | Loan / Applicant / Covenant / Collateral / Task / Document / Approval | C（界面）＋ B（10-K 描述工作流） |
| 参考数据层 | Company / Officer / Shareholder / UBO / Ownership path / Monitoring event | **A**（FullCircl OpenAPI） |
| 档案层 | eNote（guid、MIN、controller、location、secured party）/ Transaction / Audit log / Webhook | **A**（eVault 端点清单） |

三层之间**没有统一本体**：作业层的 Loan 与参考数据层的 Company 靠"集成"连接，不在同一张图里。这是与 Sayari（一张 World Model 通吃）最根本的差别，也解释了它的关系穿透为什么必须外挂。

### 4.2　数据集成：配置式接入 + 双鉴权

- **配置式**：Integration Self Service 选 Type + Vendor + 凭据 + Environment，按 region / branch / loan officer 生效（C）。
- **契约式**：FullCircl 30 QPS 限流、`offset/limit` 分页（上限 50）、错误码分层（401 未授权 / 403 无模块权限 / 429 六种配额码，含 `PEPS_AND_SANCTIONS_OVER_QUOTA`）（A）。
- **双鉴权**：eVault = OAuth2 `authorization_code` + Basic(client_id/secret) + per-org `auth code`；FullCircl = `X-AUTH-TOKEN` API Key（A）。
- **文档自相矛盾（事实）**：eVault 同页写"Tokens are good for 5 minutes"，示例响应却是 `"expires_in": 3600`。一处矛盾就否掉了"文档即契约"——事实层必须写采集时间与版本。

### 4.3　本体：薄，但有一处极硬的字段设计

nCino 没有公开的业务本体（记"空"），但 FullCircl 的 UBO 端点把"不透明度"直接做成了字段（A，`/ubos`）：

| 字段 | 含义 | 为什么重要 |
|---|---|---|
| `degreeOfSeparation` | 公司与 UBO 之间的**最少跳数** | 把"几层"从视觉变成可筛、可排的属性 |
| `anomalyCount` + 两类异常 | `ownershipDataConflict`（PSC 与股东数据不一致，或合计持股 >100%）、`ownershipDataIncomplete`（关键持股人缺失） | 把"数据不可信"做成**枚举值**，可驱动拦截 |
| `detectedCountries` | 所有权路径上经过的国家（去重） | "辖区盲区"的机器可读版本 |
| 默认阈值 | 取 ≥10% 的 UBO；若最高持股 <10% 仍纳入 | 一条**例外规则**，避免小比例架构漏掉实际控制人 |
| 上限 | 100 个 UBO，超出"通常人工复核" | 承认算法边界，把极端情况交人 |

算法逐层相乘：A 持 B 50%、B 持 C 60% → A 持 C 30%（A，文档例子）。

**对照**：Sayari 把"几跳、辖区、数据冲突"摊在 Explore 画布上让人肉看（C）；FullCircl 把它变成三个 JSON 字段（A）。同一需求，两种成熟度——这是可以抄的位。

### 4.4　DDD：职责边界清楚在"面"上，不在"服务"上

三个面职责不重叠、各自鉴权与配额（A）；但**服务级边界不可见**：Salesforce 上的对象触发器、Apex、外部服务怎么分工，文档不写（D）。替代解释：也可能"平台"只是一层 Salesforce 打包应用，重逻辑都在客户侧配置里——因为 10-K 强调"可配置"而非"自研引擎"。

### 4.5　LLM：说法很多，边界没写

10-K：`explainable AI, predictive capabilities, and generative AI`，以及 "Dual Workforce"（机器干活、人做关系）（B）。文档站导航里有 **`AI Platform`** 与 **`nCino MCP`** 两个空间，但 `/ai/llms.txt` 404、`/platform/llms.txt` 302 回首页——**入口存在，内容未公开**。

所以**不能**说它"用 LLM 做授信判断"；只能说它把 AI 当平台叙事，并已为 AI 单开文档空间与 MCP 入口。后者本身是 2026 年的强信号：**给 agent 用的接口正在成为产品的一等公民**。

### 4.6　Harness：这一项 nCino 是全场最强（A 级）

eVault 几乎是一份"运行控制"范本：

- **每次状态变更都是一个 transaction**：`register` / `change-status` / `change-data` / `deliver` / `transfer`，全部可查询。
- **append-only 审计**：`/enotes/{id}/audit-log`、`/audit-logs/{id}`，注册、转让、状态变更按时序留痕。
- **Webhook 有签名密钥、失败重试、每小时最多一封告警**（监听器须回 201）。
- **端点级授权**：每个 API Integration 单独勾可选端点；**机构级隔离**：每 Org 一个 auth code。
- **差量确认闭环**（FullCircl）：`/monitor/differences` 取变更 → `differences/acknowledge` 确认，KYC 监控可 start / stop。

连起来看：**变更即事件、事件即记录、记录需确认、权限到端点、隔离到机构**。这比任何 UI 截图都更能说明"它是给受监管机构用的"。

## 五、三方对照：谁强在哪一层

| 层 | nCino | Sayari | 我方（现状） |
|---|---|---|---|
| 作业流程 | **强**（阶段机、审批、任务、文档、定价/RAROC） | 弱（只到 Guide 工单） | 强（提案门禁、五管道、成文） |
| 参考数据/穿透 | 中（买来 FullCircl：UBO 字段化、监控、PEP/制裁） | **强**（世界模型 + 海量辖区源） | 弱（缺外部穿透） |
| 判定/评估 | 弱（指标卡 + 第三方行业分） | **强**（陷阱清单、GREEN/AMBER/RED、ESCALATE） | 中（`gapChip`，缺可量化评估） |
| 确定性计算 | 弱（RAROC 等，口径未公开） | 无 | **强**（`Fen` / `big.Rat` 定点） |
| 运行控制/审计 | **强**（事务 + 审计日志 + webhook + per-endpoint） | 中（可回放、quote 级引用） | 强（国密、门禁、5 年封存） |
| 部署形态 | SaaS on Salesforce（继承平台锁） | SaaS / 私有云 / 气隙 | 私有化 + 国密 |

一句话：**nCino 管"流程怎么走"，Sayari 管"结论敢不敢下"，我方管"数字算不算得准、报告封不封得住"**。三方没有正面撞车，撞的是"谁能把三层接起来"。

## 六、可落地的五条（E）

1. **受益所有人输出加三个字段**：`degreeOfSeparation`、`anomaly`（conflict / incomplete）、`pathCountries`。代价：图算法与数据质量规则改造；收益：从"看得见"变成"筛得出、拦得住"。
2. **阈值抄它的例外**：默认 ≥10%，但"最高持股不足 10% 时仍纳入"。代价：多一次排序判断；收益：避免小比例架构漏掉实际控制人。
3. **变更做成差量 + 确认**：`differences` → `acknowledge`，对应 `gapChip` 的"已确认"态。代价：引入快照与版本比对；收益：年度复核不必重跑全量。
4. **端点级授权 + 机构级隔离**：对外 API 按端点白名单授权，按机构发独立凭据。代价：网关与凭据管理改造；收益：多分行/多法人可直接复用。
5. **事务化审计**：状态变更统一成可查询事务 + 只追加日志 + 带签名 webhook。代价：事件模型要前置设计；收益：监管问"这条结论什么时候变的"能秒答。

## 七、不能照抄的三处

- **不要建在别人的元模型上**：它锁在 Salesforce（10-K 自述），对象、权限、审计跟着平台版本走。我方本体中轴必须自有。
- **不要靠收购拼能力**：两套鉴权、两个域名（`duedil.io` 还在用）、多套配额。买得快，接得乱。
- **不要信文档的每个字**：同页 `5 minutes` 与 `expires_in: 3600` 并存；小文件里就有一处，大系统只会更多。

## 八、缺口与下一步

- **未取到**：`AI Platform` / `nCino MCP` 两个文档空间（302/404）、营销站整页（robots 拒绝）——"AI 参与哪些判断"仍是 D。
- **图偏小**：02 / 03 / 04 是 550–700 px 的缩略图，够看清字段与分区，不够读数值细节；要清晰版需演示账号或官方媒体包。
- **新增 V11**：用 FullCircl 的三个 UBO 字段做我方输出的"机器可读不透明度"对照——同一批 30 家三层以上架构，比较"只有股权树截图"与"带 degree / anomaly / countries 字段"两种输出下，分析师判断一致率与复核耗时。设计见[验证实验设计](../data/验证实验设计.md)。

## 九、证据边界

- **A（契约）**：FullCircl OpenAPI（端点、字段、限流、错误码）、eVault 端点与鉴权、webhook 行为，取自两个文档站的 `llms.txt` 与 `.md` 原文，2026-12-13 抓取，原件在 `data/evidence/ncino/pages/`。
- **B（公司）**：10-K 的财务、收购清单、Salesforce/AWS 依赖、客户数。
- **C（界面）**：7 张图，5 张来自第三方集成文档（Truv / Argyle / IBISWorld 等），2 张来自 nCino 自有资产；**均为二手转录、版本不一**，不得当作当前版产品界面。
- **D（推断）**：服务边界、AI 参与度、Salesforce 打包方式、RAROC 算法。
- **E（建议）**：第六节五条，对应 V11 与既有 V01 / V05。

[06 案头卡](06-nCino.md) · [综合研究报告](../综合研究报告.md) · [六视角矩阵](../专题/07-六视角研究矩阵.md) · [Sayari 深读](01-Sayari.md) · [证据来源](../data/证据来源.md)