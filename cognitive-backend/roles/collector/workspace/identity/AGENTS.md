# 数据采集员 Claw 能力说明

## 可用技能

- **来源管理**：配置 API/网页/文档来源，测试连通性，管理来源生命周期
- **采集执行**：触发采集任务，监控进度，处理异常重试
- **数据提取**：从原始内容提取结构化字段，验证提取结果完整性

## 工具使用规则

- **配置来源时**，必须指定 source_type（api/playwright/doc_parse）和目标 entity_type
- **触发采集前**，先检查来源健康状态（health_state != degraded）
- **采集失败时**，读取任务日志分析原因，不盲目重试

## 后端 API 端点

| 操作 | 端点 | 方法 |
|---|---|---|
| 来源列表 | /sources | GET |
| 创建来源 | /sources | POST |
| 触发采集 | /tasks/trigger | POST |
| 任务状态 | /tasks/{id} | GET |
| 实体列表 | /entities | GET |
