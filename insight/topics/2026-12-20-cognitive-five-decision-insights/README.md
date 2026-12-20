# Cognitive 五大架构决断外部洞察

- 研究日期：2026-12-20
- 研究范围：强类型 SDK 与薄应用、单案沙箱晋升、组织运行时、证据锚定、确定性裁判
- 证据口径：优先采用官方文档、规范、开源仓库说明；厂商社区答复、路线图演讲和客户案例单独标注证据等级
- 本地衔接：复用 `insight/topics/2026-12-20-enterprise-agent-os/`、`insight/competitors/palantir/`、`insight/competitors/金融尽调/` 已有材料，本轮不重复基础本体元模型调研

---

## 0. 总判断：不要做五份彼此独立的竞品综述

五个方向表面上分别对应前端、数据、组织、报告和评测，但真正共用同一组后端契约。若每个方向各建一套状态、版本、权限和审计字段，后续会出现：

- 前端 SDK 有对象版本，审批流却没有；
- 案件沙箱有分支，委托 Agent 却拿不到案件边界；
- 报告有引用锚点，晋升命令却不保存证据哈希；
- 评测能比较模型回答，却无法断言数据库写入和外部副作用。

因此，Cognitive 应先冻结一个最小 **业务命令与事实账本信封（Command & Fact Ledger Envelope）**，再让五个方向分别用正常用例和失败用例压测它。

最小字段建议如下：

| 字段组 | 必要字段 |
|---|---|
| 命令标识 | `tenant_id`、`case_id`、`command_id`、`idempotency_key`、`request_hash`、`trace_id` |
| 行为主体 | `actor_user_id`、`position_id`、`on_behalf_of_user_id`、`delegation_grant_id`、`actor_chain` |
| 并发控制 | `expected_object_versions`、`expected_graph_version`、`rule_version`、`ontology_schema_version` |
| 时间语义 | `effective_time`、`recorded_time`、`business_date`、`case_lock_version` |
| 证据约束 | `evidence_refs`、`evidence_content_hashes`、`required_conflict_ids`、`report_template_version` |
| 外部副作用 | `external_system`、`external_request_id`、`delivery_state`、`reconciliation_deadline` |
| 结果审计 | `decision`、`reject_reason_code`、`changed_object_ids`、`external_call_count`、`audit_event_id` |

这不是要求第一版就实现完整分布式事务，而是要求所有写操作从第一天起保留这些字段；否则历史快照、撤权、幂等对账和黑盒回归都只能靠日志猜测。

### 优先级建议

1. **P0：D2 晋升与双时态账本、D3 委托/交接/未知结果、D5 确定性考卷。**  
   这三项决定数据是否串案、任务是否失控、AI 改动是否可验证，属于后补成本最高的后端不变量。
2. **P1：D1 强类型 SDK 垂直 Spike。**  
   不做完整竞品报告，直接用一个真实薄页面验证代码生成、版本兼容、Action 预检和对象冲突。
3. **D4 并入 D2 与报告导出链路。**  
   证据槽位、冲突集、报告版本和封卷应作为晋升/定稿协议的一部分，而不是单独做一个“AI 写作提示词”模块。

---

## 1. D1：强类型 SDK + AI 直写薄应用的边界

### 1.1 【可观察事实】

#### 1.1.1 Palantir Developer Console 已把代码分支、SDK 分支和全局分支联成一套开发链路

Palantir 官方文档要求分支化 Developer Console 应用使用匹配版本的 `@osdk/client`、`@osdk/vite-plugin-branch` 和 `@osdk/cli`，并通过 `osdk branch sync` 同步分支 SDK。Global Branching 下，开发环境请求可路由到对应 Ontology 分支。

来源：

- Palantir, *Branching Developer Console applications*  
  <https://www.palantir.com/docs/foundry/developer-console/branching-integration>

#### 1.1.2 OSDK 包之间存在明确的版本兼容约束

OSDK TypeScript 入门文档要求 `@osdk/api`、`@osdk/client`、`@osdk/react` 使用兼容版本；混用旧 `client` 与新 `react` 会产生 TypeScript 错误。SDK 本身由 Developer Console 的 “SDK versions” 生成并以包依赖形式进入应用。

来源：

- Palantir OSDK TypeScript, *Getting Started*  
  <https://palantir.github.io/osdk-ts/react/getting-started/>

Palantir 的 OSDK 2.0 迁移文档称，部分新接口和媒体集能力需要 TypeScript OSDK 2.0，且 1.x 在 2.0 发布后至少维护一年。该时间窗口属于厂商当前文档承诺，不代表长期 LTS 策略。

来源：

- Palantir, *TypeScript OSDK 1.x 到 2.0 迁移指南*  
  <https://www.palantir.com/docs/zh/foundry/ontology-sdk/typescript-osdk-migration>

#### 1.1.3 Palantir 社区明确提示：Object Type / Action Type 本身没有可固定的语义版本

Palantir 员工在开发者社区答复中表示，当前 Object types 和 Action types 没有版本，不能把 SDK 永久固定到某个对象或动作版本；建议通过“新增属性而非重命名、旧属性标记 deprecated、等待消费者迁移”的方式避免破坏 API。移除 Action 时，应先从 Developer Console 的可用 SDK 中移除，但暂时保留在授权 scope 中，避免旧客户端登录令牌立即失去 Action 权限。

证据等级：官方社区答复，不是正式版本规范；落地前仍需以当前版本控制台行为和合同/支持条款复核。

来源：

- Palantir Developer Community, *Guidance on OSDK Versioning*  
  <https://community.palantir.com/t/guidance-on-osdk-versioning/544/2>

#### 1.1.4 Action 提交标准、权限和最终事务校验不是同一层

Palantir 文档将 submission criteria（原 validations）定义为“决定 Action 是否可提交”的业务条件，可组合用户、参数、对象、关系等条件；只有全部条件满足，Action 才能提交。它与“用户能否编辑 Action Type 定义”的管理权限相互独立。

