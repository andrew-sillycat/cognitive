# 给 Claude Code 的启动提示词

你现在接手的是 `/Users/andredw/workspace/cognitive`。先阅读：

1. `docs/handoff/claude-code-2026-10-08/ENGINEERING_HANDOFF.md`
2. `docs/handoff/claude-code-2026-10-08/SOURCE_MAP.md`
3. `CognitiveFactory/docs/2026-10-08-CognitiveFactory-Harness-first-目标.md`
4. `ontology/JOURNEY_DESIGN_SYNC.md`
5. `/Users/andredw/workspace/cognitive/Makefile`

## 不可违反的接手规则

- 这是一个非常脏的工作区。先执行 `git status --short` 保存快照，**不要** `git reset --hard`、`git clean -fd`、批量删除未跟踪文件、覆盖本地数据库或重写用户已有修改。
- 当前产品是设计态的 CognitiveFactory，不是生产运行中心。外部 Harness 负责执行；CognitiveFactory 负责语义资产、验证、版本和交付。
- 当前不要接 Keycloak。保留本地开发 mock auth，并明确它不等于生产认证。
- 不要把 Git/Gitea 暴露给业务用户。通过 CognitiveFactory API 管理仓库。
- 不要把 Gitea、Graph、RAG 或投影表当作事实源；定义以 release 内容为准，事实和证据必须可回放。
- 先做最小垂直切片，不要同时重写全部前端、后端和 Python runtime。
- 任何 LLM 输出都只能形成候选变更集；必须经过元模型校验、来源证据、影响分析和人工提交。

## 当前目标

把现有 CognitiveFactory 收敛为：

```text
用户目标/多模态材料
  → AI 对话整理上下文
  → 生成 Object/Property/Relation/Event/Function/Logic/Policy/Action/Evidence/Journey 候选
  → 结构、引用、权限和安全校验
  → 语义 Diff 与影响分析
  → Dataset/Eval/What-if
  → 人工确认
  → Commit/Release
  → HarnessAdapter 生成运行包并交付
```

优先级：

1. 保留现有 dirty worktree 并建立现状基线。
2. 将旧 9 个导航入口渐进映射为 6 个目标入口：我的工作、资源仓库、资源连接、验证推演、交付管理、系统设置。
3. 修正调研为简单多模态资源记录：草稿/记录中/已完成/归档；不自动推荐、不自动发布、不把每次调研当 Journey。
4. 让 Builder 对话输出候选变更集，展示来源和语义 Diff。
5. 用真实验证案例打通 validate → review → commit → release。
6. 再实现 Harness 能力发现、交付包和交付回执。

## 第一轮命令

```bash
cd /Users/andredw/workspace/cognitive
git status --short
make build
make vet
make test
cd web
pnpm --filter @dintal/web-pc type-check
pnpm --filter @dintal/web-pc build:dev
```

若命令失败，先记录是基线失败还是本次修改导致，不要通过删除测试、注释代码或重置工作区“修复”。

## 第一项实现建议

只选择一个真实的端到端场景，例如合同评审或经营分析：

- 读取一个已有项目和材料。
- 对话生成一个新增 Object、一个 Relation、一个 Logic 或 Action、一个 Journey 变更。
- 返回来源定位、置信度/待确认项和语义 Diff。
- 运行一组已有 eval case。
- 用户确认后创建 commit/release。
- 不调用真实生产 Action，只生成交付 manifest。

每个阶段完成后运行相关测试并写清楚：已实现、未实现、假设、风险和下一步。不要为了“看起来完整”添加新的 CapabilityDef、OrchestrationDef、ProcedureDef 或额外的中心层；先证明现有原语不够，再提出最小扩展。
