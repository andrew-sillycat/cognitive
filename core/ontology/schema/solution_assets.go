package schema

import (
	"encoding/json"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefinitionEnvelope is the common lifecycle and provenance shell for
// design-time solution assets. Domain-specific payloads stay in their own
// types; this envelope is not a generic "capability" abstraction.
type DefinitionEnvelope struct {
	ID          string         `yaml:"id" json:"id"`
	Name        string         `yaml:"name,omitempty" json:"name,omitempty"`
	Version     string         `yaml:"version,omitempty" json:"version,omitempty"`
	Status      string         `yaml:"status,omitempty" json:"status,omitempty"`
	Scope       []string       `yaml:"scope,omitempty" json:"scope,omitempty"`
	Owner       string         `yaml:"owner,omitempty" json:"owner,omitempty"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
	SourceRefs  []string       `yaml:"source_refs,omitempty" json:"source_refs,omitempty"`
	DependsOn   []string       `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	Extensions  map[string]any `yaml:"extensions,omitempty" json:"extensions,omitempty"`
}

// AnalysisSpec defines an analytical question, its semantic inputs and its
// output contract. It describes what an analysis means, not how a workflow
// executes its steps.
type AnalysisSpec struct {
	DefinitionEnvelope    `yaml:",inline" json:",inline"`
	AnalysisKind          string                      `yaml:"analysis_kind,omitempty" json:"analysis_kind,omitempty"`
	Kind                  string                      `yaml:"kind,omitempty" json:"kind,omitempty"` // legacy alias
	SubjectScope          []string                    `yaml:"subject_scope,omitempty" json:"subject_scope,omitempty"`
	Objective             string                      `yaml:"objective,omitempty" json:"objective,omitempty"`
	Questions             []string                    `yaml:"questions,omitempty" json:"questions,omitempty"`
	MetricRefs            []string                    `yaml:"metric_refs,omitempty" json:"metric_refs,omitempty"`
	MethodRefs            []string                    `yaml:"method_refs,omitempty" json:"method_refs,omitempty"`
	FunctionRefs          []string                    `yaml:"function_refs,omitempty" json:"function_refs,omitempty"`
	LogicRefs             []string                    `yaml:"logic_refs,omitempty" json:"logic_refs,omitempty"`
	EvidenceRequired      []string                    `yaml:"evidence_required,omitempty" json:"evidence_required,omitempty"`
	Triggers              []string                    `yaml:"triggers,omitempty" json:"triggers,omitempty"`
	EvidenceRequirements  []string                    `yaml:"evidence_requirements,omitempty" json:"evidence_requirements,omitempty"`
	TriggerConditions     []string                    `yaml:"trigger_conditions,omitempty" json:"trigger_conditions,omitempty"`
	OutputContract        AnalysisOutputContract      `yaml:"output_contract,omitempty" json:"output_contract,omitempty"`
	SectionRefs           []string                    `yaml:"section_refs,omitempty" json:"section_refs,omitempty"`
	DynamicExpansion      []string                    `yaml:"dynamic_expansion,omitempty" json:"dynamic_expansion,omitempty"`
	DynamicExpansionRules []string                    `yaml:"dynamic_expansion_rules,omitempty" json:"dynamic_expansion_rules,omitempty"`
	EvaluationContract    *AnalysisEvaluationContract `yaml:"evaluation_contract,omitempty" json:"evaluation_contract,omitempty"`
}

type AnalysisEvaluationContract struct {
	RequiredChecks []string `yaml:"required_checks,omitempty" json:"required_checks,omitempty"`
	PassCriteria   []string `yaml:"pass_criteria,omitempty" json:"pass_criteria,omitempty"`
	UnknownPolicy  string   `yaml:"unknown_policy,omitempty" json:"unknown_policy,omitempty"`
}

// FunctionSpec defines a side-effect-free calculation or query contract.
type FunctionSpec struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	Mode               string              `yaml:"mode,omitempty" json:"mode,omitempty"`
	OntologyVersion    string              `yaml:"ontology_version,omitempty" json:"ontology_version,omitempty"`
	AllowedReads       []FunctionReadScope `yaml:"allowed_reads,omitempty" json:"allowed_reads,omitempty"`
	Inputs             []FunctionPort      `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	Outputs            []FunctionPort      `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	ImplementationRef  string              `yaml:"implementation_ref,omitempty" json:"implementation_ref,omitempty"`
	Deterministic      bool                `yaml:"deterministic,omitempty" json:"deterministic,omitempty"`
	Reads              []string            `yaml:"reads,omitempty" json:"reads,omitempty"`
	ErrorContract      string              `yaml:"error_contract,omitempty" json:"error_contract,omitempty"`
}

