---
name: project-document-routing-roles
description: 将已按 WorkItem 确认的责任角色投影到文档级主办协办展示；不创建新的责任，不跨 WorkItem 推断角色。
---

# 文档角色投影 SOP

> 文档角色是事项级裁决的展示投影。事项级没有闭合证明时，本 Skill 必须保留复核状态。

## 输入

- 已完成的 WorkItem 级 `RoleDecisionSet`；
- 文档与 WorkItem 的来源映射；
- 文档角色投影规则和抑制关系。

## 执行步骤

1. 只读取已确认的 WorkItem 主办，不从文档标题或组织名录新增主办。
2. 仅把具有独立贡献闭合的 WorkItem 协办投影到文档级结果。
3. 多个 WorkItem 的主办可以并列保留，不把它们强行压成唯一单位。
4. 对被抑制、待复核或缺少证据的角色保留原因和原文定位。
5. 输出稳定的文档角色投影，并绑定 artifact、knowledge 和 trace 版本。

## 禁止事项

- 不重新判断当前责任。
- 不读取 Gold 或历史文档角色答案。
- 不把宏观行政主体、泛化集合或静态成员关系自动投影为协办。
- 不因文档级格式要求删除事项级复核状态。

## 交付

输出 `DocumentRoleProjection/1.0`，每个投影角色必须能回溯到一个或多个已确认 WorkItem 及其 Evidence。
