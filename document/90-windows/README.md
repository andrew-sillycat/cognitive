# CognitiveFactory 多窗口协作协议

> 状态：Canonical,2026-10-09
> 用途：把架构与产品工作拆成 1 个总控窗口 + 7 个专业窗口 + 按行业实例化的项目窗口。
> 每个窗口 = Claude 桌面应用里一个独立会话，用对应编号的启动文件开窗。

## 怎么开一个窗口

1. 在 Claude 桌面应用新建会话（工作目录选本仓库）。
2. 把对应 `NN-*.md` 文件**全文粘贴为第一条消息**（或发送 `@` 引用该文件）。
3. 会话标题改为文件里建议的名称（`CognitiveFactory|<窗口名>`)。
4. 把会话归档到侧边栏组 **「CognitiveFactory 架构」**。

## 窗口地图

```text
01 总架构与产品决策(总控,裁决冲突,维护 ADR 与路线图)
├── 02 本体元模型与语义内核
├── 03 事实存储与溯源
├── 04 AI语义构建与个人工作区
├── 05 连接器与企业资源接入
├── 06 验证评测与推演
├── 07 版本发布与Harness交付
├── 08 UX与前端实现
└── 09 行业项目窗口(模板,按客户/方案实例化:经营分析/合同评审/…)
```

行业窗口挂在总控下，不属于任何专业窗口；其稳定结论以「候选」形式回写对应专业窗口。

## 输出纪律（每个窗口只产出三类）

| 类型 | 含义 | 落点 |
|---|---|---|
| **决策** | 已确认的设计 | 写入 `cognitive-document/20-architecture/` 对应文档（总控确认后） |
| **候选** | 需总控确认的方案 | 窗口产出，标注「候选」,提给 01 总控裁决 |
| **实现任务** | 明确到文件、接口、验收条件 | 进入实施（单独执行会话） |

**协作协议与产品架构同构**:候选 → 评审 → 合并，和平台自己的写路径（变更集 → TrustGate → 人审 → 合并）是同一条纪律。跨窗口一致性靠文档承载，不靠对话记忆。

## 仓库布局（现行，已核对）

```text
ontology/              L1-L3 语义内核(Go):schema/loader/modelcheck/store/provenance/registry/sandbox/runtime/oag
platform/              共享平台能力(Go):transport/pagination/authn/jobcenter
foundry/               企业语义与事实能力(Go):collector/datasupply/evidence/lineage/metamodel/snapshot
aip/                   认知与 Agent 能力(Go):engine/intent/logic/function/statemachine/graph/mcp/trace
fde/                   设计态交付能力(Go):changeflow/refinement/review/schema_plan/sopdiscovery
cognitive/             过渡期兼容服务(Go)，逐步拆分到上述领域包
cmd/cognitive/         服务入口与存储驱动选择
web/                   CognitiveFactory 前端(Vue3)，packages/ 为共享前端包
cognitive-solutions/   知识资产:domains/(领域包) solutions/(方案包,含 tests/)
document/              文档:20-architecture/、40-ux-spec/、90-windows/
docs/handoff/claude-code-2026-10-08/  移交三件套(仅在主检出,未跟踪,worktree 里读不到)
```

主检出 = `/Users/andredw/workspace/cognitive`。会话若运行在 worktree，读移交文档请用主检出绝对路径。

## 全局约束（所有窗口共同遵守）

1. **主检出工作区是脏的，不可 `git reset --hard` / `git clean -fd` / 批量删未跟踪文件 / 覆盖本地数据库。**
2. Gitea 只作后台仓库实现，不直接暴露给业务用户；Web 一律走 CognitiveFactory API。
3. 不接 Keycloak（除非有新的明确授权）；保持本地 mock auth 可用。
4. LLM 不直接执行高风险 Action、不变更权限、不写生产数据、不上传凭证。
5. 原始业务数据、合同全文、客户私有文件、秘密不进 Git。
6. Graph/RAG/投影表不是事实源，必须可由 release/事实/证据重建。
7. 每次改动保留可回滚 commit;UI 改动后补一次浏览器手工回归（路由切换/实例切换/折叠导航/日夜主题/刷新/后退）。
8. 对外内容涉客户人员一律脱敏：用角色/职务占位符，不用真实姓名。

## 共享参考（所有窗口引用）

- 总体架构：`cognitive-document/20-architecture/00-纲领/2026-10-09-总体架构.md`
- 功能清单：`cognitive-document/20-architecture/00-纲领/2026-10-09-本体三层架构与功能清单.md`
- UX 基线：`cognitive-document/40-ux-spec/PRODUCT-UX-MAP-V2.md`
- 移交三件套：`docs/handoff/claude-code-2026-10-08/{ENGINEERING_HANDOFF,SOURCE_MAP,CLAUDE_START_PROMPT}.md`
