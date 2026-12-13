# 10　Sayari 操作页面｜逐屏查什么

[在本地图册看原图](../index.html#doc-Sayari操作页面) · [逐图索引](../data/图像索引.csv)

2026-12-13 · 旧教程及用户手册。图 1–6 是历史画面，图 7 是用户提供的对照示例。下列顺序供复核人阅读，未实测连续操作。

## 1　检索范围

E-EXT-01　核对查询范围。第三方来源与国家条件同时存在。无结果时先看过滤条件，不能直接得出“此企业不存在”。

<figure><!--capture Sayari 高级检索与筛选 chips ../data/evidence/sayari/screenshots/app/03-search-advanced-third-party.png --><figcaption>图 1　检索视图：条件 chips（Country = Iran AND Source = Cedar Rose 3rd Party Data）、Entities/Records 双 tab、列头 Name/Identifier/Address/Contact、结果卡的 Source/Connection 计数与 Add to Graph（2020–2021 版 UI，来源：learn.sayari.com 存档，经 Wayback 取原图）</figcaption></figure>

## 2　主体档案

E-ENT-04　References 显示记录名、来源和记录日期。要验证某一项股权，仍要找出具体哪份记录给了这个值。

<figure><!--capture Sayari Dossier 左栏与 References ../data/evidence/sayari/screenshots/app/01-dossier-references.png --><figcaption>图 2　Dossier：左栏关系树按关系类型计数、References 以「记录名 + 来源 + 记录日期」三列落证据；顶部多标签页（实体 / 记录 / 检索）并行，主搜索框常驻（2020–2021 版 UI，2708×1366，来源：learn.sayari.com 存档）</figcaption></figure>

## 3　关系探索

E-ENT-05　不同模板支持不同问题。筛选面板能显示距离，不等于系统已经找到全链。

<figure><!--capture Sayari Explore 面板 ../data/evidence/sayari/screenshots/app/02-explore-watchlist-pep.png --><figcaption>图 3　Explore → Watchlist/PEP：按关系与所有权扩网，先筛实体类型与距离，再一次性扫描并列出与制裁/政治人物相关的链路；CLEAR／SUBMIT 显式提交（2020–2021 版 UI，来源：learn.sayari.com 存档）</figcaption></figure>

## 4　逐页原文

E-DOC-01　原文和提及的实体可以并排核对。被一篇文章提及不等于被它认定为股东。

<figure><!--capture Sayari Record Text 视图 ../data/evidence/sayari/screenshots/app/05-record-text.png --><figcaption>图 4　Record 视图：Document Text 逐页原文 + Entities Mentioned 计数，原文与解析结果并存（英文标题/波斯语原文，示例为伊朗官报）（2020–2021 版 UI，来源：learn.sayari.com 存档）</figcaption></figure>

## 5　正文命中

E-DOC-01　先缩小命中范围。命中次数不可当作独立来源数，同一份记录可以重复出现名称。

<figure><!--capture Sayari Records 检索与命中高亮 ../data/evidence/sayari/screenshots/app/04-records-filter-hits.png --><figcaption>图 5　Records：按标识符检索得到 134 条记录，原文中命中的身份证号逐个加粗；右侧提供下载与翻译按钮，Expand All 一次展开全部命中段落（2020–2021 版 UI，来源：learn.sayari.com 存档）</figcaption></figure>

## 6　关系画布

E-DOC-02　关系标签留在两端主体之间。担保调查还需核对主债务、方向与金额口径。

<figure><!--capture Sayari Graph 关系图 ../data/evidence/sayari/screenshots/app/06-graph-relations.png --><figcaption>图 6　Graph：WEI YAO 以 manager of 连到三家巴西华为系公司，公司之间以 shareholder of 相连；节点角标为连接数（来源：Sayari Graph User Guide PDF，2020 版）</figcaption></figure>

## 7　两版演示的差异

E-AI-02　代码式演示列出技能和风险提示。对照页面时须记录来源版本。

<figure><!--capture Sayari See the Difference 对照图 ../data/evidence/sayari/screenshots/see-the-difference.png --><figcaption>图 7　See the Difference（代码式版本）：左 GENERIC AI，右 SAYARI'S AGENTS (ONTOLOGY-GUIDED)，同一 query "Assess Meridian Trading LLC"（用户提供的截图，2406×1654；官网未定位到该图原始地址，与首页当前文案版同题异构）</figcaption></figure>

图 7 的示例以 Delaware 注册为起点，展示 0.91 与 ESCALATE 两种输出。2026-12-13 保存的[官网首页](https://sayari.com/)则从 Malta 注册、Baikal 关联与登记资料不全展开。两种示例都谈不确定性。口径不同，不能据此比较同一模型的前后表现，也不能把画面里的函数名当作可调用的 API。

## 画面没有回答的问题

官网介绍了 Signal 筛查、Superconductor 评估与 Guide 工作流。本轮未看到一笔从检索到审批的连续、有权限信息的记录。三者可能由同一工作流串起，也可能各自嵌入不同客户系统。侧栏布局、只读权限、自动派单、审计日志和最终存储位置均待核实。向供应商索取一次带角色和失败回执的演示，比要求再看一张成功截图更有用。

[原始材料索引](../data/证据来源.md) · [模型推断](09-Sayari模型设计.md) · [十二段教程](11-Sayari教程视频逐条拆解.md) · [接口复核](12-Sayari接口与界面互证.md) · [综合报告](../综合研究报告.md)
