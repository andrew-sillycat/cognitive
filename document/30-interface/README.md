# Interface Contracts

`architecture/30-interface/` 是 Dintal 平台对外接口的权威文档目录。

## 组织原则

- 按**产品能力域**分目录（不按内部角色）
- 每个能力域内按**子模块**拆文件（一组围绕同一业务对象的端点）
- 单文件不超过 200 行；超了就拆
- 公共约定（认证、错误码、分页）放在能力域的 `README.md`，子模块不重复

## 目录结构

```
30-interface/
├── README.md                  ← 你在这里
├── cognitive-center/          ← 认知中心 API
│   ├── README.md              ← 公共约定 + 子模块索引
│   ├── home-twin.md
│   ├── business-map.md
│   ├── skeleton.md
│   ├── instance.md
│   ├── entity-deep.md
│   ├── scenario.md
│   ├── capability.md
│   ├── source-binding.md
│   ├── source-coverage.md
│   ├── model-validate.md
│   ├── meta-model.md
│   ├── ask.md
│   └── governance.md
├── okf/                       ← OKF 知识传递契约
│   ├── README.md
│   ├── okf-transfer-contract.md
│   ├── personal-knowledge-okf-profile.md
│   ├── conflict-center-intake-contract.md
│   ├── rag-kms-knowledge-write-adapter.md
│   └── okf-persistence-template-contract.md
├── mcp/                       ← Harvest MCP Server（Claw 等 MCP host 接入）
│   ├── README.md              ← 认证三层 + 打包部署 + 公共约定
│   ├── tool-catalog.md        ← tool/resource 三分 + model_pack 动态 tool
│   └── stateful-sessions.md   ← 沙箱/changeflow 有状态会话模型
├── archive/                   ← 已归档的历史协商文件
└── (未来)
    ├── ontology-service/
    └── osdk/
```

## 文档编写规范

每个子模块文件结构：

```markdown
# 子模块名

> Base path: `/api/cognitive/...`
> 实现状态: implemented | planned

## GET /api/cognitive/xxx

说明。

**Query:** 参数表
**Response 200:** JSON 示例 + 字段说明
```

- 示例内联在端点下方，不单独放 examples 目录
- 类型定义内联在首次出现的端点，被多处引用时在 README 的「共享类型」section 定义
- 枚举值写在字段表的 Description 列

## 变更流程

1. 修改对应子模块文件，提交 PR
2. PR 标题格式：`interface(<子模块>): <变更描述>`
3. 新增子模块 → 加文件 + 在能力域 README 索引里加一行
