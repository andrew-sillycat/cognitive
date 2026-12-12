package loader

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"dintal.io/ontology/modelpack"
	"dintal.io/ontology/schema"
	"gopkg.in/yaml.v3"
)

// LoadedPack 加载完成的包视图
type LoadedPack struct {
	RootPath    string
	Manifest    *modelpack.Manifest
	Model       *schema.OntologyModel
	ContentHash string
	Files       []string // 参与 hash 的相对路径列表，按字典序
}

// LoadPack 从目录加载多文件 model_pack
func LoadPack(rootPath string) (*LoadedPack, error) {
	manifestPath := filepath.Join(rootPath, "manifest.yaml")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest modelpack.Manifest
	if err := yaml.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if err := validateManifest(&manifest); err != nil {
		return nil, fmt.Errorf("manifest invalid: %w", err)
	}

	model := &schema.OntologyModel{
		Version:          manifest.Version,
		Domain:           slugify(manifest.Industry),
		Description:      manifest.Description,
		CognitiveDomains: manifestToSchemaDomains(manifest.CognitiveDomains),
		EntityTypes:      map[string]schema.EntityTypeDef{},
	}

	// 加载 ontology/entities-*.yaml
	ontologyDir := filepath.Join(rootPath, "ontology")
	entries, err := os.ReadDir(ontologyDir)
	if err != nil {
		return nil, fmt.Errorf("read ontology dir: %w", err)
	}
	declaredNames := map[string]struct{}{}
	for _, name := range manifest.Entities {
		declaredNames[name] = struct{}{}
	}
	loadedNames := map[string]struct{}{}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasPrefix(name, "entities-") || !strings.HasSuffix(name, ".yaml") {
			continue
		}
		bytes, err := os.ReadFile(filepath.Join(ontologyDir, name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		if err := mergeEntitiesFile(bytes, model, manifest.Industry, loadedNames); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}

	// manifest.entities 与实际声明集合必须严格相等
	if err := compareEntitySets(declaredNames, loadedNames); err != nil {
		return nil, err
	}

	// Feature-level storage bindings are versioned separately from source
	// mappings. The manifest points at the resolved catalog embedded in this
	// runtime snapshot.
	if manifest.StorageBindingsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.StorageBindingsFile))
		if err != nil {
			return nil, fmt.Errorf("read storage bindings: %w", err)
		}
		if err := mergeStorageBindingsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.StorageBindingsFile, err)
		}
	}

	if manifest.BusinessResourcesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.BusinessResourcesFile))
		if err != nil {
			return nil, fmt.Errorf("read business resources: %w", err)
		}
		if err := mergeBusinessResourcesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.BusinessResourcesFile, err)
		}
	}

	if manifest.GovernanceFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.GovernanceFile, "governance")
		if err != nil {
			return nil, err
		}
		if err := mergeGovernanceFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.GovernanceFile, err)
		}
	}

	if manifest.OperationalFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.OperationalFile, "operational")
		if err != nil {
			return nil, err
		}
		if err := mergeOperationalFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.OperationalFile, err)
		}
	}

	if manifest.StructTypesFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.StructTypesFile, "struct types")
		if err != nil {
			return nil, err
		}
		if err := mergeStructTypesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.StructTypesFile, err)
		}
	}

	if manifest.InterfacesFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.InterfacesFile, "interfaces")
		if err != nil {
			return nil, err
		}
		if err := mergeInterfacesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.InterfacesFile, err)
		}
	}

	if manifest.MaterialsFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.MaterialsFile, "materials")
		if err != nil {
			return nil, err
		}
		if err := mergeMaterialsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.MaterialsFile, err)
		}
	}

	if manifest.SlotProfilesFile != "" {
		bytes, err := readPackSubfile(rootPath, manifest.SlotProfilesFile, "slot profiles")
		if err != nil {
			return nil, err
		}
		if err := mergeSlotProfilesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.SlotProfilesFile, err)
		}
	}

	// 加载 relations
	if manifest.RelationsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.RelationsFile))
		if err != nil {
			return nil, fmt.Errorf("read relations: %w", err)
		}
		if err := mergeRelationsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.RelationsFile, err)
		}
	}

	// 加载 logic(事理,manifest 字段仍叫 RulesFile)
	if manifest.RulesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.RulesFile))
		if err != nil {
			return nil, fmt.Errorf("read logic: %w", err)
		}
		if err := mergeLogicFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.RulesFile, err)
		}
	}

	// 加载 actions
	if manifest.ActionsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.ActionsFile))
		if err != nil {
			return nil, fmt.Errorf("read actions: %w", err)
		}
		if err := mergeActionsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.ActionsFile, err)
		}
	}

	// 加载 provenance（知识追溯台账）
	if manifest.ProvenanceFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.ProvenanceFile))
		if err != nil {
			return nil, fmt.Errorf("read provenance: %w", err)
		}
		if err := mergeProvenanceFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.ProvenanceFile, err)
		}
	}

	// 加载 capabilities（业务能力，含 rule_set）
	if manifest.CapabilitiesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.CapabilitiesFile))
		if err != nil {
			return nil, fmt.Errorf("read capabilities: %w", err)
		}
		if err := mergeCapabilitiesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.CapabilitiesFile, err)
		}
	}

	// 加载 orchestrations（能力编排 — 线性管道串接 action block）
	if manifest.OrchestrationsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.OrchestrationsFile))
		if err != nil {
			return nil, fmt.Errorf("read orchestrations: %w", err)
		}
		if err := mergeOrchestrationsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.OrchestrationsFile, err)
		}
	}

	// 加载最终模型的分析资产与外部 Workflow 契约。旧 capabilities/orchestrations
	// 字段继续兼容读取，但新包应优先使用这些独立类型。
	if manifest.AnalysisSpecsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.AnalysisSpecsFile))
		if err != nil {
			return nil, fmt.Errorf("read analysis specs: %w", err)
		}
		if err := mergeAnalysisSpecsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.AnalysisSpecsFile, err)
		}
	}
	if manifest.MetricsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.MetricsFile))
		if err != nil {
			return nil, fmt.Errorf("read metrics: %w", err)
		}
		if err := mergeMetricsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.MetricsFile, err)
		}
	}
	if manifest.AnalysisMethodsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.AnalysisMethodsFile))
		if err != nil {
			return nil, fmt.Errorf("read analysis methods: %w", err)
		}
		if err := mergeAnalysisMethodsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.AnalysisMethodsFile, err)
		}
	}
	if manifest.ReportSectionsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.ReportSectionsFile))
		if err != nil {
			return nil, fmt.Errorf("read report sections: %w", err)
		}
		if err := mergeReportSectionsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.ReportSectionsFile, err)
		}
	}
	if manifest.ReportTemplatesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.ReportTemplatesFile))
		if err != nil {
			return nil, fmt.Errorf("read report templates: %w", err)
		}
		if err := mergeReportTemplatesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.ReportTemplatesFile, err)
		}
	}
	if manifest.WorkflowsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.WorkflowsFile))
		if err != nil {
			return nil, fmt.Errorf("read workflows: %w", err)
		}
		if err := mergeWorkflowsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.WorkflowsFile, err)
		}
	}
	if manifest.FunctionsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.FunctionsFile))
		if err != nil {
			return nil, fmt.Errorf("read functions: %w", err)
		}
		if err := mergeFunctionsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.FunctionsFile, err)
		}
	}
	if manifest.EvidenceTypesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.EvidenceTypesFile))
		if err != nil {
			return nil, fmt.Errorf("read evidence types: %w", err)
		}
		if err := mergeEvidenceTypesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.EvidenceTypesFile, err)
		}
	}
	if manifest.JourneysFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.JourneysFile))
		if err != nil {
			return nil, fmt.Errorf("read journeys: %w", err)
		}
		if err := mergeJourneysFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.JourneysFile, err)
		}
	}
	if manifest.ResourceBindingsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.ResourceBindingsFile))
		if err != nil {
			return nil, fmt.Errorf("read resource bindings: %w", err)
		}
		if err := mergeResourceBindingsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.ResourceBindingsFile, err)
		}
	}
	if manifest.HarnessBindingsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.HarnessBindingsFile))
		if err != nil {
			return nil, fmt.Errorf("read harness bindings: %w", err)
		}
		if err := mergeHarnessBindingsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.HarnessBindingsFile, err)
		}
	}
	if manifest.DeliveryManifestsFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.DeliveryManifestsFile))
		if err != nil {
			return nil, fmt.Errorf("read delivery manifests: %w", err)
		}
		if err := mergeDeliveryManifestsFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.DeliveryManifestsFile, err)
		}
	}
	if manifest.EvaluationSuitesFile != "" {
		bytes, err := os.ReadFile(filepath.Join(rootPath, manifest.EvaluationSuitesFile))
		if err != nil {
			return nil, fmt.Errorf("read evaluation suites: %w", err)
		}
		if err := mergeEvaluationSuitesFile(bytes, model); err != nil {
			return nil, fmt.Errorf("%s: %w", manifest.EvaluationSuitesFile, err)
		}
	}
	normalizeSolutionAssets(model)
	normalizeCalculationFunctions(model)

	// 编排引用的 block 必须是已声明的 action（闭合校验）
	if err := checkOrchestrationBlocks(model); err != nil {
		return nil, err
	}
	if err := checkSolutionAssetRefs(model); err != nil {
		return nil, err
	}

	// 跨引用闭合校验
	if err := checkCrossRefs(model); err != nil {
		return nil, err
	}

	// 业务状态治理校验
	if err := checkBusinessStates(model); err != nil {
		return nil, err
	}

	// 关系属性治理校验
	if err := checkRelationProperties(model); err != nil {
		return nil, err
	}

	// cognitive_domain 必须在 manifest 声明的列表内
	if err := checkCognitiveDomains(model, manifest.CognitiveDomains); err != nil {
		return nil, err
	}

	// 统一归一化与静态完整性/高风险核验门禁（与 LoadYAML / Kernel.Apply 同源，存在 Error 一律拒绝加载）
	normalizeGovernanceAndOperational(model)
	if err := enforceModelCheck(model); err != nil {
		return nil, err
	}

	// 内容寻址哈希
	hash, files, err := computeContentHash(rootPath)
	if err != nil {
		return nil, fmt.Errorf("hash: %w", err)
	}

	return &LoadedPack{
		RootPath:    rootPath,
		Manifest:    &manifest,
		Model:       model,
		ContentHash: hash,
		Files:       files,
	}, nil
}

