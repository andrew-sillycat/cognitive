package main

import (
	"context"
	"database/sql"
	"fmt"

	"dintal.io/harvest/foundry/pipeline"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

type registryStore interface {
	registry.RegistryStore
	registry.RelationStore
}

type bindingStore interface {
	GetMapping(ctx context.Context, entityType, key string) (*schema.SourceMappingDef, error)
	ListMappings(ctx context.Context, entityType string) ([]*schema.SourceMappingDef, error)
	UpsertMapping(ctx context.Context, entityType, version, actor string, b *schema.SourceMappingDef) (created bool, err error)
	DeleteMapping(ctx context.Context, entityType, version, actor, key string) (deleted bool, err error)
}

// An unconfigured workspace has no active pack. Keep the ordinary pack
// validator strict and never infer an empty workspace from a failed load.
func startupModel(ctx context.Context, db *sql.DB, path string) (*schema.OntologyModel, []pipeline.DefinitionTemplate, error) {
	if path == "" {
		if err := supabase.RequireEmptyWorkspace(ctx, db); err != nil {
			return nil, nil, err
		}
		return &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{}}, nil, nil
	}
	model, err := loadModel(path)
	if err != nil {
		return nil, nil, fmt.Errorf("load model_pack %s: %w", path, err)
	}
	templates, err := pipeline.LoadSolutionDefinitionTemplates(path)
	if err != nil {
		return nil, nil, fmt.Errorf("load solution pipeline templates %s: %w", path, err)
	}
	if err := supabase.SyncModelToDB(ctx, db, model); err != nil {
		return nil, nil, fmt.Errorf("sync model to db: %w", err)
	}
	return model, templates, nil
}
