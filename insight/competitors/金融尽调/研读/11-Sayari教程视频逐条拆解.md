# 11　Sayari 官方教程 12 个视频逐条拆解

[在本地图册看原图](../index.html#doc-Sayari教程视频逐条拆解) · [逐图索引](../data/图像索引.csv)

2026-12-13　·　E-ENT-03　·　下列画面供核对历史演示，字段语义另参照 [12 接口与界面互证](12-Sayari接口与界面互证.md)。

先看 05 的持股浮层、06 的记录筛选和 09 的分析师来源。把三处画面放在一起，能看出调查员可以核对哪些内容，也能发现仅凭界面无法决定的事情。

[10 操作页面](10-Sayari操作页面.md) · [09 模型设计](09-Sayari模型设计.md) · [视频编号与来源](../data/证据来源.md)

## 一、这批素材是什么、怎么取的

教程站 `learn.sayari.com/tutoriales/`（**西班牙语版**）共 12 个嵌入视频，全部托管在 Wistia，**无字幕轨**（`captions: []`），按所列片长合计 25 分 45 秒。原始域名 `learn.sayari.com` 现已迁到 Notion 托管，`curl` 只能取到空壳、直连返回 403，因此走的是"浏览器读页面 → 取 Wistia media id → 直下 mp4 → 本地抽帧"的路径。

| 项 | 做法 |
|---|---|
| 取流 | `https://fast.wistia.net/embed/medias/<id>.json` → `assets.hd_mp4_video` 直链，1920×1108（两片 1280 宽） |
| 抽帧 | ffmpeg 按等距时间点取 8 帧/片，等比缩到 1280 宽，`-q:v 3` |
| 拼图 | 取第 1/3/5/7 帧拼 2×2 `sheet.jpg`，用于快速阅读理解叙事顺序 |
| 落盘 | `data/evidence/sayari/screenshots/app/learn/<编号-slug>/frame-01…08.jpg` + `sheet.jpg` |

**证据边界**　字段、按钮和可见状态记作 C。下文“读法”为推断 D 或我方建议 E。未转写音轨。画面里的 2020–2021 年日期属于演示数据，不能单独确定录制日期、发布版号或今日租户界面。

## 二、同一批教程里的两种首页

有两种界面组合。可能来自不同时期、不同配置或演示账号。下表按标识区别，先后顺序待核。

| 对照项 | 单行标识（01/02/03/05/06/07/08/09/10/12） | 双行标识（04/11） |
|---|---|---|
| 标识 | 单行 `SAYARI` | 双行 `SAYARI / GRAPH` |
| 顶栏 | 检索框 + 项目下拉 `Rotenberg N…` + `Saved`（高亮） | 检索框 + `Saved ▾` + **`Translate`**（西语界面翻译） |
| 首页右侧 | 只有 Featured Content + Projects 两栏 | 多出 **`Source List`**：`5 New Sources` / `Check out the countries we cover`，按国家列注册处与公报，可按 Type / Country 筛选 |
| 项目卡 | 只有名称与 Last Modified | 多出黄点 **`New information!`** 徽标 |
| 首页入口 | User Guide / Search Tips / Coverage List / Graph Feedback | 再加 **`Ontology`** |

Source List 可以帮助调查员查覆盖。项目上的黄点也可能来自已保存实体的变化，视频没有证明新增数据源会触发每个项目的提醒。

## 三、逐条拆解

### 3.1　Projects（83s）：项目是工作台的容器

<!--capture Projects ../data/evidence/sayari/screenshots/app/learn/01-projects/sheet.jpg -->

- 首页 = 左栏 Featured Content（User Guide / Search Tips / Coverage List / Graph Feedback，各自带 `Product` 或 `Support` 标签）+ 右栏 **Projects 卡**（Active / Archived 两个 tab，卡上是项目名 + Last Modified + `…`）。
- 顶栏常驻一个**项目切换器**（`Rotenberg N…`）和一个 `Saved` 状态灯——所有检索、图谱、保存动作都发生在某个项目上下文里，不是无归属的会话。
- 图谱页的证据：实体卡 `Yoswal Alexander Gavidia Flores`，`3 Relationships / 22 Attributes`，下面 **Entity Connections 逐条带数字**：`Expand All (3)`、`Has Member Of The Board Of (1)`、`Linked To (1)`、`Director Of (1)`、`Family Of (1)`；已展开的条目前面是**绿色进度条**，未展开是 `+ Add`。
- 同一图里另一张卡 `INVERSIONES DIFUSION LATINA MAGICA C.A.`：`17 Relationships / 12 Attributes`，连接项为 `Has Auditor`、`Has Employee`、`Has Shareholder (2)`、`Has Member Of The Board Of (1)`、`Has Legal Representative (1)`。
- 顶部绿色 toast：`Success · Graph Saved`。

**读法**　项目、图谱和实体可以分层浏览。分类计数便于调查员挑选下一条路径，不能据此识别底层数据库。

### 3.2　Saving Items（89s）：保存的是一个"带来源的对象"，不是一个链接

<!--capture Saving Items ../data/evidence/sayari/screenshots/app/learn/02-saving-items/sheet.jpg -->

- 检索 `3M China`，点开记录 `Company Record from China NECIPS`（结构化记录，右侧 Source 与 Country 均为 China，日期 2020-04-10），弹出 **`Save To` 对话框：`Name` / `Project`（下拉选中 Rotenberg Network）/ `Folder`（None）**，Cancel / Save。
- 被保存的对象在左侧仍是完整记录视图：`Record Text` + `Entities Mentioned (4)`，即「明尼苏达矿业制造（中国）投资」「WEI CHEN MOLINE」「3M Hong Kong Limited」「徐继伟」，右侧并列关系列 `Director Of` / `Has Shareholder` / `Shareholder Of` / `Legal Representative Of` / `Supervisor Of`。
- 保存后标签页变成 `3M China Graph (44)`，图谱是 44 个节点的放射状结构，节点分黄色（公司）与蓝色（人）。

**读法**　画面可见名称、项目和文件夹，文件夹可以显示 None。保存后是否冻结证据版本还需重开项目核对。

### 3.3　Graph（91s）：从检索到图谱，一步带上下文过去

<!--capture Graph ../data/evidence/sayari/screenshots/app/learn/03-graph-ownership/sheet.jpg -->

- 检索 `Roka Investments` 得 `19 Entities / 154 Records`；结果卡是**可直接入图的半成品**：公司名 + 国别旗 + `Identifier`（`Florida Secretary of State Document Number - L17000066579`）+ 地址 + 右侧 `1 Source` / `1 Connections`，底部 **`Add to Graph ▾`**（下拉选项待核）。
- 图谱页右侧实体卡 `MARKED NOMINEES LIMITED`：`5 Relationships / 12 Attributes`，连接为 `Expand All (5)` / `Has Director (4)` / `Shareholder Of (1)` / `Has Shareholder (4)`；画布上边标签直接写 `shareholder of`、`Director of`，节点名是人名与公司名混排。
- 切回项目图谱 `Rotenberg Graph (33)`，图中出现俄文/西里尔公司名（`ОБЩЕСТВО С ОГРАНИЧЕННОЙ ОТВЕТСТВЕННОСТЬЮ "РУТОЛ"`），实体卡 `4 Relationships / 49 Attributes`。

**读法**　多种转写可在同一界面下查看。要判断别名是否来自同一主体，仍要看编号和来源。

### 3.4　Entity Notification（48s）：变更是一条"差量"，不是一个提醒红点

<!--capture Entity Notification ../data/evidence/sayari/screenshots/app/learn/04-entity-notification/sheet.jpg -->

- 首页（双行标识）三栏：Featured Content（多了 `Ontology`）/ Projects / **Source List**（`5 New Sources`，列表是"国家—注册处"成对，如 `Afghanistan Central Business Registry`、`Albania Trade Register Bulletins`、`Argentina AFP CUT Registry`）。
- 项目卡 `Rotenberg Network` 上有黄点 `New information!`；点进去是 `Back to Dashboard` + 项目头 `Sanctions Examples [Active] ⓘ` + **Saved 表：`Name` / `Date Modified` / `New information!`**——变更是**按被保存对象**标记的，不是按项目整体。
- 实体 `Satish Seemar` 页：左栏 `Relationships (11) ●`、`Attributes ●`、`Records (40) ●`——**绿点标在"有新增的类别"上**，点开 `Linked To (4)`，其中一条指向 `Ramzan Akhmatovich Kadyrov ⚠️`。
- 右下浮出 toast：`New Linked To — Ramzan Akhmatovich Kadyrov — 2021-03-23 at 9:00 PM — [Dismiss All]`。
- 关系表里能看到非标准化的控制关系表述：`Has significant influence or control`、`Has right to appoint and remove directors or a member of a firm`（英国 PSC 口径）。

**读法**　通知能够定位到一条具体关系，并显示时间。时间可能指生成通知、导入数据或发布事件。现有画面无法证明股权生效日，也无法区分时序数据库与单独的变更日志。

### 3.5　Explore Section（139s）：查看关系方向与数量口径

<!--capture Explore ../data/evidence/sayari/screenshots/app/learn/05-explore/sheet.jpg -->

- 以海康威视（Hangzhou Hikvision Digital Technology Co., Ltd.）为例，Dossier 头部把**一个实体的全部锚点摊开**：`Legal Entity Identifier - 3003000T24CMHQ3B2Y71`、`China Registration Number - 331004000141`、`SWIFT/BIC Code - HHDCCNBHXXX`、`China Import/Export Enterprise Code - 3300733796106`、`Unified Social Credit Code - 91330000733796106P`、`China Organization Code - 733796106`；地址 `555 Qianmo Road, Binjiang District, Hangzhou` 高亮；`Sources` 写明 `SAIC (53)` 与 `Legal Entity Identifier (LEI) Registry (3rd Party Data) (5)`，后面 `Show 3 More`。
- 左栏关系计数：`Linked To (1)`、`Has Branch (98)`、`Has Manager (1)`、`Shareholder Of (36)`、`Has Shareholder (45)`、`Has Director (15)`、`Has Supervisor (6)`、`Has Subsidiary (12)`、`Has Legal Representative (2)`；再往下 `Attributes`、`References (126)`、`Explore`（`All Relationships` / **`Beneficial Ownership`** / **`Downstream Holdings`** / **`Watchlist/PEP`**）、`Possibly Same As`（置灰）。
- 关系表是四列：**`Relationship` | `Entity` | `First Observed` | `Last Observed`**——示例有观测字段；`Has Shareholder` 一行直接标 `(5)` 条、`Has Branch (98)` 展开是 Granville Korea、Haikou Branch、Harbin branch、Changchun Branch、Xian Branch、Hikvision Canada LLC…
- Explore 视图：`155 Entities scanned`，树形链路 `HANGZHOU HIKVISION… → GLOBAL POWER HALKANG GROUP → State Council / China Electronics Technology / State-owned Assets Supervision / Construction Holding / Mingli Group Holdings`。
- 点边浮出明细卡：`Has Shareholder`，`Date 2018-09-12 Record Publication Date`，`Shareholder Type Company`，**`Monetary Value 46000`**，**`Percentage 100`**，`Type: Registered Capital`；下一条 `Date 2019-09-27`、`Percentage 100`。
- 状态栏可见实体资源路径。关系是否有独立、稳定、跨版本的链接仍待核。

**读法**　比例、金额、类型与日期同时展示。这里没有足够信息认定金额的币种、实缴状态或股份比例的计算方法。

### 3.6　Introduction to Graph（139s）：检索结果里就带着"待确认的同名"

<!--capture Intro to Graph ../data/evidence/sayari/screenshots/app/learn/06-intro-graph/sheet.jpg -->

- 检索 `beijing taxi`：`105 Entities / 390 Records`，筛选条 `Sort By` / `Source` / `Source Type` / `Country` / `Region` / **`Structure Level`**（未展开）。结果卡是 `Government Procurement Record from USA USAspending.gov`，标 `UNSTRUCTURED RECORD`，`PUBLISHED 2018-07-03`，正文里 `Beijing` 等命中词加粗，右上 `⤢` 与 `⤓`（展开/下载），顶部 `Expand All`。
- 示例原文保留了 `Page 116 of 122`，可逐页核对。其他类型的记录未必有页码。
- 实体页 `北京北汽九龙出租汽车股份有限公司`：左栏 `Relationships (43)`…`References (17)`…`Possibly Same As (2)`；右栏标题 `Possibly Same As — The following entities may be the same as … based on similar attributes and relationships`，逐条对比 **`Current Entity` vs `Possibly Same As Entity`** 的 `Name`（本公司 vs 北京北汽九龙出租汽车股份有限公司）、`Identifier` 三串数字（710936778 / 110100410182037 / 110105710936778 vs 1101000182037 / 110105710936778），每条带 `Connections ↗`。

**读法**　第 4 帧（`06-intro-graph/frame-04.jpg`）的筛选条位于 Records 页，旁边还有 UNSTRUCTURED RECORD。它可能指记录的结构化程度。未见菜单展开，不能据此推出股权层数。疑似同一主体的候选可以逐字段比较，后台如何归并须另查契约。

### 3.7　Original Records（136s）：结论必须能翻到原始会议记录那一页

<!--capture Original Records ../data/evidence/sayari/screenshots/app/learn/07-original-records/sheet.jpg -->

- 实体 `SGP TECH, S.A. DE C.V.`（墨西哥）：`Identifier` 列 `Mexico Public Registries of Commerce Internal ID Number - 0094_0N-2019057219_000805726` 与 `Mx Fme - N-2019057219`；`Address` 为瓜达拉哈拉地址；`Sources - Mexico Public Registries of Commerce (4)`。
- 关系表把**持股数量写进关系本身**：`Has Shareholder` + `40 shares`（LUIZ DANIELA SEGURA GUZMÁN）、`Has Member Of The Board / Legal Representative / Has Shareholder 40 shares`（MONSERRAT SEGURA GUZMÁN，`PRESIDENTE`）、`Has Shareholder 20 shares`（LUIS HUMBERTO PIÑERA CORONADO，`TESORERO ⚠️`），日期区间 2019-10-22 至 2020-01-11。
- 记录 `M2 | Asamblea (25/10/2019)` 标 `UNSTRUCTURED RECORD`，`Acquisition Date 2020-01-11`；左栏 `Entities Mentioned (6)` 全部可点，右栏 **`Document Text — The page-by-page text of the original document`**，`1 of 5` 翻页，正文是西语原文（`Registro Público de Comercio, Guadalajara, Asamblea (FME: N-2019057219) …, Folio mercantil electrónico…`）。
- `Save To` 的下拉里能看到全部项目：`Rotenberg Network` / `3M China` / `AML Investigation` / `Sample Project` / **`Create a New Project`**。

**读法**　页面可以翻查会议记录。下一步应核对字段所在页，尤其要区分 40 股和 40%。仅凭同屏不能确认每个抽取值都有坐标。

### 3.8　Entity Resolution and PSA（139s）：消歧的产出是"候选集 + 判据"

<!--capture Entity Resolution ../data/evidence/sayari/screenshots/app/learn/08-entity-resolution-psa/sheet.jpg -->

- 检索得到 6 个实体和 20 条记录，多个同名结果并列。身份证件细节不在正文复述。
- 两位候选以姓名和出生日期逐字段对照，日期精度分别到日和到月。
- 换一位示例人物，`Possibly Same As (7)` 提示七条候选，各有连接数。
- 搜索结果同一行中可查看多种姓名写法。

**读法**　候选可以逐项比对。官方实体解析文档还描述了高置信记录归并，不能由候选界面推断所有匹配均由人裁决。

### 3.9　Advanced Search Options（152s）：布尔构造器 + chip 化的条件

<!--capture Advanced Search ../data/evidence/sayari/screenshots/app/learn/09-advanced-search/sheet.jpg -->

- 检索框内条件被**chip 化**：`Identifier = 3456787654`，旁边一个 `⚙` 打开 **Advanced Search** 弹窗。
- 弹窗结构：`Find results with` → `[And | Or | Without]` + `[Field ▾]` + 输入框 + `＋`（可叠加多组）；`Find results where` → `[Country ▾]` `[Source ▾]`；底部 `Clear` / `Search`。
- 结果 `2 Entities / 115 Records`：`ASAN SHIPPING ENTERPRISE LIMITED`（马耳他旗 + ⚠️），`Identifier` 一栏堆了四套编号——`USA Treasury OFAC SDN Number - 15136`、`Sayari Internal ID Number - 5c4878d5dd67c03866fceb`、`Malta Company Registration Number - C-43965`、`Unknown: Subject to Secondary Sanctions`；地址 `85, ST JOHN STREET, VALLETTA VLT 1165 MALTA`。
- 记录侧两类并列：西班牙商业登记公报原文（`Apoderado… Datos registrales… Page 5 of 9`）与 **`Watchlist Entry Record from Sayari Intel (Analyst-generated sanctions networks)`**，标 `STRUCTURED RECORD`、`ACQUIRED 2020-11-18`、正文 `ASAN SHIPPING ENTERPRISE LIMITED`。
- 结果卡右上恒定一对图标：`ⓘ Source` 与 `ⓘ Connections`，底部 `Add to Graph ▾`。

**读法**　分析师制作的条目能和公报一同检索。另一种解释是厂商编辑部门统一导入名单。客户能否直接写回、谁能复核、哪类证据优先，画面均未交代。

### 3.10　Graph Video（209s）：实体卡的字段密度，就是模型的信息密度

<!--capture Graph ../data/evidence/sayari/screenshots/app/learn/10-graph-connect-dots/sheet.jpg -->

- 检索 `igor rotenberg` → `3 Entities / 499 Records`；`IGOR ARKADIEVICH ROTENBERG`（乌克兰旗 + ⚠️），`Name` 一栏并列 `IGOR ARKADIEVICH ROTENBERG` / `Rotenberg Igor Arkadievich` / `Игорь Аркадьевич Ротенберг` / `Igor Arkadievich Rotenberg` / `IGOR ARKADYEVICH ROTENBERG`，**含西里尔原名**。
- 自然人卡片可见名单编号、厂商内部编号、当地标识、地址与生日。此处只记字段类别。
- 图谱节点上的边标签带**比例**：`shareholder of 50%`、`Member Of The Board Of`、`Beneficial Owner Of`、`Linked To`；同名实体在画布上用小字标注 `Igor Rotenberg`。
- 实体卡展开后是**分组的标识符清单**：`Russia INN` / `Ru Kpp` / `Russia OGRN` / `Ru ОКПО` / `Ru ОКТМО` / `License Number` / `Sayari Intel Internal ID` / 地址 / `Contact`（官网 `http://www.tok-mosenergo.ru/`），卡底 `Save Entity`。
- 浮层卡 `LIMITED LIABILITY COMPANY GREENPROJECT`：`9 Relationships / 35 Attributes`，连接 `Expand All (9)` / `Add` 分列 `Shareholder Of (3)` / `Has Shareholder (4)` / `Has Legal Representative (1)` / `Linked To (3)` / `Has Director (1)`；另有标签页以俄文法定全称命名（`ОБЩЕСТВО С ОГРАНИЧЕННОЙ ОТВЕТСТВЕННОСТЬЮ…`）。

**读法**　不同卡片分别展示了多组编号和五种姓名写法。国别、发号机构和类型要同编号一起保留。这几帧没有证明所有字段属于同一自然人。

### 3.11　Exploring a network（233s）：演示脚本本身就是一份调查方法论

<!--capture Network demo ../data/evidence/sayari/screenshots/app/learn/11-explore-network-demo/sheet.jpg -->

- 案例 `agroganadera ri sa de cv` → 实体 `AGROGANADERA R.I., S.A.`（墨西哥旗），`Attributes` 全展开：`Address - ZONA CONURBADA DE GUADALAJARA, JALISCO`、`Company Type - Sociedad Anónima`、`Country - Mexico`、`Identifier - Mexico Public Registries of Commerce Internal ID Number: N-2017067501-0007188443`、`Miscellaneous Company Information - Oficina registral Guadalajara…`。每个属性组右上都有 `Expand All`。
- 顶栏出现 `Translate` 按钮（西语界面）——多语言是**界面级**能力，不只是实体别名。
- 图谱从 `New Graph(12)`（单层放射：一个公司 + 一圈人）扩到 `New Graph(32)`（两层：上排是股东/董事/法定代表，下排是子公司与关联公司），边标签 `Director Of`、`Has Director`、`Shareholder Of`、`Has Shareholder`、`Linked To`、`Registered Agent Of`。
- 右侧 `Source List` 面板：`4 New Sources`，`Filter/Sort` + `Type` + `Country`，逐国列注册处（`Afghanistan Central Business Registry` … `Brazil CGU PEP List`）。

**读法**　图上对象数从 12 增到 32。若要复现一条所有权路径，应逐边检查关系类型、方向和主体。新增节点个数不能换算成跳数。

### 3.12　Entity Types（87s）：类型决定图标、也决定能不能进图

<!--capture Entity Types ../data/evidence/sayari/screenshots/app/learn/12-entity-types/sheet.jpg -->

- 一张"实体类型样例"图里同时摆了多种类型，且可见以下图形（类型是结合标签的推断）：绿色圆形头像 = `PERSON`（`VICTORIA CAROLINE BECKHAM`）、紫色票券 = 法律事项（`2012.0000005-6 Acção Penal - Procedimento Ordinário`、`2024330020`）、蓝色旗帜 + ⚠️ = 另一类法律/监管事项（`EP-ITK`）、橙色建筑 = 公司（`JPMORGAN CHASE & CO.`）、蓝色徽章/盾 = `ST CONFIDENCE`、`DE000SRQ2QZ3`（证券代码）等。
- 点开 `JPMORGAN CHASE & CO.`：标 `POSSIBLY SAME AS GROUP`，`19 Possibly Same As Entities`、**`19333 Relationships`**、`127 Attributes`；连接清单是 `Expand All (19333)` / `Has Registered Agent (8)` / `Has Officer (41)` / `Has Member Of The Board Of (1)` / `Officer Of (3)` / `Linked To (7)` / **`Issuer Of (19058)`** / `Has Subsidiary (213)` / `Has Shareholder Of (2)` / `Has Director (1)`。
- 英国示例显示重大控制人登记与公司登记两类来源，关系备注分别出现 `75-100% of voting rights` 和 `75-100% of shares`。二者不可换用。
- 关系表仍是四列：`Relationship | Entity | First Observed | Last Observed`（如 `Director Of - BECKHAM RETAIL LIMITED - 2013-09-27 / 2020-09-30`、`Registered Agent Of - FOOTWORK PRODUCTIONS LIMITED - 2003-12-16 / 2020-09-30`）。

**读法**　画面里有实体类型图元、发行关系与区间表达。不了解图例时无法仅凭颜色认定具体类型。公开接口样例里，区间旁还可以同时出现单个数字。

## 四、六条可带回设计评审的观察

这六项分别列明看到了什么，以及哪些结论还需要别的证据。

| 编号 | 主题 | 所见（视频号） | 检查边界 |
|---|---|---|---|
| 1 | 主体身份 | 多组编号、别名和不同文字转写（05、10、12） | 区分不同卡片。编号须带命名空间 |
| 2 | 关系时间 | First / Last Observed（05、07、12），通知时间（04） | 观测、通知和实际起止日分开保存 |
| 3 | 权利与数量 | 注册资本（05）、股数（07）、持股比例（10）、表决权区间（12） | 不能把区间下界写成精确持股 |
| 4 | 证据位置 | References（05）、有页码的原文（06、07、09） | 测试能否回到支持结论的那一页 |
| 5 | 实体消歧 | 候选与逐字段比较（06、08、12） | 区分高置信归并、候选扩展和本案确认 |
| 6 | 检索与穿透 | Records 上有 Structure Level（06），另有不同方向的 Explore 操作（05、11） | 穿透深度另查 Ubo 参数，不能与旧筛选项画等号 |

**另一个值得保留的发现**　09 里分析师记录与公报并列。若银行也让新经理检索前任的判断，应保留判断人的依据、适用案件和撤回历史。这里讨论的是我们的设计选择。

## 五、抽帧索引与复现

| # | 视频（Wistia 名） | 中文 | 时长 | 原始尺寸 | 目录 |
|---|---|---|---|---|---|
| 01 | `Projects_ES` | 项目工作台 | 83s | 1920×1108 | `app/learn/01-projects/` |
| 02 | `Saving_Items_ES` | 保存条目到项目 | 89s | 1920×1108 | `app/learn/02-saving-items/` |
| 03 | `Graph_ES` | 检索入图与关系卡 | 91s | 1920×1108 | `app/learn/03-graph-ownership/` |
| 04 | `Entity_Notification_ES` | 实体变更提醒 | 48s | 1920×1108 | `app/learn/04-entity-notification/` |
| 05 | `Explore_section_ES` | Explore 穿透（海康威视） | 139s | 1920×1108 | `app/learn/05-explore/` |
| 06 | `Introduction_to_Graph_ES` | Graph 入门（北京出租） | 139s | 1920×1108 | `app/learn/06-intro-graph/` |
| 07 | `Original_Records_ES` | 原始单据与逐页原文 | 136s | 1920×1108 | `app/learn/07-original-records/` |
| 08 | `Entity_Resolution_and_PSA_ES` | 实体消歧与 PSA | 139s | 1920×1108 | `app/learn/08-entity-resolution-psa/` |
| 09 | `Advanced_Search_Options_ES` | 高级检索（And/Or/Without） | 152s | 1920×1108 | `app/learn/09-advanced-search/` |
| 10 | `Graph_Video_ES` | 图谱实操（Rotenberg） | 209s | 1280×738 | `app/learn/10-graph-connect-dots/` |
| 11 | `Exploring_a_network…Agroganadera…_ES` | 网络穿透演示 | 233s | 1920×1108 | `app/learn/11-explore-network-demo/` |
| 12 | `Entity_Types_ES` | 实体类型与图标 | 87s | 1280×738 | `app/learn/12-entity-types/` |

每个目录内：`frame-01.jpg` … `frame-08.jpg`（等距 8 帧，1280 宽）+ `sheet.jpg`（第 1/3/5/7 帧拼 2×2）。
复核流程见[来源清单](../data/证据来源.md)。每行列有视频编号、媒体标识和片长。先核对四宫格，再查对应帧。原件下载权限及托管路径可能变化。
## 六、边界与待核验

- **无字幕、未做 ASR**：本文对"讲了什么"的判断来自帧内界面文本与画面推进，标 D。若要逐句语义，需要对 12 个 mp4 做语音转写（本轮未做）。
- **界面差异**　同批素材有两种标识。营销页另有两版文字，见[操作页面图 7](10-Sayari操作页面.md)。
- **未登录租户**：Explore 的穿透层数上限、PSA 的算法阈值、`Structure Level` 的具体档位、通知的推送延迟，均无法验证。
- 演示数据取自公开教程画面（含自然人姓名），仅作界面研究，不构成对任何主体的评价。
- 待核验的还有匹配阈值可配置性、分析师记录复核和末次观测日期的计算方式。公开接口已经分列起止日与观测日。

来源：`learn.sayari.com/tutoriales/`（12 个 Wistia 嵌入，2026-12-13 抓取解析）；Wistia media JSON 与 mp4 直链；本地抽帧见 `data/evidence/sayari/screenshots/app/learn/`。

[返回综合研究报告](../综合研究报告.md) · [操作页面与产品特色](10-Sayari操作页面.md) · [模型设计](09-Sayari模型设计.md) · [证据来源](../data/证据来源.md)
