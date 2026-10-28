# Groups：跨类型的扁平分组

2026-10-19 更新。本方案取代只服务 Object Types 的独立分组，以及 Terminology、Value Types 各自维护分类目录的方案。

[打开统一分组管理](../groups.html?ux_workbench=project&ux_scope=project&ux_demo=1)。入口统一为「管理与设置 → 分组管理」，三个资产目录提供同一入口和「调整分组」。

## 用户心智

分组回答“这些资产围绕什么业务主题一起使用”。例如「客户管理」可以同时包含客户术语、客户编号 Value Type 和 Customer Object Type。用户在三个目录看到同一个分组名称，数量只统计当前类型；管理页按类型查看全部成员。

Groups 是扁平、多对多关系，没有 parent_id。一个定义可不分组、加入一个或多个分组。多组筛选取去重并集，再与名称、状态等筛选取交集。「未分组」由缺少成员关联计算。

不再让用户区分“业务分类”和“对象类型分组”两套管理机制。采集归一使用的旧 taxonomy/category 是兼容数据，保留服务和原记录；不再作为这三个定义目录的主分类入口。

## 定义边界

| 概念 | 职责 |
|---|---|
| Groups | 分类、检索与发现，跨类型关联 |
| Object / Value Type / Terminology | 定义身份与内容，分组通过类型引用关联 |
| Link / Interface | 业务关系、类型契约，不由同组推导 |
| 维护方与权限 | Group Owner 维护分类；不会获得成员定义的数据权限 |
| Scope / Workspace | 分组注册空间，不由分组替代 |
| ChangeSet / Release | 语义内容的变更和发布，分组维护不升级依赖 |

新方案是本产品决策。借鉴 Object type groups 的发现与多归属思路，不宣称跨类型 Groups 是 Palantir 的既有实现。

## 最小模型

```json
{
  "id": "grp-stable-id",
  "name": "客户管理",
  "description": "客户身份与联系信息",
  "owner": "maintainer-user-id",
  "revision": 3,
  "members": [
    {"kind":"terminology", "id":"term-customer"},
    {"kind":"value_type", "id":"CustomerCode", "version":"0.1.0"},
    {"kind":"object_type", "id":"Customer"}
  ],
  "counts": {"terminology":1, "value_type":1, "object_type":1}
}
```

同一注册空间内名称去重；改名保持 ID，成员引用去重。Value Type 必须引用已注册的精确版本。对象支持稳定 ID 或当前模型版本引用。当前类型枚举还支持 logic、link_type、action_type；本轮目录接入聚焦上述三类。

## 页面

- Terminology、Value Types：同一个轻量、可收起的平面分组目录；保留各自编辑与筛选。
- Object Types：全宽表格，顶部多选分组弹层；保留领域、生命周期、搜索与分页。
- Groups 管理：搜索、新建、改名、用途、按类型统计、成员列表与移除。
- 行内「调整分组」一次提交所有变动。发生权限或版本冲突时，全部回滚；过期编辑不会覆盖新内容。
- 移除分组先确认，仅删除分组与成员关联，保留所有定义。

## 正式代码与接口

后端：[Groups 服务](../../../foundry/groups/groups.go)、[HTTP 接口](../../../platform/transport/handlers_groups.go)、[集成测试](../../../platform/transport/handlers_groups_test.go)。正式前端：[管理页](../../../web/src/fde/views/GroupsView.vue)、[API](../../../web/src/fde/api/groups.api.ts)。

| 方法 | 路径 | 操作 |
|---|---|---|
| GET / POST | /api/cognitive/groups | 查询 / 创建 |
| GET / PATCH / DELETE | /api/cognitive/groups/{id} | 读取 / 修改 / 移除 |
| POST | /api/cognitive/groups/membership | 事务式调整一个资产的多个分组 |
| GET / POST | /api/cognitive/value-types | 查询 / 创建 Value Type 草稿 |

术语、对象、值类型列表接受 `group=id1,id2` 或 `group=ungrouped`。对象先过滤再分页。

分组使用现有 SQL 连接，新增 ontology_group、ontology_group_member；Value Type 新增 ontology_value_type。启动建表，无演示种子和无静默内存回退。实际自动化测试使用 SQLite；MySQL 使用兼容 DDL，未在本轮运行 MySQL 集成环境。

namespace 来自可信身份的 TenantID + OrgID，以及 scope、workspace_id。scope 为 enterprise（默认）、domain、project；后两者必须提供 workspace_id。注册空间彼此隔离，不能通过 body/query 伪造租户。读写沿用现有 ontology/factory 权限，修改分组要求创建者或管理员；PATCH/DELETE 校验 Revision。

注意：namespace 隔离不是新增的项目成员授权系统。本轮未新增 workspace 成员 ACL。术语和对象仍来自现有 SourceGlossary / Snapshot，未改造成完整的按组织发布的术语版本仓库；调用方和宿主仍须落实既有资产可见性策略。Groups 不提供额外访问授权。

## 迁移与实现边界

原 HTML 使用共享脚本 [asset-groups.js](../asset-groups.js)，数据存浏览器本地，按示例 Scope / Workspace 隔离；正式 Vue 使用真实 HTTP 与 SQL。两者不是同一个运行环境。

HTML 的旧 cognitive-object-type-groups-demo-v1 只向项目示例迁移，保留旧存储原文；企业／领域示例不会导入无 Scope 的历史数据。正式数据库不自动把旧 taxonomy 转换成 Groups，以避免猜测维护方和 Scope；原 category 和采集归一 API 保持兼容。

服务保存 owner、revision、updated_at；本轮不声称实现完整操作审计账本。Value Types 正式代码新增草稿创建和查询；完整编辑、审批、发布与依赖升级不属于本次分组改造。

运行 `node document/40-ux-spec/verify-object-type-groups.mjs` 验证 HTML 跨类型共用、多归属、改名、并发、删除、旧存储迁移和上下文门禁；后端测试另行验证 SQL 重启保留、权限、作用域与原子回滚。
