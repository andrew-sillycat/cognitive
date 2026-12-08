# cognitive-postgres:16

`02-architecture §1.1` 要求 TBox 版本库、`object_heads` 实例 CAS、双时态三元组账本、Apache AGE 属性图与 PostGIS 空间索引共享**同一个本地 PostgreSQL 事务**。官方没有同时预装这些扩展的镜像，所以这里自建一个。

## 组成

| 组件 | 来源 |
| :--- | :--- |
| PostgreSQL 16 | `postgis/postgis:16-3.7` 基础镜像 |
| PostGIS | 基础镜像自带 |
| pgvector | 源码编译（`PGVECTOR_VERSION`） |
| Apache AGE | 源码编译（`AGE_SOURCE_TAG`） |
| btree_gist | `postgresql-contrib`，随基础镜像 |

扩展本身在 `ontology/store/postgres/schema.sql` 里 `CREATE EXTENSION`，镜像只负责让扩展文件可用——schema 是唯一知道需要哪些扩展的地方。

## 本地起库并跑集成测试

```bash
docker compose up -d postgres
```

等 healthcheck 通过后：

```bash
COGNITIVE_PG_DSN='postgres://cognitive:cognitive_dev_password@localhost:54329/cognitive?sslmode=disable' \
  go test dintal.io/ontology/store/postgres -v
```

测试首次运行会自己执行 `Migrate` 建齐 10 张表与 `onto_graph` 图空间，因此不需要手工初始化。

## 注意

- `spatial_trajectories` 是 `PARTITION BY RANGE (started_at)` 的分区母表，schema 里只建了一个 `DEFAULT` 分区，保证写入可用。按时间切片的分区需要在上线前按保留策略补建，补建前必须先拆出 `DEFAULT` 分区中的既有数据。
- AGE 需要按连接 `LOAD 'age'` 并设置 `search_path = ag_catalog, "$user", public`；`ontology/store/postgres.Open` 在 `AfterConnect` 里完成这一步，因此绕过 `Open` 直接用 `pgx.Connect` 的代码需要自己做。
- 基础镜像里的 `postgres` 初始化脚本（`/docker-entrypoint-initdb.d`）没有被使用；建表只走 `Migrate`。
