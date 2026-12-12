# Palantir 如何接入、治理和使用大语言模型

2026-12-12 核对 Palantir 公开文档。前三节记录官方说明，末节给出 Cognitive 的设计建议。各环境的模型可用性取决于供应商、地域和管理员配置。[支持范围](https://www.palantir.com/docs/foundry/aip/supported-llms)

**能调用模型、能把这份数据交给模型、能修改业务对象，是三项独立判断。** 管理员在 [Control Panel](https://www.palantir.com/docs/foundry/aip/enable-aip-features) 开放模型，通过 [Markings 策略](https://www.palantir.com/docs/foundry/aip/control-llm-data-access-with-markings) 限制请求。模型可以提出工具调用请求，由 [AIP Logic](https://www.palantir.com/docs/foundry/logic/blocks) 在执行权限范围内查询对象、运行函数或执行动作。

## 一、管理员如何接入模型

| 操作 | Palantir 的产品行为 |
|---|---|
| 发现并比较 | [Model Catalog](https://www.palantir.com/docs/foundry/model-catalog) 面向平台提供的语言模型，支持按能力类型和生命周期筛选，也可以让两个模型做同一道题。自定义机器学习模型另见 Modeling Objectives。 |
| 开放平台模型 | [Control Panel 的 Model enablement](https://www.palantir.com/docs/foundry/aip/enable-aip-features) 按模型家族管理，可进一步按组织限制。管理员接受条款后可启用 Disabled 家族。若显示 Disallowed，可能受法律、地域或基础设施限制，需联系 Palantir。 |
| 接入自有模型或账户 | [BYOM](https://www.palantir.com/docs/foundry/aip/bring-your-own-model) 称为注册模型。可连接外部 REST API、接入 Compute Module 中的模型服务，或使用 Model Studio 微调后的部署。2026 年 3 月推出新版注册方式，函数接口注册已标为旧版。 |
| 控制谁能使用 | [注册模型权限](https://www.palantir.com/docs/foundry/aip/bring-your-own-model) 与底层连接权限分开。注册 REST 模型的管理员需要连接的所有者或编辑者权限。注册后可向全环境或指定组开放，终端用户无需连接权限。注册模型可用于 AIP Logic 等应用，AIP Assist 等原生功能仍有限制。 |

**以外部 REST 服务为例。** 在 Data Connection 配置地址、认证和导出策略后，管理员在 Control Panel 的 Registered models 选择连接资源标识（RID），填入供应商、模型名和端点路径。每个端点分别声明推理、结构化输出、工具调用等能力，决定哪些应用可以使用它。配置数据策略、限额和访问范围后，支持的应用会在模型选择器中显示它。[REST 模型注册流程](https://www.palantir.com/docs/foundry/aip/rest-api-backed-models)

## 二、LLM 网关在哪里

本次查到的官方接口名为 [LLM-provider compatible APIs](https://www.palantir.com/docs/foundry/aip/llm-provider-compatible-apis)。下文用“网关”概括代理和治理职责，未查到官方将这些职责单独命名为 AIP Model Gateway。

| 请求方向 | 各自负责什么 |
|---|---|
| 应用或 SDK → Foundry 代理 → 已启用的供应商 | [内置代理](https://www.palantir.com/docs/foundry/aip/llm-provider-compatible-apis) 接受 Foundry 令牌，保留各厂商的请求格式。例如 OpenAI Responses 走 `/api/v2/llm/proxy/openai/v1/responses`，Anthropic Messages 走 `/api/v2/llm/proxy/anthropic/v1/messages`。代理按已启用的供应商范围转发，执行推理数据地域限制、限流和用量记录。部分接口支持会话亲和，尽量将相关请求送到同一后端。 |
| AIP → 注册模型背后的客户代理 → 一个或多个供应商 | [自建代理或联邦层](https://www.palantir.com/docs/foundry/aip/build-a-proxy-or-federation-layer) 由客户在 Compute Module 中实现。客户可在转发前脱敏、转换协议，或按价格、延迟、可用性选择供应商。这些是文档给出的自建示例，不能据此推断内置代理默认按最低价选模型。 |

运行时还要分清三种约束。

- **数据能否发送。** 启用允许名单时，AIP 检查请求令牌可访问的全部强制标记。即使提示词没有引用某份数据，令牌带有名单外标记也会被拒绝。注册模型未单独配置时继承环境策略，单独配置后会完整替换环境策略，可能更宽松。[数据访问策略](https://www.palantir.com/docs/foundry/aip/control-llm-data-access-with-markings)
- **用量算给谁。** Resource Management 按模型管理每分钟令牌数和请求数。项目请求受环境和项目限额约束，个人请求受环境和用户限额约束。例如 Logic 工作流归项目，AIP Analyst 的个人会话归用户。[容量管理](https://www.palantir.com/docs/foundry/aip/llm-capacity-management) 外部注册模型的调用费用由供应商直接结算，Resource Management 不展示这笔成本。[BYOM 费用说明](https://www.palantir.com/docs/foundry/aip/bring-your-own-model)
- **模型如何替换。** [TypeScript v2 和 Python 函数](https://www.palantir.com/docs/foundry/functions/language-models-python-tsv2) 通过代理调用模型，代码用[仓库内别名](https://www.palantir.com/docs/foundry/functions/model-aliases)解析模型 RID。Marketplace 安装时不能重映射模型别名。模型退役时，Upgrade Assistant 根据实际调用寻找受影响资源，迁移期内未运行的工作流可能漏报。[退役与迁移](https://www.palantir.com/docs/foundry/model-catalog/model-deprecation)

## 三、业务能力如何执行和验收

**一次业务操作。** [AIP Logic](https://www.palantir.com/docs/foundry/logic) 将对象或文本作为函数输入，输出文本、对象或本体变更，自动化流程可以让人先复核。函数默认以调用者权限执行，也可显式选用项目权限，两种模式的日志可见范围不同。[执行模式](https://www.palantir.com/docs/foundry/logic/execution-mode-settings) 行列权限只约束读入提示词的数据，不会自动沿用到生成内容和拟议修改。下游仍需配置标记或分级访问控制。[工具与访问边界](https://www.palantir.com/docs/foundry/logic/blocks)

**跨多轮的任务。** [Agent Stack](https://www.palantir.com/docs/foundry/aip/agent-stack) 用会话保存任务状态、带类型的上下文项和事件历史。任务可以暂停等待人工意见，再继续执行。Agent Manager 可回看任务经过。可视化的 [Agent Builder](https://www.palantir.com/docs/foundry/agent-builder/overview) 支持配置输入、预计算变量和工具，文档标注为 Beta。

**换模型后的验收。** [AIP Evals](https://www.palantir.com/docs/foundry/aip-evals/overview) 用测试输入、预期输出和评价函数比较不同模型、函数版本与重复运行的波动。涉及本体增删改时，每个用例在独立的模拟环境中执行，可以校验对象和字段的实际变化，真实本体保持不变。[本体变更评估](https://www.palantir.com/docs/foundry/aip-evals/ontology-edits)

## 四、对 Cognitive 的设计建议

以对公授信尽调的 M09 年度审计报告为例。以下是 Cognitive 的设计建议，分工与实施顺序见[下一步工程计划](../../engineering/2026-12-12-llm-capability-and-kernel-plan.md)。

1. **业务函数定义结果。** 输入获准的报告片段，返回营业收入候选值、财年、币种、单位和出处。原件回查、人工采信与正式写入分别校验。税务偏差由确定性算子计算。
2. **模型接入层选择服务。** 分开保存连接凭据引用、端点能力和业务函数的模型绑定。先按授权、数据范围、地域和必需能力筛选，再在合格端点中考虑延迟和价格。没有合格端点时返回明确原因，禁止自动放宽数据策略。
3. **发布时验证业务后果。** 换模型前，用同一批获准的脱敏案卷检查金额与单位、原文定位、缺失证据时转人工和越权拦截。模拟动作并比较拟修改字段。迁移清单同时查静态绑定和实际调用，避免漏掉低频任务。
