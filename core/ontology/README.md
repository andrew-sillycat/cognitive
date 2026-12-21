# Cognitive Ontology

```sh
go get github.com/andrew-sillycat/cognitive/core/ontology@v0.1.0
```

Go 1.25 或更高版本。`query` 提供对象集与精确聚合，`oag` 提供关系、路径和逐笔证据。应用先确定租户、时点和可见范围，再交给查询器。使用方可以单独部署，无需启动 Cognitive 服务。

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
