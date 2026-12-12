# Cognitive 本地建模工具

来源：https://github.com/sharptoolbox/Onto-Model
版本：f53da8094359c0326b59eae6e8101ffb3a2ca9ab（MIT；LICENSE 保留）。

从 Cognitive 根目录运行 `make onto-model-setup` 安装依赖并构建，然后 `make onto-model`。访问 http://127.0.0.1:9903 。仅本地单用户工具，不是生产多租户服务。

默认工作区 `sample` 是上游合同管理示例。保存会改写该示例；自己的模型请另建目录。支持上游 M1/M2/M3/ME/M4/M5 格式，尚未与 Cognitive model_packs 互转，也不会发布到 Cognitive 运行时。不要直接用它编辑现有 Cognitive 模型包。

集成改动：同源 API、Flask 托管构建后的前端（单个可选进程，关闭 debug/CORS）、共享引用索引、保存失败报错、保存后更新工作区与索引。保留上游其余实现，多文件保存不具备事务性。

该工具不加入 cognitive-server 生产镜像。Journey 设计页提供本地入口。
