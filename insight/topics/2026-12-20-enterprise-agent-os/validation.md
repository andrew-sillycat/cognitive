# 实验记录与复现说明

> 2026-12-20 · 架构映射为 `core/docs/architecture/technical/cognitive-evolution.md` 的结果复核，以及 `core/docs/architecture/00-纲领/2026-12-20-Cognitive整体产品架构-评审稿.md` 的报价、尽调和业务变更场景。
>
> [评审摘要](README.md) · [全部外部版本与源码链接](evidence.md)

本轮使用临时数据、上游原函数、应用实际处理程序与隔离 SQLite 库。测试输入包含人为设计的样例，不包含客户记录。没有编造模型或外部服务的成功响应。没有调用大模型、发邮件、执行真实付款、触发生产审批或部署外部系统。以下均为本地行为，不能据此声称客户收益或模型自动办理成功。

## 1　同一座厂房，两笔尽调能否独立验收

[跨项目检查脚本](checks/cases.py)读取当前工作区 `core/cmd/cognitive/batch01_test.go`，通过 Go 编译时的临时文件覆盖增加两处观察。一次在提案前，一次在并发提交及重试后、审核人处理提案前。脚本没有修改两方源文件，也没有替换审批、身份或数据库逻辑。原测试通过进程内 HTTP 处理程序调用场景操作。观察数据写入临时目录，用完随目录清理。

| 案件安排 | 观察到的写入 | ORYH 检查 | 反向对照 |
|---|---|---|---|
| 厂房 ASSET-A，DD-A 与 DD-B 都对应 FIN-A | DD-A 新增一条指向 FIN-A 的提案，DD-B 原样保留 | 5/5 | 交换预期，2 项失败 |
| 同一厂房，DD-A 对应 FIN-A，DD-B 对应 FIN-B | DD-A 同样新增一条，DD-B 原样保留 | 5/5 | 交换预期，2 项失败 |

五项分别是乙案未变，提案表新增 1、更新 0、删除 0，且新提案归于指定案件及融资。改变期望、保持观察结果不变时，失败的是“哪笔案件未变”和“新提案归谁”。数量检查仍通过，说明只记任务数会漏掉串案。

**检查范围**　差分只涉及两份案卷响应和提案记录。脚本另外限制发生变化的集合。保留嵌套案卷以便观察内容变化。ORYH 比较器会忽略顶层 `updated_at`、`version`、`row_version`，字符串忽略大小写，数字匹配允许小于 0.005 的差。正式校验仍需对 ID、权限、生效版本、分与基点做精确检查，不能把一次快照当成完整写入审计。其模块导入时还会设置测试数据库和邮件环境，应保持独立进程。

原 Go 套件额外验证了重复请求、换案、撤权、状态变化和封卷。仅上传 M78 时被拦截，独立核验后两次并发封卷仅一次成功，乙案仍未封。上述检查由 Cognitive 完成。对应代码为 `core/ontology/operational/case_guard.go:17–68`，锁内核对当前归属、状态和请求回执。

## 2　同一个新版本，历史记录能否改变复核建议

[豁免对照](checks/waivers.go)直接使用 Cognitive 的 SQLite 迁移、案卷、问题单和豁免接口。在同一个隔离数据库中，两个不同租户使用同一规则编号和 20% 复核阈值。模型 1.0.0 下只有甲租户解决四件缺资料问题。换到模型 2.0.0 后，两边都只新增一件问题，均先拒绝代理豁免，再由有权角色按人工类型完成豁免。

| 观察范围 | 2.0.0 阶段新增的已结问题 | 现行统计 | 提示复核 |
|---|---|---|---|
| 甲，有四件旧记录 | 1 件，获豁免 | 1/5 = 20% | 否 |
| 乙，没有旧记录 | 1 件，获豁免 | 1/1 = 100% | 是 |

`core/ontology/operational/store.go:991–1008` 按租户和规则编号取记录。`coordinator.go:579–616` 按豁免数除以已解决与豁免数之和计算，严格超过阈值才提示。两边没有串租户。这个累计口径可以回答历史总体情况，却不能单独回答新一版有没有改善。实验只切换输入模型版本，未走正式发布，也没有改变阈值或证明两版规则内容不同。

**建议加的验收**　保留累计值，另列适用规则版本、生效窗口、案件类型、分子分母、未结数及未结时长。不能可靠还原版本的旧记录单列。两边新版本均仅有一件，可逐案核实，暂不判定制度优劣。退单堆积可能让已结分母看起来更好。

## 3　关系探索四个技能

复跑 `TestGraphReasoningCredit/page_skills`。通过实际请求处理程序，比对自动识别、手动选择与同请求的页面查询。比较函数标识、请求摘要、图结构、路径、穿透、环、警告和截断状态，并检查历史响应没有完整预览与属性集。这里的“页面”指页面调用的查询接口，未做浏览器像素比对。

