package cognitive

import "time"

// GlossaryTerm 业务词汇
type GlossaryTerm struct {
	ID         string    `json:"id"`
	Term       string    `json:"term"`
	Definition string    `json:"definition"`
	Tags       []string  `json:"tags"`
	Status     string    `json:"status"` // draft | active | disabled
	UpdatedAt  time.Time `json:"updated_at"`
}

// TermFilter 业务词汇查询过滤
type TermFilter struct {
	Status string
	Query  string
}

// BusinessDomain 业务领域
type BusinessDomain struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	EntityTypeIDs    []string  `json:"entity_type_ids"`
	EntityTypeLabels []string  `json:"entity_type_labels,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}
