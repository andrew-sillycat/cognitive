package registry

import "time"

// LifecycleState 对象类型生命周期状态（对标 Palantir Experimental/Active/Deprecated）
type LifecycleState string

const (
	LifecycleExperimental LifecycleState = "experimental"
	LifecycleActive       LifecycleState = "active"
	LifecycleDeprecated   LifecycleState = "deprecated"
)

// SyncState 同步状态
type SyncState string

const (
	SyncPending SyncState = "pending"
	SyncSynced  SyncState = "synced"
	SyncStale   SyncState = "stale"
)

// Entity 实体实例
type Entity struct {
	ID             string
	EntityType     string
	TenantID       string
	SourceID       string
	IdentityFields map[string]any
	Props          map[string]any
	ContentHash    string
	Seq            int64
	LifecycleState LifecycleState
	SyncState      SyncState
	BusinessState  string
	SchemaVersion  string
	OSSRefs        []string
	FetchedAt      *time.Time
	ExpiresAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
