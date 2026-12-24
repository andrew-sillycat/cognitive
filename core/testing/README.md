# Core 标准测试体系

平台开发从仓库根或 core 运行 `make check`。默认检查包括布局、脚本、Go vet、平台测试和服务端构建。平台测试只需要 Core 源码、工具链和项目依赖。Web 类型检查与生产构建仍使用仓库根的 web-check 与 web-build。

| 范围 | 命令 | 失败时先检查 |
|---|---|---|
| L0 测试规格与不变量追溯 | `make test-specs` | [specs/invariants.yaml](specs/invariants.yaml) 中的 `T01–T12`、`INV-01–INV-11` 映射、正反覆盖（`T02`）及代码锚点。规范见 [测试规格资产与质量门禁规范](../docs/architecture/10-工程方法/测试规格资产与质量门禁规范.md) |
| L1 包内测试 | `make test-unit` | 对应包的代码和测试数据。保留历史包内集成测试 |
| L2 本体契约 | `make test-contract` | 字段、类型引用、关系和身份声明 |
| L3 数据接入 | `make test-integration` | 模型映射、CSV 解析、候选行和试运行回执 |
| L3 服务端端到端 | `make test-e2e` | 真实 HTTP 路由返回的模型概览。进程内启动临时服务，无需浏览器 |
| L4 行业验收 | `make test-industry` | 带 industry 标签运行使用兄弟工程 solutions 的 Go 包，保留方案加载和业务断言 |
| 本地安装包验收 | `make test-localpack` | 需有效的 core/model_packs 模型包 fixture；当前无已校验 fixture，仅空跑 localpack 标签 |

`make test` 执行 L1 至 L3。方案发布前另行执行仓库根的 `make solutions-check` 和 `make test-industry`。前者验证清单和转换工具，后者通过产品运行时加载方案。两者都应通过。行业验收失败不会改变平台检查结果。

## 标准样例

[标准本体](reference-ontology/ontology.yaml) 提供企业、人员、合同、资产四类对象和四种关系。企业通过 code 标识，注册资本使用 Money。合同期限使用 DateRange。资产的 leases 是 LeaseInfo 数组，每项可包含日期区间和金额。

- [契约测试](contracts/reference_test.go) 加载同一模型，另在内存中构造身份缺失和类型引用错误，确认加载失败。
- [接入测试](integration/pipeline_test.go) 将[两条合成企业](fixtures/organizations.csv)映射到企业编码与名称，检查候选值以及只试运行、预计写入两条的回执。
- [HTTP 测试](e2e/overview_test.go) 从运行时快照读取企业属性和内建、自定义复合类型。该接口只返回字段名，必填性由契约测试核对。

## 添加测试

通用能力优先使用最小合成数据。多个包复用同一业务定义时更新标准本体，另加对应断言。单文件本体和多文件发布包格式不同，快照包切换测试在临时目录创建最小发布包，验证导入、激活、导出和失败后保留旧快照。

依赖行业方案的测试和专用辅助函数放入独立的 Go 测试文件，首行使用 `//go:build industry`，与包声明空一行。新增验收包时同步更新 core/Makefile 的 test-industry 包列表。依赖开发机安装资产时用 localpack 标签。不能因缺少文件而静默跳过。禁止把生产数据、受限原件或本地安装包复制到公共样例。

当前覆盖复合类型声明及查询。金额完整写入、冲突裁决、数组编辑和浏览器交互需随对应能力增加独立用例。
