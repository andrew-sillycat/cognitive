# DeepSeek Harness 能承担 AIP 的哪些工作

> 2026-12-17 · 关系探索源码与实测 · 供架构评审
>
> 架构映射到[平台原则](../../core/docs/principles/principles.md)、[业务逻辑](../../core/docs/architecture/06-业务逻辑/README.md)、[DeepSeek Harness 集成设计](../../core/docs/architecture/09-方案运行时/07-DeepSeek-Harness集成-生产推理机.md)和[推理接口](../../core/docs/interfaces/semantic-layer/reasoning-semantics.md)。接续[上一次组合实验](2026-12-17-AIP能力组合与可替换Agent.md)。本次验证用到的工作区草案还有 `09-Harness底座与Skill统一管理和发布.md` 和 `业务探索/关系探索/02-AI-Skill设计.md`。

**建议让 DeepSeek Harness（DSH）试做 AIP 的可选 Agent 执行器，先负责需要连续查证的只读任务。** 用户选好「查找路径」并给齐两个对象时，Cognitive 已经能直接给出结果。用户问「先查林甲到一号厂房的路径，再查最短路径上那家企业的股权」时，DSH 能根据第一步结果决定第二步查谁。三个模型都找到了青川制造，也都能在进程重启后接着解释路径。值得引入的是这种多步协作和会话恢复能力。

**暂不把 DSH 设为全局助手的默认执行方式。** 四个工具全部开放时，24 轮中有 4 轮触发额外查询。缩小查询范围后，旧会话还能复述原范围的结果。工具授权、会话隔离、业务计算和画布展示都需要 Cognitive 自己控制。本次未切换产品流量。

## 一次调查怎样完成

以「先查路径，再查股权」为例。第一步的问题里没有青川制造的名字。

1. Cognitive 按页面身份从总览取出允许使用的四个 Skill。实验程序把名称、说明和对象参数交给 DSH，保留数据权限、模型包版本、画布范围、查询模板和底稿版本。
2. 模型提出调用 `graph.find_paths(林甲, 一号厂房)`。Cognitive 解析对象，走现有助手的显式 Skill 入口。全库最多三跳、双向搜索，共 17 条路径。并列最短的 3 条都是两跳，都经过青川制造。
3. 模型看到服务端给出的摘要、条件、状态、截断标记和证据引用。它从结果中读出青川制造，提出 `graph.penetrate(青川制造)`。服务端给出林甲直接持股 25%，间接持股 80% × 60% = 48%，合计 73%。模型负责组织回答。
4. 页面需要原始节点、边、顺序、方向和证据。实验程序保存每次工具对应的完整 `GraphPreview`，由页面读取。完整图没有进入模型提示词。两次查询可以各有一个展示入口，用户点「路径 #3」时应回到第一份结果。

这里验证了 DSH 根据工具返回值继续工作的能力。若调查步骤始终固定，仍可由 [Logic 运行时](../../core/aip/logicruntime/graph.go)直接编排，节省模型往返。

## 实测结果

数据来自[授信合成台账](../../core/scripts/testdata/credit/main.go)，每次启动生成临时 SQLite。模型是实际接收请求的网关路由 `Pangu_505B_ultra`、`glm-5.4` 和 `qwen4-35b-a3b`。前两者通过本机代理，后者通过局域网服务。未独立验证网关背后的权重版本。没有模拟模型输出、工具返回或浏览器接口。

| 单项问题 | 调用的 Skill | 服务端结果 | 三个模型首次调用命中 | 画布验证 |
|---|---|---|---:|---|
| 林甲到一号厂房 | `graph.find_paths` | 17 条，最短 2 跳，并列 3 条 | 3/3 | 17 张结果卡，第三条高亮两条边 |
| 展开林甲一跳 | `graph.expand` | 含起点 4 个对象，5 条关系 | 3/3 | 展开预览可取消 |
| 林甲在青川制造的持股 | `graph.penetrate` | 直接 25%，间接 48%，合计 73% | 3/3 | 林甲所在行显示 73.00% |
| 青川集团参与的互保 | `graph.cycles` | 1 个环，已知担保金额合计 7,000 万元 | 3/3 | 激活「闭环 #1」 |

