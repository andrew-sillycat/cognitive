package fact

import "time"

type Snapshot struct {
	ID              string
	TenantID        string
	ScopeRef        string
	SourceWatermark map[string]string
	ObservedAt      time.Time
	RecordedAt      time.Time
	FactDigest      string
	EvidenceDigest  string
}