来源：

- Palantir, *Action submission criteria*  
  <https://palantirfoundation.org/docs/foundry/action-types/submission-criteria>

Validate Action API 可返回参数和 submission criteria 的 `VALID` / `INVALID` 评估，但文档明确说明：出于性能原因，校验不会考虑 Foundry 中已有对象或其他数据，例如主键唯一性、用户 ID 是否存在；未传参数会按 `null` 处理。

来源：

- Palantir, *Validate Action*  
  <https://palantirfoundation.org/docs/foundry/api/v1/ontology-resources/actions/validate-action>

Action 权限文档还说明，新 Object Type 默认只允许通过 Action 编辑；通过直接数据集编辑会要求底层数据集编辑权限，并可能暴露比业务工作流所需更多的数据。

来源：

- Palantir, *Action permissions*  
  <https://www.palantir.com/docs/zh/foundry/action-types/permissions>

#### 1.1.5 行/列权限在读取后不会自动随派生数据传播

Palantir 把 object security policies、property security policies、restricted views 归为读取过滤控制。文档明确提示：用户读到的行在读取后是普通数据，不携带可供后续代码自动重新套用策略的元数据或分类标签；强制访问控制与自主访问控制的传播行为不同。

来源：

- Palantir, *Access control propagation*  
  <https://www.palantir.com/docs/foundry/security/access-control-propagation>

#### 1.1.6 并发冲突由 Action 隔离级别和对象版本检查承担

Palantir Action 一致性文档说明：使用批量写入的新 Action Type 默认采用 snapshot isolation；Action 内所有读取基于同一快照，若其他 Action 在本 Action 加载对象后、提交前修改了本 Action 写入的对象，本 Action 会因冲突错误失败。即使两个 Action 修改同一对象的不同属性，也可能发生写-写冲突。

来源：

- Palantir, *Action consistency and isolation*  
  <https://palantirfoundation.org/docs/foundry/action-types/consistency-guarantees>

冲突排查文档同时说明，`Actions:ObjectVersionChanged` 可能由底层数据源更新触发，甚至更新的是同一 Object Type 下其他对象，也可能导致当前 Action 失败。这说明粗粒度版本保护会带来误冲突和重试成本。

来源：

- Palantir, *Debug conflict errors*  
  <https://palantirfoundation.org/docs/foundry/action-types/debug-conflict-errors>

### 1.2 【机制推断】

1. **强类型 SDK 的主要价值不是“页面生成得快”，而是把对象字段、Action 参数、枚举和返回结构的错误左移到编译期。**  
   但它只能覆盖进入正式构建链、使用生成包版本的代码；AI 临时生成后直接动态执行的脚本不能享受同等保护。

2. **SDK 版本兼容必须分成三层：**
   - 语言/包版本兼容：`@osdk/*` 或 Cognitive SDK 内部包；
   - 生成产物版本：某个 Ontology Schema 生成出的客户端；
   - 服务端运行时兼容：旧客户端、滚动发布中的服务端、旧 Action 授权 scope。

3. **前端不能保存第二套业务事实状态。**  
   选中对象、筛选条件、抽屉开关、列宽排序属于视图状态；金额、担保关系、审批状态、证据结论必须来自对象查询或 Action 提交结果。页面可以有表单草稿，但草稿必须显式标记为未提交，不能伪装成已采信事实。

4. **Action 预检只能改善表单体验，不能替代提交时事务。**  
   唯一性、外键存在性、最新对象版本、权限撤销、外部系统状态都可能在预检后、提交前变化。

5. **字段脱敏不能只靠前端隐藏列。**  
   若 SDK 查询结果已经包含敏感字段，浏览器缓存、AI 上下文、导出文件和错误日志都可能成为泄漏面。字段级权限应在服务端查询投影、Action 参数授权和导出层同时执行。

### 1.3 【尚未证实的边界】

- 本轮没有找到 Palantir 关于“终端用户保存临时视图（列宽、筛选、排序）”的独立声明式状态模型、JSON Schema 或版本迁移机制；不能据此断言 Workshop 一定存在一个可直接照搬的“薄视图层”。
- 没有验证 OSDK 在浏览器端对字段级权限、对象缓存失效、切行未提交表单保护的具体默认行为；这些需要实际搭建最小应用测试。
- Palantir 社区关于 Object/Action 无独立版本的答复时间为 2024 年，当前版本可能已有新的版本能力，正式设计前需复核最新官方 Schema 和 OpenAPI。
- Shopify App Bridge、Airplane、Supabase Typed Client 本轮未取得足够强的一手契约证据，因此不把它们的经验写成确定结论。

### 1.4 【对 Cognitive 的具体取舍建议】

1. **做一个两周内可完成的 SDK Spike，而不是先做低代码画布。**  
   选“尽调专席”一个真实页面，生成 TypeScript SDK，覆盖：查询案件对象集、打开单个担保关系、提交《担保解除函》Action、展示字段权限、处理版本冲突。

2. **Cognitive SDK 采用“新增不破坏 + 显式废弃窗口 + 服务端兼容路由”：**
   - 字段重命名必须同时保留旧字段读兼容和双写期；
   - 删除 Action 前先标记 deprecated，并保留授权 scope；
   - CI 中加入 SDK 生成、类型检查、契约测试和示例应用构建；
   - 每个生成包记录 `schema_version`、`generator_version`、兼容服务端版本范围。

3. **前端统一错误模型：**
   - `VALIDATION_FAILED`：字段级错误，回到具体输入槽；
   - `PERMISSION_DENIED`：不暴露字段是否存在；
   - `OBJECT_VERSION_CONFLICT`：展示“他人已更新”的字段差异，让用户选择合并或放弃；
   - `SUBMISSION_CRITERIA_FAILED`：展示当前不满足的业务条件；
   - `DELIVERY_UNKNOWN`：进入对账状态，不允许盲目重复提交。

