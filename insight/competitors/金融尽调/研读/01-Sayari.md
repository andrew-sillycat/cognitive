# 01　Sayari｜外部调查能给银行留下什么

[在本地图册看原图](../index.html#doc-Sayari) · [逐图索引](../data/图像索引.csv)

2026-12-13　·　E-ENT-01 至 07、E-ONT-01、E-AI-01　·　A 接口，B 产品介绍，C 教程画面

一位股东有多少个名字、出现在哪份登记里、最后一次见于何时，适合交给查询系统。要在今年的贷款里认定他的身份，还得看原件支持到什么程度。先读[接口反例](12-Sayari接口与界面互证.md)，再看[模型设计](09-Sayari模型设计.md)、[操作页面](10-Sayari操作页面.md)和[十二段教程](11-Sayari教程视频逐条拆解.md)。

## 官网如何介绍产品

[产品页](https://sayari.com/products/)列出 Graph、Signal 等入口。[世界模型](https://sayari.com/foundation/world-model)介绍原始记录和知识图谱。[Ontology](https://sayari.com/foundation/ontology)介绍调查技能和常见推理错误。[Superconductor](https://sayari.com/foundation/superconductor)给出判断、理由、来源与建议升级人工的例子。下列规模和部署说明均按厂商口径，不能换算为实际召回率。

<figure><!--capture Sayari 首页 ../data/evidence/sayari/screenshots/home.png --><figcaption>图 1　首页：Investigate. Screen. Resolve. Monitor.；12B+/550M+/650M+/250+ 口径（来源：sayari.com）</figcaption></figure>

<figure><!--capture Commercial World Model ../data/evidence/sayari/screenshots/world-model.png --><figcaption>图 2　World Model：Source Documents → Knowledge Graph → Ontology 三层，含确定性+概率性双路径与"预解析基底"（来源：sayari.com/foundation/world-model）</figcaption></figure>

<figure><!--capture Judgment Ontology ../data/evidence/sayari/screenshots/ontology.png --><figcaption>图 3　Ontology：7 项技能、13 类陷阱、67,000+ 标注决策，GREEN/AMBER/RED 判定（来源：sayari.com/foundation/ontology）</figcaption></figure>

<figure><!--capture Superconductor 评估层 ../data/evidence/sayari/screenshots/superconductor.png --><figcaption>图 4　Superconductor：模型无关的评估层，可 API/sidecar 接入，GREEN/AMBER/RED + 理由 + 来源 + 下一步（来源：sayari.com/foundation/superconductor）</figcaption></figure>

<figure><!--capture Graph 实体消歧与所有权 ../data/evidence/sayari/screenshots/graph.png --><figcaption>图 5　Graph：实体消歧、关系映射与所有权情报，可加供应链/地理图层（来源：sayari.com/platform/graph）</figcaption></figure>

<figure><!--capture Signal 风险筛查数据 ../data/evidence/sayari/screenshots/signal.png --><figcaption>图 6　Signal：制裁、出口管制与监管筛查数据，合并并解析到世界模型（来源：sayari.com/platform/signal）</figcaption></figure>

## 与操作界面的区别

<figure><!--capture Sayari Graph Tutorial 视频封面 ../data/evidence/sayari/screenshots/app/cover.jpg --><figcaption>图 A　官方 Graph 教程封面（1280×720，来源：youtube.com/watch?v=rmf_zdAOJZc）</figcaption></figure>

图 A 仅为[公开教程封面](https://www.youtube.com/watch?v=rmf_zdAOJZc)。另见[历史用户手册](https://d3bql97l1ytoxn.cloudfront.net/app_resources/298174/documentation/878305_en.pdf)。画面和产品页用途不同。前者能核对按钮和字段，后者能核对厂商如何介绍自己的方法。

## 给授信产品的建议

先保留原始记录和路径，再讨论是否自动采用。把模型答得很肯定但证据来自两期的情况加入复核样例。评估服务能否降低错误采信，交 V03 比较。数据查询是否扩大到疑似同一主体，交 V01 比较。不要把营销示例里的置信数字、技能数量或分档直接当成本行的判断规则。

[综合报告](../综合研究报告.md) · [证据来源](../data/证据来源.md) · [验证设计](../data/验证实验设计.md)
