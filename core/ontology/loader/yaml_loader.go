package loader

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// LoadYAML 从文件路径加载本体模型
func LoadYAML(path string) (*schema.OntologyModel, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ontology file: %w", err)
	}
	return Parse(data)
}

// Parse 从字节流解析本体模型
func Parse(data []byte) (*schema.OntologyModel, error) {
	if err := rejectRetiredFields(data); err != nil {
		return nil, err
	}
	var model schema.OntologyModel
	if err := yaml.Unmarshal(data, &model); err != nil {
		return nil, fmt.Errorf("parse ontology yaml: %w", err)
	}
	if err := normalizeModel(&model); err != nil {
		return nil, err
	}
	if err := validate(&model); err != nil {
		return nil, err
	}
	if err := enforceModelCheck(&model); err != nil {
		return nil, err
	}
	return &model, nil
}

func enforceModelCheck(m *schema.OntologyModel) error {
	report := modelcheck.ValidateModel(m)
	if report.Errors == 0 {
		return nil
	}
	for _, issue := range report.Issues {
		if issue.Severity == modelcheck.SeverityError {
			return fmt.Errorf("ontology modelcheck rejected (%d error(s)): [%s] %s: %s",
				report.Errors, issue.Code, issue.Location, issue.Message)
		}
	}
	return fmt.Errorf("ontology modelcheck rejected (%d error(s))", report.Errors)
}

// normalizeModel 加载后归一：把零散的检索开关（Vectorized/Searchable）收敛到 semantic_role，
// 向后兼容旧 pack。map 值是拷贝，归一后写回。
func normalizeModel(m *schema.OntologyModel) error {
	for etName, et := range m.EntityTypes {
		if err := et.NormalizeObjectFeatures(); err != nil {
			return fmt.Errorf("entity_type %s: %w", etName, err)
		}
		et.NormalizeLifecycleState()
		idSet := make(map[string]struct{}, len(et.IdentityFields))
		for _, idf := range et.IdentityFields {
			idSet[idf] = struct{}{}
		}
		for pName, prop := range et.Properties {
			if _, isID := idSet[pName]; isID && prop.Cardinality == "" {
				prop.Cardinality = schema.CardinalityOne
			}
			prop.NormalizeSemanticRole()
			prop.NormalizeFederatedFeature()
			if prop.Semantic != nil {
				prop.Semantic.NormalizeSemanticState()
			}
			et.Properties[pName] = prop
		}
		m.EntityTypes[etName] = et
	}
	normalizeGovernanceAndOperational(m)
	normalizeCalculationFunctions(m)
	normalizeSolutionAssets(m)
	normalizeDictionaries(m)
	return nil
}

// normalizeGovernanceAndOperational 修剪治理分级、作业策略与动作主体白名单的首尾空白，
// 确保静态 modelcheck 与运行时精确匹配不会因首尾空格产生门禁漂移。
func normalizeGovernanceAndOperational(m *schema.OntologyModel) {
	if m == nil {
		return
	}
	if m.Governance != nil {
		m.Governance.RiskTier = strings.TrimSpace(m.Governance.RiskTier)
	}
	for name, et := range m.EntityTypes {
		et.ObjectKind = strings.TrimSpace(et.ObjectKind)
		et.ConflictStrategy = strings.TrimSpace(et.ConflictStrategy)
		m.EntityTypes[name] = et
	}
	if m.Operational != nil {
		m.Operational.CasePolicy.IsolationScope = strings.TrimSpace(m.Operational.CasePolicy.IsolationScope)
		m.Operational.IssuePolicy.HighWaiverRateThreshold = strings.TrimSpace(m.Operational.IssuePolicy.HighWaiverRateThreshold)
		for i := range m.Operational.IssuePolicy.WaiverApproverRoles {
			m.Operational.IssuePolicy.WaiverApproverRoles[i] = strings.TrimSpace(m.Operational.IssuePolicy.WaiverApproverRoles[i])
		}
		for i := range m.Operational.ProposalPolicy.HumanOnlyRelations {
			m.Operational.ProposalPolicy.HumanOnlyRelations[i] = strings.TrimSpace(m.Operational.ProposalPolicy.HumanOnlyRelations[i])
		}
		for i := range m.Operational.ProposalPolicy.HumanOnlyProperties {
			m.Operational.ProposalPolicy.HumanOnlyProperties[i] = strings.TrimSpace(m.Operational.ProposalPolicy.HumanOnlyProperties[i])
		}
	}
	for i := range m.Actions {
		for j := range m.Actions[i].Governance.AllowedActorKinds {
			m.Actions[i].Governance.AllowedActorKinds[j] = strings.TrimSpace(m.Actions[i].Governance.AllowedActorKinds[j])
		}
	}
}