4. **视图状态单独建表/JSON：**
   - 只保存 `columns`、`filters`、`sort`、`density`、`selected_case_id` 等展示偏好；
   - 带 `view_schema_version`，可迁移、可重置；
   - 一旦需要跨对象计算、业务规则、写操作或复杂权限，就升级为版本化 Query/Function/Action，而不是继续扩展视图 DSL。

### 1.5 正反例

- **正常用例：** 经办人在尽调专席选择一条担保关系，上传解除函并提交。SDK 在编译期确认参数类型，页面调用 validate 展示可提交状态，最终 Action 在一个事务中更新关系状态、写入证据引用和审计事件。
- **失败反例：** 底座把 `guaranteeAmount` 从字符串改为金额对象，或另一经办人先提交了解除函。旧页面可能在编译期失败；若绕过编译期，则服务端因参数 Schema 或对象版本冲突拒绝。拦截层依次是 **CI/SDK 类型检查 → API Schema 校验 → Action 提交标准 → 数据库乐观锁/事务**，不能只靠前端弹窗。

---

## 2. D2：单案沙箱事实向全企图谱的受控晋升

### 2.1 【可观察事实】

#### 2.1.1 Palantir Scenario 提供与主 Ontology 隔离的假设编辑空间

Palantir 官方文档将 Ontology Scenario 描述为隔离的 what-if 环境：Scenario 内的 Action 编辑不会直接影响主 Ontology，可用于分支分析、比较和后续合并/应用。OSDK 文档提供在 Scenario 中执行 Action、处理 Scenario 引用、检查冲突对象等客户端能力；其中 `getConflictingObjects` / `conflictingObjectsAsyncIter` 标注需要较新的 `@osdk/client` 版本。

来源：

- Palantir, *Ontology scenarios overview*  
  <https://www.palantir.com/docs/foundry/ontology/overview-ontology-scenario>
- Palantir, *Use scenarios with the OSDK*  
  <https://www.palantir.com/docs/foundry/ontology/osdk-scenario>

本轮证据能证明“存在隔离编辑、分支同步和冲突查询机制”，但没有完整证明 Scenario 自带金融案件所需的证据顺位、跨案审批、法律封卷和历史报告快照。

#### 2.1.2 lakeFS 用三向合并处理对象存储分支冲突

lakeFS 文档说明，merge 会寻找共同祖先并进行三向合并；双方对同一文件/对象内容作出不同修改、一方修改而另一方删除等情况会形成 conflict。底层 KV 实现使用 Compare-And-Set 乐观锁，在提交时检查分支状态是否仍与开始时一致。

来源：

- lakeFS, *Merges*  
  <https://docs.lakefs.io/latest/understand/how/merge/>
- lakeFS, *Internals*  
  <https://docs.lakefs.io/concepts/internals/>
- lakeFS, *Glossary: atomic merge / cross-collection consistency*  
  <https://docs.lakefs.io/understand/glossary/>

lakeFS 的原子性是数据版本和多集合提交层面的保证，不等于业务实体合并、证据冲突裁决或审批合规。

#### 2.1.3 Dolt 提供 SQL 数据库分支、合并和冲突表机制

Dolt 文档把分支、合并、冲突解决和 SQL 事务纳入数据库版本控制流程；合并可能因数据冲突、约束冲突等失败，冲突需要通过冲突表和解决流程处理。

来源：

- Dolt, *Merges*  
  <https://www.dolthub.com/docs/sql-reference/version-control/merges/>

#### 2.1.4 双时态数据有成熟的数据库模型

MariaDB 文档区分：

- System-versioned tables：由数据库记录行版本的系统时间；
- Application-time periods：由应用定义业务有效时间区间；
- Bitemporal tables：两者结合，同时管理业务有效期和系统记录历史。

应用时间期间可通过 `WITHOUT OVERLAPS` 唯一索引约束同一实体的有效区间不重叠。

来源：

- MariaDB, *System-Versioned Tables*  
  <https://mariadb.com/kb/en/system-versioned-tables/>
- MariaDB, *Application-Time Periods*  
  <https://mariadb.com/kb/en/application-time-periods/>
- MariaDB, *Bitemporal Tables*  
  <https://mariadb.com/resources/blog/temporal-tables-part-5/>

#### 2.1.5 Gotham 的公开资料只能证明动态对象数据库和任务交接定位，不能证明案卷晋升细节

Gotham API 文档说明其后端 RevDB 是由动态 Ontology 支持的对象数据库，可通过 REST API 创建和操作对象。Palantir 2025 Form 10-K 称 Gotham 支持分析人员与操作人员之间的交接并维护完整操作图景。

来源：

- Palantir, *Gotham API Introduction*  
  <https://www.palantir.com/docs/docs/gotham/api>
- Palantir, *Gotham API getting started*  
  <https://www.palantir.com/docs/gotham/api/v1/general/overview/getting-started>
- Palantir 2025 Form 10-K  
  <https://investors.palantir.com/files/2025+FY+PLTR+10-K.pdf>

但本轮没有取得“调查 Notebook 候选实体 → 审批发布 → 全局图谱”的一手操作手册或 API 契约，不能把该流程当作已证实产品能力。

### 2.2 【机制推断】

单案事实至少需要三种可见性状态，而不是简单的“草稿表 + 正式表”：

1. `case_draft`：仅案件成员可见的候选节点、边、数值和判断；
2. `promotion_proposed`：已提交晋升、等待复核或冲突裁决的变更集；
3. `adopted`：经授权 Action 写入全局图谱并带证据和版本的事实。

查询案件图谱时，可在服务端组装：

```text
全局已采信事实
UNION 本案候选草稿（仅本案授权角色）
UNION 本案晋升中变更（按审批状态控制可见性）
```