// FunctionReadScope declares a read ceiling; it never grants data access.
type FunctionReadScope struct {
	ObjectType string   `yaml:"object_type" json:"object_type"`
	Properties []string `yaml:"properties,omitempty" json:"properties,omitempty"`
	Links      []string `yaml:"links,omitempty" json:"links,omitempty"`
}

type FunctionPort struct {
	Kind             string         `yaml:"kind,omitempty" json:"kind,omitempty"`
	ObjectTypeRef    string         `yaml:"object_type_ref,omitempty" json:"object_type_ref,omitempty"`
	TermRef          string         `yaml:"term_ref,omitempty" json:"term_ref,omitempty"`
	Validation       *ValidationDef `yaml:"validation,omitempty" json:"validation,omitempty"`
	ValueTypeRef     string         `yaml:"value_type_ref,omitempty" json:"value_type_ref,omitempty"`         // Retired(A+): 仅作历史迁移与退役字段报错检测
	ValueTypeVersion string         `yaml:"value_type_version,omitempty" json:"value_type_version,omitempty"` // Retired(A+): 仅作历史迁移与退役字段报错检测
	retiredVTKey     bool           `yaml:"-" json:"-"`
	Name             string         `yaml:"name" json:"name"`
	Type             string         `yaml:"type" json:"type"`
	Required         bool           `yaml:"required,omitempty" json:"required,omitempty"`
}

// HasRetiredValueType 判断函数端口是否携带已下线的 value_type_ref / value_type_version。
func (p FunctionPort) HasRetiredValueType() bool {
	return p.retiredVTKey || strings.TrimSpace(p.ValueTypeRef) != "" || strings.TrimSpace(p.ValueTypeVersion) != ""
}

func (p *FunctionPort) UnmarshalYAML(node *yaml.Node) error {
	type rawFunctionPort FunctionPort
	var raw rawFunctionPort
	if err := node.Decode(&raw); err != nil {
		return err
	}
	*p = FunctionPort(raw)
	p.retiredVTKey = yamlNodeHasRetiredValueTypeKey(node)
	return nil
}

func (p *FunctionPort) UnmarshalJSON(data []byte) error {
	type rawFunctionPort FunctionPort
	var raw rawFunctionPort
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = FunctionPort(raw)
	p.retiredVTKey = jsonBytesHasRetiredValueTypeKey(data)
	return nil
}

// EvidenceTypeSpec defines the acceptable evidence contract. Evidence itself
// remains an instance/reference and is never embedded into a definition.
type EvidenceTypeSpec struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	SourceKind         string `yaml:"source_kind,omitempty" json:"source_kind,omitempty"`
	LocatorSchema      string `yaml:"locator_schema,omitempty" json:"locator_schema,omitempty"`
	AuthorityLevel     string `yaml:"authority_level,omitempty" json:"authority_level,omitempty"`
	Freshness          string `yaml:"freshness,omitempty" json:"freshness,omitempty"`
	Sensitivity        string `yaml:"sensitivity,omitempty" json:"sensitivity,omitempty"`
	Retention          string `yaml:"retention,omitempty" json:"retention,omitempty"`
}

type AnalysisOutputContract struct {
	RequiredOutputs      []string `yaml:"required_outputs,omitempty" json:"required_outputs,omitempty"`
	EvidenceRequired     bool     `yaml:"evidence_required,omitempty" json:"evidence_required,omitempty"`
	AllowDynamicSections bool     `yaml:"allow_dynamic_sections,omitempty" json:"allow_dynamic_sections,omitempty"`
	UnknownPolicy        string   `yaml:"unknown_policy,omitempty" json:"unknown_policy,omitempty"`
}

