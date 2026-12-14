# 对象集服务 OSS

从对象浏览进入「对象集工作台」。保存在浏览器的个人集合继续留在本机。工作台使用服务端资产，按租户、组织、模型域和创建人隔离。只读者可以预览，写入需要 `factory:write`。只有创建人能更新、改变组织共享范围或归档。

## 查询和保存

`GET /api/cognitive/object-sets` 返回可见集合、可用类型、字段及关系。附加 `?id=<集合 ID>` 返回可读的历史版本。`POST` 使用 JSON，租户和用户由服务端确定。

```json
{
  "action": "preview",
  "asset": {
    "definition": {
      "entityType": "Organization",
      "filters": [{"property":"net_assets_fen","operator":"gte","value":3200000000}],
      "sort": [{"property":"net_assets_fen","direction":"desc"}],
      "groupBy": "ownership_nature",
      "metric": "net_assets_fen"
    }
  },
  "limit": 20,
  "offset": 0
}
```

- `save` 传 `asset.name`、`asset.shared` 和 `asset.definition`。更新时加上 `id` 和当前 `revision`，旧版本写入返回 409。写入新版本立即生效。`archive` 传 ID 和当前版本，归档后所有引用均不可读取。
- `execute` 传 `asset.id`、`asset.revision` 及外层 `offset`、`limit`。`impact` 用同样的标识查询 Logic 草稿、历史版本及间接调用。场景和版图链接是运行时引用，不登记为持久依赖。
- `ids` 省略或为 null 时动态求值。空数组表示空集，最多 500 个固定起始编号。静态集仍检查当前租户、类型和状态。共享会公开定义中的条件值和编号，撤销后无权再读取原资产，但不会撤回别人已保存的副本。
- 同一层筛选按 AND 组合。支持 `eq/neq/gt/gte/lt/lte/contains/in/between`，后两项用数组。缺失或类型不符的值不匹配。`traversals` 每一步给出 `relationType`、`direction`、`targetType`，可配置目标 `filters`。每条分支最多四跳。集合运算用 `operation` 和 `other`，可选 `intersection/union/difference`，必须同输出类型。组合嵌入对方条件副本，不跟随对方后续版本。
- 成员按属性排序，ID 升序打破平局。每页最多 100 条。同一 SQL 语句计算当前页、总数和全体分组，超过 200 组时报错。不同请求间数据发生变化会影响偏移量分页。统计面向数值分析，合计和均值使用双精度，金额保留源单位，不做币种换算或会计舍入。仅支持模型声明的内联标量，外部特征、复合值和精确小数未纳入计算。

## 应用引用

- 场景 `records` 加 `setId` 和 `setRevision`，仅适用于同类型实例队列。集合用于筛选，不授予查看详情或执行动作的权限。沿用队列原有的 10,000 条扫描保护。
- 业务版图显示前 100 个成员与集合的归属。Logic 的 `object_set_count` 节点用 `setId`、整数 `setRevision` 和 `Number` 输出，按本次运行身份计算。有依赖的执行历史也要通过版本访问检查。
- OSDK 调用 `client.queryObjectSet(definition)` 或 `POST /api/osdk/v2/ontologies/{ontology}/objectSets/query`，请求体为 `{"objectSet":{"entityType":"Organization","limit":20}}`。需要 `objects:read`，应用授权同时约束中间类型、关系和字段。该接口接收查询定义，不开放个人资产目录。

## 复验

从 core 运行 `make check`。`OSS_TEST_POSTGRES` 传入独立测试库连接串，运行 `OSS_TEST_MILLION=1 go test -count=1 -v ./foundry/objectset` 可附加百万行测试。PostgreSQL 用临时表，SQLite 用完整迁移。

运行 `scripts/preview-credit.command --no-open` 启动隔离合成数据。使用已安装的 Playwright 和 Chrome 运行 `node scripts/verify-object-sets.mjs`，可用 `PLAYWRIGHT_MODULE` 和 `CHROMIUM_PATH` 指定路径。临时库随预览进程退出清理，勿在此预览保存正式资产。