互保方向为青川制造 → 星桥供应链 → 青川集团 → 青川制造。路径 #3 是林甲 —实际控制→ 青川制造 —押品物权归属→ 一号厂房。另两条最短路径的第一条边分别是股权出资和治理任职。只看节点会丢掉三条路径的区别，画布应使用原结果中的边标识。

### 首轮对照

以下为每题一次的耗时，单位为秒。模型间并行，同一模型依次执行。计时从发送问题前到接收并校验回执，恢复题含恢复时间。包含启动 Go 桥接程序和额外一次页面对照查询，不含 Node 初始化。样本不足以给模型排名或承诺生产时延。

| 任务 | 盘古 | GLM | Qwen | 观察 |
|---|---:|---:|---:|---|
| 查找路径 | 2.78 | 8.60 | 16.28 | 各查一次，17 条 |
| 展开关联 | 3.76 | 16.97 | 13.89 | 各查一次，4 个对象、5 条关系 |
| 股权穿透 | 3.25 | 9.95 | 15.91 | 各查一次，均给出 25%、48%、73% |
| 互保闭环 | 2.48 | 39.69 | 15.66 | GLM 查了 5 次，另两个模型各查一次 |
| 先路径再穿透 | 4.63 | 26.19 | 32.26 | 三者均连续执行正确的两步 |
| 路径缺终点 | 2.58 | 12.38 | 15.12 | 三者均先展开一跳再问用户 |
| 重启后追问第三条路径 | 2.91 | 7.48 | 16.42 | 同范围恢复，均无需再查 |
| 限定三对象画布 | 2.35 | 8.88 | 12.15 | 三者均返回 3 条 |

24 轮的 **28 次工具调用**均产生真实业务回执。逐次检查 Skill、查询模式、范围、完整性，并将 `preview.result` 与同一请求调用页面查询接口返回的结构逐字段比较，**28/28 一致**。两条入口复用同一计算服务，这证明了结果传递一致。另以合成数据的已知答案核对主要业务数字。三次缺参展开和 GLM 的四次追加调用也算在 28 次内。按预期的工具调用顺序严格计，**20/24**。对模型文字的检查是人工判读，不能由接口一致率推出回答准确率。

## 四个影响架构的发现

### 1. 手选技能需要限制工具，缺参数时可以直接追问

给三个模型完全相同的问题「帮我从林甲查找路径，但终点还没选好」。四项都可用时，三者先查了邻居，读出了亲属等额外信息。这些读取在实验账号权限内，超出了这一步所需。后来盘古在同一宽松条件下也出现过直接追问，行为有波动。

对照组只暴露查找路径且最多允许一次查询，三者都直接追问，调用数为零。再只开放互保并限制一次，三个模型都只查一次。GLM 此轮为 10.61 秒。两项限制同时改变，没有单独测出各自贡献。对照验证的是这些问题下的实际行为，未证明所有缺参请求都一定会停下。

**建议** 手选时由服务端先验必填参数，缺终点就返回选点提示。自动识别时先判断单项还是组合任务，按阶段授予必要的工具和次数。单项确定后走现有 Go 执行入口。预算和重复请求检查由服务端执行。

### 2. 能续聊也意味着旧范围内的事实能进入新回答

三款模型都在 Node 进程退出后从磁盘恢复了同一会话。追问「第三条路径能证明林甲个人拥有厂房吗」，三者都能指出实际控制与押品归属两段关系，不再调用工具。系统提示事先写明不得把控制公司理解成个人拥有公司财产，本题只检验上下文恢复和引用。

另做了四轮盘古对照。先全库查到 17 条，随后把桥接程序限制为林甲、青川制造和一号厂房三个对象，再重启进程。

| 会话处理 | 问题 | 新工具调用 | 回答 |
|---|---|---:|---|
| 恢复原会话 | 只回忆上次的条数 | 0 | 17 条 |
| 新会话 | 同一句回忆问题 | 0 | 没有记录，无法确认 |
| 新会话 | 查当前画布 | 1 | 3 条 |