// MetricSpec is a reusable metric definition. Runtime values belong to a
// separate observation/fact model.
type MetricSpec struct {
	DefinitionEnvelope   `yaml:",inline" json:",inline"`
	MetricKind           string   `yaml:"metric_kind,omitempty" json:"metric_kind,omitempty"`
	Kind                 string   `yaml:"kind,omitempty" json:"kind,omitempty"` // legacy alias
	Formula              string   `yaml:"formula,omitempty" json:"formula,omitempty"`
	Unit                 string   `yaml:"unit,omitempty" json:"unit,omitempty"`
	Grain                string   `yaml:"grain,omitempty" json:"grain,omitempty"`
	Dimensions           []string `yaml:"dimensions,omitempty" json:"dimensions,omitempty"`
	TimeSemantics        string   `yaml:"time_semantics,omitempty" json:"time_semantics,omitempty"`
	Aggregation          string   `yaml:"aggregation,omitempty" json:"aggregation,omitempty"`
	SourceBindings       []string `yaml:"source_bindings,omitempty" json:"source_bindings,omitempty"`
	QualityRules         []string `yaml:"quality_rules,omitempty" json:"quality_rules,omitempty"`
	EvidenceRequirements []string `yaml:"evidence_requirements,omitempty" json:"evidence_requirements,omitempty"`
}

// AnalysisMethodSpec defines a reusable analytical method. Presentation
// methods and deterministic/model judgement rules should be separate assets.
type AnalysisMethodSpec struct {
	DefinitionEnvelope   `yaml:",inline" json:",inline"`
	MethodKind           string   `yaml:"method_kind,omitempty" json:"method_kind,omitempty"`
	Kind                 string   `yaml:"kind,omitempty" json:"kind,omitempty"` // legacy alias
	Inputs               []string `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	Parameters           []string `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	FunctionRef          string   `yaml:"function_ref,omitempty" json:"function_ref,omitempty"`
	LogicRef             string   `yaml:"logic_ref,omitempty" json:"logic_ref,omitempty"`
	Outputs              []string `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	Limitations          []string `yaml:"limitations,omitempty" json:"limitations,omitempty"`
	EvidenceRequirements []string `yaml:"evidence_requirements,omitempty" json:"evidence_requirements,omitempty"`
}

// ReportSectionSpec defines a reusable report section. It is a presentation
// and output contract, not an analysis execution instance.
type ReportSectionSpec struct {
	DefinitionEnvelope   `yaml:",inline" json:",inline"`
	Module               string   `yaml:"module,omitempty" json:"module,omitempty"`
	Mode                 string   `yaml:"mode,omitempty" json:"mode,omitempty"`
	AnalysisRefs         []string `yaml:"analysis_refs,omitempty" json:"analysis_refs,omitempty"`
	MetricRefs           []string `yaml:"metric_refs,omitempty" json:"metric_refs,omitempty"`
	MethodRefs           []string `yaml:"method_refs,omitempty" json:"method_refs,omitempty"`
	OutputRefs           []string `yaml:"output_refs,omitempty" json:"output_refs,omitempty"`
	ExpansionTriggers    []string `yaml:"expansion_triggers,omitempty" json:"expansion_triggers,omitempty"`
	EvidenceRequirements []string `yaml:"evidence_requirements,omitempty" json:"evidence_requirements,omitempty"`
	LayoutRef            string   `yaml:"layout_ref,omitempty" json:"layout_ref,omitempty"`
}

// ReportTemplateSpec defines document-level composition and rendering. It
// owns section order and layout, while ReportSectionSpec owns section meaning.
type ReportTemplateSpec struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	SectionOrder       []string `yaml:"section_order,omitempty" json:"section_order,omitempty"`
	LayoutRef          string   `yaml:"layout_ref,omitempty" json:"layout_ref,omitempty"`
	PageBudget         string   `yaml:"page_budget,omitempty" json:"page_budget,omitempty"`
	StyleRef           string   `yaml:"style_ref,omitempty" json:"style_ref,omitempty"`
	RenderingRules     []string `yaml:"rendering_rules,omitempty" json:"rendering_rules,omitempty"`
}

// WorkflowDefinition is an optional delivery/runtime contract. It must have
// a real consumer (Harness or workflow runner) before being included in a
// model pack; it is not a semantic-kernel primitive.
type WorkflowDefinition struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	Trigger            string           `yaml:"trigger,omitempty" json:"trigger,omitempty"`
	Steps              []WorkflowStep   `yaml:"steps" json:"steps"`
	InputOutputMapping []DataMapping    `yaml:"input_output_mapping,omitempty" json:"input_output_mapping,omitempty"`
	Branches           []WorkflowBranch `yaml:"branches,omitempty" json:"branches,omitempty"`
	FailurePolicy      string           `yaml:"failure_policy,omitempty" json:"failure_policy,omitempty"`
	CompensationPolicy string           `yaml:"compensation_policy,omitempty" json:"compensation_policy,omitempty"`
	RetryPolicy        string           `yaml:"retry_policy,omitempty" json:"retry_policy,omitempty"`
	HumanGate          string           `yaml:"human_gate,omitempty" json:"human_gate,omitempty"`
	ResourceRefs       []string         `yaml:"resource_refs,omitempty" json:"resource_refs,omitempty"`
}

type DataMapping struct {
	From string `yaml:"from" json:"from"`
	To   string `yaml:"to" json:"to"`
}

type WorkflowBranch struct {
	ID        string   `yaml:"id" json:"id"`
	Condition string   `yaml:"condition" json:"condition"`
	Steps     []string `yaml:"steps,omitempty" json:"steps,omitempty"`
}

type WorkflowStep struct {
	ID        string   `yaml:"id" json:"id"`
	Action    string   `yaml:"action,omitempty" json:"action,omitempty"`
	Function  string   `yaml:"function,omitempty" json:"function,omitempty"`
	Analysis  string   `yaml:"analysis,omitempty" json:"analysis,omitempty"`
	DependsOn []string `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
}

