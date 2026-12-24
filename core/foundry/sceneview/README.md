# 场景视图

一个视图从一个生效对象类型选择有序字段，适合用同一抵质押物分别做租赁核查与估值复核。视图发布只改变消费字段集合，保留本体和业务记录原状。视图按租户、组织及生效模型完整摘要隔离。

## 试用

在 `core/` 目录分别启动以下两个进程。示例仅供本机开发，使用临时 Supabase 服务和原生 CypherLite，关闭认证和助手外部模型调用。若端口已占用，请复用当前演示或同时调整服务地址与前端代理。

```sh
make native
demo_dir="$(mktemp -d)"
COGNITIVE_AUTH_MODE=disabled go run ./scripts/testdata/withsupabase go run ./cmd/cognitive \
  --addr=127.0.0.1:19933 \
  --llm-config="$demo_dir/no-model.yaml" --pipeline-artifacts="$demo_dir/pipeline" \
  --model-pack=ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml
```

```sh
COGNITIVE_LOCAL_SERVICE=http://127.0.0.1:19933 pnpm --dir web exec vite --host 127.0.0.1 --mode dev --port 5199 --strictPort
```

打开[场景视图](http://127.0.0.1:5199/#/cognitive/scene-views)，在「构建资产」下进入。演示按浏览器会话隔离。配置文件缺失提示符合本例的离线设置。

加载[对公授信尽调样例](../../ontology/testdata/model_packs/njcb_credit_dd_sample/README.md)后，选择 `collateral-lease`，打开示例厂房 `DD-001`。该视图包含 `lease_info.has_waiver_letter` 及其示例材料位置。切换到 `collateral-value` 后，记录响应与助手上下文中都不再包含此字段及其证据。

1. 在「押品租赁核查」点「请 AIP 核对」，确认破租承诺和第二顺位提示。展开核对依据。通过「查看结构体」可检查 `CollateralLeaseInfo` 及字段引用。
2. 切换到「押品估值复核」，再次核对。示例账面净值 520 万元，评估净值 480 万元，差额 40 万元。切换场景会解除旧引用，已有回复仍保留在个人历史中。
3. 在估值视图取消勾选账面净值，预览布局并保存草稿。已发布视图仍能显示差额。发布草稿后再次核对，当前回复不再出现账面净值或差额。
4. 也可新建「合同履约核对」，选择业务合同及交货、开票、结算三个结构体字段。发布后，核对示例合同 `CON-001` 的交付与开票差异。详见 [Copilot 场景请求](../../aip/copilot/README.md#消费已发布场景视图)。

所有记录及材料提示均为[合成示例](sample.go)。仅对领域 `njcb_corporate_credit_dd` 且带有 `source.kind=sample`、`source.solution_id=njcb-credit-dd-sample` 的模型提供这批记录。其他模型可以创建、保存、发布视图，当前记录接口返回空列表和 `sample: false`。接入真实记录源时需要在投影前按身份授权筛选记录，并核对记录标识、展示名称与证据本身的可见性。

## 服务契约

根路径为 `/api/cognitive/scene-views`。读取需要身份所属租户、组织及本体读取权限。写操作另需本体写权限，沿用平台的 OIDC 或受信代理模式。只读账号仅看到已发布快照。服务端通过 [Resolve](projection.go) 重新读取并校验 AIP 引用。

| 请求 | 行为 |
| --- | --- |
| `GET` 根路径 | 返回 `base`、对象可选字段、视图及权限。结构体按点路径展开为标量叶字段，排除循环、数组及无类型容器 |
| `POST` 根路径 | JSON 字段为 `base`、`id`、`name`、`entity`、`fields`、`revision`、`action`。创建时 `id` 可留空且 `revision` 为 0。成功返回目录和 `changed_id` |
| `GET /{id}/records?base=…&revision=…` | 传入 `published_revision`，返回限于已发布字段的值及证据。缺失字段保留缺失语义，数值零和布尔假按原值返回 |

保存草稿使用 `save`，不影响已发布内容。`publish` 发布本次提交，允许首次直接发布。已有视图的对象类型固定。`delete` 同时移除草稿与发布快照，保留 ID 墓碑，防止已删除的引用意外指向新视图。服务保留最新草稿与最近发布快照。版本冲突返回 409，请刷新核对后再提交。
