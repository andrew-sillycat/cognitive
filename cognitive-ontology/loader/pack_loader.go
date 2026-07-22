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

	// 编排引用的 block 必须是已声明的 action（闭合校验）
	if err := checkOrchestrationBlocks(model); err != nil {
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

type rawEntity struct {
	Alias            string                 `yaml:"alias"`
	CognitiveDomain  string                 `yaml:"cognitive_domain"`
	NLDefinition     string                 `yaml:"natural_language_definition"`
	Description      string                 `yaml:"description"`
	Identity         rawIdentity            `yaml:"identity"`
	LifecycleState   string                 `yaml:"lifecycle_state,omitempty"` // 类型成熟度: experimental/active/deprecated（缺省 experimental）
	Lifecycle        any                    `yaml:"lifecycle,omitempty"`       // 兼容旧 lifecycle: 块（保留解析，不再消费）
	States           rawStates              `yaml:"states,omitempty"`          // 实例级 business_state 枚举声明
	Invariants       []any                  `yaml:"invariants,omitempty"`
	Properties       map[string]rawProp     `yaml:"properties"`
	Features         map[string]rawProp     `yaml:"features,omitempty"`
	BoundMappings    []rawBoundSource       `yaml:"bound_mappings,omitempty"`
	BoundSources     []rawBoundSource       `yaml:"bound_sources,omitempty"` // 向后兼容旧 YAML，优先 bound_mappings
	Relations        []any                  `yaml:"relations,omitempty"`
	Storage          map[string]string      `yaml:"storage,omitempty"`
	ConflictStrategy string                 `yaml:"conflict_strategy,omitempty"`
	ObjectViews      []schema.ObjectViewDef `yaml:"object_views,omitempty"`
	Projections      []schema.ProjectionDef `yaml:"projections,omitempty"`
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
	Key         string            `yaml:"key"`
	BindsEntity string            `yaml:"binds_entity"`
	Descriptor  map[string]string `yaml:"descriptor,omitempty"`
	FieldMap    map[string]string `yaml:"field_map,omitempty"`
	IdentityMap map[string]string `yaml:"identity_map,omitempty"`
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
		props := map[string]schema.PropertyDef{}
		for pname, rp := range declaredFeatures {
			pd := schema.PropertyDef{
				Type:         rp.Type,
				Required:     rp.Validation != nil && rp.Validation.Required,
				Description:  rp.Description,
				DisplayLabel: displayLabel(rp.Display),
				Supply:       schema.SupplyDef{Kind: rp.Supply.Kind, Descriptor: rp.Supply.Descriptor},
				Carrier:      rp.Carrier,
				Shape:        rp.Shape,
				SemanticRole: rp.SemanticRole,
				Searchable:   rp.Searchable,
				Vectorized:   rp.Vectorized,
				VectorIndex:  rp.VectorIndex,
				Validation:   convertValidation(rp.Validation),
				Modality:     rp.Modality,
				Cardinality:  rp.Cardinality,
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
				IdentityMap: bs.IdentityMap,
			})
		}
		et := schema.EntityTypeDef{
			Alias:            raw.Alias,
			NLDefinition:     raw.NLDefinition,
			Description:      raw.Description,
			IdentityFields:   raw.Identity.Fields,
			Properties:       props,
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
	Alias        string         `yaml:"alias"`
	Description  string         `yaml:"description,omitempty"`
	SourceEntity string         `yaml:"source_entity"`
	TargetEntity string         `yaml:"target_entity"`
	Cardinality  string         `yaml:"cardinality"`
	Direction    string         `yaml:"direction,omitempty"`
	Discovery    map[string]any `yaml:"discovery,omitempty"`
	Sync         map[string]any `yaml:"sync,omitempty"`
}

func mergeRelationsFile(b []byte, model *schema.OntologyModel) error {
	var f relationsFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for typ, r := range f.Relations {
		mode, _ := r.Discovery["mode"].(string)
		if mode == "" {
			mode = "explicit"
		}
		model.Relations = append(model.Relations, schema.RelationDef{
			Type:         typ,
			Alias:        r.Alias,
			Description:  r.Description,
			SourceEntity: r.SourceEntity,
			TargetEntity: r.TargetEntity,
			Cardinality:  r.Cardinality,
			Direction:    r.Direction,
			Discovery:    schema.RelationDiscovery{Mode: mode},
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
	Capabilities []schema.CapabilityDef `yaml:"capabilities"`
}

func mergeCapabilitiesFile(b []byte, model *schema.OntologyModel) error {
	var f capabilitiesFile
	if err := yaml.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	for _, c := range f.Capabilities {
		if c.ID == "" {
			return fmt.Errorf("capability missing id")
		}
		model.Capabilities = append(model.Capabilities, c)
	}
	return nil
}

// === orchestrations.yaml ===

type orchestrationsFile struct {
	Orchestrations []schema.OrchestrationDef `yaml:"orchestrations"`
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

// === cross-ref check ===

func checkCrossRefs(m *schema.OntologyModel) error {
	for _, r := range m.Relations {
		if _, ok := m.EntityTypes[r.SourceEntity]; !ok {
			return fmt.Errorf("relation %q: source_entity %q not declared", r.Type, r.SourceEntity)
		}
		if _, ok := m.EntityTypes[r.TargetEntity]; !ok {
			return fmt.Errorf("relation %q: target_entity %q not declared", r.Type, r.TargetEntity)
		}
	}
	logicIDs := map[string]struct{}{}
	for _, l := range m.Logic {
		logicIDs[l.ID] = struct{}{}
		if _, ok := m.EntityTypes[l.AppliesTo]; !ok {
			return fmt.Errorf("logic %q: applies_to %q not declared as entity_type", l.ID, l.AppliesTo)
		}
	}
	// 属性来历闭合: derived→logic_ref / sourced→source_ref / field_map 落 binds_entity 属性
	for ename, et := range m.EntityTypes {
		mappingKeys := map[string]schema.SourceMappingDef{}
		for _, bs := range et.BoundMappings {
			mappingKeys[bs.Key] = bs
		}
		for pname, pd := range et.Properties {
			switch pd.Supply.Kind {
			case schema.SupplyDerived:
				if ref := pd.Supply.Descriptor["logic_ref"]; ref != "" {
					if _, ok := logicIDs[ref]; !ok {
						return fmt.Errorf("property %s.%s: derived logic_ref %q not declared", ename, pname, ref)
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
