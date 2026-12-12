package capability

// PlatformCapabilityCategory 平台能力分类，与 OAG 查询原语族对齐。
type PlatformCapabilityCategory string

const (
	PlatformCapabilityCategoryObject   PlatformCapabilityCategory = "object"
	PlatformCapabilityCategoryRelation PlatformCapabilityCategory = "relation"
	PlatformCapabilityCategoryReview   PlatformCapabilityCategory = "review"
	PlatformCapabilityCategoryEvidence PlatformCapabilityCategory = "evidence"
	PlatformCapabilityCategoryExplain  PlatformCapabilityCategory = "explain"
	PlatformCapabilityCategoryAnalysis PlatformCapabilityCategory = "analysis"
)

const (
	PlatformCapabilityUnprobed    = "unprobed"
	PlatformCapabilityAvailable   = "available"
	PlatformCapabilityUnsupported = "unsupported"
	PlatformCapabilityError       = "error"
)

// GetPlatformCapabilitiesRequest 平台能力清单请求。
type GetPlatformCapabilitiesRequest struct {
	TenantID string
}

// PlatformCapabilityView 单条平台能力：查询原语契约、实测结果与语义 grounding。
type PlatformCapabilityView struct {
	ID                  string                     `json:"id"`
	Name                string                     `json:"name"`
	Category            PlatformCapabilityCategory `json:"category"`
	Question            string                     `json:"question"`
	Status              string                     `json:"status"`
	StatusReason        string                     `json:"status_reason,omitempty"`
	ProbeMeasured       bool                       `json:"probe_measured"`
	ProbeSampleCount    int                        `json:"probe_sample_count"`
	ServesEntityTypes   []string                   `json:"serves_entity_types,omitempty"`
	ServesRelationTypes []string                   `json:"serves_relation_types,omitempty"`
	ResolvedBy          []string                   `json:"resolved_by,omitempty"`
	ComputeKinds        []string                   `json:"compute_kinds,omitempty"`
}

// PlatformCapabilityListView 平台能力清单完整载荷。
type PlatformCapabilityListView struct {
	Domain         string                   `json:"domain"`
	Version        string                   `json:"version"`
	Source         string                   `json:"source"`
	Probed         bool                     `json:"probed"`
	TotalDeclared  int                      `json:"total_declared"`
	TotalAvailable int                      `json:"total_available"`
	Capabilities   []PlatformCapabilityView `json:"capabilities"`
}