func validateManifest(m *modelpack.Manifest) error {
	if m.Name == "" {
		return fmt.Errorf("name is required")
	}
	if m.Version == "" {
		return fmt.Errorf("version is required")
	}
	if m.ModelPackType == "" {
		return fmt.Errorf("model_pack_type is required")
	}
	switch m.ModelPackType {
	case modelpack.PackTypeL0Metamodel,
		modelpack.PackTypeL1Solution,
		modelpack.PackTypeL2Tenant:
	default:
		return fmt.Errorf("model_pack_type %q must be one of l0_metamodel_pack/l1_solution_package/l2_tenant_increment", m.ModelPackType)
	}
	for _, cd := range m.CognitiveDomains {
		if cd.Key == "" {
			return fmt.Errorf("cognitive_domains entry: key is required")
		}
		if cd.Label == "" {
			return fmt.Errorf("cognitive_domains entry %q: label is required", cd.Key)
		}
	}
	if len(m.Entities) == 0 {
		return fmt.Errorf("entities list is required")
	}
	return nil
}

// === entities-*.yaml ===

type entitiesFile struct {
	Entities map[string]rawEntity `yaml:"entities"`
}

func mergeStorageBindingsFile(b []byte, model *schema.OntologyModel) error {
	catalog, err := ParseStorageBindingCatalog(b)
	if err != nil {
		return err
	}
	model.StorageBindings = append(model.StorageBindings, catalog.Bindings...)
	return nil
}

type businessResourcesFile struct {
	BusinessResources []schema.BusinessResourceDef `yaml:"business_resources"`
}

func mergeBusinessResourcesFile(b []byte, model *schema.OntologyModel) error {
	var file businessResourcesFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	model.BusinessResources = append(model.BusinessResources, file.BusinessResources...)
	return nil
}

func readPackSubfile(rootPath, relPath, label string) ([]byte, error) {
	if !filepath.IsLocal(relPath) {
		return nil, fmt.Errorf("read %s: path %q must be relative and stay inside pack root", label, relPath)
	}
	data, err := os.ReadFile(filepath.Join(rootPath, relPath))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", label, err)
	}
	return data, nil
}

type governanceFile struct {
	Governance *schema.GovernanceDef `yaml:"governance"`
}

func mergeGovernanceFile(b []byte, model *schema.OntologyModel) error {
	if model.Governance != nil {
		return fmt.Errorf("governance declared multiple times")
	}
	var file governanceFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	if file.Governance == nil {
		return fmt.Errorf("governance block is empty")
	}
	g := *file.Governance
	model.Governance = &g
	return nil
}

type operationalFile struct {
	Operational *schema.OperationalSpecDef `yaml:"operational"`
}

func mergeOperationalFile(b []byte, model *schema.OntologyModel) error {
	if model.Operational != nil {
		return fmt.Errorf("operational declared multiple times")
	}
	var file operationalFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	if file.Operational == nil {
		return fmt.Errorf("operational block is empty")
	}
	op := *file.Operational
	model.Operational = &op
	return nil
}

type structTypesFile struct {
	StructTypes map[string]schema.StructTypeDef `yaml:"struct_types"`
}

func mergeStructTypesFile(b []byte, model *schema.OntologyModel) error {
	var file structTypesFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	if model.StructTypes == nil && len(file.StructTypes) > 0 {
		model.StructTypes = make(map[string]schema.StructTypeDef, len(file.StructTypes))
	}
	for name, def := range file.StructTypes {
		if _, dup := model.StructTypes[name]; dup {
			return fmt.Errorf("struct_type %q declared multiple times", name)
		}
		model.StructTypes[name] = def
	}
	return nil
}

type interfacesFile struct {
	Interfaces []schema.InterfaceDef `yaml:"interfaces"`
}

func mergeInterfacesFile(b []byte, model *schema.OntologyModel) error {
	var file interfacesFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	existing := make(map[string]struct{}, len(model.Interfaces)+len(file.Interfaces))
	for _, iface := range model.Interfaces {
		if iface.Name != "" {
			existing[iface.Name] = struct{}{}
		}
	}
	for _, iface := range file.Interfaces {
		if strings.TrimSpace(iface.Name) == "" {
			return fmt.Errorf("interface missing name")
		}
		if _, dup := existing[iface.Name]; dup {
			return fmt.Errorf("interface %q declared multiple times", iface.Name)
		}
		existing[iface.Name] = struct{}{}
		model.Interfaces = append(model.Interfaces, iface)
	}
	return nil
}

