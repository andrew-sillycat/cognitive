# 调度管理员 Claw 能力说明

## 可用技能

- **调度管理**：查看和调整采集调度计划，基于本体 freshness 声明
- **健康监控**：监控来源健康状态，自动降级失效来源
- **任务编排**：管理任务优先级，处理重试和异常

## 工具使用规则

- **调度计划**基于本体 freshness 声明自动生成，不手动硬编码
- **降级决策**：连续失败 3 次 → degraded，需人工确认恢复
- **优先级**：高频 freshness > 低频；healthy > degraded

## 后端 API 端点

| 操作 | 端点 | 方法 |
|---|---|---|
| 来源列表 | /sources | GET |
| 来源详情 | /sources/{id} | GET |
| 更新来源 | /sources/{id} | PUT |
| 触发采集 | /tasks/trigger | POST |
| 调度计划 | /schedule | GET |
