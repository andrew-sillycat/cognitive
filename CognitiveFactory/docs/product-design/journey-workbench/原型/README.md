# Cognitive · AI Business Journey Factory

## Ghostwriter Meta-layer UX

2026-09-18 · UX 0.3

入口：`cognitive-ghostwriter.html`。这是对 AI Business Journey Factory 的 Ghostwriter meta-layer 原型：用户先用自然语言或上传 SOP、通话转写、白板照片和业务目标，Ghostwriter 生成 Agent 配置包，再进入优化、产物审查、沙箱验证、版本协作。

核心交互：

```text
自然语言 / SOP / Transcript / Whiteboard
→ Ghostwriter Build
→ Journeys + Context Blocks + Guardrails + Integrations + Simulations
→ 人工 Review
→ Sandbox
→ Review & Ship
→ 运行中问题 → Ghostwriter Optimize
```

页面：Build Agent、持续优化、Agent 产物、沙箱验证、版本与协作。

主入口是对话构建。Journey、条件化 Context Blocks、工具与 Guardrails 是生成后可审查的产物；Journey 编辑器用于检查和微调。`cognitive-factory.html` 与本入口保持同步。

当前可操作：材料登记、目标保存、载入汽车跟进样例、确认业务选择、检查产物、运行六个本地规则案例、审查撤回规则修复提案、重新验证、记录业务审查、保存和导出本地版本快照。自然语言输入尚不触发真实模型生成。

Action Guard 在页面中的角色：Ghostwriter 可以提出 guardrail 和动作变更，但不能绕过权限、审批、证据、版本和沙箱；提案需人工审查后才能进入发布流程。

当前数据和行为是独立 HTML 的演示数据。未接入真实模型、OCR / 转写、DeepSeek Harness、ADP、Context Engine API、工具调用或生产发布。原型没有声称“production-ready Agent”已经生成。

验证：

```sh
node docs/product-design/journey-workbench/原型/verify-ghostwriter.cjs
```

验证覆盖：Build → Agent 产物 → Sandbox 发现撤回规则缺口 → Optimize diff 审查 → 重新运行案例 → 业务审查 → 本地快照；移动端无横向溢出；无页面 JS 错误。本地规则检查通过不代表生产验收通过。
