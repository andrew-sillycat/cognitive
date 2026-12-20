package schema

const (
	GraphReasoningAlgorithmPenetrate = "penetrate"
	GraphReasoningAlgorithmCycles    = "cycles"
	GraphReasoningAlgorithmSimulate  = "simulate"

	GraphReasoningRelationModeAll       = "all"
	GraphReasoningRelationModeExclusive = "exclusive"
)

type GraphReasoningDef struct {
	Presets []GraphReasoningPreset `yaml:"presets,omitempty" json:"presets,omitempty"`
}

// Missing presentation keeps the original toolbar or scenario entry.
type GraphReasoningPresentation struct {
	Placements []string `yaml:"placements" json:"placements"`
	Order      int      `yaml:"order,omitempty" json:"order,omitempty"`
}

type GraphReasoningPreset struct {
	AllowCopilot     bool                        `yaml:"allow_copilot,omitempty" json:"allowCopilot,omitempty"`
	Disabled         bool                        `yaml:"disabled,omitempty" json:"disabled,omitempty"`
	Presentation     *GraphReasoningPresentation `yaml:"presentation,omitempty" json:"presentation,omitempty"`
	LockedParameters []string                    `yaml:"locked_parameters,omitempty" json:"lockedParameters,omitempty"`
	ID               string                      `yaml:"id" json:"id"`
	Label            string                      `yaml:"label" json:"label"`
	Algorithm        string                      `yaml:"algorithm" json:"algorithm"`
	Description      string                      `yaml:"description,omitempty" json:"description,omitempty"`
	Direction        string                      `yaml:"direction,omitempty" json:"direction,omitempty"`
	Relations        []string                    `yaml:"relations,omitempty" json:"relations,omitempty"`
	RelationMode     string                      `yaml:"relation_mode,omitempty" json:"relationMode,omitempty"`
	MaxHops          int                         `yaml:"max_hops,omitempty" json:"maxHops,omitempty"`
	TargetTypes      []string                    `yaml:"target_types,omitempty" json:"targetTypes,omitempty"`
	Variants         []GraphReasoningVariant     `yaml:"variants,omitempty" json:"variants,omitempty"`

	WeightFields   []string `yaml:"weight_fields,omitempty" json:"weightFields,omitempty"`
	WeightBasisBps int64    `yaml:"weight_basis_bps,omitempty" json:"weightBasisBps,omitempty"`
	ThresholdBps   int64    `yaml:"threshold_bps,omitempty" json:"thresholdBps,omitempty"`

	AmountFields []string `yaml:"amount_fields,omitempty" json:"amountFields,omitempty"`

	CycleRelation string                   `yaml:"cycle_relation,omitempty" json:"cycleRelation,omitempty"`
	Scenarios     []GraphReasoningScenario `yaml:"scenarios,omitempty" json:"scenarios,omitempty"`
	Finance       *GraphReasoningFinance   `yaml:"finance,omitempty" json:"finance,omitempty"`

	Verification *GraphReasoningVerification `yaml:"verification,omitempty" json:"verification,omitempty"`
	Labels       *GraphReasoningLabels       `yaml:"labels,omitempty" json:"labels,omitempty"`
}

type GraphReasoningScenario struct {
	ID          string               `yaml:"id" json:"id"`
	Label       string               `yaml:"label" json:"label"`
	Description string               `yaml:"description,omitempty" json:"description,omitempty"`
	Shock       *GraphReasoningShock `yaml:"shock,omitempty" json:"shock,omitempty"`
}

type GraphReasoningShock struct {
	Property    string `yaml:"property,omitempty" json:"property,omitempty"`
	DeltaPctBps int64  `yaml:"delta_pct_bps,omitempty" json:"deltaPctBps,omitempty"`
}