但不能让草稿直接覆盖全局对象 ID。候选实体应使用 `candidate_id` 与全局 `golden_id` 建立匹配/合并关系，避免 AI 或经办人误把相似企业当成同一法人。

晋升应是一个命令，而不是后台 ETL：

- 输入案件 ID、变更集 ID、证据哈希、规则版本、预期图谱版本；
- 执行权限、封卷状态、必填证据、冲突未决项和 Maker-Checker 校验；
- 成功后生成全局事实版本、晋升事件和审计记录；
- 失败时保持案件草稿不变并返回具体冲突。

### 2.3 【尚未证实的边界】

- lakeFS/Dolt 解决的是文件、表、行或提交级合并；“同一担保关系出现解除函”“同一企业股权比例存在区间值”这类业务冲突仍需 Cognitive 自建证据模型和裁决规则。
- 双时态表能保存时间区间，但不会自动决定哪份证据优先、谁有权采信、历史报告应绑定哪个规则版本。
- 历史报告不漂移不能只依赖数据库历史行；报告中的计算结果、模板、规则、证据文件和 AI 模型输出也需要版本清单。
- Palantir Scenario 的合并权限、审批、审计和法律保留能力需在真实环境或更细文档中验证。

### 2.4 【对 Cognitive 的具体取舍建议】

1. **建立 Claim / Assertion 层，而不是只存最终实体属性。**  
   每条关键主张记录：主体、谓词、客体、数值/区间、单位、业务有效期、证据、来源等级、采集时间、采信状态、案件 ID。

2. **晋升变更集按聚合边界提交。**  
   一笔担保关系及其证据、主体匹配、审批意见应属于同一 promotion command；避免只晋升边而遗漏证据或反向义务。

3. **冲突队列按“同一业务主张”归并。**  
   例如同一 `guarantee_id` 的当前余额、效力状态、担保期限出现矛盾时，不允许 last-write-wins；应并列展示证据时间、来源、案件、经办人、证据哈希和冲突类型。

4. **定稿报告保存可重放 Manifest：**
   - 输入对象版本 ID；
   - 证据文件哈希和页码区域；
   - 规则/评分/计算函数版本；
   - 报告模板和段落版本；
   - 生成模型与提示词版本（若使用 AI）；
   - 最终 PDF/结构化报告哈希。

5. **新案件默认读取当前已采信事实；回看旧报告读取报告 Manifest 固定的版本集合。**  
   全局图谱更新不反向修改已封卷报告。

### 2.5 正反例

- **正常用例：** 甲案发现一条担保边，标记为候选并关联合同；复核人批准晋升后，第二个案件查询同一企业时可看到该已采信关系及其来源案件。
- **失败反例：** 甲、乙两案同时引用同一厂房抵押，乙案提交晚到的《担保解除函》。两边并发晋升时，服务端对象版本或变更集版本不匹配，系统生成冲突任务而不是覆盖甲案结论；在有权人员裁决前，全局图谱保留原有效力状态并展示解除函候选证据。拦截层为 **案件授权查询 → 晋升 Action → 冲突检测/乐观锁 → 数据库事务与审计**。

---

## 3. D3：岗位、限期委托、换人换 AI 不断档的组织运行时

### 3.1 【可观察事实】

#### 3.1.1 Temporal 明确要求 Activity 按可能重复执行来设计幂等

Temporal 错误处理文档说明，Activity 可能因重试执行多次；Worker 可能已完成 Activity、但在向 Temporal 服务回报结果前崩溃，导致服务端再次重试。官方建议使用幂等键防止重复操作，并可组合 Workflow Run ID 与 Activity ID 形成跨重试稳定、跨工作流唯一的值。

文档还将授权失败、业务规则违反、输入校验错误等归为不应盲目重试的永久错误；Saga 模式用于多步流程失败后的补偿。

来源：

- Temporal, *Error handling*  
  <https://docs.temporal.io/best-practices/error-handling>

Temporal Activity 取消需要 Activity 心跳才能收到取消信号，并给 Activity 时间清理资源；取消不是对任意阻塞外部调用的即时强杀。

来源：

- Temporal, *Activity execution*  
  <https://docs.temporal.io/activity-execution>

Signal 可异步改变运行中 Workflow 状态，但 Signal handler 本身不直接返回处理结果。

来源：

- Temporal, *Workflow message passing*  
  <https://docs.temporal.io/develop/java/message-passing>

#### 3.1.2 Restate 提供入口幂等键、调用标识和取消/杀死语义

Restate 文档说明，HTTP/gRPC 请求可通过 `Idempotency-Key` 请求头幂等调用；调用完成后响应默认保留 30 分钟，同一幂等键在保留期内重发会返回同一响应而不重新执行服务。保留期可通过请求头调整。

Restate 的 cancel 会尝试中断睡眠、等待和子调用，并让 handler 执行补偿逻辑；kill 则立即停止调用树且不给 handler 补偿机会，可能留下不一致状态。

来源：

- Restate, *Invocation*  
  <https://docs.restate.dev/services/invocation/>

#### 3.1.3 特权身份系统已有“合格身份—激活—时限—审批”模型

Microsoft Entra PIM 区分 eligible assignment 与 active assignment。用户需激活合格角色，激活可要求 MFA、业务理由和审批；激活最大持续时间可配置为 1–24 小时，分配也可设置起止日期。

来源：

- Microsoft Learn, *Configure Azure resource role settings in PIM*  
  <https://learn.microsoft.com/en-gb/entra/id-governance/privileged-identity-management/pim-resource-roles-configure-role-settings>
- Microsoft Learn, *What is Privileged Identity Management?*  
  <https://learn.microsoft.com/zh-cn/entra/id-governance/privileged-identity-management/pim-configure>

NIST SP 800-53 AC-12 要求系统在组织定义的条件或触发事件后自动终止会话；NIST SP 800-63B 还定义整体会话超时和不活动超时。

来源：

- NIST SP 800-53 AC-12 控制文本镜像  
  <https://commoncriteria.github.io/pp/references/nist800-53controls.html>
