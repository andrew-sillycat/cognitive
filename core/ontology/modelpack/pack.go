package modelpack

// PackTypeL0 / L1 / L2 — model_pack_type 合法值
const (
	PackTypeL0Metamodel = "l0_metamodel_pack"
	PackTypeL1Solution  = "l1_solution_package"
	PackTypeL2Tenant    = "l2_tenant_increment"
)

// CognitiveDomainDef 认知域声明 — key 是代码/API 标识（英文），label 是前端展示名（中文）。
type CognitiveDomainDef struct {
	Key   string `yaml:"key" json:"key"`
	Label string `yaml:"label" json:"label"`
}

// Manifest 对应 manifest.yaml — 包的入口契约
type Manifest struct {
	Name                  string               `yaml:"name"`
	Version               string               `yaml:"version"`
	Industry              string               `yaml:"industry"`
	Description           string               `yaml:"description,omitempty"`
	Author                string               `yaml:"author,omitempty"`
	ModelPackType         string               `yaml:"model_pack_type"`
	Status                string               `yaml:"status,omitempty"`
	SourceDocument        string               `yaml:"source_document,omitempty"`
	CreatedAt             string               `yaml:"created_at,omitempty"`
	Requires              RequiresDef          `yaml:"requires,omitempty"`
	CognitiveDomains      []CognitiveDomainDef `yaml:"cognitive_domains,omitempty"`
	Entities              []string             `yaml:"entities,omitempty"`
	GovernanceFile        string               `yaml:"governance_file,omitempty"`
	OperationalFile       string               `yaml:"operational_file,omitempty"`
	StructTypesFile       string               `yaml:"struct_types_file,omitempty"`
	InterfacesFile        string               `yaml:"interfaces_file,omitempty"`
	MaterialsFile         string               `yaml:"materials_file,omitempty"`
	SlotProfilesFile      string               `yaml:"slot_profiles_file,omitempty"`
	RelationsFile         string               `yaml:"relations_file,omitempty"`
	RulesFile             string               `yaml:"rules_file,omitempty"`
	ActionsFile           string               `yaml:"actions_file,omitempty"`
	ProvenanceFile        string               `yaml:"provenance_file,omitempty"`
	CapabilitiesFile      string               `yaml:"capabilities_file,omitempty"`
	OrchestrationsFile    string               `yaml:"orchestrations_file,omitempty"`
	AnalysisSpecsFile     string               `yaml:"analysis_specs_file,omitempty"`
	AnalysisMethodsFile   string               `yaml:"analysis_methods_file,omitempty"`
	ReportSectionsFile    string               `yaml:"report_sections_file,omitempty"`
	ReportTemplatesFile   string               `yaml:"report_templates_file,omitempty"`
	WorkflowsFile         string               `yaml:"workflows_file,omitempty"`
	FunctionsFile         string               `yaml:"functions_file,omitempty"`
	EvidenceTypesFile     string               `yaml:"evidence_types_file,omitempty"`
	JourneysFile          string               `yaml:"journeys_file,omitempty"`
	LogObjectTypesFile    string               `yaml:"log_object_types_file,omitempty"`
	ResourceBindingsFile  string               `yaml:"resource_bindings_file,omitempty"`
	HarnessBindingsFile   string               `yaml:"harness_bindings_file,omitempty"`
	DeliveryManifestsFile string               `yaml:"delivery_manifests_file,omitempty"`
	EvaluationSuitesFile  string               `yaml:"evaluation_suites_file,omitempty"`
	StorageBindingsFile   string               `yaml:"storage_bindings_file,omitempty"`
	BusinessResourcesFile string               `yaml:"business_resources_file,omitempty"`
	SeedData              []string             `yaml:"seed_data,omitempty"`
	ValidationSamples     []string             `yaml:"validation_samples,omitempty"`
	Phase1Acceptance      []string             `yaml:"phase1_acceptance,omitempty"`
	Extra                 map[string]any       `yaml:",inline"`
}

type RequiresDef struct {
	OntologyEngineVersion string `yaml:"ontology_engine_version,omitempty"`
	MetamodelEpoch        string `yaml:"metamodel_epoch,omitempty"`
}

// Pack 模型包元信息（已装包视图，给 list/diff 用）
type Pack struct {
	ID            string
	Name          string
	Version       string
	Domain        string
	ModelPackType string
	ContentHash   string
	Status        string // installed | disabled
	EntityCount   int
	RelationCount int
	RuleCount     int
	ActionCount   int
}

// Discovery 模型包发现接口（保留历史接口签名）
type Discovery interface {
	List() ([]*Pack, error)
	Get(id string) (*Pack, error)
}