type materialsFile struct {
	MaterialCatalog []schema.MaterialSpecDef `yaml:"material_catalog"`
}

func mergeMaterialsFile(b []byte, model *schema.OntologyModel) error {
	var file materialsFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	model.MaterialCatalog = append(model.MaterialCatalog, file.MaterialCatalog...)
	return nil
}

type slotProfilesFile struct {
	SlotProfiles []schema.SlotProfileDef `yaml:"slot_profiles"`
}

func mergeSlotProfilesFile(b []byte, model *schema.OntologyModel) error {
	var file slotProfilesFile
	if err := yaml.Unmarshal(b, &file); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	model.SlotProfiles = append(model.SlotProfiles, file.SlotProfiles...)
	return nil
}

type rawEntity struct {
	Alias            string                    `yaml:"alias"`
	CognitiveDomain  string                    `yaml:"cognitive_domain"`
	NLDefinition     string                    `yaml:"natural_language_definition"`
	Description      string                    `yaml:"description"`
	Identity         rawIdentity               `yaml:"identity"`
	LifecycleState   string                    `yaml:"lifecycle_state,omitempty"` // 类型成熟度: experimental/active/deprecated（缺省 experimental）
	Lifecycle        any                       `yaml:"lifecycle,omitempty"`       // 兼容旧 lifecycle: 块（保留解析，不再消费）
	States           rawStates                 `yaml:"states,omitempty"`          // 实例级 business_state 枚举声明
	Invariants       []any                     `yaml:"invariants,omitempty"`
	Properties       map[string]rawProp        `yaml:"properties"`
	Features         map[string]rawProp        `yaml:"features,omitempty"`
	PropertyGroups   []schema.PropertyGroupDef `yaml:"property_groups,omitempty"`
	BoundMappings    []rawBoundSource          `yaml:"bound_mappings,omitempty"`
	BoundSources     []rawBoundSource          `yaml:"bound_sources,omitempty"` // 向后兼容旧 YAML，优先 bound_mappings
	Relations        []any                     `yaml:"relations,omitempty"`
	Storage          map[string]string         `yaml:"storage,omitempty"`
	ConflictStrategy string                    `yaml:"conflict_strategy,omitempty"`
	ObjectViews      []schema.ObjectViewDef    `yaml:"object_views,omitempty"`
	Projections      []schema.ProjectionDef    `yaml:"projections,omitempty"`
}

type rawStates struct {
	Values  []string `yaml:"values"`
	Default string   `yaml:"default"`
}

type rawIdentity struct {
	Fields        []string `yaml:"fields"`
	MatchStrategy string   `yaml:"match_strategy,omitempty"`
}

type rawProp struct {
	Type         string                 `yaml:"type"`
	StructRef    string                 `yaml:"struct_ref,omitempty"`
	TruthPolicy  *schema.TruthPolicyDef `yaml:"truth_policy,omitempty"`
	Supply       rawSupply              `yaml:"supply,omitempty"`
	Carrier      string                 `yaml:"carrier,omitempty"`
	Shape        string                 `yaml:"shape,omitempty"`
	Storage      string                 `yaml:"storage,omitempty"`
	Validation   *rawValidation         `yaml:"validation,omitempty"`
	Display      *rawDisplay            `yaml:"display,omitempty"`
	Values       []string               `yaml:"values,omitempty"`
	Description  string                 `yaml:"description,omitempty"`
	SemanticRole string                 `yaml:"semantic_role,omitempty"`
	Searchable   bool                   `yaml:"searchable,omitempty"`
	Vectorized   bool                   `yaml:"vectorized,omitempty"`
	VectorIndex  string                 `yaml:"vector_index,omitempty"`
	Modality     string                 `yaml:"modality,omitempty"`
	Cardinality  string                 `yaml:"cardinality,omitempty"`
	Temporality  schema.TemporalityDef  `yaml:"temporality,omitempty"`
	BindingRef   string                 `yaml:"binding_ref,omitempty"`
	Projections  []schema.ProjectionDef `yaml:"projections,omitempty"`
}

type rawSupply struct {
	Kind       string            `yaml:"kind,omitempty"`
	Descriptor map[string]string `yaml:"descriptor,omitempty"`
}

type rawBoundSource struct {
	Key         string                          `yaml:"key"`
	BindsEntity string                          `yaml:"binds_entity"`
	Descriptor  map[string]string               `yaml:"descriptor,omitempty"`
	FieldMap    map[string]string               `yaml:"field_map,omitempty"`
	FieldProofs map[string]schema.FieldProofDef `yaml:"field_proofs,omitempty"`
	IdentityMap map[string]string               `yaml:"identity_map,omitempty"`
}

type rawValidation struct {
	Required bool     `yaml:"required,omitempty"`
	Min      *float64 `yaml:"min,omitempty"`
	Max      *float64 `yaml:"max,omitempty"`
	Pattern  string   `yaml:"pattern,omitempty"`
	Enum     []string `yaml:"enum,omitempty"`
}

type rawDisplay struct {
	Label string `yaml:"label,omitempty"`
	Unit  string `yaml:"unit,omitempty"`
}

