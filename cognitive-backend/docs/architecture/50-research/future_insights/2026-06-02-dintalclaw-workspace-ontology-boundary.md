# DintalClaw Workspace 与本体边界讨论

> 洞察时间：2026-06-02  
> 来源聚合：`arch/dintal-harvest-architecture_future_insights.md`

## 洞察来源

- 2026-06-01 DintalClaw + 本体架构讨论纪要
- 核心议题：workspace 分层、本体实例化、数据源映射、工具 / Action 映射、task 级上下文、个人版与企业版部署边界
- 讨论重点：产品不能做成“全能 Agent 接管一切”，而应做成受控 workspace，把用户授权的数据、知识、工具和任务映射成 Agent 可安全消费的上下文

## 洞察结论

DintalClaw 的产品边界应从“通用 Agent 助手”收敛为“受控 AI Workspace”。稳定本体提供约束和映射依据，客户 workspace 承载动态实例化、数据映射、工具映射、知识和 task。Agent 消费的是经过 setup、权限控制、映射和裁剪后的 task 级上下文，而不是原始本体、全量数据源或用户电脑环境。

这条边界对 Harvest / Ontology / Claw 的关系有直接约束：Harvest 和 Ontology 负责事实资产、本体约束、映射与可追溯；Claw 负责运行时、模型调用、工具执行和界面交互；workspace 是二者之间的受控装配层。

## 产品边界约束

### P0：产品是受控 workspace，不是本地超级助手

DintalClaw 不应默认扫描用户硬盘、读取微信 / 邮箱 / 企业聊天记录、直连裸数据库、任意调用系统 API 或任意执行本机命令。

正确边界：

```text
用户显式授权的资源
  → workspace 接入
  → 权限受控连接器
  → 本体映射
  → task 级上下文
  → Agent 使用
```

没有授权、没有接入、没有映射的资源，Agent 必须假装看不见。

### P0：核心产品能力是 setup，而不是聊天框

真正的产品壁垒在 workspace setup：

- 数据源如何接入
- source schema 如何映射到 ontology target
- 工具 action 如何映射到真实 API / service
- 知识如何结构化和裁剪
- task 如何绑定本体、数据、工具和知识
- FDE / 用户如何确认映射
- 如何形成可复用模板和飞轮资产

聊天框只是消费入口之一，不是产品内核。产品对象应是：

```text
连接器 + 映射 + 权限 + 溯源 + task 模板 + Agent 执行
```

### P0：本体不直接暴露给普通用户改

L0 本体 / 元规则是版本发布的稳定契约，不允许普通用户在 workspace 中随意修改。用户可以配置 workspace、映射字段、选择工具、上传知识、定义 task、确认 AI 建议、发起治理候选；但不能直接改底层元模型、绕过治理流程改本体规则、直接修改事实可信状态。

边界应表达为：

```text
用户 / FDE 可配置 workspace
导师 / 治理流程可提出候选
大师 / 发布流程决定 L0 版本
```

### P0：Agent 消费 task 级上下文，不消费全量 workspace

每个 task 只取相关本体子图、相关数据视图、相关工具 action、相关知识片段。产品必须提供上下文裁剪和解释能力，而不是把全量本体、全量数据、全量知识和全量工具塞进 prompt。

```text
task
  → 相关本体子图
  → 相关数据视图
  → 相关工具 action
  → 相关知识片段
  → 最小上下文
  → Agent 执行
```

这要求产品上有 task 设计器、上下文预览、工具授权预览、数据来源预览和溯源解释。

### P0：数据接入是桥接可访问视图，不是导入一切

产品不能承诺自动理解所有企业数据库、自动搬走所有数据、自动建立完整数仓或无人工确认地完成映射。合理承诺是：连接指定系统，探索 schema / metadata，辅助生成字段描述，建议本体映射，人工确认，建立可访问视图，并支持离线同步或在线查询。

```text
source schema → metadata → mapping → governed view → task context
```

