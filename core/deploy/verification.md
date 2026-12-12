# 迁移验证（2026-09-21）

- `make check` 通过：两个模块 go vet、全部 go test、CGO_ENABLED=0 构建。
- 本地二进制使用临时 SQLite 启动，GET /healthz 返回 200 ok。
- `make image` 通过，镜像 cognitive:local。
- 镜像使用临时 SQLite 启动，GET /healthz 返回 200 ok；测试容器已停止并移除。
- `GOWORK=off go list -m dintal.io/ontology` 正确解析到 ../ontology。
- `git diff --check` 通过。
- 本地 Git 历史接续旧归档 HEAD cd5690c；未提交、推送或修改旧归档历史。

迁移前 backend 测试因缺失 doc-providers/schema-extractor/run 失败；本次从旧归档复制该提取器后通过。其他 doc-providers 能力没有按需启用，不能据此推断 OCR/MinerU 可用。

只验证了 SQLite 基础服务及现有自动化测试；未连接生产 MySQL、LLM、CRM 或身份系统。CI 配置已生成，尚未远程执行。其他项目、研究资料和原有业务数据库保留原位置，旧产物归档清单见 migration-2026-09-21.json。
