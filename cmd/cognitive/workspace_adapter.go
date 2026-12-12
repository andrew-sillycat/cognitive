package main

import (
	"context"
	"database/sql"
	"log"

	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
)

// newWorkspaceService 按 storeKind 构造 workspace store 并 Migrate,返回 WorkspaceService。
func newWorkspaceService(ctx context.Context, storeKind string, db *sql.DB) *fdeworkspace.WorkspaceService {
	var store workspace.Store
	switch storeKind {
	case "postgres", "postgresql":
		store = workspace.NewPostgresStore(db)
	default:
		store = workspace.NewSQLiteStore(db)
	}
	if err := store.Migrate(ctx); err != nil {
		log.Printf("warning: workspace migrate: %v", err)
	}
	return fdeworkspace.NewWorkspaceService(store)
}
