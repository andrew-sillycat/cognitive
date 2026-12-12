package fact

import "time"

type Source struct {
	ID             string
	TenantID       string
	Kind           string
	URI            string
	ContentDigest  string
	CollectedAt    time.Time
	AuthorityLevel string
	Sensitivity    string
}

type Evidence struct {
	ID               string
	SourceID         string
	TenantID         string
	Locator          string
	ContentDigest    string
	ExtractorVersion string
	ModelID          string
	PromptHash       string
	Confidence       *float64
	Status           string
}

type EvidenceLink struct {
	ID         string
	TenantID   string
	FactID     string
	EvidenceID string
}
