# Cognitive Ontology

```sh
go get github.com/andrew-sillycat/cognitive/core/ontology@v0.2.0
```

Go 1.25 或更高版本。`query` 提供对象集与精确聚合，`oag` 提供关系、路径和逐笔证据。应用先确定租户、时点和可见范围，再交给查询器。使用方可以单独部署，无需启动 Cognitive 服务。

## 同一查询接口，两种账本

| 使用场景 | 应用打开的连接 | 对象集入口 |
|---|---|---|
| Claw 单机 | `sqlite.Open(ctx, file)`，包路径 `store/sqlite` | `query.NewSQLiteSnapshot(db, input)` |
| 企业服务 | `store/supabase/connection`，用 `sqlutil.Wrap(db)` 处理占位符 | `query.NewSnapshot(reader, input)`，与 v0.1.0 兼容 |
| Claw 代理 | 只访问中心业务 API | 在中心创建查询快照，断连时返回不可用 |

两种构造函数都返回 `*query.Snapshot`，按同一份 `ObjectSet` 执行 `Execute`、`Count`、`All`。应用在可信边界选择连接，提供已授权的对象、有效关系、可见字段、范围和业务时点。空范围不会读取其他表。只有完整导出使用 `All`，分页请求会被拒绝。整数金额按分传入，超过 int64 范围时报错。SQLite 通过 JSON1 展开本地数据，定点汇总按组收集本次授权的整数做精确加总，内存开销随组内记录数增长，适用于有限的本地案卷。

单机应用负责本地表结构、业务提案、审核、凭证与回执。`store/sqlite` 提供私有文件连接，未实现中心的全量注册表和跨设备同步。查询范围由业务服务随结果声明，本机范围内的完整结果不能代表全企业。两端都可使用原生 CypherLite 读取授权图投影。

### 结果范围

业务适配器按当前连接和已核验的授权填充 `oag.DataScope`，不读取请求中的范围声明。`origin` 区分 `local` 和 `central`，`range` 区分本案、授权组合、租户或应用授权范围。`partial` 表示该范围内是否有截断或缺失。裸注册表未提供范围时省略 `data_scope`，不能推断为全量。

## 原生图

使用 `store/cypherlite` 时需要 CGO、C 编译器、Rust/Cargo、Git 和 [CypherLite 源码](https://github.com/Epsilondelta-ai/CypherLite)。`CYPHERLITE_SRC` 必须指向含提交 `581d3b1451ca8c0e7c8dfc2b05db3d6ffc48ac50` 的 Git 仓库。支持 macOS arm64、Linux amd64 和 arm64。源码和依赖由模块内脚本与 Cargo.lock 锁定。原生库写入调用方 `.build/cypherlite`，可通过 `CYPHERLITE_OUT` 覆盖。以下命令在调用方工程执行。

```sh
module=github.com/andrew-sillycat/cognitive/core/ontology
go mod download "$module"
dir="$(GOWORK=off go list -m -f '{{.Dir}}' "$module")"
bash "$dir/scripts/cypherlite/with-native.sh" -- go build ./...
```

[独立验收步骤](TEST_PLAN.md#五验证独立发布的-go-模块)包含 Supabase 数据库、原生图引擎和互保路径验证。

## 设计资料

- [AI Native 元模型与原语规范 v1](AI_NATIVE_METAMODEL_V1.md)
- [CognitiveFactory AI-Native 本体与语义工程架构](COGNITIVE_FACTORY_SEMANTIC_ENGINEERING.md)
- [Journey 设计同步](JOURNEY_DESIGN_SYNC.md)
- [联邦多模态对象模型](docs/federated-object-model.md)
- [语义中间层与存储适配](docs/semantic-middle-layer.md)
- [完整 YAML 示例](examples/federated-object/ontology.yaml)
- [独立存储绑定目录示例](examples/federated-object/storage-bindings.production.yaml)
