# Common semantic layer

此目录保存跨行业共享的上层语义约定。行业包可以引用并扩展这些定义，但不能改变
`Journey`、`Event`、`Intent`、`Action`、`Outcome`、`Evidence` 等核心语义。

当前兼容版本的通用 TBOX 文件仍位于 `runtime/data/ontology`；后续迁移时优先把稳定
的上层类和关系移动到 `common/ontology`，行业差异保留在 `industries/<pack_id>`。