数据源访问应通过 API / Roma 式连接器控制权限，不应开放数据库 socket 给 Agent。

### P0：LLM 只能辅助，不能成为确定性边界

LLM 可以做字段语义猜测、映射建议、task 推荐、文档摘要、规则草案和数据源探索解释，但字段映射、权限范围、本体变更、工具 action、关键业务规则、高风险动作必须由人或确定性规则确认。

产品不应宣称“大模型自动完成企业数据治理”。

### P0：工具调用必须 API 化、权限化、白名单化

工具不是本机随便执行命令。工具必须注册，action 必须声明，参数必须有 schema，权限必须可控，调用必须可审计，高风险 action 必须确认，企业版必须可禁用工具。

```text
Tool / API / Service
  → Action Mapping
  → Permission Scope
  → Audit Log
  → Agent Call
```

## 部署边界

个人版和企业版部署形态可以不同，但逻辑架构一致：

```text
workspace → mapping → governed context → task → agent
```

个人版重点是安全沙箱、单人 workspace、模型 key / 数据源 / 知识 / 工具自配置；企业版重点是云端或私有化、多角色权限、审计、审批、多人多 Agent 协同。

工程约束：

- Web UI 是默认产品入口，CLI / API 只是补充入口
- UI 必须极简，能在弱浏览器和低资源环境中跑
- 最小版本应尽量小，目标能在 2C2G 级别环境中顺畅运行
- 镜像 / 安装包应预装常用能力，减少用户手动安装
- 单机版、Docker 版、云端个人版、企业云版是部署差异，不改变逻辑架构

## 最小可落地范围

MVP 不应一开始做完整企业数据治理平台、全量本体编辑器、多 Agent 协同画布、通用流程编排平台、企业 IM 深度接管、全自动 RPA 或任意本地文件助手。

最小边界应先落：

1. workspace 创建
2. 数据源 / 知识 / 工具接入
3. source schema → ontology target 映射
4. task 定义
5. task 级上下文生成
6. Agent 执行
7. 溯源展示

最值得优先做的产品界面是：

- 数据映射界面：source schema → ontology target
- 连接器开发界面：source、target、字段映射、权限、通道
- 溯源展示：数据从哪里来、映射到哪个本体字段、经过什么转换
- 离线 / 在线两类通道：周期同步与 task 执行时实时获取

## 对 Harvest 架构的影响

这次讨论对 Harvest 当前架构有三条约束：

1. [采集适配] 需要把 connector / datasource / source schema / mapping / channel 作为一等对象，而不是只做采集脚本。
2. [认知中心] 应展示 workspace setup、映射、来源覆盖、上下文可解释性，而不是只展示事实图谱。
3. [事实消费] / OAG 应支持 task 级上下文裁剪，输出“这个 task 为什么看到这些事实、工具和知识”的解释材料。

同时要保持原有边界：Harvest / Ontology 不持有 LLM provider，不直接调用 LLM API；LLM 辅助映射和自然语言润色应由 Claw 运行时完成。

## 暂不跟进

- **全自动企业数据治理**：LLM 可辅助映射，但不能替代人审和确定性规则。
- **开放式本地文件助手**：安全边界过大，和受控 workspace 冲突。
- **直连裸数据库给 Agent**：权限和审计不可控，必须通过连接器 / API。
- **把全部本体塞进上下文**：成本高、命中率低，也破坏 task 级上下文裁剪。
- **一开始做多人多 Agent 协同画布**：属于企业版后续能力，MVP 先跑通单 workspace 导轨。

## 一句话总结

> DintalClaw 的产品边界不是“让 Agent 随便看一切、调一切、改一切”，而是“受控 workspace”：把用户授权的数据、知识、工具和任务，通过本体映射、权限控制、上下文裁剪和溯源解释，转成 Agent 可安全消费的 task 级上下文。真正的产品壁垒在 setup 和映射，而不是聊天框。