- NIST SP 800-63B, *Session Management*  
  <https://pages.nist.gov/800-63-4/sp800-63b/session/>

这些机制主要解决用户会话和特权激活，不自动解决后台工作流、Agent 任务、岗位队列和外部系统副作用。

#### 3.1.4 Maker-Checker 要求创建人与审批人分离

Citi 对 Dual Approval 的公开说明是：maker 创建请求，checker 审核并批准；启用后符合条件的交易进入预选 checker 池，审批人可在独立设备上核验并放行。

来源：

- Citi, *Why dual approval matters*  
  <https://www.citigroup.com/global/insights/print/why-dual-approval-matters>

厂商说明可证明产品层常见控制形态，但自审自批的最终拦截仍应在 Cognitive 服务端命令事务中实现，不能依赖前端按钮隐藏。

#### 3.1.5 委托链有标准身份声明，但长期异步 Agent 委托仍在草案阶段

RFC 8693 定义 OAuth 2.0 Token Exchange，并用 `act` claim 表达委托发生后的实际行为者；令牌交换是否允许委托由授权服务器策略决定，RFC 本身不定义具体授权策略。

来源：

- IETF RFC 8693, *OAuth 2.0 Token Exchange*  
  <https://datatracker.ietf.org/doc/html/rfc8693>

关于长期运行 Agent、后台任务在原 subject token 过期后继续获取令牌的问题，IETF 异步委托草案提出 delegation handle、`scope`、`aud`、`exp`、`jti`、剩余续期次数等字段。该文档是草案，不是已完成标准，只能作为字段设计参考。

来源：

- IETF Draft, *OAuth 2.0 Async Delegation*  
  <https://datatracker.ietf.org/doc/html/draft-zhu-oauth-async-delegation-04/>

### 3.2 【机制推断】

1. **岗位与个人必须解耦。**  
   任务、审批单、案件权限和 Agent 运行实例应绑定 `position_id` 与当前任职关系；人员调岗或离职时，岗位历史保留，但当前授权和任务租约失效。

2. **撤权要区分三个时刻：**
   - 阻止新命令：API 网关/PDP 立即拒绝旧岗位令牌；
   - 中断可取消工作：工作流收到撤销信号，停止后续 Activity；
   - 已发出的外部副作用：不能假设可撤回，必须查询外部状态并进入对账。

3. **委托给 AI 的不是“无限员工账号”，而是一张受控委托单。**  
   至少包含委托人、岗位、Agent 身份、案件/对象范围、可调用 Action/工具子集、金额或次数上限、预算、有效期、执行频率、异常交还条件、是否允许转委托、撤销方式和幂等约束。

4. **任务交接需要租约和队列语义。**  
   经办人领取任务后获得带心跳的 lease；lease 过期、岗位变更或委托撤销时，任务回到岗位队列，同时保留未完成承诺、最近外部请求号、已完成步骤和禁止重试原因。

5. **`delivery_unknown` 是显式状态，而不是失败重试的同义词。**  
   超时只代表“调用方不知道结果”，可能外部已经受理、已经发函、已经锁额度。必须先按幂等键/外部请求号查询或等待对账回调。

### 3.3 【尚未证实的边界】

- 没有证据表明 Temporal/Restate 能直接理解企业岗位、异人复核、限期授权或银行审批权限；这些是 Cognitive 必须自建的组织模型和 PDP。
- NIST 会话终止不等于工作流终止；访问令牌撤销也不一定能中断已经在外部系统执行的请求。
- RFC 8693 的 `act` 只解决委托身份表达，不提供预算、任务频次、业务交还条件和外部副作用对账。
- 异步委托草案尚未成为正式标准，不能向客户表述为“兼容官方长期标准”。

### 3.4 【对 Cognitive 的具体取舍建议】

1. **建立岗位任职历史表和授权纪元（auth epoch）。**  
   每次任职、调岗、停权、委托变更生成新的授权版本；工作流在每个敏感 Activity 提交前重新检查 `grant_id`、`position_id` 和 auth epoch。

2. **委托单字段结构化：**
   - 目标与案件范围；
   - 允许工具/Action 白名单；
   - 最大金额、次数、Token 预算和运行时长；
   - 计划执行时间/频率；
   - 必须升级给人的条件；
   - 撤销开关和撤销生效点；
   - 外部请求幂等键前缀；
   - 委托到期后的任务归属岗位。

3. **审批命令在服务端强制 Maker-Checker：**
   - `maker_user_id != checker_user_id`；
   - checker 必须拥有当前岗位授权且不能是委托链中的同一自然人；
   - 审批期间对象版本变化时要求重新确认；
   - 自审请求返回确定性错误码并写审计。

4. **外部调用采用 Outbox + 对账状态机：**
   `pending → dispatched → acknowledged / rejected / delivery_unknown → reconcile_required → confirmed / compensated`。  
   未知状态下禁止自动发起第二笔相同业务请求；只有外部明确不存在受理记录，或对账确认可安全重试时，才允许使用同一幂等键重试。

### 3.5 正反例

- **正常用例：** 主管委托 Agent 每日检查待补件并催办，超过 24 小时未处理则交还主管。Agent 在限定案件范围和催办 Action 内运行，每次催办带幂等键，到期自动生成交接摘要。
- **失败反例：** 经办人离职瞬间，Agent 正在调用外部锁额度接口。网关先阻止后续新 Action；工作流尝试取消等待中的步骤，但锁额度请求超时进入 `delivery_unknown`。系统不重复锁额度，而是通过外部请求号对账；确认已锁则更新本地额度状态并把任务归还接任岗位，确认未受理才安全重试。拦截层为 **API 授权/PDP → 工作流取消信号 → Activity 幂等键 → 外部系统查询/对账 → 本地事务与审计**。

---

## 4. D4：原件证据锚定、受保护数字锁与反报喜不报忧

