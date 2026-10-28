# Legacy Harvest Python service

旧版 Python 数据采集实验服务，已从 Cognitive 根源码树移出。它只用于历史回归和迁移参考，不参与当前 Go 服务构建，也不是新的运行时边界。

当前产品代码请使用：

- Go 服务：仓库根 `go.mod`、`cmd/cognitive`；
- 语义内核：`ontology/`；
- 领域包：`platform/`、`foundry/`、`aip/`、`fde/`；
- Web：`web/`。
