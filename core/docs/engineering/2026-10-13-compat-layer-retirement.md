# 兼容层最终退役验收

日期：2026-10-13
基线 HEAD：`bb9819ac9339265d99977ec0e8bf2eda2e1e1e8e`

## 结论

`cognitive/` 兼容层（80 个 `.go` shim + 1 个 `README.md`，共 81 个 tracked 文件）已在本工作区完成收尾删除，迁移前基线测试计数保持不变。本文仅断言「兼容层收尾完成」，不是整个架构完成。

## 退役范围

- `git rm` 删除全部 81 个 tracked 文件：80 个 `cognitive/*.go`（全部为别名/单行委托兼容辅助，无唯一实质实现）+ `cognitive/README.md`。
- 删除前核查：
  - `git ls-files cognitive` 共 81 个 tracked 文件。唯一忽略项是 Finder 元数据 `.DS_Store`，先移至下述临时备份路径；备份后确认目录中只剩待退役的已跟踪文件，无其他用户文件。
  - 真实 Go import 引用旧包 `dintal.io/harvest/cognitive`（含子路径 `cognitive/...`）在 `cognitive/` 目录之外为 **0 命中**（`grep -rn --include='*.go' 'dintal\.io/harvest/cognitive' . --exclude-dir=cognitive` 空）。
  - `cmd/cognitive/main.go` 已直引真实包（`aip/*`、`fde/*`、`foundry/*`），不依赖 shim（commit `e9c1de5`）。
- 唯一实质定义核查：带 `struct` 的 shim（如 `FactoryRuntimeRunService`、`FactorySemanticBuilderService`、`FactoryReleaseService`、`OrchestrationService`、`MetaModelService`）全部持有 `inner` 字段并委托真实域包（`fde/runtime`、`fde/factory`、`aip/action`、`foundry/metamodel`），无唯一实现。未发现实际消费者或唯一实现，未触发 BLOCKED。

## 8 批测试迁移 commit

| commit | 内容 |
| --- | --- |
| `3116fe8d9486c47f6c070359189951ec4c4b68c1` | test(aip): 将兼容包回归测试迁入所属领域 |
| `025c33b1ca8bccc5e6758a30a05a2430596f934c` | test(foundry): 迁移数据供给与对象网关回归测试 |
| `a4485fb01a998726469cdb7bc47ee178635d81c5` | test(foundry): 迁移业务版图与实例读模型回归测试 |
| `1d86eb4f9406ed233a4e346650fd8bb919ac99c5` | test(foundry): 迁移溯源集成与对象工作台回归测试 |
| `9769c4b8f9baa229f1c31b7adef6961fea93dcc1` | test(foundry): 迁移 Ingest 与 Pipeline 回归测试 |
| `a35b003569b4a46ec3bd4ba5c83b365cd2448c9a` | test(fde): 迁移 Factory 设计评审与验证回归测试 |
| `0ead073b6a5d2b4faaf8a06a75ece3e569e1d351` | test(fde): 迁移版本发布与运行记录回归测试 |
| `bb9819ac9339265d99977ec0e8bf2eda2e1e1e8e` | test(platform): 迁出最后兼容测试并回收旧 fixture |

## 保留覆盖

测试已全部迁入所属域包并双审查通过，`cognitive/` 下 `_test.go` 计数为 **0**。迁移前基线 `go test -count=1 -json ./ontology/... ./...` exit 0，共 **855** 个 test-level event（`"Action":"run"` = 855）；pass 事件共 **920**，拆分为 **855 个 test pass + 65 个 package pass**（920 是 pass 事件总数，不是 920 个测试）。删除后同一命令 exit 0，计数一致：**855 run / 920 pass**（855 test pass + 65 package pass），唯一差异是 `dintal.io/harvest/cognitive` 的 `skip` 事件消失（该包无测试文件），符合「包消失仅 no tests，非 case 失落」。

## 守卫证据

`scripts/check_layout.py` 已增强（先 RED 后 GREEN）：