### 4.1 【可观察事实】

#### 4.1.1 Workiva 的链接模型区分源值、目标值、发布状态和单元格锁

Workiva 官方文档说明：

- 源链接是原始信息来源，目标链接是其他文件中的引用实例；
- 源值改变后不会自动更新所有目标，需要用户执行 Publish；
- 发布者只能发布自己的链接变更，文档 Owner 可发布全部链接；
- 锁定目标单元格可阻止本地编辑和格式修改，但若源值变化并发布，目标仍会随源更新；
- 只有文档 Owner 能锁定或解锁单元格。

来源：

- Workiva, *Create a link*  
  <https://support.workiva.com/hc/en-us/articles/360036000611-Creating-Links>
- Workiva, *Link and publish in Documents*  
  <https://support.workiva.com/hc/en-us/articles/360042390592-Link-and-publish-in-Documents>
- Workiva, *Link and publish in Spreadsheets*  
  <https://support.workiva.com/hc/en-us/articles/360036003251-Link-and-publish-in-Spreadsheets>
- Workiva, *Manage a table: Lock cells*  
  <https://support.workiva.com/hc/en-us/articles/360036002571-Manage-a-table>

Workiva 一场产品路线图交流中还提到，用户担心源表格在审批后继续被修改，因此希望锁定已批准值。该内容属于厂商路线图/问题陈述，不能证明所有审批后锁定能力已正式发布。

来源：

- Workiva, *Sustainability Management Product Roadmap and Innovations*  
  <https://www.workiva.com/resources/sustainability-management-product-roadmap-and-innovations>

#### 4.1.2 Hebbia 已把幻灯片引用和数字核对作为产品能力公开

Hebbia 2026 年 6 月产品更新称：

- Chat 生成的 PowerPoint 可在页脚显示内联引用标记和来源；
- Tick-and-Tie Agent 可提取演示材料中的指标，并与上传的参考文件逐页交叉核对。

来源：

- Hebbia, *What’s New: June Disclosure 2026*  
  <https://www.hebbia.com/blog/whats-new-june-disclosure-2026/>

OpenAI 客户案例引用 Hebbia 测试称，在相同金融研究案例和专家评分标准下，相关引用摘录表现较高。该测试由厂商/模型方语境披露，样本、提示词和复现实验未在本轮独立验证，不能作为 Cognitive 的准确率承诺。

来源：

- OpenAI, *Hebbia 借助 GPT-6 Astra 提升金融研究表现*  
  <https://openai.com/zh-Hans-CN/business/customer-stories/hebbia/>

#### 4.1.3 Palantir Citation 能定位对象、文档页和外部 URL，但引用本身不是数值锁

Palantir Agent Studio 支持三类引用格式：

- Ontology 对象：object RID，或 object type ID + primary key；
- PDF 文档：media set key、media item key 和可选页码；
- 外部 URL：名称和链接。

文档明确说明，Document/Ontology context 可自动生成引用；function-backed context 默认不提供引用，需要通过提示词要求模型按格式输出。

来源：

- Palantir, *Agent Studio citations*  
  <https://palantirfoundation.org/docs/foundry/agent-studio/citations>

因此，Citation 解决“跳到来源”的交互问题，但不能单独证明抽取值正确、段落未被改写、冲突已披露或报告已封卷。

### 4.2 【机制推断】

严肃报告至少要拆成以下对象：

1. `EvidenceSpan`：文件、页码、区域、原文摘录、哈希、采集时间；
2. `FactSlot`：报告中可被程序识别的数值/日期/主体/比例槽位；
3. `FactValueVersion`：槽位的一次取值，支持单值、区间、单位、期间、口径和来源；
4. `ConflictSet`：同一业务主张的矛盾证据、不利记录和处置状态；
5. `ReportBlock`：自然语言段落、表格行或图表，绑定若干 FactSlot；
6. `ReportVersion`：报告草稿、待发布、已发布、已封卷和过期状态；
7. `HumanOverride`：人工覆盖 AI 校验结果的理由、批准人和时间。

“AI 润色”只能改变语言表达，不能创建或替换已锁定数值槽位。若需要改数，必须回到事实采信动作，留下新证据、新版本和变更原因。

当源事实更新时，系统不应静默改写已发布报告，而应：

- 标记引用该事实的段落为 `source_changed`；
- 生成新旧值差异和影响范围；
- 要求经办人重新确认或创建报告新版本；
- 已封卷历史报告继续使用旧版本 Manifest。

### 4.3 【尚未证实的边界】

- Workiva 的链接和单元格锁能证明“源—目标传播 + 发布控制 + 本地防编辑”，但没有证明自然语言段落语义与结构化数值之间存在细粒度双向绑定。
- Hebbia Tick-and-Tie 的具体抽取 Schema、误报率、冲突处理和审计导出格式未取得技术文档；需要产品实测或演示环境验证。
- “强制暴露不利证据”不能简单规定为所有负面材料都进入报告，否则会造成材料堆砌。重要性判断规则、人工豁免和法律边界需要业务制度共同定义。
- 大模型可以辅助发现冲突，但不能作为数值是否被篡改的最终裁判。

### 4.4 【对 Cognitive 的具体取舍建议】

1. **导出前执行确定性报告门禁：**
   - 每个重大数值槽位必须绑定至少一个有效 EvidenceSpan；
   - 单位、币种、期间、主体、口径必须匹配；
   - 原文为区间时，不得被模型收窄为确定单值；
   - 引用页码和文件哈希必须可打开、可还原；
   - 未解决的高优先级冲突、逾期、诉讼、亏损等不利项必须有“已披露/不适用/人工豁免”状态。

2. **人工豁免必须独立留痕。**  
   若经办人认为某项不利证据不重大，需要选择制度依据、填写理由并由有权角色复核；AI 不得自行删除冲突或把豁免理由写得看似系统结论。

