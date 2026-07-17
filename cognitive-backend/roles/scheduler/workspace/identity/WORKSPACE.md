# 调度管理员工作区

## 目录结构

```
workspace/
├── identity/
│   ├── SOUL.md          # 角色灵魂定义
│   ├── AGENTS.md        # 能力与工具说明
│   ├── WORKSPACE.md     # 本文件
│   └── GREETING.md      # 问候语
└── memory/
    └── MEMORY_INSIGHT.md # 角色记忆
```

## 关联资源

- 调度器: `src/ingest/scheduler.py`
- 来源管理: `/sources` API
- Freshness 配置: `model_packs/auto_retail/ontology.yaml` → freshness 声明
- Celery Beat: `src/workers/celery_app.py`