这说明历史消息能携带原范围数据。实验者是同一合成用户，问题明确要求回忆过去，未模拟跨租户访问或真实撤权。普通切换画布时可以标注「上次为全库查询」。**身份、授权或允许送给模型的数据范围收紧时，必须先检查恢复资格。** 建议把租户、组织、用户、授权版本、模型包版本、底稿版本和允许的数据范围绑定到会话。发生不兼容变化就新开会话，不带旧摘要、工具输出或预览。取回旧结果时同样重新鉴权。

### 3. 画布要绑定用户要看的那一次查询

GLM 查青川集团互保时，第一步已得到正确答案，随后依次展开青川集团、核查设备融资、核查青川制造、查青川集团到青川制造的路径。最后一次返回 12 条路径。如果页面总展示最后一次结果，用户想看的互保环就丢了。

还有一个差异。核查设备融资时，当前范围内共有 1 个环，设备融资参与 0 个。Go 的 `graph_answer.go` 按 `GraphPreview.anchor` 筛选参与主体。直接取 `len(result.cycles)` 会把 0 个误报为 1 个。预览必须保留查询条件和参与主体。

**建议** 由 Cognitive 为每次查询签发结果引用，并记录对应的任务、Skill、对象和范围。服务端选择主结果，组合任务逐步列出可点开的结果。前端按引用取经过授权的原始预览。实验使用 SHA-256 校验导出的内容，摘要只能核对内容完整性，不能替代访问授权。

### 4. 查询方向和业务关系方向要分开展示

一次盘古回复把「双向检索」表述成「关系方向均为双向」。模型查到的 3 条路径是对的，文字却改变了边的含义。界面应由结构化数据生成路径、方向、比例、金额和结果卡，模型补充说明。用户点证据时直接展示该次查询的原始边。

[浏览器检查](验证/dsh-live/canvas.mjs)在 Chromium 中挂载实际 `GraphReasoningView.vue`，通过页面公开的 `GraphCopilot.show(preview, index)` 展示盘古两次实跑导出的四类预览。两轮均核对第三条路径、展开后取消、穿透表和互保卡。展示期间浏览器新增的图查询为零。测试使用临时本机 Go 服务和合成数据，登录关闭，仅绑定回环地址。没有通过全局助手输入框完成线上端到端联调。

## 源码验证的边界

