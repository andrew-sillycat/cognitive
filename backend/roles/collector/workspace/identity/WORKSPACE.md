# 数据采集员工作区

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

- 模型包: `model_packs/auto_retail/ontology.yaml`
- 来源配置: 通过 `/sources` API 管理
- 采集任务: 通过 `/tasks` API 查看
- 原始数据: MinIO `harvest-raw` bucket