// normalizeCalculationFunctions migrates the legacy derived-property shape in
// memory without changing source YAML: a calculation Logic gets a same-ID
// FunctionSpec, and properties switch from logic_ref to function_ref.
func normalizeCalculationFunctions(m *schema.OntologyModel) {
	if m == nil {
		return
	}
	logicByID := make(map[string]schema.LogicDef, len(m.Logic))
	functionIDs := make(map[string]struct{}, len(m.Functions))
	for _, logic := range m.Logic {
		logicByID[logic.ID] = logic
	}
	for _, fn := range m.Functions {
		functionIDs[fn.ID] = struct{}{}
	}
	for _, logic := range m.Logic {
		if logic.LogicType != schema.LogicTypeCalculation {
			continue
		}
		if _, exists := functionIDs[logic.ID]; exists {
			continue
		}
		fn := schema.FunctionSpec{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: logic.ID, Name: logic.Name, Version: logic.Version, Status: logic.Status, Description: logic.Description},
			Deterministic:      logic.Resolution.Kind == schema.ResolutionDeterministic || logic.Resolution.Kind == schema.ResolutionHybrid,
		}
		for _, in := range logic.Inputs {
			fn.Inputs = append(fn.Inputs, schema.FunctionPort{Name: in.Name, Type: in.Type, Required: in.Required})
		}
		if logic.Output != nil {
			fn.Outputs = append(fn.Outputs, schema.FunctionPort{Name: logic.Output.Name, Type: logic.Output.Type, Required: logic.Output.Required})
		} else if len(logic.Writes) > 0 {
			fn.Outputs = append(fn.Outputs, schema.FunctionPort{Name: logic.Writes[0], Type: "string"})
		} else {
			fn.Outputs = append(fn.Outputs, schema.FunctionPort{Name: "result", Type: "string"})
		}
		if logic.Expression != "" {
			fn.ImplementationRef = logic.Expression
			if len(fn.ImplementationRef) < len("expr://") || fn.ImplementationRef[:len("expr://")] != "expr://" {
				fn.ImplementationRef = "expr://" + fn.ImplementationRef
			}
		}
		m.Functions = append(m.Functions, fn)
		functionIDs[logic.ID] = struct{}{}
	}
	for ename, entity := range m.EntityTypes {
		for pname, property := range entity.Properties {
			if property.Supply.Kind != schema.SupplyDerived || property.Supply.Descriptor == nil || property.Supply.Descriptor["function_ref"] != "" {
				continue
			}
			legacyRef := property.Supply.Descriptor["logic_ref"]
			logic, ok := logicByID[legacyRef]
			if !ok || logic.LogicType != schema.LogicTypeCalculation {
				continue
			}
			property.Supply.Descriptor["function_ref"] = legacyRef
			delete(property.Supply.Descriptor, "logic_ref")
			entity.Properties[pname] = property
		}
		m.EntityTypes[ename] = entity
	}
}