func mergeEntitiesFile(b []byte, model *schema.OntologyModel, industry string, loaded map[string]struct{}) error {
	var f entitiesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for name, raw := range f.Entities {
		if _, dup := model.EntityTypes[name]; dup {
			return fmt.Errorf("entity %q declared in multiple files", name)
		}
		declaredFeatures := make(map[string]rawProp, len(raw.Properties)+len(raw.Features))
		for pname, rp := range raw.Properties {
			declaredFeatures[pname] = rp
		}
		for pname, feature := range raw.Features {
			if _, duplicate := declaredFeatures[pname]; duplicate {
				return fmt.Errorf("entity %q feature %q declared in both features and properties", name, pname)
			}
			declaredFeatures[pname] = feature
		}
		idSet := make(map[string]struct{}, len(raw.Identity.Fields))
		for _, idf := range raw.Identity.Fields {
			idSet[idf] = struct{}{}
		}
		props := map[string]schema.PropertyDef{}
		for pname, rp := range declaredFeatures {
			card := rp.Cardinality
			if _, isID := idSet[pname]; isID && card == "" {
				card = schema.CardinalityOne
			}
			pd := schema.PropertyDef{
				Type:         rp.Type,
				StructRef:    rp.StructRef,
				Required:     rp.Validation != nil && rp.Validation.Required,
				Description:  rp.Description,
				DisplayLabel: displayLabel(rp.Display),
				Supply:       schema.SupplyDef{Kind: rp.Supply.Kind, Descriptor: rp.Supply.Descriptor},
				TruthPolicy:  rp.TruthPolicy,
				Carrier:      rp.Carrier,
				Shape:        rp.Shape,
				SemanticRole: rp.SemanticRole,
				Searchable:   rp.Searchable,
				Vectorized:   rp.Vectorized,
				VectorIndex:  rp.VectorIndex,
				Validation:   convertValidation(rp.Validation),
				Modality:     rp.Modality,
				Cardinality:  card,
				Temporality:  rp.Temporality,
				BindingRef:   rp.BindingRef,
				Projections:  rp.Projections,
			}
			pd.NormalizeSemanticRole()
			pd.NormalizeFederatedFeature()
			props[pname] = pd
		}
		boundRaw := raw.BoundMappings
		if len(boundRaw) == 0 && len(raw.BoundSources) > 0 {
			boundRaw = raw.BoundSources
		}
		bound := make([]schema.SourceMappingDef, 0, len(boundRaw))
		for _, bs := range boundRaw {
			binds := bs.BindsEntity
			if binds == "" {
				binds = name // 默认绑定到声明它的实体
			}
			bound = append(bound, schema.SourceMappingDef{
				Key:         bs.Key,
				BindsEntity: binds,
				Descriptor:  bs.Descriptor,
				FieldMap:    bs.FieldMap,
				FieldProofs: bs.FieldProofs,
				IdentityMap: bs.IdentityMap,
			})
		}
		et := schema.EntityTypeDef{
			Alias:            raw.Alias,
			NLDefinition:     raw.NLDefinition,
			Description:      raw.Description,
			IdentityFields:   raw.Identity.Fields,
			Properties:       props,
			PropertyGroups:   raw.PropertyGroups,
			BoundMappings:    bound,
			Storage:          schema.StorageDef{Primary: raw.Storage["primary"], Attachments: raw.Storage["attachments"]},
			ConflictStrategy: raw.ConflictStrategy,
			ObjectViews:      raw.ObjectViews,
			Projections:      raw.Projections,
			CognitiveDomain:  raw.CognitiveDomain,
			LifecycleState:   raw.LifecycleState,
			States:           schema.EntityStatesDef{Values: raw.States.Values, Default: raw.States.Default},
		}
		et.NormalizeLifecycleState()
		if et.Storage.Primary == "" {
			et.Storage.Primary = "registry"
		}
		if len(et.IdentityFields) == 0 {
			return fmt.Errorf("entity %q: identity.fields is required", name)
		}
		for _, f := range et.IdentityFields {
			if _, ok := et.Properties[f]; !ok {
				return fmt.Errorf("entity %q: identity field %q not declared in properties", name, f)
			}
		}
		model.EntityTypes[name] = et
		loaded[name] = struct{}{}
	}
	return nil
}

func displayLabel(d *rawDisplay) string {
	if d == nil {
		return ""
	}
	return d.Label
}

func convertValidation(v *rawValidation) *schema.ValidationDef {
	if v == nil {
		return nil
	}
	if v.Min == nil && v.Max == nil && v.Pattern == "" && len(v.Enum) == 0 {
		return nil
	}
	return &schema.ValidationDef{
		Min:     v.Min,
		Max:     v.Max,
		Pattern: v.Pattern,
		Enum:    v.Enum,
	}
}

// === relations.yaml ===

type relationsFile struct {
	Relations map[string]rawRelation `yaml:"relations"`
}

type rawRelation struct {
	Alias         string                       `yaml:"alias"`
	Description   string                       `yaml:"description,omitempty"`
	LinkKind      string                       `yaml:"link_kind,omitempty"`
	SourceEntity  string                       `yaml:"source_entity,omitempty"`
	SourceTypes   []string                     `yaml:"source_types,omitempty"`
	TargetEntity  string                       `yaml:"target_entity,omitempty"`
	TargetTypes   []string                     `yaml:"target_types,omitempty"`
	Cardinality   string                       `yaml:"cardinality"`
	Direction     string                       `yaml:"direction,omitempty"`
	ForwardLabel  string                       `yaml:"forward_label,omitempty"`
	ReverseLabel  string                       `yaml:"reverse_label,omitempty"`
	ForwardAPI    string                       `yaml:"forward_api,omitempty"`
	ReverseAPI    string                       `yaml:"reverse_api,omitempty"`
	Mapping       *schema.RelationMappingDef   `yaml:"mapping,omitempty"`
	Timeline      bool                         `yaml:"timeline,omitempty"`
	IdentityProps []string                     `yaml:"identity_props,omitempty"`
	TruthPolicy   *schema.TruthPolicyDef       `yaml:"truth_policy,omitempty"`
	Properties    []schema.RelationPropDef     `yaml:"properties,omitempty"`
	Discovery     map[string]any               `yaml:"discovery,omitempty"`
	Derivation    schema.RelationDerivationDef `yaml:"derivation,omitempty"`
	AnswerView    *schema.RelationAnswerView   `yaml:"answer_view,omitempty"`
	Projections   []schema.ProjectionDef       `yaml:"projections,omitempty"`
	Sync          map[string]any               `yaml:"sync,omitempty"`
}

func mergeRelationsFile(b []byte, model *schema.OntologyModel) error {
	var f relationsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	names := make([]string, 0, len(f.Relations))
	for typ := range f.Relations {
		names = append(names, typ)
	}
	sort.Strings(names)
	for _, typ := range names {
		r := f.Relations[typ]
		mode, _ := r.Discovery["mode"].(string)
		rule, _ := r.Discovery["rule"].(string)
		var conf float64
		switch v := r.Discovery["confidence_threshold"].(type) {
		case float64:
			conf = v
		case int:
			conf = float64(v)
		}
		if mode == "" && strings.TrimSpace(r.Derivation.Mode) == "" && r.LinkKind != schema.LinkKindDerivedClue {
			mode = "explicit"
		}
		model.Relations = append(model.Relations, schema.RelationDef{
			Type:          typ,
			Alias:         r.Alias,
			Description:   r.Description,
			LinkKind:      r.LinkKind,
			SourceEntity:  r.SourceEntity,
			SourceTypes:   r.SourceTypes,
			TargetEntity:  r.TargetEntity,
			TargetTypes:   r.TargetTypes,
			Cardinality:   r.Cardinality,
			Direction:     r.Direction,
			ForwardLabel:  r.ForwardLabel,
			ReverseLabel:  r.ReverseLabel,
			ForwardAPI:    r.ForwardAPI,
			ReverseAPI:    r.ReverseAPI,
			Mapping:       r.Mapping,
			Timeline:      r.Timeline,
			IdentityProps: r.IdentityProps,
			TruthPolicy:   r.TruthPolicy,
			Properties:    r.Properties,
			Discovery: schema.RelationDiscovery{
				Mode:                mode,
				Rule:                rule,
				ConfidenceThreshold: conf,
			},
			Derivation:  r.Derivation,
			AnswerView:  r.AnswerView,
			Projections: r.Projections,
		})
	}
	return nil
}

// === logic.yaml(事理,文件名仍可叫 rules.yaml) ===

type logicFile struct {
	Logic []schema.LogicDef `yaml:"logic"`
}

func mergeLogicFile(b []byte, model *schema.OntologyModel) error {
	var f logicFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, l := range f.Logic {
		if l.ID == "" {
			return fmt.Errorf("logic missing id")
		}
		if l.AppliesTo == "" {
			return fmt.Errorf("logic %s: applies_to is required", l.ID)
		}
		model.Logic = append(model.Logic, l)
	}
	return nil
}

// === actions.yaml ===

type actionsFile struct {
	Actions []rawAction `yaml:"actions"`
}

