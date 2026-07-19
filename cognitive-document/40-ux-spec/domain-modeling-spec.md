# T-040 — 领域建模与语义链接

## 1. 定位

领域建模是企业 KOS 的主要创作入口。领域是对象、关系、Logic、Policy、Action 和事实 Schema 的语义所有权与发布边界；全局资产页只提供跨领域检索与治理。

模型包不在本页面承担隔离。模型包只在领域发布后，将一个或多个 `DomainRelease` 与 overlay、流水线、UI、样例和测试组装为交付物。

## 2. 用户

- Domain Owner：确认领域边界和发布版本。
- FDE：扩展领域对象、关系、Logic、Policy、Action、映射和验证样例。
- Data Steward：审核事实 Schema、语义链接和来源映射。
- Platform Architect：治理共享领域、跨领域契约和兼容性。

## 3. 页面结构

```text
企业 KOS
├─ 领域
│  ├─ 领域模型
│  ├─ 语义链接
│  └─ 发布契约
├─ 全局术语
├─ 全局分类
├─ 全局对象与关系
├─ 全局 Logic / Policy
├─ 全局 Action
├─ 实例与事实
└─ 领域演进
```

### 3.1 领域列表

展示领域名称、namespace、owner 和状态。切换领域后，右侧全部内容切换到该领域，不混入其他领域草稿。

### 3.2 领域模型

- `owns`：该领域拥有并负责演进的语义。
- `excludes`：明确由其他领域负责的语义。
- 内聚资产：对象与关系、Logic/Policy、Action、事实 Schema、验证套件。
- 导入/导出摘要：显示已锁定 SemanticContract 版本。

### 3.3 语义链接

- Imports：使用其他权威领域的公开语义。
- Exports：本领域对外提供的稳定对象、关系与能力。
- CrossDomainLink：exactMatch、closeMatch、broader/narrower、references、mapsTo、derivedFrom。
- 显示链接版本、mapping 和兼容状态；链接不产生对象复制。

### 3.4 发布契约

展示契约版本、公开语义、消费领域和兼容性。破坏性变更先做消费方影响分析。

## 4. 创建资产规则

1. 新建对象、关系、Logic、Policy、Action 必须选择 `domain_ref`。
2. 作用对象选择器只搜索当前领域和已导入契约中的公开对象。
3. 选择外部对象时创建语义引用，不复制定义。
4. 新建资产先进入领域草稿，随 DomainRelease 验证和发布。
5. 无领域资产禁止保存。

## 5. 核心交互

- 领域切换：更新 URL `domain`，保持可分享上下文。
- Tab 切换：更新 URL `view=model|links|contracts`。
- 新建领域：先填写名称、namespace、purpose，再明确 owns/excludes。
- 发布领域版本：执行内部引用闭合、契约兼容、验证套件和依赖影响检查。
- 加入解决方案：仅把已发布 DomainRelease 写入解决方案声明，不改变资产 owner。

## 6. 状态与错误

| 状态 | 处理 |
|---|---|
| 外部契约版本兼容 | 正常引用 |
| 外部契约有兼容新版本 | 提示升级，不自动漂移 |
| 外部契约破坏性变化 | 阻断发布，生成迁移提案 |
| 链接目标不存在 | 标为 broken，禁止发布 |
| 语义疑似重复 | 建议 exactMatch/closeMatch，不自动合并 |
| Domain Owner 缺失 | 禁止发布 |

## 7. 页面契约草案

```text
GET  /api/kos/domains
POST /api/kos/domains
GET  /api/kos/domains/{domain_id}/workspace
POST /api/kos/domains/{domain_id}/links
POST /api/kos/domains/{domain_id}/releases:validate
POST /api/kos/domains/{domain_id}/releases
POST /api/kos/model-packs:compose
```

## 8. 验收

- [ ] 页面先显示当前领域，再显示资产类型。
- [ ] 经济运行监测、政务公文办理、督办管理可切换。
- [ ] 领域模型、语义链接、发布契约三个视图可切换并写入 URL。
- [ ] 新建 Logic 和对象要求所属领域。
- [ ] 语义链接同时展示提供方、消费方、版本和兼容状态。
- [ ] 解决方案只以“加入解决方案”动作出现；领域页面不提供模型包上传导入。
- [ ] 全局对象/Logic/Action 页面明确是跨领域目录，不是编辑所有权入口。
