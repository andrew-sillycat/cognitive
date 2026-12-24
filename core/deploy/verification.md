# 服务部署复核

按[存储与图查询规范](../docs/architecture/technical/supabase-cypherlite.md)准备私有模式、原件库、模型包及后端凭据。开发机运行 `make check`、`make eval-supabase`、`make web-check` 和 `make web-build`。真实镜像部署需独立执行 `make image`，按[部署说明](../README.md#部署)挂载模型并验证进程、健康检查、认证、跨租户隔离和受控写回执。

本地数据库验收只使用临时 Supabase 服务，不验证生产实例、外部身份、Storage API 或生产数据迁移。上线前请单独验证目标环境的备份恢复、原件校验和授权撤回。历史搬迁清单保留在 `migration-2026-09-21.json`。
