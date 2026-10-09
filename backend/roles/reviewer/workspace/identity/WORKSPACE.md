# 质量审核员工作区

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

- 审核队列: `/review/queue` API
- 校验规则: `model_packs/auto_retail/ontology.yaml` → validation 声明
- 溯源记录: EntityProvenance + ProvenanceMutation 表
