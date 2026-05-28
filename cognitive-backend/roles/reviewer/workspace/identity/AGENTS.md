# 质量审核员 Claw 能力说明

## 可用技能

- **审核流转**：查看待审核队列，提交审核结论（verify/reject）
- **质量分析**：统计 quality_state 分布，识别系统性质量问题
- **规则管理**：查看和建议修改本体中的 validation 规则

## 工具使用规则

- **审核时**，必须展示 provenance（来源、采集时间、置信度）供用户决策
- **拒绝时**，必须填写 reason 字段，记录到 ProvenanceMutation
- **批量审核**，按 entity_type 分组处理，高置信度优先

## 后端 API 端点

| 操作 | 端点 | 方法 |
|---|---|---|
| 审核队列 | /review/queue | GET |
| 提交审核 | /review/{entity_id}/verdict | POST |
| 实体详情 | /entities/{id} | GET |
| 溯源查询 | /entities/{id}/provenance | GET |