- 新增拒绝根 `cognitive/` 目录存在；`cmd/cognitive/` 为合法入口不被拒绝。
- 取消 transport 豁免：所有 current 源码根（`ontology/platform/foundry/aip/fde/cmd/internal`）实际 import 旧 `dintal.io/harvest/cognitive` 包或其子路径均拒绝。
- 保留原规则：拒绝 `backend/`、`cognitive-app/`、`web/src/features/`；方向规则 foundry↛aip/fde、aip↛fde、ontology↛harvest、domain↛cmd；`tools/onto-model` 第三方例外。
- 规则匹配真实 Go import（单行/多行 block/标识符别名/`.` dot 别名/raw string），用段边界 `==prefix or startswith(prefix+"/")` 匹配子路径；注释与普通字符串字面量不再误报（简单词法 `_tokenize`/`go_import_paths`，无大型依赖）。
- 字面量按 Go 语义解码（`strconv.Unquote` 规则）：interpreted string 解码标准转义、3 位八进制、`\xHH`、`\uHHHH`、`\UHHHHHHHH`；raw literal 去除回车 CR；非法转义（含 surrogate `\uD800`–`\uDFFF`）不当作合法 path。rune 字面量（含转义）整段跳过，避免其内双引号触发字符串误报。源码用 `read_bytes().decode("utf-8")` 读取以保留原始换行字节，使 raw 路径内 CR 端到端可达 decoder（read_text 的 universal-newline 会把 lone CR 折成 LF 导致漏报）。
- 重构为 `check_layout(root)` 可注入根目录，回归测试用 `tempfile.TemporaryDirectory`，不触碰真实仓库。

回归测试（`scripts/test_check_layout.py`，unittest，**37 项**）覆盖上述新规则与全部原规则，含 dot 别名（quoted/raw 旧包与子路径、foundry→aip dot 方向、多行 block）、转义 import path（八进制/`\x`/`\u`/`\U` 解码旧包与 foundry→aip 方向）、raw CR 去除（decoder 层 + 端到端 `write_bytes` 插 CR 的 check_layout 旧包/方向两条）、surrogate 非法 literal 不入 path、rune 误报负向。RED 阶段 23 项失败（10 项新规则 + 3 项 dot 别名 + 7 项转义/rune + 2 项端到端 raw CR + 1 项 surrogate），实现后 37 项全 GREEN。已接入 `make check`：新增最小 target `layout-test`，`check: layout layout-test vet test build`，其余 target 未改。

## 验证结果

- `make check` exit **0**（layout 通过 + 37 layout-test 通过 + vet + test + `CGO_ENABLED=0 go build ./cmd/cognitive`）。
- 全仓 `go test -count=1 -json ./ontology/... ./...` exit **0**，**855 run / 920 pass**（855 test pass + 65 package pass），与迁前日志事件 Counter 一致（差异仅为 cognitive 包 no-tests skip 消失）。
- `pnpm --filter @dintal/web type-check` exit **0**。
- CGO0 build 由既有 `make` target 覆盖（`CGO_ENABLED=0 go build -trimpath -o bin/cognitive-server ./cmd/cognitive`）。
- Docker/CI 仅静态路径核对（不启动部署、不称 container build 绿）：`deploy/Dockerfile` 只引用 `./cmd/cognitive`（真实包入口），`.github/workflows/go.yml` 无 `cognitive/` 引用，无与 shim 相关的构建路径。
- 未跑全量 race（Ingest 已知竞态另会话处理，见下），未触碰该实现。

## metadata 备份

前 agent 已备份 `/tmp/cognitive-retirement-metadata.MDWK3L/.DS_Store`，本会话无需重做。

## 未完成事项（明确标注，不称整体架构完成）

- 前端页面分域。
- `main` 装配拆分。
- `platform/capability` 跨层传递。
- 外部 Harness E2E 待验。

## Ingest 已知 race（未修，未 race-clean）

根因：内存 store `MemIngestTaskStore.Get` 返回原指针（`foundry/factingestion/ingest_task.go:146-149`），异步 `advance`（`foundry/factingestion/ingest_service.go:513`，由 `go s.runPipeline(...)` 在 `:271`/`:482` 启动）原地改该指针字段，与测试读取冲突。测试读取处 `foundry/factingestion/ingest_service_test.go:96` 与 `:186`。属既有竞态，另会话修复，本次退役不触碰该实现。