| 用户请求 | 样例全库结果 | 限定画布的结果 |
|---|---|---|
| K01 林甲到一号厂房 | 17 条路径，最短 2 跳，最短路径 3 条 | 只留两个端点得 0，加入青川制造得 3 |
| K02 林甲一跳关联 | 4 个对象、5 条关系 | 先提示切换范围，不向外读 |
| K03 林甲在青川制造的权益 | 73% | 仅林甲、厂房、青川制造时为 25% |
| K04 青川制造相关互保环 | 1 个 | 同一三节点画布内为 0 |

入口为 `core/cmd/cognitive/graph_skills_test.go:73–90,132–205`。`core/aip/copilot/graph_query.go:16–30` 限制查询范围，`graph_answer.go` 由结构化结果生成答语。这个实验能验证页面与助手的一致性，不能衡量不同大模型对任意问法的理解率。

## 4　规则文本与报价执行

[报价脚本](checks/quotation.py)使用 ORYH 的进程内 API、真实数据库读写和临时租户。按日期发布 v1 和 v2，在标价 100,000 的情况下交替提交两张报价。

1. 6 月 30 日按日查到 v1。A 报价 84,000，折扣 16%。7 月 1 日查到 v2。B 报价 85,000，折扣 15%。
2. 两张单据都是 `submitted`。重复提交 B 后，各自仍只有一条提交事件。两张都出现在无开放待办的已提交清单。A 在发布 v2 前后的状态、金额、审批记录三项未变。
3. 脚本显式为 A 选定审批人、建立待办并写入 v1 编号。无待办清单只剩 B。7 月 1 日再发布 v3 后按日只查到 v3，A 的待办仍能读到原审批人及 v1 标记。
4. 前两张报价的日期、审批安排和折扣同时不同。为排除这些干扰，另在 7 月 2 日确认仅有 v3 生效，给同一客户同一商品提交 85,001、85,000、84,999 元三张新报价，分别对应 14.999%、15%、15.001% 折扣。三张都各有一条提交记录，都在无开放待办清单中。按本例制度，最后一张还必须有人接手。实验证明单独调用提交接口不足以保证分派，不评价另行运行代理后的结果。未跑上游预写的代理轨迹。

上游业务规则、价格、报价三个测试文件共 34 项通过，有一条 Starlette 对 httpx 的弃用提示。没有验证生产数据库、真实邮件到达或自然语言自动分派。

## 5　局部行为与工具链

| 运行对象 | 实际结果 | 尚未验证 |
|---|---|---|
| [前端与服务端小函数](checks/operations.mjs) | BKN Studio 组合显示键有碰撞样例。NocoBase 参与者判定两真一假。NocoCRM 两份技能各五条标准文字相同。FlowWink 可识别 HTTP 成功中的业务错误、已批、已执行与结果错误 | 没有启动整套服务，NocoCRM 只做文本比对，未验证最终审批权限 |
| [Sico 原模块](checks/experience.py) | 未知标记被丢弃。容量为 2 时有害建议还在，减到 1 时被淘汰 | 临时包下链接原始两个文件，没有运行经验生成或模型训练 |
| Node-Features 评估包 | 4 项通过，覆盖成功率、样本不足、通过与失败 | 未运行审批数据库及组织代理 |
| Rattle 的 AnTT 判断器 | 指定测试目标 86 项通过 | 未证明 Cognitive 程序或验证整个编译器 |
| [Cognitive 既有规则实验](../../reports/rattle/README.md) | 四个实现各对照 201 个输入。两个正确实现全部一致。两个故意写错的实现在 100、101 各出现一次差异。另有两次回答相同，实际依赖调用分别 1 次和 0 次 | 有限输入覆盖，不能代替一般性证明 |

## 6　如何复跑

从 Cognitive 仓库根目录开始。该脚本组是研究用的独立进程，产品运行时没有依赖这 16 个仓库。本次环境为 macOS ARM64、Go 1.26.4、Node 26.5.1、Python 3.14.6 与 3.12.13、Rust stable 1.97.1。需已准备本项目 Go 依赖，AnTT 的离线命令需要本地 Cargo 缓存。Python 依赖取自所列上游版本，首次安装需要下载。临时目录由操作者保留用于重复测试。

