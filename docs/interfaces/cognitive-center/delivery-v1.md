---
title: Cognitive 交付能力接口
status: Draft
version: v0.1
designed_at: 2026-08-04
last_updated: 2026-08-04
parent: 30-interface/cognitive-center/README.md
---

# Cognitive 交付能力接口

> 这份契约承接 20-architecture/平台/交付/，用于 AI 设计、定义治理、知识项目、Skill 发布和评测追溯。

## 1. 公共约定

- Base path：/api/cognitive
- 所有写请求需要身份上下文：X-User-Id、X-Org-Id，生产环境由 OIDC middleware 注入。
- 所有资产引用都必须带 revision；禁止隐式读取 latest。
- 失败统一返回：

~~~json
{
  "error": {
    "code": "validation_failed",
    "message": "human readable message",
    "details": [{"path": "changes[0].target_id", "reason": "not_found"}],
    "request_id": "req_..."
  }
}
~~~

## 2. AI 设计任务

### POST /api/cognitive/design-tasks

创建一个围绕业务问题的 AI 设计任务。

~~~json
{
  "name": "修正 V6 责任裁决",
  "goal": "解释 case-042 的责任单位错误并提出本体修正",
  "project_id": "kp-event-routing",
  "base_kos_release": "kos://government-oa@0.2.0",
  "resource_refs": [
    {"id": "resource://event-routing/evaluation-reports", "revision": "external-v6"}
  ]
}
~~~

### POST /api/cognitive/design-tasks/{id}/messages

追加用户消息。消息可以引用资源、CaseRun、Evidence 或定义。

### POST /api/cognitive/design-tasks/{id}/draft

触发一次起草，返回 ChangeProposal 引用。起草不会修改本体。

## 3. 变更提案

### GET /api/cognitive/change-proposals/{id}

返回：

~~~json
{
  "proposal_id": "cp_01J...",
  "base_release": "kos://government-oa@0.2.0",
  "status": "draft",
  "changes": [
    {
      "op": "replace",
      "target_kind": "logic",
      "target_id": "logic://routing/responsibility-match",
      "before": {},
      "after": {},
      "evidence_refs": ["ev_01J..."]
    }
  ],
  "impact": {
    "definitions": 2,
    "pipelines": ["pipeline://event-routing/evidence-routing@6"],
    "cases": ["case-042", "case-071"]
  }
}
~~~

### POST /api/cognitive/change-proposals/{id}/validate

执行结构、引用、冲突、影响、治理五项校验。返回每项 passed、warning 或 failed。

### POST /api/cognitive/change-proposals/{id}/review

请求：

~~~json
{
  "decision": "accept|reject|request_changes",
  "comment": "关系方向和责任边界符合职责清单第 3 节",
  "evidence_refs": ["ev_01J..."]
}
~~~

### POST /api/cognitive/change-proposals/{id}/apply

仅允许 validated 且已被有权用户接受的提案写入 Working Copy。Published Release 不可被原地修改。

## 4. 资源和定义

### GET /api/cognitive/resources

Query：kind、status、query、page、page_size。

响应中的资源只包含稳定身份、实现引用、Owner、权限和 revision，不返回凭据。

### GET /api/cognitive/definitions

Query：kind=object|relation|logic|action|all、query、domain、lifecycle、revision。

### GET /api/cognitive/definitions/{id}

返回定义详情、schema_revision、引用关系、provenance 和可用的 ChangeProposal 操作。

## 5. Knowledge Project

### POST /api/cognitive/knowledge-projects

~~~json
{
  "name": "EventRouting 知识追溯",
  "goal": "从失败案例和 ActionLog 沉淀可复用的本体和规则知识"
}
~~~

### PATCH /api/cognitive/knowledge-projects/{id}

可修改 Working Copy 的：

- resources[]。
- base_kos_release。
- kos_objects[]。
- evidence_snapshot_ref。
- pipeline_ref。
- pending_candidates。
- retrieval_evaluation。

Published 项目返回 immutable_release。

### POST /api/cognitive/knowledge-projects/{id}/publish

若存在阻断项，返回 200 但 blockers 非空，项目保持原状态；不得返回“发布成功”。

~~~json
{
  "project": {"id": "kp-event-routing", "status": "draft"},
  "blockers": [
    "尚未固定 Evidence Snapshot",
    "检索评测尚未全部通过"
  ]
}
~~~

## 6. Pipeline

### GET /api/cognitive/knowledge-pipelines

返回 Pipeline 的 source、project、outputs、trigger、version 和 status。

### POST /api/cognitive/knowledge-pipelines

~~~json
{
  "name": "V6 证据路由",
  "kind": "application_trace",
  "source_ref": "resource://event-routing/evaluation-reports",
  "project_id": "kp-event-routing",
  "outputs": ["ActionLog", "RoutingDecision", "EvaluationEvidence"],
  "trigger": "external_report"
}
~~~

Published PipelineVersion 不可原地更新。

## 7. 评测和追溯

### GET /api/cognitive/evaluations/applications

返回应用名称、runtime_owner、source_uri、integration、可用性和 Action definitions。

### GET /api/cognitive/evaluations/runs

Query：application_id、limit、cursor、status。

### GET /api/cognitive/evaluations/runs/{run_id}

返回 Run summary、CaseRun、EvaluationEvidence 和每个 CaseRun 的 ActionLog/Artifact 引用。

### GET /api/cognitive/lineage/reasoning-traces/{trace_id}

返回推理节点、读取事实、规则评估、冲突裁决、输出和 evidence_refs。不得返回隐藏思维链。

## 8. 评测门

### POST /api/cognitive/evaluations/gates

~~~json
{
  "run_id": "v6-skill-eval-20260804-001",
  "gates": [
    {"name": "contract", "passed": true},
    {"name": "business", "passed": true},
    {"name": "variance", "passed": false, "reason": "case-042 variance 0.42 > 0.10"},
    {"name": "regression", "passed": true}
  ],
  "release_decision": "blocked"
}
~~~

## 9. 与 EventRouting 的接缝

- Cognitive 只读访问 EventRouting 评测报告、ActionLog 和证据关系图。
- EventRouting 负责生成原始报告和业务 Gold。
- Cognitive 保存 source URI、文件哈希、外部 revision 和边界说明。
- Cognitive 的 ChangeProposal 通过用户审阅后，才可能生成新的 KOS/Skill Release。
- Cognitive 不向 EventRouting 写回业务执行结果；知识回流通过显式提案或领域包升级完成。