// normalizeSolutionAssets keeps the final vocabulary canonical while allowing
// packs from the short-lived prototype fields to load during migration.
func normalizeSolutionAssets(m *schema.OntologyModel) {
	for i := range m.AnalysisSpecs {
		item := &m.AnalysisSpecs[i]
		if item.AnalysisKind == "" {
			item.AnalysisKind = item.Kind
		}
		if item.Kind == "" {
			item.Kind = item.AnalysisKind
		}
		if len(item.EvidenceRequirements) == 0 {
			item.EvidenceRequirements = append([]string(nil), item.EvidenceRequired...)
		}
		if len(item.TriggerConditions) == 0 {
			item.TriggerConditions = append([]string(nil), item.Triggers...)
		}
		if len(item.DynamicExpansionRules) == 0 {
			item.DynamicExpansionRules = append([]string(nil), item.DynamicExpansion...)
		}
	}
	for i := range m.AnalysisMethods {
		item := &m.AnalysisMethods[i]
		if item.MethodKind == "" {
			item.MethodKind = item.Kind
		}
		if item.Kind == "" {
			item.Kind = item.MethodKind
		}
	}
	normalizeJourneyGuards(m)
}

// normalizeJourneyGuards 把 guard_contract.checks 遗留简写归一到具名布尔，
// 使运行时只读布尔单一形状；未知检查名留给 modelcheck 报 error。
func normalizeJourneyGuards(m *schema.OntologyModel) {
	for i := range m.Journeys {
		guard := m.Journeys[i].GuardContract
		if guard == nil {
			continue
		}
		// Unknown condition outcomes are an engine invariant, never an editable
		// policy switch. Normalization removes the legacy FailClosed=false trap.
		guard.FailClosed = true
		for _, check := range guard.Checks {
			switch check {
			case "identity":
				guard.IdentityCheck = true
			case "permission":
				guard.PermissionCheck = true
			case "logic", "policy":
				guard.LogicCheck = true
			case "evidence":
				guard.EvidenceCheck = true
			case "state":
				guard.StateCheck = true
			case "approval":
				guard.ApprovalCheck = true
			case "idempotency":
				guard.IdempotencyCheck = true
			case "freshness":
				guard.FreshnessCheck = true
			}
		}
	}
}

// normalizeDictionaries 归一字典值状态：空或非法 state 一律归 active。
func normalizeDictionaries(m *schema.OntologyModel) {
	for di := range m.Dictionaries {
		for ei := range m.Dictionaries[di].Entries {
			switch m.Dictionaries[di].Entries[ei].State {
			case schema.DictEntryActive, schema.DictEntryDeprecated:
				// 合法值保留
			default:
				m.Dictionaries[di].Entries[ei].State = schema.DictEntryActive
			}
		}
	}
}

// validate 校验模型包自身的合法性
func validate(m *schema.OntologyModel) error {
	if m.Version == "" {
		return fmt.Errorf("ontology: version is required")
	}
	if m.Domain == "" {
		return fmt.Errorf("ontology: domain is required")
	}
	if len(m.EntityTypes) == 0 {
		return fmt.Errorf("ontology: at least one entity_type is required")
	}
	for name, et := range m.EntityTypes {
		if err := validateEntityType(name, &et); err != nil {
			return err
		}
	}
	if err := validateStorageBindings(m); err != nil {
		return err
	}
	if err := validateBusinessResources(m); err != nil {
		return err
	}
	if err := validateDictionaries(m); err != nil {
		return err
	}
	return nil
}

