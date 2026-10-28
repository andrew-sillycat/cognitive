package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"dintal.io/harvest/fde/refinement"
)

type ToolRegistry interface {
	Register(tool Tool) error
}

type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, params map[string]any) (string, error)
}

type refinementTool struct {
	name        string
	description string
	execute     func(ctx context.Context, params map[string]any) (any, error)
}

func (t refinementTool) Name() string { return t.name }

func (t refinementTool) Description() string { return t.description }

func (t refinementTool) Execute(ctx context.Context, params map[string]any) (string, error) {
	out, err := t.execute(ctx, params)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func RegisterRefinementTools(registry ToolRegistry, svc *refinement.Service) error {
	items := []Tool{
		refinementTool{
			name:        "harvest.refinement.create_draft",
			description: "Create a Harvest ontology refinement draft.",
			execute: func(ctx context.Context, params map[string]any) (any, error) {
				return svc.CreateDraft(refinement.CreateDraftRequest{
					Actor:       stringParam(params, "actor"),
					EntityType:  stringParam(params, "entityType"),
					Field:       stringParam(params, "field"),
					FieldType:   stringParam(params, "fieldType"),
					Description: stringParam(params, "description"),
					Reason:      stringParam(params, "reason"),
				})
			},
		},
		refinementTool{
			name:        "harvest.refinement.get_flow",
			description: "Get a Harvest ontology refinement flow.",
			execute: func(ctx context.Context, params map[string]any) (any, error) {
				flowID := stringParam(params, "flowId")
				if flowID == "" {
					return nil, fmt.Errorf("flowId is required")
				}
				return svc.GetFlow(flowID)
			},
		},
	}
	for _, item := range items {
		if err := registry.Register(item); err != nil {
			return err
		}
	}
	return nil
}

func stringParam(params map[string]any, key string) string {
	v, _ := params[key].(string)
	return v
}
