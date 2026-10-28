# PCA 完整运行包

源码继续在 CognitiveFactory；生成物在 `CognitiveSolution/福田拟办/package/<version>/`。编辑源码、编译 artifact、生成完整包、离线/Docker 验证、同集评测、门禁发布，顺序不能反过来。

```sh
python3 -B -m cognitive_factory.runtime_package build --artifact /absolute/artifact.json --package-root /absolute/package --parent-version PREVIOUS_VERSION
python3 -B -m cognitive_factory.runtime_package verify /absolute/package/VERSION
python3 -B -m cognitive_factory.runtime_package compare /absolute/package/A /absolute/package/B
python3 -B eval/publish_pca_release.py --evaluation-report /absolute/evaluation.json --package-root /absolute/package --environment staging
```

发布器先检验评测门禁，再生成不可变的全量快照，最后原子更新发布指针。不会再覆盖根目录 `pca_runtime/`，也不会复制整个 `runtime/data/`。完整包包含通用 runtime、领域 Python/知识/Skill、声明的 PCA 定义文件、依赖、Docker 入口，以及 `indexes/knowledge.sqlite` 和 `indexes/runtime.lbdb` 两个不可变的发布基线索引；不包含其他行业数据、评测数据/Gold、凭证或案件在线状态数据库。

部署修订使用新的 `--package-version`，不必假装职责知识有变化；manifest 同时记录完整包 `version` 和领域 `engine_revision`。父版本必须是可校验的完整快照，不能用仅剩 artifact 的历史记录冒充。

完整包生产发布额外要求报告 `engine.runtime_package_digest` 与包完全一致。历史报告若只绑定 artifact/domain runtime，只能作为有限范围的历史证据，staging 记录会明确标记这一点。包校验/离线检查不证明准确率；本轮不改职责判定、模型参数或 Gold。

当前 `.16` 的模型客户端仍依赖历史路径层级，Docker 固定安装到 `/opt/cognitive/runtime`。未来清除此限制要生成新领域 runtime SHA，不能原地更改 `.16`。
