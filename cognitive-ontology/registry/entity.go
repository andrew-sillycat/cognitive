package registry

import "time"

// QualityState 数据质量状态
type QualityState string

const (
	QualityUnverified QualityState = "unverified"
	QualityVerified   QualityState = "verified"
	QualityRejected   QualityState = "rejected"
	QualityConflict   QualityState = "conflict"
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
	QualityState   QualityState
	SyncState      SyncState
	BusinessState  string
	SchemaVersion  string
	OSSRefs        []string
	FetchedAt      *time.Time
	ExpiresAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
