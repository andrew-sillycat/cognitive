package registry

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

type RelationInstance struct {
	ID             string
	TenantID       string
	RelationType   string
	FromEntityID   string
	ToEntityID     string
	IdentityProps  []string // 可选：RelationDef.IdentityProps 多边区分属性名列表（PutRelation 自动计算 ID 时使用）
	Props          map[string]any
	Confidence     float64
	RunID          string
	ReviewState    string // pending/approved/rejected
	ReviewedAt     *time.Time
	LifecycleState LifecycleState
	SchemaVersion  string
	ProvenanceRefs []int64
	EffectiveFrom  time.Time
	EffectiveTo    *time.Time // nil = 无截止时点
	CreatedAt      time.Time
}

// ReviewState 常量
const (
	ReviewPending  = "pending"
	ReviewApproved = "approved"
	ReviewRejected = "rejected"
)

// WriteInterval returns microsecond UTC bounds for both SQL stores. An
// omitted interval defaults to now on insert and is preserved on update.
// To close a relation, send its actual start along with the end.
func (r *RelationInstance) WriteInterval(now time.Time) (time.Time, *time.Time, error) {
	from := r.EffectiveFrom
	if from.IsZero() {
		if r.EffectiveTo != nil {
			return time.Time{}, nil, fmt.Errorf("relation end requires an explicit start")
		}
		from = now
	}
	from = from.UTC().Truncate(time.Microsecond)
	if r.EffectiveTo == nil {
		return from, nil, nil
	}
	end := r.EffectiveTo.UTC().Truncate(time.Microsecond)
	if !from.Before(end) {
		return time.Time{}, nil, fmt.Errorf("invalid relation interval")
	}
	return from, &end, nil
}

// EligibleAt checks the relation itself. Callers also check both endpoints
// and their tenant. Approval and confidence have distinct meanings.
func (r *RelationInstance) EligibleAt(at time.Time) bool {
	return r.LifecycleState == LifecycleActive && r.ReviewState == ReviewApproved &&
		!r.EffectiveFrom.IsZero() && !at.Before(r.EffectiveFrom) && (r.EffectiveTo == nil || at.Before(*r.EffectiveTo))
}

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

type scopedIdentityEntry struct {
	Key     string `json:"k"`
	Present bool   `json:"p"`
	Kind    string `json:"t,omitempty"`
	Value   string `json:"v,omitempty"`
}

type scopedRelationKeyEnvelope struct {
	RelationType string                `json:"r"`
	FromEntityID string                `json:"f"`
	ToEntityID   string                `json:"t"`
	Scope        []scopedIdentityEntry `json:"s"`
}

// ComputeScopedRelationID 计算支持同对主体多条边区分键（IdentityProps）的抗碰撞确定性关系实例 ID。
//   - 当归一化后的 identityProps 为空时，完全退化为 ComputeRelationID，保持存量单边关系 100% 兼容；
//   - 对 identityProps 自动去空白、排序、去重，确保声明顺序无关；
//   - 使用结构化 JSON 信封 + 显式值类型标签（missing / null / bool / num / str / json），
//     彻底杜绝分隔符注入（如 "x|b=y"）、类型塌缩（1 vs "1"、缺键 vs nil vs "<nil>"）与浮点科学计数法漂移。
func ComputeScopedRelationID(relationType, fromEntityID, toEntityID string, identityProps []string, props map[string]any) string {
	keys := normalizeIdentityPropKeys(identityProps)
	if len(keys) == 0 {
		return ComputeRelationID(relationType, fromEntityID, toEntityID)
	}
	entries := make([]scopedIdentityEntry, 0, len(keys))
	for _, key := range keys {
		if props == nil {
			entries = append(entries, scopedIdentityEntry{Key: key, Present: false})
			continue
		}
		raw, exists := props[key]
		if !exists {
			entries = append(entries, scopedIdentityEntry{Key: key, Present: false})
			continue
		}
		kind, val := canonicalizeScopedValue(raw)
		entries = append(entries, scopedIdentityEntry{
			Key:     key,
			Present: true,
			Kind:    kind,
			Value:   val,
		})
	}
	payload, _ := json.Marshal(scopedRelationKeyEnvelope{
		RelationType: relationType,
		FromEntityID: fromEntityID,
		ToEntityID:   toEntityID,
		Scope:        entries,
	})
	sum := sha256.Sum256(payload)
	return "rel_" + hex.EncodeToString(sum[:20])
}

func normalizeIdentityPropKeys(identityProps []string) []string {
	if len(identityProps) == 0 {
		return nil
	}
	keys := make([]string, 0, len(identityProps))
	for _, k := range identityProps {
		trimmed := strings.TrimSpace(k)
		if trimmed != "" {
			keys = append(keys, trimmed)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

func canonicalizeScopedValue(raw any) (kind string, val string) {
	if raw == nil {
		return "null", ""
	}
	switch v := raw.(type) {
	case bool:
		return "bool", strconv.FormatBool(v)
	case string:
		return "str", v
	case int:
		return "num", strconv.FormatInt(int64(v), 10)
	case int8:
		return "num", strconv.FormatInt(int64(v), 10)
	case int16:
		return "num", strconv.FormatInt(int64(v), 10)
	case int32:
		return "num", strconv.FormatInt(int64(v), 10)
	case int64:
		return "num", strconv.FormatInt(v, 10)
	case uint:
		return "num", strconv.FormatUint(uint64(v), 10)
	case uint8:
		return "num", strconv.FormatUint(uint64(v), 10)
	case uint16:
		return "num", strconv.FormatUint(uint64(v), 10)
	case uint32:
		return "num", strconv.FormatUint(uint64(v), 10)
	case uint64:
		return "num", strconv.FormatUint(v, 10)
	case float32:
		f := float64(v)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return "num_special", strconv.FormatFloat(f, 'g', -1, 32)
		}
		return "num", strconv.FormatFloat(f, 'f', -1, 32)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "num_special", strconv.FormatFloat(v, 'g', -1, 64)
		}
		return "num", strconv.FormatFloat(v, 'f', -1, 64)
	case json.Number:
		if f, err := v.Float64(); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			if i, ierr := v.Int64(); ierr == nil {
				return "num", strconv.FormatInt(i, 10)
			}
			return "num", strconv.FormatFloat(f, 'f', -1, 64)
		}
		return "num", v.String()
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			return "repr", fmt.Sprintf("%T:%v", v, v)
		}
		return "json", string(encoded)
	}
}
