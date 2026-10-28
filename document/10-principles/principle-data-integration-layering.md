# 数据集成分层原则（Data Integration Layering）

## 定位

本原则定义数据从外部系统进入本体平台的**分层存储规矩**，确保每条数据可追溯、可重算、不混淆。

## 三层模型

```
┌─────────────────────────────────────────────────────────┐
│                    Derived（派生层）                      │
│  指标聚合 · 宽表拼接 · 时间窗口计算 · TopN · View       │
│  来源：事理引擎按 LogicDef 计算                          │
│  特征：可重算、非事实源、有刷新策略                       │
├─────────────────────────────────────────────────────────┤
│                  Integrated（整合层）                     │
│  去重 · field_map 映射 · identity resolution · 合并      │
│  来源：Raw 经 WriteAdmission 校验后写入                  │
│  特征：标准实例、有 provenance、可更新、有版本            │
├─────────────────────────────────────────────────────────┤
│                      Raw（原始层）                        │
│  源系统原样数据 · 不做变换 · 按接入批次追加              │
│  来源：Connector / Sync / 手动导入                       │
│  特征：只追加不改、保留源系统字段名和值                   │
└─────────────────────────────────────────────────────────┘
```

## 强约束（MUST）

| # | 规则 | 理由 |
|---|------|------|
| D1 | **不跳层** — Raw 必须经 field_map + WriteAdmission 校验后才能进 Integrated | 防止脏数据污染标准实例 |
| D2 | **可溯源** — Integrated 的每条实例必须能追回到 Raw 记录（provenance_refs） | 数据出问题时能定位源头 |
| D3 | **派生可重算** — Derived 层数据丢了能从 Integrated 重新算出来 | Derived 不是事实源 |
| D4 | **不反写** — Derived 结果不能回写 Integrated | 防止因果倒挂 |
| D5 | **物理可区分** — Raw / Integrated / Derived 在存储上有明确标识 | 运维和排查时能快速定位 |
| D6 | **Integrated 是唯一事实源** — OAG 查询只读 Integrated + Derived，不直读 Raw | Raw 是过程数据，不是消费数据 |
| D7 | **幂等写入** — 同一条 Raw 数据重复导入不产生重复 Integrated 实例 | 保证 sync 安全可重试 |

## 各层详细职责

### Raw 层

- **存什么**：源系统的原始记录，保留源字段名、源编码、源时间戳
- **谁写**：Connector（API/DB sync）、文件导入、人工录入
- **存哪里**：独立表（`raw_record`）或对象存储（OBS），按 source + batch 分区
- **保留策略**：至少保留 N 天（可配置），超期可归档到冷存储
- **不做什么**：不做字段映射、不做去重、不做校验

### Integrated 层

- **存什么**：经过 field_map 映射、identity resolution、WriteAdmission 校验后的标准实体/关系实例
- **谁写**：本体引擎的写入接口（由事实入库调用）
- **存哪里**：`entity` 表 + `entity_relation` 表（现有）
- **版本**：每次更新 schema_version 跟随 manifest.version
- **不做什么**：不存原始字段名、不存未映射的值

### Derived 层

- **存什么**：聚合指标、宽表视图、排名、时间窗口计算结果
- **谁写**：事理引擎（logic_type: metric / aggregation）或定时任务
- **存哪里**：
  - 轻量/实时：OAG 查询时动态计算，不落盘
  - 重量/定时：独立表（`derived_view`）或缓存，标记刷新时间
- **刷新策略**：声明在 LogicDef 中（realtime / 5min / hourly / daily）
- **不做什么**：不存原始数据、不替代 Integrated 作为事实源

## 当前平台能力 Gap

| 能力 | 现状 | 需要做 |
|------|------|--------|
| Raw 层存储 | 无，sync-ducha 直接写 Integrated | 加 `raw_record` 表或 OBS 落盘，sync 先写 Raw 再走 field_map |
| Raw → Integrated 链路 | sync-ducha 内联做 field_map | 抽象为通用 Connector 框架：Raw 写入 → field_map → WriteAdmission → Integrated |
| Provenance Raw→Integrated | provenance_refs 字段有但没填 | 写入时自动填 raw_record_id 或 batch_id |
| Derived 层 | 不存在 | 先用 OAG 动态算（logic_type: metric），等规模上来再物化 |
| 物理标识 | entity 表无 layer 标记 | Raw 走独立表，Integrated 就是 entity 表，Derived 走 derived_view 表或实时 |
| 幂等去重 | sync-ducha 用 ON DUPLICATE KEY | 通用化到 Connector 框架，基于 content_hash 去重 |
| 数据集导入（M:N） | 无 | 加 dataset 导入通道：Excel/CSV → Raw → field_map → entity_relation |

## 实施优先级

1. **P1（现在）**：把 sync-ducha 的 field_map 逻辑抽象为通用 Connector 接口（不急改存储）
2. **P2（近期）**：加 `raw_record` 表，sync 先写 Raw 再转 Integrated，填 provenance
3. **P3（中期）**：Derived 层物化（derived_view 表 + 刷新调度）
4. **P4（远期）**：数据集导入通道（Excel → Raw → Relation）

## 与现有原则的关系

- **数据模型可追溯性** — 本原则是追溯性的存储层实现
- **属性来历声明** — supply.kind=sourced 的属性来自 Raw→Integrated 链路
- **事实与事理边界** — Integrated 存事实，Derived 存事理计算结果，不混
- **本体引擎写入边界** — Integrated 写入必须经本体引擎，不能直插