type rawAction struct {
	ID           string              `yaml:"id"`
	Name         string              `yaml:"name"`
	Alias        string              `yaml:"alias,omitempty"`
	ActionType   string              `yaml:"action_type,omitempty"`
	OwnerModule  string              `yaml:"owner_module,omitempty"`
	Description  string              `yaml:"description,omitempty"`
	Instruction  string              `yaml:"instruction,omitempty"`
	InputSchema  map[string]any      `yaml:"input_schema,omitempty"`
	OutputSchema map[string]any      `yaml:"output_schema,omitempty"`
	Routing      map[string]any      `yaml:"routing,omitempty"`
	IO           *schema.ActionIODef `yaml:"io,omitempty"`
}

func mergeActionsFile(b []byte, model *schema.OntologyModel) error {
	var f actionsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, a := range f.Actions {
		if a.ID == "" {
			return fmt.Errorf("action missing id")
		}
		if a.IO != nil {
			a.IO.NormalizeEvalKind()
		}
		model.Actions = append(model.Actions, schema.ActionDef{
			ID:          a.ID,
			Name:        a.Name,
			Alias:       a.Alias,
			Description: a.Description,
			Instruction: a.Instruction,
			SkillRef: schema.SkillRefDef{
				SkillID:      a.ID,
				RuntimeOwner: a.OwnerModule,
			},
			IO: a.IO,
		})
	}
	return nil
}

// === provenance.yaml ===

type provenanceFile struct {
	Provenance []schema.ProvenanceEntry `yaml:"provenance"`
}

func mergeProvenanceFile(b []byte, model *schema.OntologyModel) error {
	var f provenanceFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, p := range f.Provenance {
		if p.Ref == "" {
			return fmt.Errorf("provenance entry missing ref")
		}
		model.Provenance = append(model.Provenance, p)
	}
	return nil
}

// === capabilities.yaml ===

type capabilitiesFile struct {
	Capabilities []schema.LegacyScenarioPolicyDef `yaml:"capabilities"`
}

type legacyCapabilitiesOverlayFile struct {
	Capabilities []struct {
		Activation struct {
			Trigger    string `yaml:"trigger"`
			Conditions []struct {
				Condition string `yaml:"condition"`
			} `yaml:"conditions"`
		} `yaml:"activation"`
		Participants struct {
			Entities []struct {
				EntityType string `yaml:"entity_type"`
				Role       string `yaml:"role"`
			} `yaml:"entities"`
		} `yaml:"participants"`
		ContextView struct {
			Fields []string `yaml:"fields"`
		} `yaml:"context_view"`
		ActionContracts []struct {
			ActionID string `yaml:"action_id"`
		} `yaml:"action_contracts"`
	} `yaml:"capabilities"`
}

func mergeCapabilitiesFile(b []byte, model *schema.OntologyModel) error {
	var f capabilitiesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	var overlay legacyCapabilitiesOverlayFile
	_ = yaml.Unmarshal(b, &overlay)

	for idx, c := range f.Capabilities {
		if c.ID == "" {
			return fmt.Errorf("capability missing id")
		}
		if idx < len(overlay.Capabilities) {
			rc := overlay.Capabilities[idx]
			if c.Activation.TriggerEvent == "" && rc.Activation.Trigger != "" {
				c.Activation.TriggerEvent = rc.Activation.Trigger
			}
			for i := range c.Activation.Conditions {
				if c.Activation.Conditions[i].Entity == "" && i < len(rc.Activation.Conditions) {
					condExpr := strings.TrimSpace(rc.Activation.Conditions[i].Condition)
					if dot := strings.IndexByte(condExpr, '.'); dot > 0 {
						c.Activation.Conditions[i].Entity = strings.TrimSpace(condExpr[:dot])
					}
				}
			}
			if c.Participants.Primary == "" && len(rc.Participants.Entities) > 0 {
				c.Participants.Primary = rc.Participants.Entities[0].EntityType
				for _, rel := range rc.Participants.Entities[1:] {
					c.Participants.Related = append(c.Participants.Related, schema.CapParticipant{
						Entity: rel.EntityType,
						Role:   rel.Role,
					})
				}
			}
			if len(c.ContextView.Include) == 0 && len(rc.ContextView.Fields) > 0 {
				c.ContextView.Include = make(map[string][]string)
				for _, fieldRef := range rc.ContextView.Fields {
					if dot := strings.IndexByte(fieldRef, '.'); dot > 0 {
						et := strings.TrimSpace(fieldRef[:dot])
						prop := strings.TrimSpace(fieldRef[dot+1:])
						c.ContextView.Include[et] = append(c.ContextView.Include[et], prop)
					}
				}
			}
			if len(rc.ActionContracts) == len(c.Actions) {
				for i := range c.Actions {
					if c.Actions[i].Action == "" && rc.ActionContracts[i].ActionID != "" {
						c.Actions[i].Action = rc.ActionContracts[i].ActionID
						if c.Actions[i].Verdict == "" {
							c.Actions[i].Verdict = schema.VerdictAllowed
						}
					}
				}
			}
		}
		model.LegacyScenarioPolicies = append(model.LegacyScenarioPolicies, c)
	}
	return nil
}

// === orchestrations.yaml ===

type orchestrationsFile struct {
	Orchestrations []schema.OrchestrationDef `yaml:"orchestrations"`
}

type analysisSpecsFile struct {
	AnalysisSpecs []schema.AnalysisSpec `yaml:"analysis_specs"`
}

type metricsFile struct {
	Metrics []schema.MetricSpec `yaml:"metrics"`
}

type analysisMethodsFile struct {
	Methods []schema.AnalysisMethodSpec `yaml:"analysis_methods"`
}

type reportSectionsFile struct {
	Sections []schema.ReportSectionSpec `yaml:"report_sections"`
}

type reportTemplatesFile struct {
	Templates []schema.ReportTemplateSpec `yaml:"report_templates"`
}

type workflowsFile struct {
	Workflows []schema.WorkflowDefinition `yaml:"workflows"`
}

type functionsFile struct {
	Functions []schema.FunctionSpec `yaml:"functions"`
}

type evidenceTypesFile struct {
	EvidenceTypes []schema.EvidenceTypeSpec `yaml:"evidence_types"`
}

type journeysFile struct {
	Journeys []schema.JourneyDef `yaml:"journeys"`
}

type resourceBindingsFile struct {
	ResourceBindings []schema.ResourceBinding `yaml:"resource_bindings"`
}

type harnessBindingsFile struct {
	HarnessBindings []schema.HarnessBinding `yaml:"harness_bindings"`
}

type deliveryManifestsFile struct {
	DeliveryManifests []schema.DeliveryManifest `yaml:"delivery_manifests"`
}

func mergeAnalysisSpecsFile(b []byte, model *schema.OntologyModel) error {
	var f analysisSpecsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.AnalysisSpecs {
		if item.ID == "" {
			return fmt.Errorf("analysis spec missing id")
		}
		model.AnalysisSpecs = append(model.AnalysisSpecs, item)
	}
	return nil
}

func mergeMetricsFile(b []byte, model *schema.OntologyModel) error {
	var f metricsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Metrics {
		if item.ID == "" {
			return fmt.Errorf("metric spec missing id")
		}
		model.MetricSpecs = append(model.MetricSpecs, item)
	}
	return nil
}

func mergeAnalysisMethodsFile(b []byte, model *schema.OntologyModel) error {
	var f analysisMethodsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Methods {
		if item.ID == "" {
			return fmt.Errorf("analysis method missing id")
		}
		model.AnalysisMethods = append(model.AnalysisMethods, item)
	}
	return nil
}