3. **报告编辑器采用“文本可改、数值槽受控”的交互。**  
   AI 可重写解释性段落，但数值以 chip/变量槽展示；直接键入未绑定数字时提示“该数字未溯源”，导出时按未绑定项拦截或加水印。

4. **封卷后采用不可变报告包。**  
   包内包含 PDF、结构化 JSON、证据文件哈希、对象版本、规则版本、报告模板版本和审批记录。

### 4.5 正反例

- **正常用例：** 原文为“2019 年记录载明持股比例区间 75%–100%”。报告保留区间、年份、口径和页码引用；导出前校验通过，读者可点击跳到原件区域。
- **失败反例：** AI 将区间改写成 80%，或遗漏最新诉讼记录。报告服务在导出时比对 FactSlot 与已采信值，并检查高优先级 ConflictSet 是否全部处置；校验失败则阻止封卷。若有权人员强制豁免，系统记录豁免人、理由、时间和报告版本。拦截层为 **编辑器槽位约束 → 报告服务校验 → 冲突/证据数据库 → 封卷导出 API**，而不是只靠提示词要求模型“不要篡改”。

---

## 5. D5：不依赖大模型主观打分的业务级黑盒裁判

### 5.1 【可观察事实】

#### 5.1.1 AIP Evals 把测试用例、目标函数和评估函数拆成独立概念

Palantir AIP Evals 官方文档说明，其用于评估 AIP Logic、Chatbot、代码函数和 Agent；核心概念包括 evaluation suite、target function、test case、evaluation function 和 metrics，并支持跨运行比较结果、观察多次运行差异。

来源：

- Palantir, *AIP Evals overview*  
  <https://www.palantir.com/docs/foundry/aip-evals/overview>

这证明厂商评测平台支持可编程评估函数，但“评估函数”是否断言数据库对象、相邻案件和外部调用，取决于使用方实现；平台本身不等于业务黑盒最高法院。

#### 5.1.2 Stripe 的迁移方案给出了影子模式、幂等切换和监控指标

Stripe 官方升级指南在 Webhook 事件迁移中建议：

- 新处理程序先以 shadow mode 运行，获取完整事件和相关对象，但不写数据库，只记录“本应执行的操作”；
- 影子运行至少 24–48 小时，检查签名、延迟、行为一致性、错误率和缺失数据；
- 双处理程序重叠期使用同一幂等键去重，例如用旧快照事件 ID 关联新精简事件；
- 切换期比较数据库写入模式，异常时禁用新处理程序写入；
- 重叠窗口保持较短，通常为数小时到一天。

来源：

- Stripe, *升级您的集成*  
  <https://docs.stripe.com/upgrades>

#### 5.1.3 GitHub Scientist 明确限制影子实验不能用于有副作用的写路径

GitHub Scientist 的控制块始终作为正式返回值，候选块用于比较、计时和记录异常；比较逻辑可自定义。文档明确提示：因为实验是否运行候选代码不完全可控，Scientist 只适合不会改变数据的方法；涉及写入时，应同时改造新旧系统的写入侧，并在读时验证结果，同时准备对账脚本。

来源：

- GitHub Scientist README  
  <https://github.com/github/scientist>

#### 5.1.4 属性测试可自动生成操作序列并在每步后检查不变量

Hypothesis 有状态测试文档说明，RuleBasedStateMachine 可生成一系列规则调用，通过 Bundle 在步骤间传递生成对象，并在每一步后执行 invariant；失败时输出可复现的最短操作序列。

来源：

- Hypothesis, *Stateful tests*  
  <https://hypothesis.readthedocs.org/en/latest/stateful.html>

### 5.2 【机制推断】

Cognitive 的“黑盒裁判”应分层：

1. **确定性业务断言：** 对象字段、状态、版本、权限拒绝、案件隔离、外部调用次数；
2. **状态差分：** 实际写入对象 ID 集合与预期集合比较，而不是只比较新增/更新/删除数量；
3. **契约测试：** SDK、Action、Webhook、外部系统请求/响应 Schema；
4. **属性/并发测试：** 随机生成领取、转办、撤权、重复回调、并发晋升序列，检查不变量；
5. **语义评测：** 仅对报告完整性、回答相关性等难以完全确定的部分使用模型评分，且评分模型本身要有固定考卷和一致性评估。

线上例外、人工豁免、反复补件和长耗时卡点只能作为改进线索。它们不能自动修改规则；应先形成假设，再进入离线回放、影子比对、限定范围灰度和一键撤回。

### 5.3 【尚未证实的边界】

- Stripe/GitHub 的模式来自 API 迁移和关键代码重构，不直接等同于金融制度灰度、监管报备或客户告知流程。
- 影子比对不能安全地双发外部副作用；对发函、放款、锁额度等操作，只能记录意图或使用沙箱/模拟网关。
- 属性测试需要可执行的业务模型和不变量；若制度规则本身模糊，自动生成用例不能消除规则歧义。
- 大模型裁判可能产生不稳定评分，不能作为唯一上线门禁。

### 5.4 【对 Cognitive 的具体取舍建议】

1. **建立冻结真案考卷。**  
   每个用例包含输入数据快照、身份与岗位、委托状态、外部系统录制响应、预期命令结果、预期数据库状态、预期外部调用和预期审计事件。

2. **每个案件至少断言五类结果：**
   - 目标对象精确匹配；
   - 相邻案件/共享资产零误伤；
   - 越权、自审、跨案访问和旧令牌 100% 被拒；
   - 外部副作用恰好一次或进入可对账未知状态；
   - 报告证据、冲突和导出状态一致。

3. **加入变异测试。**  
   故意交换两案预期对象、篡改金额、删除证据、重复提交回调、撤权后继续提交、并发晋升同一担保，验证测试能否抓到错误。