```sh
set -eu
D="$(cd ../3RD项目 && pwd)"
C="$PWD/insight/topics/2026-12-20-enterprise-agent-os/checks"
W="$(mktemp -d)"
uv --no-config venv --python 3.14 "$W/venv"
uv --no-config pip install --only-binary :all: --python "$W/venv/bin/python3" \
  --requirements "$D/Oryh/pyproject.toml" 'pytest>=8.4.1,<9'
(
  cd "$D/Oryh"
  env -i HOME="$W" PATH="$W/venv/bin:/usr/bin:/bin" LANG=en_US.UTF-8 \
    PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 python3 -B -m pytest -q -p no:cacheprovider --tb=short \
    tests/test_business_rules.py tests/test_price_rules.py tests/test_quotation.py
)
env -i HOME="$W" PATH="$W/venv/bin:/usr/bin:/bin" LANG=en_US.UTF-8 \
  python3 -IB "$C/quotation.py" "$D/Oryh"
"$W/venv/bin/python3" -IB "$C/cases.py" "$D/Oryh"
node "$C/operations.mjs" "$D"
python3.12 -IB "$C/experience.py" "$D/Sico"
(
  cd core/ontology
  go run "$C/waivers.go"
)
(
  cd core
  go test -count=1 -v -run '^(TestGraphReasoningCredit|TestBatch01TwoCases|TestBatch01TwoFacilities)$' ./cmd/cognitive
)
(
  cd "$D/Node-Features-company-os/apps/companyd"
  GOPROXY=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -v ./internal/departments/monitoringevaluation
)
(
  cd "$D/rattle"
  CARGO_TARGET_DIR="$W/antt" cargo +stable test --locked --offline --manifest-path antt/Cargo.toml -p antt-judge --tests
)
sh insight/reports/rattle/run.sh
```

**复现限制**　Cognitive 基于 `6aa18aaece614b9f73fc90118db8c9431a19ff0a` 加本机既有工作区。本研究提交不包含产品改动。只检出该提交无法重现还未入库的 `batch01_test.go` 等文件。`cases.py` 对两处插入位置做了唯一性检查，若测试有变化，应先核对提案前后的取样时点。不要删掉校验以取得通过结果。下面是本轮直接相关的本地文件摘要，不包含原始业务数据，也不是整个环境锁文件。

```text
dc37a06397011346600b02c93de7123c17d6652bef14b4ad68c0a8f0e8555e7b  core/docs/architecture/00-纲领/2026-12-20-Cognitive整体产品架构-评审稿.md
331a84062c1d1e7b864ce06862711c6a9a3f4e5cd7577592fe3e6cb920b35b38  core/docs/architecture/technical/cognitive-evolution.md
113d8579b3a8fb0108b6ae6a8649be855ed9ffdbbe51d77c63304b8044c664df  core/aip/skill/types.go
6b4039d152ce2c1fe99669f718627af78991f1bdbd4391e4a334150a91026566  core/ontology/operational/coordinator.go
a1b61bec91c1857b263772561b072b5270199f7ec47580e353972f125c588e03  core/ontology/operational/case_guard.go
11fcb7e75a5535b8fff0ea613151060cffed25820d4a379d3d046fe9a15a9252  core/cmd/cognitive/batch01_test.go
333299bc46a57687497c0aa575158ddaebb459a0690652812e2ef935a1566902  core/cmd/cognitive/graph_skills_test.go
d8050c732f768d92fc790f194e772b0dcbd1ee4a7e051248bb6d7bdedbe9b5d0  core/cmd/cognitive/graph_reasoning_test.go
6fd36df32be491bfe77dd2c317b63229afad79234008032c40a465c1eb511162  core/cmd/cognitive/sceneview_m1_test.go
30f0a4feee853183cb8f1ccf9f0a59867497cb6aa70c6c5305c5b06fc7fb777a  core/aip/copilot/graph_query.go
6b7930a9c8321a204c73af77ef212b2705ecf509744e5f740507432c3065bcc3  core/aip/copilot/graph_answer.go
e8f21d858c210f8e93569e63d5bf361f16986d1ea5564a00d5c0868544cc209e  core/aip/logicruntime/runtime.go
522b6b74c6ca00c3024be9276145baa053e7d0f5ad42be9cf6446cb69631b878  core/ontology/operational/store.go
```

## 7　下载与完整性

16 个仓库根目录与本工作区并列，位于 `../3RD项目/`。15 个为默认分支浅克隆，带当前提交全部受版本控制的文件，不含完整历史。复用的 Rattle 为已有完整仓库，已核对官方主分支。下载时检查了来源、固定提交、工作区状态、Git 对象连通性、子模块与 LFS 指针。没有把外部仓库、镜像或配置加入产品仓库。

`nocobase-studio-ce/` 保存 Docker Hub 标签元数据、多架构清单、官方安装脚本文本和 OCI 标准目录。校验了 ARM64 清单、配置和九层数据的大小与 SHA-256。九层压缩合计 249,703,206 字节。目录只含所选平台镜像，没有启动服务、执行安装脚本或归档配套服务。下次比较请用摘要，因为 latest 标签会移动。

| 文件 | SHA-256 |
|---|---|
| 多架构清单 | `d1fc6ff10eb7fd9c959643b6a79b05205d1a2e92b5d32f7c8bc05c3148a531ae` |
| Linux ARM64 镜像清单 | `4a3b6b60c29c5036242abce67d63a6fb409c3471600abaa3016c1969318ffd36` |
| 镜像配置 | `b50e7a512d1b1c2cd4e1504108a7228ed66bc3761647ab35d0100666350e1dbe` |
