---
title: T-025 解决方案目录与环境启用
status: Draft
version: v0.2
designed_at: 2026-07-18
last_updated: 2026-07-18
mock: ../../../../40-ux-spec/model-pack-loading.html
---

# T-025 — 解决方案目录与环境启用

## 1. Goal

展示平台从 `cognitive-solutions` 声明式发现的行业解决方案，并让管理员完成依赖检查、环境输入配置、启用、升级和回退。

页面不是上传工具，也不是 zip 包仓库：

```text
解决方案随产品内容累计
  → 系统发现
  → 管理员查看适用场景与依赖
  → 生成启用计划
  → 原子激活
```

用户文案使用“解决方案”；`ModelPack` 只作为内部组合制品术语。

## 2. 页面信息架构

### 2.1 顶部环境条

- 当前环境名称；
- 当前启用方案及版本；
- Snapshot/lock 摘要；
- 健康状态、启用时间；
- 刷新目录入口。

### 2.2 目录筛选

用紧凑 Tab 显示数量：`全部（N）/ 政务（N）/ 企业（N）/ 通用（N）`。不设置大型统计卡。

支持关键词、场景、成熟度和状态过滤。

### 2.3 方案列表

采用列表而非大卡片。每行展示：

- 名称、行业/场景、版本、成熟度；
- 已引用领域数量及主要领域；
- Pipeline、Skill、MCP、Tool 等组件摘要；
- 目录状态：可启用 / 缺少环境输入 / 不兼容 / 当前启用；
- 查看详情、生成启用计划。

### 2.4 右侧详情抽屉

只在点击方案后打开，不常驻遮挡列表。包含：

- 能解决的业务问题；
- DomainRelease 与 SemanticContract 依赖；
- 组件依赖；
- 所需数据源、目标存储和权限；
- 版本变更、验收测试与诊断；
- “生成启用计划”按钮。

### 2.5 启用计划

启用前分四组检查：

1. 契约：Manifest、DomainRelease、SemanticContract、lock 摘要；
2. 兼容：平台版本、元模型纪元、同版本内容冲突；
3. 环境：数据源、目标存储、Secret 引用、权限；
4. 影响：领域/组件 diff、事实投影和回退点。

全部必需项通过后才能启用。启用失败保留当前 Snapshot。

## 3. 状态模型

| 状态 | 含义 | 主操作 |
|---|---|---|
| `available` | 已发现且依赖可解析 | 生成启用计划 |
| `needs_configuration` | 缺少环境输入，不是包缺失 | 配置环境 |
| `incompatible` | 契约/平台/内容摘要冲突 | 查看诊断 |
| `active` | 当前环境正在使用 | 查看运行状态 |
| `upgrade_available` | 当前方案有可兼容新版本 | 查看升级差异 |
| `deprecated` | 仍可运行但不建议新启用 | 查看替代方案 |

不再出现 `importing`、`pulled`、`installed` 等状态。

## 4. Data Binding

| 区域 | API |
|---|---|
| 目录列表 | `GET /api/solutions/catalog` |
| 刷新目录 | `POST /api/solutions/catalog/refresh` |
| 方案详情 | `GET /api/solutions/{id}/{version}` |
| 版本列表 | `GET /api/solutions/{id}/versions` |
| 当前环境 | `GET /api/solution-activations/current?environment_id=` |
| 生成启用计划 | `POST /api/solutions/{id}/{version}/plan` |
| 激活 | `POST /api/solution-activations` |
| 回退 | `POST /api/solution-activations/{id}/rollback` |

## 5. Red Lines

1. 不提供 zip 上传、本地路径输入、导入或拉取按钮。
2. 前端不解析 Manifest，不自行判断兼容性，只展示后端诊断。
3. 方案不拥有对象/关系/Logic/Policy/Action，详情必须显示引用领域。
4. 环境密钥和客户事实不进入 Solution Manifest。
5. 同 ID 同版本内容不一致必须阻断，不能按 root 优先级静默覆盖。
6. 激活必须生成 lock、影响分析和回退点，并原子切换。
7. 大数字统计不占页面主视觉；数量只进入筛选 Tab 或列表摘要。

## 6. Acceptance

- [ ] 页面标题为“解决方案”，不再叫“模型包装载”。
- [ ] 当前环境条展示激活方案、版本、Snapshot 与健康状态。
- [ ] 列表内容来自声明目录，没有上传/导入入口。
- [ ] 数量展示在分类 Tab 中。
- [ ] 点击列表才打开详情抽屉，关闭后列表恢复完整宽度。
- [ ] 详情明确区分 DomainRelease、Pipeline、Skill、MCP、Tool。
- [ ] 启用前能看到契约、兼容、环境和影响四组检查。
- [ ] 激活失败提示保留上一 Snapshot；可从历史记录回退。
