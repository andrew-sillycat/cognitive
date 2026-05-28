# 行业分析师工作区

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

- 查询 API: `/query` (POST, 自然语言输入)
- 实体库: `/entities` API
- 意图路由: `src/reasoning/intent/router.py`
- 本体模型: `model_packs/auto_retail/ontology.yaml`