type GraphReasoningFinance struct {
	ExposureEntity        string `yaml:"exposure_entity" json:"exposureEntity"`
	ExposureProperty      string `yaml:"exposure_property" json:"exposureProperty"`
	MitigationRelation    string `yaml:"mitigation_relation" json:"mitigationRelation"`
	MitigantEntity        string `yaml:"mitigant_entity" json:"mitigantEntity"`
	MitigantValueProperty string `yaml:"mitigant_value_property" json:"mitigantValueProperty"`
	MitigantCapProperty   string `yaml:"mitigant_cap_property,omitempty" json:"mitigantCapProperty,omitempty"`
	DefaultCapBps         int64  `yaml:"default_cap_bps,omitempty" json:"defaultCapBps,omitempty"`
	WarnBps               int64  `yaml:"warn_bps,omitempty" json:"warnBps,omitempty"`
	BreachBps             int64  `yaml:"breach_bps,omitempty" json:"breachBps,omitempty"`
	RatioFunction         string `yaml:"ratio_function,omitempty" json:"ratioFunction,omitempty"`
	RatioRule             string `yaml:"ratio_rule,omitempty" json:"ratioRule,omitempty"`
	LimitFunction         string `yaml:"limit_function,omitempty" json:"limitFunction,omitempty"`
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

	Measured           string `yaml:"measured,omitempty" json:"measured,omitempty"`
	Unmeasured         string `yaml:"unmeasured,omitempty" json:"unmeasured,omitempty"`
	MinAmount          string `yaml:"min_amount,omitempty" json:"minAmount,omitempty"`
	TotalAmount        string `yaml:"total_amount,omitempty" json:"totalAmount,omitempty"`
	MissingAmount      string `yaml:"missing_amount,omitempty" json:"missingAmount,omitempty"`
	MissingWeight      string `yaml:"missing_weight,omitempty" json:"missingWeight,omitempty"`
	Threshold          string `yaml:"threshold,omitempty" json:"threshold,omitempty"`
	Holder             string `yaml:"holder,omitempty" json:"holder,omitempty"`
	Direct             string `yaml:"direct,omitempty" json:"direct,omitempty"`
	Indirect           string `yaml:"indirect,omitempty" json:"indirect,omitempty"`
	Total              string `yaml:"total,omitempty" json:"total,omitempty"`
	Verification       string `yaml:"verification,omitempty" json:"verification,omitempty"`
	Paths              string `yaml:"paths,omitempty" json:"paths,omitempty"`
	VerifiedMatch      string `yaml:"verified_match,omitempty" json:"verifiedMatch,omitempty"`
	VerifiedOnly       string `yaml:"verified_only,omitempty" json:"verifiedOnly,omitempty"`
	AboveThreshold     string `yaml:"above_threshold,omitempty" json:"aboveThreshold,omitempty"`
	BelowThreshold     string `yaml:"below_threshold,omitempty" json:"belowThreshold,omitempty"`
	NoPath             string `yaml:"no_path,omitempty" json:"noPath,omitempty"`
	SourceShockSummary string `yaml:"source_shock_summary,omitempty" json:"sourceShockSummary,omitempty"`
	StageBaseline      string `yaml:"stage_baseline,omitempty" json:"stageBaseline,omitempty"`
	StageShocked       string `yaml:"stage_shocked,omitempty" json:"stageShocked,omitempty"`
	StageRemediated    string `yaml:"stage_remediated,omitempty" json:"stageRemediated,omitempty"`
	CycleBanner        string `yaml:"cycle_banner,omitempty" json:"cycleBanner,omitempty"`
	IdleBanner         string `yaml:"idle_banner,omitempty" json:"idleBanner,omitempty"`
	PropertyShock      string `yaml:"property_shock,omitempty" json:"propertyShock,omitempty"`
	PropertyLabel      string `yaml:"property_label,omitempty" json:"propertyLabel,omitempty"`
	DeltaLabel         string `yaml:"delta_label,omitempty" json:"deltaLabel,omitempty"`
	SourceLabel        string `yaml:"source_label,omitempty" json:"sourceLabel,omitempty"`
	SetSourceLabel     string `yaml:"set_source_label,omitempty" json:"setSourceLabel,omitempty"`
	HopsLabel          string `yaml:"hops_label,omitempty" json:"hopsLabel,omitempty"`
	FacilityLabel      string `yaml:"facility_label,omitempty" json:"facilityLabel,omitempty"`
	CollateralLabel    string `yaml:"collateral_label,omitempty" json:"collateralLabel,omitempty"`
	RatioLabel         string `yaml:"ratio_label,omitempty" json:"ratioLabel,omitempty"`
	NoFacilityLabel    string `yaml:"no_facility_label,omitempty" json:"noFacilityLabel,omitempty"`
}