func validateBusinessResources(m *schema.OntologyModel) error {
	ids := make(map[string]struct{}, len(m.BusinessResources))
	refs := make(map[string]struct{}, len(m.BusinessResources))
	actions := make(map[string]struct{}, len(m.Actions))
	for _, action := range m.Actions {
		actions[action.ID] = struct{}{}
	}
	for _, resource := range m.BusinessResources {
		if resource.ID == "" || resource.Name == "" || resource.ResourceRef == "" || resource.Version == "" || resource.OwnerRef == "" {
			return fmt.Errorf("business_resource: id, name, resource_ref, version and owner_ref are required")
		}
		if _, duplicate := ids[resource.ID]; duplicate {
			return fmt.Errorf("business_resource %q: duplicate id", resource.ID)
		}
		ids[resource.ID] = struct{}{}
		if _, duplicate := refs[resource.ResourceRef]; duplicate {
			return fmt.Errorf("business_resource %q: duplicate resource_ref %q", resource.ID, resource.ResourceRef)
		}
		refs[resource.ResourceRef] = struct{}{}
		switch resource.Type {
		case schema.BusinessResourceTypeData, schema.BusinessResourceTypeAPI, schema.BusinessResourceTypeMCP,
			schema.BusinessResourceTypeTool, schema.BusinessResourceTypeSkill:
		default:
			return fmt.Errorf("business_resource %q: invalid type %q", resource.ID, resource.Type)
		}
		switch resource.Status {
		case schema.BusinessResourceStatusDraft, schema.BusinessResourceStatusActive,
			schema.BusinessResourceStatusDeprecated, schema.BusinessResourceStatusBlocked:
		default:
			return fmt.Errorf("business_resource %q: invalid status %q", resource.ID, resource.Status)
		}
		switch resource.LifecycleStage {
		case schema.BusinessResourceStageRegister, schema.BusinessResourceStageAcquire,
			schema.BusinessResourceStageParse, schema.BusinessResourceStageOrganize,
			schema.BusinessResourceStageClassify, schema.BusinessResourceStageSupply:
		default:
			return fmt.Errorf("business_resource %q: invalid lifecycle_stage %q", resource.ID, resource.LifecycleStage)
		}
		switch resource.Access.Mode {
		case schema.BusinessResourceAccessPublic, schema.BusinessResourceAccessInternal, schema.BusinessResourceAccessRestricted:
		default:
			return fmt.Errorf("business_resource %q: invalid access.mode %q", resource.ID, resource.Access.Mode)
		}
		if resource.Access.Mode == schema.BusinessResourceAccessRestricted && len(resource.Access.Roles) == 0 {
			return fmt.Errorf("business_resource %q: restricted access requires roles", resource.ID)
		}
		if err := resource.ValidateDeploymentNeutral(); err != nil {
			return fmt.Errorf("business_resource %q: %w", resource.ID, err)
		}
		for _, actionRef := range resource.ActionRefs {
			if _, ok := actions[actionRef]; !ok {
				return fmt.Errorf("business_resource %q: action_ref %q not found", resource.ID, actionRef)
			}
		}
	}
	return nil
}

func validateStorageBindings(m *schema.OntologyModel) error {
	seen := make(map[string]schema.StorageBindingDef, len(m.StorageBindings))
	targets := make(map[string]string, len(m.StorageBindings))
	for _, binding := range m.StorageBindings {
		if binding.Ref == "" {
			return fmt.Errorf("storage_binding: ref is required")
		}
		if _, duplicate := seen[binding.Ref]; duplicate {
			return fmt.Errorf("storage_binding %q: duplicate ref", binding.Ref)
		}
		if binding.ConnectorRef == "" {
			return fmt.Errorf("storage_binding %q: connector_ref is required", binding.Ref)
		}
		if err := binding.ValidateDeploymentNeutral(); err != nil {
			return fmt.Errorf("storage_binding %q: %w", binding.Ref, err)
		}
		switch binding.Consistency {
		case "", schema.ConsistencyStrong, schema.ConsistencySnapshot, schema.ConsistencyEventual:
		default:
			return fmt.Errorf("storage_binding %q: invalid consistency %q", binding.Ref, binding.Consistency)
		}
		entity, ok := m.EntityTypes[binding.EntityType]
		if !ok {
			return fmt.Errorf("storage_binding %q: entity_type %q not found", binding.Ref, binding.EntityType)
		}
		feature, ok := entity.Properties[binding.Feature]
		if !ok {
			return fmt.Errorf("storage_binding %q: feature %q not found on %s", binding.Ref, binding.Feature, binding.EntityType)
		}
		target := binding.EntityType + "." + binding.Feature
		if previous, duplicate := targets[target]; duplicate {
			return fmt.Errorf("storage_binding %q: target %s is already bound by %q", binding.Ref, target, previous)
		}
		targets[target] = binding.Ref
		feature.NormalizeFederatedFeature()
		if feature.Carrier == schema.CarrierInline {
			return fmt.Errorf("storage_binding %q: target %s is inline and cannot use a federated binding", binding.Ref, target)
		}
		if feature.BindingRef != binding.Ref {
			return fmt.Errorf("storage_binding %q: target %s declares binding_ref %q", binding.Ref, target, feature.BindingRef)
		}
		seen[binding.Ref] = binding
	}
	for entityName, entity := range m.EntityTypes {
		for featureName, feature := range entity.Properties {
			if feature.BindingRef != "" {
				binding, ok := seen[feature.BindingRef]
				if !ok {
					return fmt.Errorf("entity_type %s feature %s: binding_ref %q not found", entityName, featureName, feature.BindingRef)
				}
				if binding.EntityType != entityName || binding.Feature != featureName {
					return fmt.Errorf("entity_type %s feature %s: binding_ref %q targets %s.%s", entityName, featureName, feature.BindingRef, binding.EntityType, binding.Feature)
				}
			}
		}
	}
	return nil
}