func mergeReportSectionsFile(b []byte, model *schema.OntologyModel) error {
	var f reportSectionsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Sections {
		if item.ID == "" {
			return fmt.Errorf("report section missing id")
		}
		model.ReportSections = append(model.ReportSections, item)
	}
	return nil
}

func mergeReportTemplatesFile(b []byte, model *schema.OntologyModel) error {
	var f reportTemplatesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Templates {
		if item.ID == "" {
			return fmt.Errorf("report template missing id")
		}
		model.ReportTemplates = append(model.ReportTemplates, item)
	}
	return nil
}

func mergeWorkflowsFile(b []byte, model *schema.OntologyModel) error {
	var f workflowsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Workflows {
		if item.ID == "" {
			return fmt.Errorf("workflow missing id")
		}
		if len(item.Steps) == 0 {
			return fmt.Errorf("workflow %q: steps are empty", item.ID)
		}
		model.Workflows = append(model.Workflows, item)
	}
	return nil
}

func mergeFunctionsFile(b []byte, model *schema.OntologyModel) error {
	var f functionsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Functions {
		if item.ID == "" {
			return fmt.Errorf("function missing id")
		}
		model.Functions = append(model.Functions, item)
	}
	return nil
}

func mergeEvidenceTypesFile(b []byte, model *schema.OntologyModel) error {
	var f evidenceTypesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.EvidenceTypes {
		if item.ID == "" {
			return fmt.Errorf("evidence type missing id")
		}
		model.EvidenceTypes = append(model.EvidenceTypes, item)
	}
	return nil
}

func mergeJourneysFile(b []byte, model *schema.OntologyModel) error {
	var f journeysFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.Journeys {
		if item.ID == "" {
			return fmt.Errorf("journey missing id")
		}
		if item.TrackedObjectType == "" && item.BoundObjectType == "" {
			return fmt.Errorf("journey %q: tracked_object_type is required", item.ID)
		}
		model.Journeys = append(model.Journeys, item)
	}
	return nil
}

func mergeResourceBindingsFile(b []byte, model *schema.OntologyModel) error {
	var f resourceBindingsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.ResourceBindings {
		if item.ID == "" || item.ResourceKind == "" {
			return fmt.Errorf("resource binding requires id and resource_kind")
		}
		model.ResourceBindings = append(model.ResourceBindings, item)
	}
	return nil
}

func mergeHarnessBindingsFile(b []byte, model *schema.OntologyModel) error {
	var f harnessBindingsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.HarnessBindings {
		if item.ID == "" || item.HarnessType == "" {
			return fmt.Errorf("harness binding requires id and harness_type")
		}
		model.HarnessBindings = append(model.HarnessBindings, item)
	}
	return nil
}

func mergeDeliveryManifestsFile(b []byte, model *schema.OntologyModel) error {
	var f deliveryManifestsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.DeliveryManifests {
		if item.ID == "" || item.ReleaseRef == "" {
			return fmt.Errorf("delivery manifest requires id and release_ref")
		}
		model.DeliveryManifests = append(model.DeliveryManifests, item)
	}
	return nil
}

type evaluationSuitesFile struct {
	EvaluationSuites []schema.EvaluationSuite `yaml:"evaluation_suites"`
}

func mergeEvaluationSuitesFile(b []byte, model *schema.OntologyModel) error {
	var f evaluationSuitesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, item := range f.EvaluationSuites {
		if item.ID == "" {
			return fmt.Errorf("evaluation suite missing id")
		}
		model.EvaluationSuites = append(model.EvaluationSuites, item)
	}
	return nil
}

func mergeOrchestrationsFile(b []byte, model *schema.OntologyModel) error {
	var f orchestrationsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, o := range f.Orchestrations {
		if o.ID == "" {
			return fmt.Errorf("orchestration missing id")
		}
		if len(o.Pipeline) == 0 {
			return fmt.Errorf("orchestration %q: pipeline is empty", o.ID)
		}
		o.Normalize()
		model.Orchestrations = append(model.Orchestrations, o)
	}
	return nil
}

// checkOrchestrationBlocks 校验编排引用的 block 都是已声明的 action（闭合）。
func checkOrchestrationBlocks(m *schema.OntologyModel) error {
	actionIDs := make(map[string]struct{}, len(m.Actions))
	for _, a := range m.Actions {
		actionIDs[a.ID] = struct{}{}
	}
	for _, o := range m.Orchestrations {
		for _, step := range o.Pipeline {
			if _, ok := actionIDs[step.Block]; !ok {
				return fmt.Errorf("orchestration %q: pipeline block %q not declared as action", o.ID, step.Block)
			}
		}
	}
	return nil
}