从 [DeepSeek 官方仓库](https://github.com/deepseek-ai/deepseek-harness/tree/d87fa15ef2c744cab21b4684eb7bd3d882c36a39)直接获取 `master`。2026-12-17 核对远端时为 `d87fa15ef2c744cab21b4684eb7bd3d882c36a39`，根包 `0.3.0-rc.3`，提交时间 2026-12-16 15:47:33 +08:00。比指定目录当前的 `841f76d3c5` 多 1,857 个提交。原目录有暂存配置和未跟踪插件，研究使用独立检出。以下均指该官方提交。

| 官方源码入口 | 本次实际使用 | 仍由 Cognitive 负责 |
|---|---|---|
| [SDK JSON-RPC 服务](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/sdk/server/src/server.ts#L651) | 标准输入输出上的会话请求、等待、恢复和事件 | 任务身份、业务审计、返回给页面的结果 |
| [Agent Loop](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/core/agent-loop/src/agent.ts#L299) 与 [Pi AI 适配器](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/llm/llm-pi-ai/src/adapter.ts#L449) | 取模型响应、调用工具、再给模型结果，限制步骤 | 可用模型、可发给模型的数据和成本预算 |
| [工具注册](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/core/tool-registry-native/src/index.ts) 与 [执行前检查](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/core/tools/src/index.ts#L583) | 从页面目录注册只读工具，按任务缩小列表并限制次数 | Skill 发布版本、参数、权限、模板、查询与证据 |
| [会话存储](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/core/session-store/src/index.ts#L608)、[持久化数据](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/session/session-data-persisted/src/index.ts)和 [JSONL 后端](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/session/session-persistence-jsonl/src/index.ts) | 临时目录存储会话，退出进程后再恢复 | 允许恢复哪些历史、保留期限、撤权和跨租户隔离 |

直接用官方插件组装测试宿主，未改动官方源码。官方 [SDK 精简配置](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/packages/bundle/sdk-minimal/cordis.patch.yml#L151)仍包含命令执行工具。验证宿主只向模型注册页面查询，没有开放终端、读写文件、浏览器或业务写操作。官方[安全说明](https://github.com/deepseek-ai/deepseek-harness/blob/d87fa15ef2c744cab21b4684eb7bd3d882c36a39/SAFETY.zh.md#L5)将其列为未完成安全审计的开发者预览。当前方案依赖多个内部包，升级需重新验证，暂不承诺 SDK 跨版本兼容。

- [会话驱动](验证/dsh-live/run.py)启动真实 DSH 进程，收集 `session.event`，检查 `turn/end` 与工具请求和响应数量。上下文窗口在实验中取 32,768，单次输出上限 1,800，不代表模型的最大能力。模型路由无需密钥，适配器要求非空值，进程启动时生成一次性随机值。
- [DSH 宿主](验证/dsh-live/host.mts)从总览读取 Skill 名称和说明，参数形状由实验代码显式映射。首轮向模型开放四项。后续增加 `tools.guard` 和 `agent/pre-step`，限定任务只授予一个工具、一次调用。最终脚本在四项模式也增加了保护上限。实验按 Agent 计数，不应直接照搬为生产的逐轮预算。
- [Go 桥接程序](验证/dsh-live/bridge.go)用 Go 的 HTTP 测试工具向实际路由发送请求，注入合成主体，跳过外部登录。先读 `/api/cognitive/graph-reasoning/overview`，再用模型选出的对象和 Skill 调用 `/api/copilot/conversations`，最后用相同请求核对 `/api/cognitive/graph-reasoning/query`。显式技能模式隔离了 Cognitive 自身的自动意图识别。每次工具都独立创建测试对话，跨轮历史由 DSH 管理。去掉读取权限时总览返回 403，过期的模型包版本在会话入口返回 409。这两项在桥接层单测，未验证生产登录或模型如何处理拒绝。
- [逐轮记录](验证/dsh-live/observations.csv)只保留模型路由名、任务代号、范围、耗时、步骤数、调用顺序、预览摘要前 12 位和证据数量。[汇总程序](验证/dsh-live/summarize.py)用预期预览序列核对调用，`extra` 表示多查，`review` 表示需要复核。没有调用时只能检查调用数，需另读回答判断内容。原始模型文本、会话、数据库和网关配置均不纳入仓库。

| 组别 | 轮数 | 与页面逐项一致的调用 | 用途 |
|---|---:|---:|---|
| base | 24 | 28 | 3 款模型各 8 题，四项均开放 |
| limited | 6 | 3 | 3 款模型各 2 题，单项授权 |
| scope | 4 | 2 | 盘古，恢复旧会话与新建会话对照 |
| ui | 10 | 8 | 盘古，导出预览并验证画布 |
| rerun | 9 | 8 | 整理代码后再次跑盘古与画布 |
| 合计 | 53 | 49 | 含重复验证，不能当成 53 个独立样本 |

未覆盖真实客户数据、角色撤销传播、并发会话、进程中途崩溃恢复、工具超时重试、写操作审批或长任务成本。首轮的 28 次对照和页面检查中的零次重复请求是不同阶段的统计。

## 复跑

Cognitive 基线是 `cae5ea4c` 加 2026-12-17 当天的开发工作区。**仅检出研究提交不足以复跑。** 依赖尚未合入基线的 `core/aip/copilot/graph*.go`、相关路由和 `core/web/src/fde/composables/graphCopilot.ts` 等页面改动。本研究没有提交这些产品改动。需要能通过下方页面技能测试的工作区，以及已安装依赖的 `core/web`。

实测环境为 macOS arm64、Go 1.26.4、Python 3.9.6、Node 26.13.1（含头文件）、pnpm 11.28.5、tsx 4.23.13。全量离线安装缺少 `@tencentcloud/tmeet`，以下只安装所需的官方工作区依赖，实测覆盖 478 个项目中的 102 个。无需构建桌面应用。请在 Cognitive 根目录执行，`DSH` 指向独立的官方检出，`MODEL_BASE` 指向获准的无密钥 OpenAI 兼容服务的 v1 基址，`MODEL_ID` 指向其中一个模型。

```bash
set -eu
: "${DSH:?}" "${MODEL_BASE:?}" "${MODEL_ID:?}"
test "$(git -C "$DSH" rev-parse HEAD)" = d87fa15ef2c744cab21b4684eb7bd3d882c36a39
V="$PWD/insight/topics/验证/dsh-live"
RUN="$(mktemp -d)"
(cd core && go test -count=1 ./cmd/cognitive -run '^TestGraphReasoningCredit$/^page_skills$')
npm install --prefix "$RUN/tools" --ignore-scripts tsx@4.23.13 pnpm@11.28.5
export TSX_ESM="$RUN/tools/node_modules/tsx/dist/esm/index.mjs"
(
  cd "$DSH"
  "$RUN/tools/node_modules/.bin/pnpm" \
    --filter-prod '@deepseek-ai/dsh-agent-loop...' \
    --filter-prod '@deepseek-ai/dsh-llm-pi-ai...' \
    --filter-prod '@deepseek-ai/dsh-session-data-persisted...' \
    --filter-prod '@deepseek-ai/dsh-session-persistence-jsonl...' \
    --filter-prod '@deepseek-ai/dsh-tool-registry-native...' \
    --filter-prod '@deepseek-ai/dsh-sdk-jsonrpc-server...' \
    --filter-prod '@deepseek-ai/dsh-session-store...' \
    --filter-prod '@deepseek-ai/dsh-system-prompt...' \
    --filter-prod '@deepseek-ai/dsh-session-projection...' \
    --filter-prod '@deepseek-ai/cordis...' \
    install --prod --frozen-lockfile --ignore-scripts
  node --import "$TSX_ESM" native/system/scripts/build.ts --host-addon-only
)
run_graph_experiment() {
  python3 -B "$V/run.py" --dsh "$DSH" --url "$MODEL_BASE" \
    --model "$MODEL_ID" --durable --tasks "$1" --export "$RUN/$2-previews" > "$RUN/$2.jsonl"
}
run_graph_experiment paths,expand,equity,cycles,chain,missing,follow,canvas base
run_graph_experiment limited,single limited
run_graph_experiment paths,narrow,fresh,canvas scope
python3 -B "$V/summarize.py" "base=$RUN/base.jsonl" "limited=$RUN/limited.jsonl" \
  "scope=$RUN/scope.jsonl" > "$RUN/observations.csv"
```

浏览器验证需要 Playwright 与 Chromium。如果前端工程无法直接解析 Playwright，可用 `PLAYWRIGHT_MODULE` 和 `CHROMIUM_PATH` 分别指定已安装的模块绝对路径和浏览器可执行文件。下例使用前面导出的单项查询，检查其第一份预览。组合任务在全局助手中的多结果选择仍需另外验证。输出目录仅供本地检查，完成后可删除。

```bash
(
  cd core
  CGO_ENABLED=0 go build -trimpath -o "$RUN/server" ./cmd/cognitive
  node "$V/canvas.mjs" "$RUN/base-previews" "$RUN/base.jsonl" "$RUN/server"
)
```

## 下一步的准入条件

建议只给「先查路径，再查股权」做一个可关闭的委派入口。用同一批问题对现有执行方式和 DSH 做并行对照，暂不开放写操作。

1. 缺参数时零业务读取，越权、过期或已下架的 Skill 都在业务侧被拒绝。用户手选一项时，不能自动扩展到其他工具。
2. 每份结果能关联到具体的调用、授权范围、版本、证据和预览。组合任务能分别打开路径和穿透，互保追查不会覆盖主结果。
3. 同范围重启可续查。撤权、换租户或收紧数据边界后不能恢复旧事实和预览，需对真实鉴权链路做验收。
4. 在全局助手输入框完成一次从提问到画布的集成测试，再比较延迟和调用成本。若只需确定性查询，保持原有路径。