// validateDictionaries 校验字典：key 必填、字典内 code 唯一。
func validateDictionaries(m *schema.OntologyModel) error {
	seenDict := map[string]struct{}{}
	for _, d := range m.Dictionaries {
		if d.Key == "" {
			return fmt.Errorf("dictionary: key is required")
		}
		if _, dup := seenDict[d.Key]; dup {
			return fmt.Errorf("dictionary %q: duplicate dictionary key", d.Key)
		}
		seenDict[d.Key] = struct{}{}
		seenCode := map[string]struct{}{}
		for _, e := range d.Entries {
			if e.Code == "" {
				return fmt.Errorf("dictionary %q: entry code is required", d.Key)
			}
			if _, dup := seenCode[e.Code]; dup {
				return fmt.Errorf("dictionary %q: duplicate code %q", d.Key, e.Code)
			}
			seenCode[e.Code] = struct{}{}
		}
	}
	return nil
}

func validateEntityType(name string, et *schema.EntityTypeDef) error {
	if len(et.IdentityFields) == 0 {
		return fmt.Errorf("entity_type %s: identity_fields is required", name)
	}
	for _, field := range et.IdentityFields {
		if _, ok := et.Properties[field]; !ok {
			return fmt.Errorf("entity_type %s: identity_field %q not found in properties", name, field)
		}
	}
	// cognitive_domain 合法值校验由 checkCognitiveDomains 对照 manifest 做，此处不再硬编码。
	return nil
}

// Prevent silent data loss when the YAML decoder ignores retired declarations.
// Check only these levels so evaluation metrics and user properties stay valid.
func rejectRetiredFields(data []byte) error {
	if !bytes.Contains(data, []byte("metric")) {
		return nil
	}
	type refs struct {
		Refs yaml.Node `yaml:"metric_refs"`
	}
	var fields struct {
		File     yaml.Node `yaml:"metrics_file"`
		Specs    yaml.Node `yaml:"metric_specs"`
		Analyses []refs    `yaml:"analysis_specs"`
		Sections []refs    `yaml:"report_sections"`
	}
	if err := yaml.Unmarshal(data, &fields); err != nil {
		return err
	}
	retired := func(name string) error {
		return fmt.Errorf("%s 已停用，请将事实迁移到对象属性，将计算迁移到函数", name)
	}
	if fields.File.Kind != 0 {
		return retired("metrics_file")
	}
	if fields.Specs.Kind != 0 {
		return retired("metric_specs")
	}
	for _, item := range append(fields.Analyses, fields.Sections...) {
		if item.Refs.Kind != 0 {
			return retired("metric_refs")
		}
	}
	return nil
}
