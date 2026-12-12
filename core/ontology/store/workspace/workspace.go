// Package workspace 提供 Workspace 存储层：workspace 注册表、源引用、通用治理认知。
//
// 与 vecstore 同级，属于 ontology store 层的可选子模块。
// harvest 侧 WorkspaceService 通过此 Store 接口读写 workspace 数据。
package workspace

import (
	"context"
	"time"
)

// Workspace 表示一个工作空间（治理/认知隔离单元）。
type Workspace struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // active | archived
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Cognition 是 workspace 对全局对象的治理认知记录（通用 key-value）。
// 一条记录表示"workspace W 对 target_kind/target_id 对象的 key 维度认知为 value"。
type Cognition struct {
	WorkspaceID string    `json:"workspace_id"`
	TargetKind  string    `json:"target_kind"` // source | object | field | entity | relation
	TargetID    string    `json:"target_id"`
	Key         string    `json:"key"`   // biz | category | description | tags | synonyms
	Value       string    `json:"value"` // JSON encoded
	UpdatedAt   time.Time `json:"updated_at"`
}

// Store 是 workspace 存储层的抽象接口。SQLite/MySQL 各一套实现。
type Store interface {
	Migrate(ctx context.Context) error

	// workspace CRUD
	CreateWorkspace(ctx context.Context, ws *Workspace) error
	GetWorkspace(ctx context.Context, id string) (*Workspace, error)
	ListWorkspaces(ctx context.Context) ([]*Workspace, error)
	UpdateWorkspace(ctx context.Context, ws *Workspace) error

	// source refs
	AddSourceRef(ctx context.Context, workspaceID, sourceID string) error
	RemoveSourceRef(ctx context.Context, workspaceID, sourceID string) error
	ListSourceRefs(ctx context.Context, workspaceID string) ([]string, error)

	// cognition (通用 key-value)
	PutCognition(ctx context.Context, c *Cognition) error
	GetCognitions(ctx context.Context, workspaceID, targetKind, targetID string) ([]*Cognition, error)
	ListCognitionsByWorkspace(ctx context.Context, workspaceID, targetKind string) ([]*Cognition, error)
	DeleteCognition(ctx context.Context, workspaceID, targetKind, targetID, key string) error
}