func checkSolutionAssetRefs(m *schema.OntologyModel) error {
	metricIDs := map[string]struct{}{}
	methodIDs := map[string]struct{}{}
	analysisIDs := map[string]struct{}{}
	sectionIDs := map[string]struct{}{}
	functionIDs := map[string]struct{}{}
	actionIDs := map[string]struct{}{}
	workflowIDs := map[string]struct{}{}
	resourceIDs := map[string]struct{}{}
	for _, item := range m.MetricSpecs {
		metricIDs[item.ID] = struct{}{}
	}
	for _, item := range m.AnalysisMethods {
		methodIDs[item.ID] = struct{}{}
	}
	for _, item := range m.AnalysisSpecs {
		analysisIDs[item.ID] = struct{}{}
	}
	for _, item := range m.ReportSections {
		sectionIDs[item.ID] = struct{}{}
	}
	for _, item := range m.Functions {
		functionIDs[item.ID] = struct{}{}
	}
	for _, item := range m.Actions {
		actionIDs[item.ID] = struct{}{}
	}
	for _, item := range m.Workflows {
		workflowIDs[item.ID] = struct{}{}
	}
	for _, item := range m.ResourceBindings {
		resourceIDs[item.ID] = struct{}{}
	}
	for _, item := range m.AnalysisSpecs {
		for _, ref := range item.MetricRefs {
			if _, ok := metricIDs[ref]; !ok {
				return fmt.Errorf("analysis spec %q: metric %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.MethodRefs {
			if _, ok := methodIDs[ref]; !ok {
				return fmt.Errorf("analysis spec %q: method %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.SectionRefs {
			if _, ok := sectionIDs[ref]; !ok {
				return fmt.Errorf("analysis spec %q: report section %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.FunctionRefs {
			if _, ok := functionIDs[ref]; !ok {
				return fmt.Errorf("analysis spec %q: function %q not declared", item.ID, ref)
			}
		}
	}
	for _, item := range m.AnalysisMethods {
		if item.FunctionRef != "" {
			if _, ok := functionIDs[item.FunctionRef]; !ok {
				return fmt.Errorf("analysis method %q: function %q not declared", item.ID, item.FunctionRef)
			}
		}
		if item.LogicRef != "" {
			found := false
			for _, logic := range m.Logic {
				if logic.ID == item.LogicRef {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("analysis method %q: logic %q not declared", item.ID, item.LogicRef)
			}
		}
	}
	for _, item := range m.ReportSections {
		for _, ref := range item.MetricRefs {
			if _, ok := metricIDs[ref]; !ok {
				return fmt.Errorf("report section %q: metric %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.MethodRefs {
			if _, ok := methodIDs[ref]; !ok {
				return fmt.Errorf("report section %q: method %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.AnalysisRefs {
			if _, ok := analysisIDs[ref]; !ok {
				return fmt.Errorf("report section %q: analysis %q not declared", item.ID, ref)
			}
		}
	}
	for _, item := range m.ReportTemplates {
		for _, ref := range item.SectionOrder {
			if _, ok := sectionIDs[ref]; !ok {
				return fmt.Errorf("report template %q: section %q not declared", item.ID, ref)
			}
		}
	}
	for _, item := range m.Workflows {
		for _, step := range item.Steps {
			refs := 0
			if step.Action != "" {
				refs++
				if _, ok := actionIDs[step.Action]; !ok {
					return fmt.Errorf("workflow %q: action %q not declared", item.ID, step.Action)
				}
			}
			if step.Function != "" {
				refs++
				if _, ok := functionIDs[step.Function]; !ok {
					return fmt.Errorf("workflow %q: function %q not declared", item.ID, step.Function)
				}
			}
			if step.Analysis != "" {
				refs++
				if _, ok := analysisIDs[step.Analysis]; !ok {
					return fmt.Errorf("workflow %q: analysis %q not declared", item.ID, step.Analysis)
				}
			}
			if refs != 1 {
				return fmt.Errorf("workflow %q: each step must reference exactly one action, function or analysis", item.ID)
			}
		}
		for _, ref := range item.ResourceRefs {
			if _, ok := resourceIDs[ref]; !ok {
				return fmt.Errorf("workflow %q: resource binding %q not declared", item.ID, ref)
			}
		}
	}
	for _, item := range m.DeliveryManifests {
		for _, ref := range item.WorkflowRefs {
			if _, ok := workflowIDs[ref]; !ok {
				return fmt.Errorf("delivery manifest %q: workflow %q not declared", item.ID, ref)
			}
		}
		for _, ref := range item.ResourceRefs {
			if _, ok := resourceIDs[ref]; !ok {
				return fmt.Errorf("delivery manifest %q: resource binding %q not declared", item.ID, ref)
			}
		}
	}
	for _, journey := range m.Journeys {
		tracked := journey.TrackedObjectType
		if tracked == "" {
			tracked = journey.BoundObjectType
		}
		if tracked == "" {
			return fmt.Errorf("journey %q: tracked_object_type is required", journey.ID)
		}
		if _, ok := m.EntityTypes[tracked]; !ok {
			return fmt.Errorf("journey %q: tracked object type %q not declared", journey.ID, tracked)
		}
		if journey.SubjectType != "" {
			if _, ok := m.EntityTypes[journey.SubjectType]; !ok {
				return fmt.Errorf("journey %q: subject type %q not declared", journey.ID, journey.SubjectType)
			}
		}
		if journey.ActivationContract != nil {
			for _, eventRef := range journey.ActivationContract.EventTriggers {
				if !eventDeclared(m.EventTypes, eventRef) {
					return fmt.Errorf("journey %q: activation event %q not declared", journey.ID, eventRef)
				}
			}
		}
		if journey.DecisionContract != nil {
			for _, logicRef := range journey.DecisionContract.DeterministicLogicRefs {
				if !logicDeclared(m.Logic, logicRef) {
					return fmt.Errorf("journey %q: decision logic %q not declared", journey.ID, logicRef)
				}
			}
		}
		if journey.EvaluationContract != nil {
			for _, suiteRef := range journey.EvaluationContract.SuiteRefs {
				if !suiteDeclared(m.EvaluationSuites, suiteRef) {
					return fmt.Errorf("journey %q: evaluation suite %q not declared", journey.ID, suiteRef)
				}
			}
		}
		if journey.ActionContract != nil {
			for _, actionRef := range journey.ActionContract.AllowedActionRefs {
				if _, ok := actionIDs[actionRef]; !ok {
					return fmt.Errorf("journey %q: allowed action %q not declared", journey.ID, actionRef)
				}
			}
			stageIDs := map[string]struct{}{}
			for _, stage := range journey.Stages {
				stageIDs[stage.ID] = struct{}{}
			}
			for _, constraint := range journey.ActionContract.StageConstraints {
				if _, ok := stageIDs[constraint.Stage]; !ok {
					return fmt.Errorf("journey %q: stage constraint stage %q not declared", journey.ID, constraint.Stage)
				}
				for _, actionRef := range constraint.ActionRefs {
					if _, ok := actionIDs[actionRef]; !ok {
						return fmt.Errorf("journey %q: allowed action %q not declared", journey.ID, actionRef)
					}
				}
			}
		}
		if journey.CompletionContract != nil && journey.CompletionContract.OutcomeEvent != "" {
			if !eventDeclared(m.EventTypes, journey.CompletionContract.OutcomeEvent) {
				return fmt.Errorf("journey %q: outcome event %q not declared", journey.ID, journey.CompletionContract.OutcomeEvent)
			}
		}
		stageIDs := map[string]struct{}{}
		for _, stage := range journey.Stages {
			stageIDs[stage.ID] = struct{}{}
		}
		for _, stage := range journey.Stages {
			for _, transition := range stage.Transitions {
				if _, ok := stageIDs[transition.NextStage]; !ok {
					return fmt.Errorf("journey %q: transition stage %q not declared", journey.ID, transition.NextStage)
				}
			}
			for _, nextStage := range stage.NextStages {
				if _, ok := stageIDs[nextStage]; !ok {
					return fmt.Errorf("journey %q: next stage %q not declared", journey.ID, nextStage)
				}
			}
		}
		for _, branch := range journey.Branches {
			for _, stageRef := range branch.Stages {
				if _, ok := stageIDs[stageRef]; !ok {
					return fmt.Errorf("journey %q: branch stage %q not declared", journey.ID, stageRef)
				}
			}
		}
		for _, timeout := range journey.Timeouts {
			if _, ok := stageIDs[timeout.Stage]; !ok {
				return fmt.Errorf("journey %q: timeout stage %q not declared", journey.ID, timeout.Stage)
			}
		}
	}
	return nil
}

func eventDeclared(items []schema.EventTypeDef, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}

func logicDeclared(items []schema.LogicDef, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

// === cross-ref check ===

func checkCrossRefs(m *schema.OntologyModel) error {
	seenInterfaces := make(map[string]struct{}, len(m.Interfaces))
	for _, iface := range m.Interfaces {
		if iface.Name == "" {
			return fmt.Errorf("interface: name is required")
		}
		if _, dup := seenInterfaces[iface.Name]; dup {
			return fmt.Errorf("interface %q: duplicate interface name", iface.Name)
		}
		seenInterfaces[iface.Name] = struct{}{}
		if _, shadows := m.EntityTypes[iface.Name]; shadows {
			return fmt.Errorf("interface %q: cannot share the same name as entity_type", iface.Name)
		}
		for _, impl := range iface.Implementations {
			if _, ok := m.EntityTypes[impl.EntityType]; !ok {
				return fmt.Errorf("interface %q: implementation entity_type %q not declared", iface.Name, impl.EntityType)
			}
		}
	}
	for _, r := range m.Relations {
		if r.SourceEntity != "" && len(r.SourceTypes) > 0 {
			return fmt.Errorf("relation %q: specify either source_entity or source_types, not both", r.Type)
		}
		if r.SourceEntity == "" && len(r.SourceTypes) == 0 {
			return fmt.Errorf("relation %q: source_entity or source_types is required", r.Type)
		}
		if r.SourceEntity != "" && !m.IsEntityOrInterface(r.SourceEntity) {
			return fmt.Errorf("relation %q: source_entity %q not declared", r.Type, r.SourceEntity)
		}
		for _, st := range r.SourceTypes {
			if !m.IsEntityOrInterface(st) {
				return fmt.Errorf("relation %q: source_types entry %q not declared", r.Type, st)
			}
		}

		if r.TargetEntity != "" && len(r.TargetTypes) > 0 {
			return fmt.Errorf("relation %q: specify either target_entity or target_types, not both", r.Type)
		}
		if r.TargetEntity == "" && len(r.TargetTypes) == 0 {
			return fmt.Errorf("relation %q: target_entity or target_types is required", r.Type)
		}
		if r.TargetEntity != "" && !m.IsEntityOrInterface(r.TargetEntity) {
			return fmt.Errorf("relation %q: target_entity %q not declared", r.Type, r.TargetEntity)
		}
		for _, tt := range r.TargetTypes {
			if !m.IsEntityOrInterface(tt) {
				return fmt.Errorf("relation %q: target_types entry %q not declared", r.Type, tt)
			}
		}
	}
	logicIDs := map[string]struct{}{}
	functionIDs := map[string]struct{}{}
	for _, l := range m.Logic {
		logicIDs[l.ID] = struct{}{}
		if l.AppliesTo == "" && l.LogicType == schema.LogicTypeConstraint {
			continue // 治理约束可不挂宿主对象,范围由 scope/governs 决定
		}
		if !m.IsEntityOrInterface(l.AppliesTo) {
			return fmt.Errorf("logic %q: applies_to %q not declared as entity_type or interface", l.ID, l.AppliesTo)
		}
	}
	for _, fn := range m.Functions {
		functionIDs[fn.ID] = struct{}{}
	}
	// 属性来历闭合: derived→function_ref（旧 logic_ref 兼容）/ sourced→source_ref / field_map 落 binds_entity 属性
	for ename, et := range m.EntityTypes {
		mappingKeys := map[string]schema.SourceMappingDef{}
		for _, bs := range et.BoundMappings {
			mappingKeys[bs.Key] = bs
		}
		for pname, pd := range et.Properties {
			switch pd.Supply.Kind {
			case schema.SupplyDerived:
				if ref := pd.Supply.Descriptor["function_ref"]; ref != "" {
					if _, ok := functionIDs[ref]; !ok {
						return fmt.Errorf("property %s.%s: derived function_ref %q not declared", ename, pname, ref)
					}
				} else if ref := pd.Supply.Descriptor["logic_ref"]; ref != "" {
					if _, ok := logicIDs[ref]; !ok {
						return fmt.Errorf("property %s.%s: legacy derived logic_ref %q not declared", ename, pname, ref)
					}
				}
			case schema.SupplySourced:
				if ref := pd.Supply.Descriptor["source_ref"]; ref != "" {
					if _, ok := mappingKeys[ref]; !ok {
						return fmt.Errorf("property %s.%s: sourced source_ref %q not in bound_mappings", ename, pname, ref)
					}
				}
			}
		}
		// field_map 的目标属性必须是 binds_entity 的属性(单对象约束 I1/I2)
		for _, bs := range et.BoundMappings {
			if bs.BindsEntity != ename {
				return fmt.Errorf("entity %s: bound_source %q binds_entity %q != owning entity (single-object constraint)", ename, bs.Key, bs.BindsEntity)
			}
			for src, dst := range bs.FieldMap {
				if _, ok := et.Properties[dst]; !ok {
					return fmt.Errorf("entity %s: bound_source %q field_map %q→%q target not a property", ename, bs.Key, src, dst)
				}
			}
		}
	}
	if err := validateStorageBindings(m); err != nil {
		return err
	}
	return validateBusinessResources(m)
}

// === manifest.entities = loaded check ===

func compareEntitySets(declared, loaded map[string]struct{}) error {
	var missing, extra []string
	for n := range declared {
		if _, ok := loaded[n]; !ok {
			missing = append(missing, n)
		}
	}
	for n := range loaded {
		if _, ok := declared[n]; !ok {
			extra = append(extra, n)
		}
	}
	if len(missing) == 0 && len(extra) == 0 {
		return nil
	}
	sort.Strings(missing)
	sort.Strings(extra)
	return fmt.Errorf("manifest.entities mismatch: declared but not found in files: %v; found in files but not declared: %v", missing, extra)
}

// === content_hash ===

func computeContentHash(root string) (string, []string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, rel := range files {
		h.Write([]byte(rel))
		h.Write([]byte{0})
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return "", nil, err
		}
		h.Write(b)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), files, nil
}

func slugify(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "default"
	}
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			out = append(out, r)
		case r >= 'A' && r <= 'Z':
			out = append(out, r+32)
		case r == ' ' || r == '-' || r == '/':
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "default"
	}
	return string(out)
}

// checkBusinessStates 校验所有实体的 business_state 声明是否符合行业包治理约束
func checkBusinessStates(model *schema.OntologyModel) error {
	for name, et := range model.EntityTypes {
		if len(et.States.Values) == 0 {
			continue
		}
		if err := schema.ValidateBusinessStates(name, et.States, model.Governance); err != nil {
			return err
		}
	}
	return nil
}

// checkRelationProperties 校验所有关系定义的属性数量是否符合治理约束
func checkRelationProperties(model *schema.OntologyModel) error {
	for _, rel := range model.Relations {
		if len(rel.Properties) == 0 {
			continue
		}
		if err := schema.ValidateRelationProperties(rel.Type, rel.Properties, model.Governance); err != nil {
			return err
		}
	}
	return nil
}

// manifestToSchemaDomains 将 manifest 的 CognitiveDomainDef 转为 schema 层的结构。
func manifestToSchemaDomains(defs []modelpack.CognitiveDomainDef) []schema.CognitiveDomainDef {
	if len(defs) == 0 {
		return nil
	}
	out := make([]schema.CognitiveDomainDef, len(defs))
	for i, d := range defs {
		out[i] = schema.CognitiveDomainDef{Key: d.Key, Label: d.Label}
	}
	return out
}

// checkCognitiveDomains 校验实体的 cognitive_domain 是否在 manifest 声明的列表内。
// 如果 manifest 未声明 cognitive_domains（空列表），则跳过校验。
func checkCognitiveDomains(model *schema.OntologyModel, declared []modelpack.CognitiveDomainDef) error {
	if len(declared) == 0 {
		return nil // manifest 未声明则不约束
	}
	allowed := make(map[string]struct{}, len(declared))
	keys := make([]string, 0, len(declared))
	for _, d := range declared {
		allowed[d.Key] = struct{}{}
		keys = append(keys, d.Key)
	}
	for name, et := range model.EntityTypes {
		if et.CognitiveDomain == "" {
			continue
		}
		if _, ok := allowed[et.CognitiveDomain]; !ok {
			return fmt.Errorf("entity %q: cognitive_domain %q not in manifest.cognitive_domains %v", name, et.CognitiveDomain, keys)
		}
	}
	return nil
}

func suiteDeclared(items []schema.EvaluationSuite, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}
