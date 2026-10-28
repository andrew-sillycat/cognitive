# Foundry

企业本体与事实底座：数据接入、统一语义断言图、TBox/ABox、词汇标准、来源、版本和发布快照。

当前包：

- `assets/`：由本体 `asset_set` 属性声明的资产槽位、覆盖率和上传绑定；
- `catalog/`：外部解决方案包和企业业务资源的只读目录摘要；导入、验证和发布仍由 FDE/AIP 流程负责；
- `instances/`：ABox 实例事件时间线及其证据投影；
- `gateway/`：对象/关系写入准入、版本哈希、来源记录和变更事件；
- `datasupply/`：数据源注册、Schema/字段画像、数据集、字段映射、映射校验写回、Schema 缓存和来源覆盖投影；
- `collector/`：原始资源采集与结构画像；
- `factingestion/`：事实入账、证据和信任门；
- `evidence/`：来源证据节点及其与事实的绑定；
- `glossary/`：源域术语、同义词、字典和分类树；
- `snapshot/`：已发布本体快照、原子切换和消费接口；
- `metamodel/`：已发布本体元模型的只读投影；
- `harvestschedule/`：数据采集调度；
- `lineage/`：知识资产、语义、数据和影响溯源，以及面向工作台的只读溯源视图投影；
- `businessmap/`：企业对象、关系、Logic、Action 和 Journey 的业务版图只读投影；
- `entityworkbench/`：对象工作台、字段覆盖、来源映射、认知卡片和对象提案投影；
- `analysis/`：场景、质量、就绪度和本体健康的事实投影与评分；
- `oag/`：面向事实消费的只读业务图查询适配器；
- `pipeline/`：数据与语义管线定义及执行。
- `pipeline/document.go`：文档解析、OCR、抽取和多模态聊天的稳定连接器契约；不直接写入本体。
- `supplyruntime/`：数据接入运行工作区契约，供 `factingestion/` 等数据接入链路消费。
- `cluster/`：语义聚类和确定性分类等底层算法能力（自 aip 下移，余弦相似度为包内私有实现）；

不建立 `definition/` 和 `instance/` 两套存储。定义与事实都是 `ontology/fact.Statement`，通过 `layer=tbox|abox` 查询。FDE 只提交 ChangeSet，AIP 只消费 Foundry 发布快照。
