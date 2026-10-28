# RAGFlow for cognitive-km

`cognitive-km` 的首期实现是 RAGFlow HTTP facade。RAGFlow 自带 Elasticsearch +
MySQL + Redis + MinIO，建议用官方 compose 独立启动，cognitive-backend 通过
HTTP API 访问，不把 RAGFlow 的依赖塞进 cognitive-backend 的 compose。

## 启动 RAGFlow

```bash
# 1. 克隆 RAGFlow（锁定 v0.26.4）
git clone --depth 1 --branch v0.26.4 https://github.com/infiniflow/ragflow.git /tmp/ragflow

# 2. 进入 docker 目录，按官方文档调整 .env（端口、密码）
cd /tmp/ragflow/docker
#   - 默认 HTTP 端口 80；如冲突改为 9380:80
#   - DOC_ENGINE 默认 elasticsearch，保持不变

# 3. 启动
docker compose -f docker-compose.yml up -d

# 4. 在 RAGFlow Web UI（http://localhost:80 或 :9380）注册管理员账号，
#    在「设置 → API Key」生成一个 API Key，用于下一步。
```

## 配置 cognitive-backend 连接 RAGFlow

```bash
export HARVEST_KM_PROVIDER=ragflow
export HARVEST_KM_RAGFLOW_BASE_URL=http://localhost:80    # 或映射后的端口
export HARVEST_KM_RAGFLOW_API_KEY=ragflow-xxxxxxxx
export HARVEST_KM_BINDING_DSN=./pipeline_artifacts/km_bindings.db
```

启动 cognitive-server 后，`sink.knowledge-rag@1` 即可使用。

## 切换 / 关闭

- 关闭：`HARVEST_KM_PROVIDER=disabled`（默认）。sink 算子不可运行，进程其余功能不受影响。
- 未来换 dintal-km：实现 `dintalkm.Store` 并新增 `HARVEST_KM_PROVIDER=dintal-km` 分支。

旧版本的 `HARVEST_KM_BACKEND` 仍作为兼容别名读取，但新部署统一使用 `HARVEST_KM_PROVIDER`。
