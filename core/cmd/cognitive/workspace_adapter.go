package main

import (
	"context"
	"database/sql"
	"log"

	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

func newWorkspaceService(ctx context.Context, db *sql.DB) *fdeworkspace.WorkspaceService {
	store := workspace.NewSupabaseStore(db)
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("workspace migrate: %v", err)
	}
	return fdeworkspace.NewWorkspaceService(store)
}
