package workspace

import (
	"context"
	"fmt"
	"time"

	storeworkspace "github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
	"github.com/google/uuid"
)

// WorkspaceService 是 Workspace 层的业务服务:workspace CRUD + 源引用 + 治理认知。
// 不做采集调度(手动刷新),不做独立同义词管理(同义词只作为字段定义附属)。
type WorkspaceService struct {
	store storeworkspace.Store
}

// NewWorkspaceService 创建 workspace 服务实例。
func NewWorkspaceService(store storeworkspace.Store) *WorkspaceService {
	return &WorkspaceService{store: store}
}

// --- workspace CRUD ---

func (s *WorkspaceService) Create(ctx context.Context, name, description string) (*storeworkspace.Workspace, error) {
	if name == "" {
		return nil, fmt.Errorf("workspace name is required")
	}
	now := time.Now()
	ws := &storeworkspace.Workspace{
		ID:          "ws-" + uuid.NewString(),
		Name:        name,
		Description: description,
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateWorkspace(ctx, ws); err != nil {
		return nil, err
	}
	return ws, nil
}

func (s *WorkspaceService) Get(ctx context.Context, id string) (*storeworkspace.Workspace, error) {
	return s.store.GetWorkspace(ctx, id)
}

func (s *WorkspaceService) List(ctx context.Context) ([]*storeworkspace.Workspace, error) {
	return s.store.ListWorkspaces(ctx)
}

func (s *WorkspaceService) Update(ctx context.Context, id, name, description, status string) error {
	ws, err := s.store.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}
	if ws == nil {
		return fmt.Errorf("workspace %s not found", id)
	}
	if name != "" {
		ws.Name = name
	}
	if description != "" {
		ws.Description = description
	}
	if status != "" {
		ws.Status = status
	}
	return s.store.UpdateWorkspace(ctx, ws)
}

// --- source refs ---

func (s *WorkspaceService) AddSource(ctx context.Context, workspaceID, sourceID string) error {
	return s.store.AddSourceRef(ctx, workspaceID, sourceID)
}

func (s *WorkspaceService) RemoveSource(ctx context.Context, workspaceID, sourceID string) error {
	return s.store.RemoveSourceRef(ctx, workspaceID, sourceID)
}

func (s *WorkspaceService) ListSources(ctx context.Context, workspaceID string) ([]string, error) {
	return s.store.ListSourceRefs(ctx, workspaceID)
}

// --- cognition (治理认知 key-value) ---

// PutCognition 设置 workspace 对某对象的治理认知。
// key: biz | category | description | tags | synonyms
// value: JSON 编码的值(字符串用 "\"xxx\"", 数组用 "[...]")
func (s *WorkspaceService) PutCognition(ctx context.Context, workspaceID, targetKind, targetID, key, value string) error {
	if workspaceID == "" || targetKind == "" || targetID == "" || key == "" {
		return fmt.Errorf("workspace cognition: all fields are required")
	}
	c := &storeworkspace.Cognition{
		WorkspaceID: workspaceID,
		TargetKind:  targetKind,
		TargetID:    targetID,
		Key:         key,
		Value:       value,
	}
	return s.store.PutCognition(ctx, c)
}

func (s *WorkspaceService) GetCognitions(ctx context.Context, workspaceID, targetKind, targetID string) ([]*storeworkspace.Cognition, error) {
	return s.store.GetCognitions(ctx, workspaceID, targetKind, targetID)
}

func (s *WorkspaceService) ListCognitions(ctx context.Context, workspaceID, targetKind string) ([]*storeworkspace.Cognition, error) {
	return s.store.ListCognitionsByWorkspace(ctx, workspaceID, targetKind)
}

func (s *WorkspaceService) DeleteCognition(ctx context.Context, workspaceID, targetKind, targetID, key string) error {
	return s.store.DeleteCognition(ctx, workspaceID, targetKind, targetID, key)
}