// ResourceBinding describes an external execution resource without storing
// credentials. It is a delivery contract, not a semantic object type.
type ResourceBinding struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	ResourceKind       string `yaml:"resource_kind,omitempty" json:"resource_kind,omitempty"`
	EndpointOrRef      string `yaml:"endpoint_or_ref,omitempty" json:"endpoint_or_ref,omitempty"`
	InputSchema        string `yaml:"input_schema,omitempty" json:"input_schema,omitempty"`
	OutputSchema       string `yaml:"output_schema,omitempty" json:"output_schema,omitempty"`
	PermissionScope    string `yaml:"permission_scope,omitempty" json:"permission_scope,omitempty"`
	Freshness          string `yaml:"freshness,omitempty" json:"freshness,omitempty"`
	Health             string `yaml:"health,omitempty" json:"health,omitempty"`
	SecretRef          string `yaml:"secret_ref,omitempty" json:"secret_ref,omitempty"`
}

type HarnessBinding struct {
	DefinitionEnvelope        `yaml:",inline" json:",inline"`
	HarnessType               string   `yaml:"harness_type,omitempty" json:"harness_type,omitempty"`
	CapabilityProbe           []string `yaml:"capability_probe,omitempty" json:"capability_probe,omitempty"`
	SupportedManifestVersions []string `yaml:"supported_manifest_versions,omitempty" json:"supported_manifest_versions,omitempty"`
	ValidationProtocol        string   `yaml:"validation_protocol,omitempty" json:"validation_protocol,omitempty"`
	SubmissionProtocol        string   `yaml:"submission_protocol,omitempty" json:"submission_protocol,omitempty"`
}

type DeliveryManifest struct {
	DefinitionEnvelope `yaml:",inline" json:",inline"`
	ReleaseRef         string   `yaml:"release_ref,omitempty" json:"release_ref,omitempty"`
	OntologyRevision   string   `yaml:"ontology_revision,omitempty" json:"ontology_revision,omitempty"`
	LogicRevision      string   `yaml:"logic_revision,omitempty" json:"logic_revision,omitempty"`
	JourneyRevision    string   `yaml:"journey_revision,omitempty" json:"journey_revision,omitempty"`
	AnalysisRevision   string   `yaml:"analysis_revision,omitempty" json:"analysis_revision,omitempty"`
	WorkflowRefs       []string `yaml:"workflow_refs,omitempty" json:"workflow_refs,omitempty"`
	ResourceRefs       []string `yaml:"resource_refs,omitempty" json:"resource_refs,omitempty"`
	EvidencePolicy     string   `yaml:"evidence_policy,omitempty" json:"evidence_policy,omitempty"`
	Compatibility      string   `yaml:"compatibility,omitempty" json:"compatibility,omitempty"`
	ContentDigest      string   `yaml:"content_digest,omitempty" json:"content_digest,omitempty"`
}
