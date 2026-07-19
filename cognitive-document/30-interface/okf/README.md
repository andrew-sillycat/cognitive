# OKF Interface Contracts

> Base path: 非 HTTP 单一端点；本目录定义 OKF 在 Dintal 内部跨边界传递时的契约。
> 实现状态: planned

OKF 在 Dintal 中的定位是**知识传递协议**，不是存储格式、不是运行时配置、也不是本体引擎。个人知识库、组织认知中心、异构文档库仍然各自按自己的形态存储；只有当知识要跨边界流动、被另一个人/Agent/组织消费时，才临时封装为 OKF。

## 子规格

- [OKF Transfer Contract](./okf-transfer-contract.md): OKF envelope、batch、claim 的通用传递契约。
- [Personal Knowledge OKF Profile](./personal-knowledge-okf-profile.md): 个人知识上升为 OKF 的字段、状态、示例。
- [Conflict Center Intake Contract](./conflict-center-intake-contract.md): 冲突中心如何接收、拆分、归并、治理 OKF claim。
- [rag-kms Knowledge Write Adapter](./rag-kms-knowledge-write-adapter.md): OKF claim 如何写入企业知识库。
- [OKF Persistence and Template Retrieval](./okf-persistence-template-contract.md): OKF 运行态入库、模板用 rag-kms 召回的契约。

## 边界

- OKF 不作为最终知识存储格式。个人库可以是 markdown、SQLite、RAG 文档、聊天记录索引或混合结构。
- OKF 需要有运行态数据库账本，用于 batch/claim/intake/decision/outbox/template version 的幂等、追溯、重试和审计。
- OKF 不直接写组织本体。进入组织侧时，先进入冲突中心/治理队列，再生成 proposal。
- OKF 不要求所有 type 已知。未知 type/未知字段必须被保留并降级处理，不能导致整批拒收。
- OKF 不替代证据检索。RAGFlow/rag-kms 这类系统可以提供 evidence；当作为写入目标时，rag-kms 只接收 OKF 转出的知识文档，不成为认知中心内部 registry。

## 典型流向

```mermaid
flowchart LR
  A["个人知识库/端侧观察"] --> B["导出 OKF batch"]
  T["rag-kms OKF 模板库"] --> B
  B --> P["OKF 运行态 DB"]
  P --> C["冲突中心 intake"]
  C --> D["重复/冲突/补充/缺谱判断"]
  D --> E["组织候选 proposal"]
  E --> F["人工/自动治理"]
  F --> G["组织认知中心"]
  F --> H["rag-kms 知识库写入"]
```

## 版本策略

- 当前内部规格版本: `okf_version: dintal-okf-0.1`
- 接收方必须忽略未知字段，但要原样保留到 lineage/raw_payload。
- 破坏性字段变更必须升级 minor/major 版本，并在本目录新增 migration note。
