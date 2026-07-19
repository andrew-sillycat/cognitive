# 知识治理规格

> Route: `/cognitive/knowledge-governance`
> Mock: `knowledge-governance.html`
> Status: draft

## 定位

知识治理由四个中心组成：

| Center | 负责什么 | 确定性 |
| --- | --- | --- |
| 知识中心 | 已沉淀的权威知识、对象口径、术语、外规、标准 | 高 |
| 规则中心 | 已生效的红线、声明式规则、写闸、执行约束 | 高 |
| 经验中心 | 已采纳或可复用的实践经验、案例、反馈回流 | 中 |
| 冲突中心 | 正在变确定的知识：OKF 构建、个人经验上升、冲突裁决、rag-kms 写入 | 从低到高 |

前三个中心是“已确定知识的货架”。冲突中心是“个人/Agent/任务留痕进入组织知识前的海关”，不直接替代前三个中心。

## 冲突中心能力

冲突中心在知识治理中作为第四个中心，承接以下能力：

- OKF 构建：把个人观察、Agent 抽取、任务留痕转换为 `knowledge_batch.claims[]`。
- OKF 入库：保存 batch、claim、evidence、intake、decision、outbox、template version 的运行态账本。
- OKF 模板召回：从 rag-kms 模板库检索 OKF 模板，作为构建器的 schema 约束与示例。
- 入 rag-kms：将允许写入的 claim 通过 `KnowledgeWriteSink + outbox` 写入企业知识库。
- 冲突治理：判断 duplicate、complement、value_conflict、schema_gap、low_confidence、out_of_scope。
- 上升出口：生成经验中心、规则中心、知识中心的 proposal。
- 回退出口：保留个人侧、请求补证、拒绝或转为缺谱任务。

## 页面结构

```text
知识治理
├── 知识中心
├── 规则中心
├── 经验中心
└── 冲突中心
    ├── OKF 构建队列
    ├── OKF 运行态账本
    ├── OKF 模板库召回
    ├── 冲突裁决队列
    ├── rag-kms 写入 outbox
    └── 上升/回退记录
```

## 数据契约引用

- OKF 传递契约：`architecture/30-interface/okf/okf-transfer-contract.md`
- 个人知识 OKF Profile：`architecture/30-interface/okf/personal-knowledge-okf-profile.md`
- 冲突中心 Intake：`architecture/30-interface/okf/conflict-center-intake-contract.md`
- rag-kms 写入适配器：`architecture/30-interface/okf/rag-kms-knowledge-write-adapter.md`
- OKF 入库与模板召回：`architecture/30-interface/okf/okf-persistence-template-contract.md`

## 决策边界

- 冲突中心不是 OKF 管理页。OKF 是传递格式，冲突中心是使用 OKF 的治理工作台。
- OKF 需要入数据库，但入的是运行态账本，不是把 OKF 当最终知识库。
- OKF 模板使用 rag-kms 模板库召回，不能散落硬编码在 prompt 里。
- 冲突中心不直接写组织 registry。进入组织知识前必须产生 proposal 或 merge 决策。
- 冲突中心不直接裸写 rag-kms。实际写入由 outbox 执行，并保留 claim_id、batch_id、doc_id 映射。
- 个人敏感知识默认不上升为组织知识；只能在个人 KB 或去标识化后进入组织治理。