4. **制度灰度采用单部门/单案件类型/单周范围：**
   - 新规则先离线回放历史案件；
   - 再 shadow 只生成建议不写业务状态；
   - 小范围启用时保留旧规则对照和一键停用；
   - 在途案件锁定规则版本，避免切换中同一案件前后适用不同制度；
   - 灰度指标包括错误拒绝、错误放行、人工豁免、补件次数、外部重复请求和结案时长。

### 5.5 正反例

- **正常用例：** 新审批规则在历史快照上回放，系统比较新旧决策、写入对象和外部请求；差异经人工分类后进入限定部门灰度。
- **失败反例：** 新模型在测试中生成了正确的新增/更新数量，却把担保关系写到相邻案件。状态差分按对象 ID、案件 ID 和边 ID 断言失败，CI 阻止发布；同时模拟外部超时后的重复回调，断言只产生一次有效发函。拦截层为 **隔离数据快照 → 命令执行器 → 数据库状态差分 → 外部调用模拟网关 → CI 门禁**。

---

## 6. 建议的落地顺序

### 第一阶段：共享契约与三个硬失败用例

先实现最小命令信封、对象版本、岗位授权、幂等键、证据引用和审计事件，并打通三个端到端反例：

1. 两案并发晋升同一担保关系，冲突不得 last-write-wins；
2. 经办人撤权/外部超时后，任务可交接且不得重复发函；
3. AI 篡改报告数值或遗漏未决冲突时，导出被拦截。

### 第二阶段：D1 SDK Spike 与 D5 考卷合并

用同一个尽调薄页面生成 SDK，并把上述三个失败用例转成自动回归测试。SDK 字段变更、Action 错误和版本冲突直接在页面上验证。

### 第三阶段：灰度与制度进化

从运行日志中提取高频豁免、退回补件和超时对账事件，形成规则改进候选；所有候选必须先进入冻结考卷或影子比对，再限定范围灰度。

---

## 7. 主要来源清单

### D1

- <https://www.palantir.com/docs/foundry/developer-console/branching-integration>
- <https://palantir.github.io/osdk-ts/react/getting-started/>
- <https://www.palantir.com/docs/zh/foundry/ontology-sdk/typescript-osdk-migration>
- <https://community.palantir.com/t/guidance-on-osdk-versioning/544/2>
- <https://palantirfoundation.org/docs/foundry/action-types/submission-criteria>
- <https://palantirfoundation.org/docs/foundry/api/v1/ontology-resources/actions/validate-action>
- <https://www.palantir.com/docs/zh/foundry/action-types/permissions>
- <https://www.palantir.com/docs/foundry/security/access-control-propagation>
- <https://palantirfoundation.org/docs/foundry/action-types/consistency-guarantees>
- <https://palantirfoundation.org/docs/foundry/action-types/debug-conflict-errors>

### D2

- <https://www.palantir.com/docs/foundry/ontology/overview-ontology-scenario>
- <https://www.palantir.com/docs/foundry/ontology/osdk-scenario>
- <https://docs.lakefs.io/latest/understand/how/merge/>
- <https://docs.lakefs.io/concepts/internals/>
- <https://docs.lakefs.io/understand/glossary/>
- <https://www.dolthub.com/docs/sql-reference/version-control/merges/>
- <https://mariadb.com/kb/en/system-versioned-tables/>
- <https://mariadb.com/kb/en/application-time-periods/>
- <https://mariadb.com/resources/blog/temporal-tables-part-5/>
- <https://www.palantir.com/docs/docs/gotham/api>
- <https://investors.palantir.com/files/2025+FY+PLTR+10-K.pdf>

### D3

- <https://docs.temporal.io/best-practices/error-handling>
- <https://docs.temporal.io/activity-execution>
- <https://docs.temporal.io/develop/java/message-passing>
- <https://docs.restate.dev/services/invocation/>
- <https://learn.microsoft.com/en-gb/entra/id-governance/privileged-identity-management/pim-resource-roles-configure-role-settings>
- <https://learn.microsoft.com/zh-cn/entra/id-governance/privileged-identity-management/pim-configure>
- <https://pages.nist.gov/800-63-4/sp800-63b/session/>
- <https://www.citigroup.com/global/insights/print/why-dual-approval-matters>
- <https://datatracker.ietf.org/doc/html/rfc8693>
- <https://datatracker.ietf.org/doc/html/draft-zhu-oauth-async-delegation-04/>

### D4

- <https://support.workiva.com/hc/en-us/articles/360036000611-Creating-Links>
- <https://support.workiva.com/hc/en-us/articles/360042390592-Link-and-publish-in-Documents>
- <https://support.workiva.com/hc/en-us/articles/360036003251-Link-and-publish-in-Spreadsheets>
- <https://support.workiva.com/hc/en-us/articles/360036002571-Manage-a-table>
- <https://www.workiva.com/resources/sustainability-management-product-roadmap-and-innovations>
- <https://www.hebbia.com/blog/whats-new-june-disclosure-2026/>
- <https://openai.com/zh-Hans-CN/business/customer-stories/hebbia/>
- <https://palantirfoundation.org/docs/foundry/agent-studio/citations>

### D5

- <https://www.palantir.com/docs/foundry/aip-evals/overview>
- <https://docs.stripe.com/upgrades>
- <https://github.com/github/scientist>
- <https://hypothesis.readthedocs.org/en/latest/stateful.html>

### 本地既有研究

- `insight/topics/2026-12-20-enterprise-agent-os/README.md`
- `insight/topics/2026-12-20-enterprise-agent-os/evidence.md`
- `insight/topics/2026-12-20-enterprise-agent-os/validation.md`
- `insight/competitors/palantir/研读/09 实体消歧与黄金记录.md`
- `insight/competitors/palantir/研读/10 动态本体与类型演进.md`
- `insight/competitors/palantir/研读/11 数据融合与冲突裁决.md`
- `insight/competitors/金融尽调/专题/05-AI成文与证据评估层.md`
- `insight/competitors/金融尽调/专题/06-作业流与导出门禁封存.md`
