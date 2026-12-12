# 产品工程

从 core 运行 Go、pnpm 和部署脚本。服务模块依赖 ontology，保持现有导入方向。产品行为以代码、契约、测试和已采纳的设计为依据。研究方案需另行验证。

产品检查使用 make check。Web 改动可运行 pnpm --filter @dintal/web type-check 和 pnpm build:prod:web。方案读取测试使用仓库内的 ../solutions，勿依赖本机其他仓库。不要将本地配置、运行数据或模型包放入 Git。
