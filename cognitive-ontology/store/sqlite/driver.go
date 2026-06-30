// Package sqlite 是 dintal-ontology/store/mysql 的 SQLite 镜像实现。
//
// 设计前提：认知中心下沉到 claw 进程内后，本体库改用单文件 SQLite（modernc.org/sqlite，
// 纯 Go 无 CGo），与 claw 原生 statsdb/codesearch 同款驱动，消除 go-sql-driver/mysql 这条
// 仅为认知中心引入的外部依赖，回归"单二进制、离线自洽"定位。
//
// 与 mysql 包的关系：完全独立的镜像包，导出 API（构造函数签名 + Migrate/SyncModelToDB/Bootstrap）
// 与 mysql 包一一对应，消费方（cmd/dinui/cognitive_setup.go）只换 import 即可切换后端。
// 不复用 mysql 包任何代码——方言差异（ENUM/AUTO_INCREMENT/ON DUPLICATE KEY/JSON_CONTAINS）
// 渗透到每条 SQL，共享反而割裂。
//
// 终态建表：认知中心是全新库，无历史数据需迁移，故跳过 mysql 包的全部迁移历史
// （dropMigrations / alterMigrations / reconcile*），直接 CREATE TABLE IF NOT EXISTS 写出
// 最终 schema（alterMigrations 的补列已折进建表 DDL）。
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // 纯 Go SQLite 驱动，注册 "sqlite" driverName
)

// Open 打开（必要时创建）SQLite 数据库文件并完成连接级初始化。
//
// dsn 形如 "file:/path/to/cognitive.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"；
// 调用方通常直接传文件路径，本函数补齐 PRAGMA。返回的 *sql.DB 由调用方负责关闭。
//
// PRAGMA 说明：
//   - foreign_keys=ON —— entity_relation 等表有逻辑外键关系，开启后 SQLite 强制约束。
//   - journal_mode=WAL —— 并发读不阻塞写，单机桌面场景吞吐与一致性兼得。
//   - busy_timeout=5000 —— 写冲突时等 5s 而非立即 SQLITE_BUSY 报错。
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("sqlite: empty dsn")
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	// modernc.org/sqlite 支持通过 DSN 内嵌 _pragma 传参；为防调用方未带，连接后显式设一遍。
	for _, pragma := range []string{
		"PRAGMA foreign_keys=ON",
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("sqlite: %s: %w", pragma, err)
		}
	}
	// 单连接串行化写，规避 SQLite 写并发下的 SQLITE_BUSY（桌面场景无高并发，可接受）。
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("sqlite: ping: %w", err)
	}
	return db, nil
}
