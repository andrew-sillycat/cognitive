package registry

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"
)

type RelationInstance struct {
	ID             string
	TenantID       string
	RelationType   string
	FromEntityID   string
	ToEntityID     string
	Props          map[string]any
	Confidence     float64
	RunID          string
	ReviewState    string // pending/approved/rejected
	ReviewedAt     *time.Time
	LifecycleState LifecycleState
	SchemaVersion  string
	ProvenanceRefs []int64
	EffectiveFrom  time.Time
	EffectiveTo    *time.Time // nil = 当前有效
	CreatedAt      time.Time
}

// ReviewState 常量
const (
	ReviewPending  = "pending"
	ReviewApproved = "approved"
	ReviewRejected = "rejected"
)

type RelationFilter struct {
	TenantID       string
	RelationType   string
	FromEntityID   string
	ToEntityID     string
	LifecycleState *LifecycleState
	ReviewState    string
	RunID          string
	Limit          int
	Offset         int
}

func ComputeRelationID(relationType, fromEntityID, toEntityID string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("%s:%s:%s", relationType, fromEntityID, toEntityID)))
	return "rel_" + hex.EncodeToString(sum[:])
}
