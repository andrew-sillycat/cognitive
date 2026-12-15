package schema

const (
	GraphReasoningAlgorithmPenetrate = "penetrate"
	GraphReasoningAlgorithmCycles    = "cycles"

	GraphReasoningRelationModeAll       = "all"
	GraphReasoningRelationModeExclusive = "exclusive"
)

type GraphReasoningDef struct {
	Presets []GraphReasoningPreset `yaml:"presets,omitempty" json:"presets,omitempty"`
}

type GraphReasoningPreset struct {
	ID           string                  `yaml:"id" json:"id"`
	Label        string                  `yaml:"label" json:"label"`
	Algorithm    string                  `yaml:"algorithm" json:"algorithm"`
	Description  string                  `yaml:"description,omitempty" json:"description,omitempty"`
	Direction    string                  `yaml:"direction,omitempty" json:"direction,omitempty"`
	Relations    []string                `yaml:"relations,omitempty" json:"relations,omitempty"`
	RelationMode string                  `yaml:"relation_mode,omitempty" json:"relationMode,omitempty"`
	MaxHops      int                     `yaml:"max_hops,omitempty" json:"maxHops,omitempty"`
	TargetTypes  []string                `yaml:"target_types,omitempty" json:"targetTypes,omitempty"`
	Variants     []GraphReasoningVariant `yaml:"variants,omitempty" json:"variants,omitempty"`

	WeightFields   []string `yaml:"weight_fields,omitempty" json:"weightFields,omitempty"`
	WeightBasisBps int64    `yaml:"weight_basis_bps,omitempty" json:"weightBasisBps,omitempty"`
	ThresholdBps   int64    `yaml:"threshold_bps,omitempty" json:"thresholdBps,omitempty"`

	AmountFields []string `yaml:"amount_fields,omitempty" json:"amountFields,omitempty"`

	Verification *GraphReasoningVerification `yaml:"verification,omitempty" json:"verification,omitempty"`
	Labels       *GraphReasoningLabels       `yaml:"labels,omitempty" json:"labels,omitempty"`
}

type GraphReasoningVariant struct {
	ID        string   `yaml:"id" json:"id"`
	Label     string   `yaml:"label" json:"label"`
	Relations []string `yaml:"relations,omitempty" json:"relations,omitempty"`
}

type GraphReasoningVerification struct {
	Relation     string            `yaml:"relation" json:"relation"`
	BasisField   string            `yaml:"basis_field,omitempty" json:"basisField,omitempty"`
	DetailField  string            `yaml:"detail_field,omitempty" json:"detailField,omitempty"`
	BasisLabels  map[string]string `yaml:"basis_labels,omitempty" json:"basisLabels,omitempty"`
	DefaultBasis string            `yaml:"default_basis,omitempty" json:"defaultBasis,omitempty"`
}

type GraphReasoningLabels struct {
	Title       string `yaml:"title,omitempty" json:"title,omitempty"`
	Subtitle    string `yaml:"subtitle,omitempty" json:"subtitle,omitempty"`
	Unit        string `yaml:"unit,omitempty" json:"unit,omitempty"`
	Export      string `yaml:"export,omitempty" json:"export,omitempty"`
	EmptyIdle   string `yaml:"empty_idle,omitempty" json:"emptyIdle,omitempty"`
	EmptyResult string `yaml:"empty_result,omitempty" json:"emptyResult,omitempty"`
	PickHint    string `yaml:"pick_hint,omitempty" json:"pickHint,omitempty"`

	Measured       string `yaml:"measured,omitempty" json:"measured,omitempty"`
	Unmeasured     string `yaml:"unmeasured,omitempty" json:"unmeasured,omitempty"`
	MinAmount      string `yaml:"min_amount,omitempty" json:"minAmount,omitempty"`
	TotalAmount    string `yaml:"total_amount,omitempty" json:"totalAmount,omitempty"`
	MissingAmount  string `yaml:"missing_amount,omitempty" json:"missingAmount,omitempty"`
	MissingWeight  string `yaml:"missing_weight,omitempty" json:"missingWeight,omitempty"`
	Threshold      string `yaml:"threshold,omitempty" json:"threshold,omitempty"`
	Holder         string `yaml:"holder,omitempty" json:"holder,omitempty"`
	Direct         string `yaml:"direct,omitempty" json:"direct,omitempty"`
	Indirect       string `yaml:"indirect,omitempty" json:"indirect,omitempty"`
	Total          string `yaml:"total,omitempty" json:"total,omitempty"`
	Verification   string `yaml:"verification,omitempty" json:"verification,omitempty"`
	Paths          string `yaml:"paths,omitempty" json:"paths,omitempty"`
	VerifiedMatch  string `yaml:"verified_match,omitempty" json:"verifiedMatch,omitempty"`
	VerifiedOnly   string `yaml:"verified_only,omitempty" json:"verifiedOnly,omitempty"`
	AboveThreshold string `yaml:"above_threshold,omitempty" json:"aboveThreshold,omitempty"`
	BelowThreshold string `yaml:"below_threshold,omitempty" json:"belowThreshold,omitempty"`
	NoPath         string `yaml:"no_path,omitempty" json:"noPath,omitempty"`
}
