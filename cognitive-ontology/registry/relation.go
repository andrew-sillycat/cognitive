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
	DerivationMode string
	QualityState   QualityState
	Confidence     float64
	SchemaVersion  string
	ProvenanceRefs []int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type RelationFilter struct {
	TenantID     string
	RelationType string
	FromEntityID string
	ToEntityID   string
	QualityState *QualityState
	Limit        int
	Offset       int
}

func ComputeRelationID(relationType, fromEntityID, toEntityID string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("%s:%s:%s", relationType, fromEntityID, toEntityID)))
	return "rel_" + hex.EncodeToString(sum[:])
}
