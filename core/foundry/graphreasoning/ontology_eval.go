package graphreasoning

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func isLocalDemoScope(scope Scope) bool {
	return strings.HasPrefix(scope.Tenant, "local-demo:") &&
		scope.Org == "demo" &&
		strings.HasPrefix(scope.User, "demo:") &&
		scope.DataTenant != "" &&
		scope.DataTenant != scope.Tenant
}

// ScopeNamespace resolves the enterprise asset namespace for Functions & Rule Logic,
// matching sceneview.Scope.Namespace() so loopback browser demos share the seeded
// enterprise namespace while authenticated tenants stay strictly isolated.
func ScopeNamespace(scope Scope) string {
	tenant, org := scope.Tenant, scope.Org
	if isLocalDemoScope(scope) {
		tenant, org = "", ""
	}
	data, _ := json.Marshal([]string{tenant, org, "enterprise", ""})
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (svc *Service) WithAssets(fn *functions.Service, rules *logicassets.Store) *Service {
	if svc == nil {
		return nil
	}
	configured := *svc
	configured.functions = fn
	configured.rules = rules
	return &configured
}

func (svc *Service) WithEvaluator(eval Evaluator) *Service {
	if svc == nil {
		return nil
	}
	configured := *svc
	configured.eval = eval
	return &configured
}

type loadedRuleAsset struct {
	// Include the complete contract and executable configuration in baseline
	// identities, even if the reduced UI metadata does not change.
	DefinitionDigest string
	Meta             SkeletonRuleMeta
	PortTypes        map[string]string
	Executable       bool
}

type ontologyAssetBundle struct {
	Namespace     string
	CalcFunctions []functions.Definition
	AllFunctions  []SkeletonFunctionMeta
	Rules         []loadedRuleAsset
	SceneByEntity map[string]string
	Skeleton      OntologySkeleton
}

var fallbackRelationPropLabels = map[string]string{
	"share_bps":            "持股/交易占比",
	"paid_in_fen":          "实缴出资额",
	"beneficial_bps":       "受益/实控比例",
	"control_kind":         "控制方式",
	"control_basis":        "实控认定依据",
	"amount_fen":           "担保责任金额",
	"guarantee_amount_fen": "担保责任金额",
	"nature":               "担保责任性质",
	"resolution_verified":  "股东会/董事会决议已核验",
	"party_role":           "融资参与角色",
	"ownership_share_bps":  "共有物权份额",
	"lease_end_date":       "租约到期日",
	"annual_rent_fen":      "年租金",
	"has_waiver_letter":    "破租承诺函已收齐",
	"direction":            "购销方向",
	"annual_trade_fen":     "年度交易额",
	"contract_role":        "合同签约角色",
	"role_title":           "治理职务",
	"valid_from":           "任职起始日",
	"valid_to":             "任职截止日",
	"kinship_kind":         "亲属关系类别",
	"revenue_share_bps":    "并表营收占比",
	"debt_share_bps":       "并表负债占比",
	"change_kind":          "并表变动类别",
}

var fallbackInterfacePropLabels = map[string]string{
	"subject_identity_code":    "主体唯一登记编码",
	"subject_display_name":     "主体登记名称",
	"verifiable_net_worth_fen": "可核验净资产",
	"provider_cert_no":         "权属/主体登记编号",
	"guarantee_capacity_fen":   "可折算担保净值",
}

var fallbackActionParamLabels = map[string]string{
	"supplement_margin_bps":     "核定保证金比例",
	"adjusted_exposure_fen":     "调整后授信风险敞口",
	"verified_track":            "合规复核行业赛道",
	"compliance_opinion":        "总行合规审查意见",
	"adjusted_discount_cap_bps": "调整后最高抵质押率",
	"waiver_archive_no":         "破租承诺函归档编号",
}

func isNumericOntologyType(typ string) bool {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "money_fen", "rate_bps", "int", "int64", "integer", "long", "number", "float", "float64":
		return true
	default:
		return false
	}
}

func cleanSemanticAlias(alias, fallback string) string {
	label := strings.TrimSpace(alias)
	if label == "" {
		label = fallback
	}
	for _, suffix := range []string{"(分)", "（分）", "(bps)", "（bps）"} {
		label = strings.TrimSuffix(label, suffix)
	}
	return strings.TrimSpace(label)
}

func cleanPropertyLabel(prop schema.PropertyDef, key string) string {
	if prop.Semantic != nil && strings.TrimSpace(prop.Semantic.Alias) != "" {
		return cleanSemanticAlias(prop.Semantic.Alias, key)
	}
	if strings.TrimSpace(prop.DisplayLabel) != "" {
		return cleanSemanticAlias(prop.DisplayLabel, key)
	}
	return key
}

func formatMoneyWan(fen int64) string {
	return big.NewRat(fen, 1000000).FloatString(2) + " 万元"
}

func formatRateBps(bps int64) string {
	return fmt.Sprintf("%s%% (%d bps)", big.NewRat(bps, 100).FloatString(2), bps)
}

func formatMetricDisplay(value any, outputType string) string {
	num, ok := toInt64(value)
	if !ok {
		return fmt.Sprint(value)
	}
	switch outputType {
	case "MoneyAmountFen", "money_fen":
		return formatMoneyWan(num)
	case "BasisPointRate", "rate_bps":
		return formatRateBps(num)
	default:
		return strconv.FormatInt(num, 10)
	}
}

func toInt64(v any) (int64, bool) {
	switch typed := v.(type) {
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || math.Abs(typed) > maxSafe || math.Trunc(typed) != typed {
			return 0, false
		}
		return int64(typed), true
	default:
		return 0, false
	}
}

func initNodeSlices(node *Node) {
	if node.Properties == nil {
		node.Properties = map[string]any{}
	}
	if node.RiskStatus == "" {
		node.RiskStatus = "normal"
	}
	if node.Interfaces == nil {
		node.Interfaces = []string{}
	}
	if node.InterfaceProjections == nil {
		node.InterfaceProjections = []NodeInterfaceProjection{}
	}
	if node.FunctionMetrics == nil {
		node.FunctionMetrics = []NodeFunctionMetric{}
	}
	if node.RuleVerdicts == nil {
		node.RuleVerdicts = []NodeRuleVerdict{}
	}
	if node.CandidateActions == nil {
		node.CandidateActions = []NodeActionCandidate{}
	}
}

func emptySkeleton() OntologySkeleton {
	return OntologySkeleton{
		EntityTypes: []SkeletonEntityType{},
		Interfaces:  []SkeletonInterfaceMeta{},
		Relations:   []SkeletonRelationType{},
		Functions:   []SkeletonFunctionMeta{},
		Rules:       []SkeletonRuleMeta{},
		Actions:     []SkeletonActionMeta{},
	}
}

func (svc *Service) loadPublishedSceneByEntity(ctx context.Context, scope Scope) (map[string]string, error) {
	out := map[string]string{}
	if svc.db == nil || strings.TrimSpace(scope.Tenant) == "" {
		return out, nil
	}
	sceneTenant, sceneOrg := scope.Tenant, scope.Org
	if isLocalDemoScope(scope) {
		sceneTenant, sceneOrg = scope.DataTenant, "demo"
	}
	rows, err := svc.db.QueryContext(ctx, `SELECT view_id, definition FROM scene_view WHERE tenant_id=? AND org_id=? ORDER BY view_id`, sceneTenant, sceneOrg)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "scene_view") {
			return out, nil
		}
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var viewID, raw string
		if err := rows.Scan(&viewID, &raw); err != nil {
			return nil, err
		}
		var parsed struct {
			Entity            string `json:"entity"`
			PublishedRevision int    `json:"published_revision"`
		}
		if json.Unmarshal([]byte(raw), &parsed) == nil && parsed.PublishedRevision > 0 && parsed.Entity != "" {
			if _, exists := out[parsed.Entity]; !exists {
				out[parsed.Entity] = viewID
			}
		}
	}
	return out, rows.Err()
}

func parseRulePayload(id, name, version, status string, contractRaw, configRaw json.RawMessage) (loadedRuleAsset, bool) {
	var contract struct {
		Inputs []schema.LogicPortDef `json:"inputs"`
	}
	var config struct {
		Rule struct {
			Host      string   `json:"hostObject"`
			Joined    []string `json:"joinedRelations"`
			Severity  string   `json:"severity"`
			ActionRef string   `json:"actionRef"`
		} `json:"ruleLogic"`
		Editor struct {
			Expression string `json:"expression"`
		} `json:"editor"`
	}
	if err := json.Unmarshal(contractRaw, &contract); err != nil {
		return loadedRuleAsset{}, false
	}
	if err := json.Unmarshal(configRaw, &config); err != nil {
		return loadedRuleAsset{}, false
	}
	inputs := make([]string, 0, len(contract.Inputs))
	portTypes := make(map[string]string, len(contract.Inputs))
	for _, p := range contract.Inputs {
		inputs = append(inputs, p.Name)
		portTypes[p.Name] = p.Type
	}
	joined := slices.Clone(config.Rule.Joined)
	if joined == nil {
		joined = []string{}
	}
	digest, err := hashJSON([]json.RawMessage{contractRaw, configRaw})
	if err != nil {
		return loadedRuleAsset{}, false
	}
	return loadedRuleAsset{
		DefinitionDigest: digest,
		Meta: SkeletonRuleMeta{
			ID:              id,
			Name:            cmp.Or(strings.TrimSpace(name), id),
			Version:         version,
			Status:          status,
			HostObject:      strings.TrimSpace(config.Rule.Host),
			JoinedRelations: joined,
			Inputs:          inputs,
			Severity:        cmp.Or(strings.TrimSpace(config.Rule.Severity), "MANUAL_REVIEW"),
			ActionRef:       strings.TrimSpace(config.Rule.ActionRef),
			Expression:      strings.TrimSpace(config.Editor.Expression),
		},
		PortTypes:  portTypes,
		Executable: status == "active",
	}, true
}

func entityOwnsProperty(model *schema.OntologyModel, entityType, propName string) (schema.PropertyDef, bool) {
	def, ok := model.EntityTypes[entityType]
	if !ok {
		return schema.PropertyDef{}, false
	}
	prop, exists := def.Properties[propName]
	return prop, exists
}

func relationEndpoints(model *schema.OntologyModel, rel schema.RelationDef) ([]string, []string) {
	expand := func(single string, many []string) []string {
		out := []string{}
		for _, item := range endpoints(single, many) {
			expanded := model.ExpandSubjectTypes(item)
			if len(expanded) > 0 {
				out = append(out, expanded...)
			} else if _, ok := model.EntityTypes[item]; ok {
				out = append(out, item)
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	return expand(rel.SourceEntity, rel.SourceTypes), expand(rel.TargetEntity, rel.TargetTypes)
}

func entityOneHopNeighbors(model *schema.OntologyModel, entityType string, allowedRelations []string) []string {
	neighbors := []string{}
	for _, rel := range model.Relations {
		if len(allowedRelations) > 0 && !slices.Contains(allowedRelations, rel.Type) {
			continue
		}
		srcs, dsts := relationEndpoints(model, rel)
		if slices.Contains(srcs, entityType) {
			neighbors = append(neighbors, dsts...)
		}
		if slices.Contains(dsts, entityType) {
			neighbors = append(neighbors, srcs...)
		}
	}
	slices.Sort(neighbors)
	return slices.Compact(neighbors)
}

func functionApplicableToEntity(model *schema.OntologyModel, entityType string, fn functions.Definition) bool {
	if fn.Spec.Mode == "ontology_query" {
		for _, in := range fn.Spec.Inputs {
			if in.ObjectTypeRef == entityType || slices.Contains(model.ExpandSubjectTypes(in.ObjectTypeRef), entityType) {
				return true
			}
		}
		return false
	}
	if len(fn.Spec.Inputs) == 0 {
		return false
	}
	neighbors := entityOneHopNeighbors(model, entityType, nil)
	local := 0
	for _, port := range fn.Spec.Inputs {
		if _, ok := entityOwnsProperty(model, entityType, port.Name); ok {
			local++
			continue
		}
		foundNeighbor := false
		for _, nb := range neighbors {
			if _, ok := entityOwnsProperty(model, nb, port.Name); ok {
				foundNeighbor = true
				break
			}
		}
		if !foundNeighbor {
			return false
		}
	}
	return local > 0
}

func ruleApplicableToEntity(model *schema.OntologyModel, entityType string, rule SkeletonRuleMeta) bool {
	if len(rule.Inputs) == 0 {
		return false
	}
	neighbors := entityOneHopNeighbors(model, entityType, rule.JoinedRelations)
	if rule.HostObject != "" && rule.HostObject != entityType && !slices.Contains(neighbors, rule.HostObject) {
		return false
	}
	local := 0
	for _, inputName := range rule.Inputs {
		if _, ok := entityOwnsProperty(model, entityType, inputName); ok {
			local++
			continue
		}
		foundNeighbor := false
		for _, nb := range neighbors {
			if _, ok := entityOwnsProperty(model, nb, inputName); ok {
				foundNeighbor = true
				break
			}
		}
		if !foundNeighbor {
			return false
		}
	}
	return local > 0
}

func (svc *Service) loadOntologyAssets(ctx context.Context, scope Scope, model *schema.OntologyModel, entityCounts, relCounts map[string]int) (*ontologyAssetBundle, error) {
	ns := ScopeNamespace(scope)
	sceneByEntity, err := svc.loadPublishedSceneByEntity(ctx, scope)
	if err != nil {
		return nil, err
	}
	bundle := &ontologyAssetBundle{
		Namespace:     ns,
		CalcFunctions: []functions.Definition{},
		AllFunctions:  []SkeletonFunctionMeta{},
		Rules:         []loadedRuleAsset{},
		SceneByEntity: sceneByEntity,
		Skeleton:      emptySkeleton(),
	}

	var rawFunctions []functions.Definition
	if svc.functions != nil {
		defs, err := svc.functions.List(ctx, ns)
		if err != nil {
			return nil, err
		}
		rawFunctions = defs
		slices.SortFunc(rawFunctions, func(a, b functions.Definition) int {
			return cmp.Compare(a.Spec.ID, b.Spec.ID)
		})
		for _, def := range rawFunctions {
			inputs := make([]string, 0, len(def.Spec.Inputs))
			for _, p := range def.Spec.Inputs {
				inputs = append(inputs, p.Name)
			}
			outName, outType := "", ""
			if len(def.Spec.Outputs) > 0 {
				outName = def.Spec.Outputs[0].Name
				outType = def.Spec.Outputs[0].Type
			}
			formula := strings.TrimSpace(def.Implementation.Source)
			if formula == "" {
				formula = strings.TrimPrefix(strings.TrimSpace(def.Spec.ImplementationRef), "expr://")
			}
			bundle.AllFunctions = append(bundle.AllFunctions, SkeletonFunctionMeta{
				ID:         def.Spec.ID,
				Name:       cmp.Or(def.Spec.Name, def.Spec.ID),
				Version:    def.Spec.Version,
				Mode:       def.Spec.Mode,
				Inputs:     inputs,
				Output:     outName,
				OutputType: outType,
				Formula:    formula,
			})
			if def.BindingStatus == "ready" && def.Spec.Deterministic && def.Spec.Mode == "calculation" &&
				def.Implementation.Kind == "expression" && len(def.Spec.Outputs) == 1 {
				bundle.CalcFunctions = append(bundle.CalcFunctions, def)
			}
		}
	}

	if svc.rules != nil {
		drafts, err := svc.rules.ListDrafts(ctx, ns)
		if err != nil {
			return nil, err
		}
		slices.SortFunc(drafts, func(a, b logicassets.Draft) int {
			return cmp.Compare(a.ID, b.ID)
		})
		for _, draft := range drafts {
			if draft.Implementation.Kind != "rule" {
				continue
			}
			active, err := svc.rules.GetActive(ctx, ns, draft.ID)
			if err == nil {
				ver, verErr := svc.rules.GetVersion(ctx, ns, draft.ID, active.Version)
				if verErr == nil && ver.Implementation.Kind == "rule" {
					if parsed, ok := parseRulePayload(ver.ID, ver.Name, ver.Version, "active", ver.Contract, ver.Implementation.Config); ok {
						bundle.Rules = append(bundle.Rules, parsed)
						continue
					}
				}
			} else if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
			if parsed, ok := parseRulePayload(draft.ID, draft.Name, "draft", "draft", draft.Contract, draft.Implementation.Config); ok {
				bundle.Rules = append(bundle.Rules, parsed)
			}
		}
	}

	// Build Skeleton.Interfaces
	entityInterfaces := map[string][]string{}
	sortedIfaces := slices.Clone(model.Interfaces)
	slices.SortFunc(sortedIfaces, func(a, b schema.InterfaceDef) int {
		return cmp.Compare(a.Name, b.Name)
	})
	for _, iface := range sortedIfaces {
		impls := make([]string, 0, len(iface.Implementations))
		totalCount := 0
		for _, impl := range iface.Implementations {
			if _, ok := model.EntityTypes[impl.EntityType]; ok {
				impls = append(impls, impl.EntityType)
				entityInterfaces[impl.EntityType] = append(entityInterfaces[impl.EntityType], iface.Name)
				totalCount += entityCounts[impl.EntityType]
			}
		}
		slices.Sort(impls)
		impls = slices.Compact(impls)
		sharedProps := make([]SkeletonPropertyMeta, 0, len(iface.SharedProperties))
		for _, sp := range iface.SharedProperties {
			sharedProps = append(sharedProps, SkeletonPropertyMeta{
				Key:      sp.Name,
				Label:    cmp.Or(fallbackInterfacePropLabels[sp.Name], sp.Name),
				Type:     sp.Type,
				Required: sp.Required,
				Numeric:  isNumericOntologyType(sp.Type),
				Enum:     []string{},
			})
		}
		bundle.Skeleton.Interfaces = append(bundle.Skeleton.Interfaces, SkeletonInterfaceMeta{
			Name:             iface.Name,
			Label:            cmp.Or(iface.Alias, iface.Name),
			Description:      iface.Description,
			Implementers:     impls,
			SharedProperties: sharedProps,
			Count:            totalCount,
		})
	}

	// Build Skeleton.Actions
	sortedActions := slices.Clone(model.Actions)
	slices.SortFunc(sortedActions, func(a, b schema.ActionDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	actionsByEntity := map[string][]string{}
	for _, act := range sortedActions {
		params := make([]SkeletonActionParamMeta, 0, len(act.Parameters))
		for _, p := range act.Parameters {
			params = append(params, SkeletonActionParamMeta{
				Name:     p.Name,
				Label:    cmp.Or(fallbackActionParamLabels[p.Name], p.Name),
				Type:     p.Type,
				Required: p.Required,
				Source:   p.Source,
			})
		}
		pre := slices.Clone(act.Preconditions)
		if pre == nil {
			pre = []string{}
		}
		targetTypes := model.ExpandSubjectTypes(act.TargetEntity)
		if len(targetTypes) == 0 {
			targetTypes = []string{act.TargetEntity}
		}
		sceneViewID := bundle.SceneByEntity[act.TargetEntity]
		for _, et := range targetTypes {
			actionsByEntity[et] = append(actionsByEntity[et], act.ID)
			if sceneViewID == "" {
				sceneViewID = bundle.SceneByEntity[et]
			}
		}
		bundle.Skeleton.Actions = append(bundle.Skeleton.Actions, SkeletonActionMeta{
			ID:               act.ID,
			Label:            cmp.Or(act.Alias, act.Name, act.ID),
			Description:      act.Description,
			TargetEntity:     act.TargetEntity,
			RequiresApproval: act.Governance.RequiresApproval,
			Preconditions:    pre,
			Parameters:       params,
			SceneViewID:      sceneViewID,
		})
	}

	// Build Skeleton.Functions & Rules
	bundle.Skeleton.Functions = bundle.AllFunctions
	for _, r := range bundle.Rules {
		bundle.Skeleton.Rules = append(bundle.Skeleton.Rules, r.Meta)
	}

	// Build Skeleton.EntityTypes
	for _, key := range slices.Sorted(maps.Keys(model.EntityTypes)) {
		def := model.EntityTypes[key]
		idFields := slices.Clone(def.IdentityFields)
		if idFields == nil {
			idFields = []string{}
		}
		props := make([]SkeletonPropertyMeta, 0, len(def.Properties))
		for _, propKey := range slices.Sorted(maps.Keys(def.Properties)) {
			propDef := def.Properties[propKey]
			if propDef.Type == "struct" || propDef.Type == "struct[]" {
				continue
			}
			enums := []string{}
			if propDef.Validation != nil && len(propDef.Validation.Enum) > 0 {
				enums = slices.Clone(propDef.Validation.Enum)
			}
			props = append(props, SkeletonPropertyMeta{
				Key:      propKey,
				Label:    cleanPropertyLabel(propDef, propKey),
				Type:     propDef.Type,
				Required: propDef.Required,
				Numeric:  isNumericOntologyType(propDef.Type),
				Identity: slices.Contains(idFields, propKey),
				Enum:     enums,
			})
		}
		ifaces := slices.Clone(entityInterfaces[key])
		if ifaces == nil {
			ifaces = []string{}
		}
		slices.Sort(ifaces)
		boundFns := []string{}
		for _, fn := range rawFunctions {
			if functionApplicableToEntity(model, key, fn) {
				boundFns = append(boundFns, fn.Spec.ID)
			}
		}
		boundRules := []string{}
		for _, r := range bundle.Rules {
			if ruleApplicableToEntity(model, key, r.Meta) {
				boundRules = append(boundRules, r.Meta.ID)
			}
		}
		boundActs := slices.Clone(actionsByEntity[key])
		if boundActs == nil {
			boundActs = []string{}
		}
		slices.Sort(boundActs)
		bundle.Skeleton.EntityTypes = append(bundle.Skeleton.EntityTypes, SkeletonEntityType{
			Key:            key,
			Label:          cmp.Or(def.Alias, key),
			Description:    cmp.Or(def.Description, def.NLDefinition),
			Count:          entityCounts[key],
			IdentityFields: idFields,
			Interfaces:     ifaces,
			Properties:     props,
			BoundFunctions: boundFns,
			BoundRules:     boundRules,
			BoundActions:   boundActs,
			SceneViewID:    bundle.SceneByEntity[key],
		})
	}

	// Build Skeleton.Relations
	sortedRels := slices.Clone(model.Relations)
	slices.SortFunc(sortedRels, func(a, b schema.RelationDef) int {
		return cmp.Compare(a.Type, b.Type)
	})
	for _, rel := range sortedRels {
		srcs, dsts := relationEndpoints(model, rel)
		weights := []string{}
		props := make([]SkeletonPropertyMeta, 0, len(rel.Properties))
		for _, rp := range rel.Properties {
			if rp.Type == "rate_bps" || strings.HasSuffix(rp.Name, "_bps") {
				weights = append(weights, rp.Name)
			}
			enums := slices.Clone(rp.Enum)
			if enums == nil {
				enums = []string{}
			}
			props = append(props, SkeletonPropertyMeta{
				Key:      rp.Name,
				Label:    cmp.Or(strings.TrimSpace(rp.Description), fallbackRelationPropLabels[rp.Name], rp.Name),
				Type:     rp.Type,
				Required: rp.Required,
				Numeric:  isNumericOntologyType(rp.Type),
				Enum:     enums,
			})
		}
		slices.Sort(weights)
		bundle.Skeleton.Relations = append(bundle.Skeleton.Relations, SkeletonRelationType{
			Key:          rel.Type,
			Label:        cmp.Or(rel.Alias, rel.Type),
			Description:  rel.Description,
			SourceTypes:  srcs,
			TargetTypes:  dsts,
			Cardinality:  cmp.Or(rel.Cardinality, "M:N"),
			ForwardLabel: cmp.Or(rel.ForwardLabel, rel.Alias),
			ReverseLabel: cmp.Or(rel.ReverseLabel, rel.Alias),
			HumanOnly:    model.IsHumanOnlyRelation(rel.Type),
			Count:        relCounts[rel.Type],
			WeightFields: weights,
			Properties:   props,
		})
	}

	return bundle, nil
}

func filterStepsByRelations(steps []step, allowedRelations []string) []step {
	if len(allowedRelations) == 0 {
		return steps
	}
	filtered := make([]step, 0, len(steps))
	for _, st := range steps {
		if st.edge != nil && slices.Contains(allowedRelations, st.edge.RelationType) {
			filtered = append(filtered, st)
		}
	}
	return filtered
}

func resolveNodeInputs(model *schema.OntologyModel, fullGraph GraphView, allSteps []step, node Node, inputNames, allowedRelations []string) (map[string]any, inputBasis) {
	var basis inputBasis
	resolved := make(map[string]any, len(inputNames))
	steps := filterStepsByRelations(allSteps, allowedRelations)
	complete := len(inputNames) > 0
	for _, name := range inputNames {
		if propDef, owns := entityOwnsProperty(model, node.EntityType, name); owns {
			val, exists := node.Properties[name]
			if !exists || val == nil || val == "" {
				complete = false
				continue
			}
			if name == "appraised_value_fen" {
				if num, ok := toInt64(val); !ok || num <= 0 {
					complete = false
					continue
				}
			} else if isNumericOntologyType(propDef.Type) {
				if _, ok := toInt64(val); !ok {
					complete = false
					continue
				}
			}
			resolved[name] = val
			continue
		}
		// Resolve from distinct 1-hop neighbors that declare this property in the Ontology model.
		seenNeighbor := map[string]bool{}
		neighborNodes := make([]Node, 0, len(steps))
		var neighborPropDef schema.PropertyDef
		for _, st := range steps {
			nb, ok := fullGraph.node(st.next)
			if !ok {
				continue
			}
			if pDef, owns := entityOwnsProperty(model, nb.EntityType, name); owns {
				basis.add(name, st.edge, nb, !seenNeighbor[st.next])
				if seenNeighbor[st.next] {
					continue
				}
				seenNeighbor[st.next] = true
				neighborNodes = append(neighborNodes, nb)
				neighborPropDef = pDef
			}
		}
		if len(neighborNodes) == 0 {
			complete = false
			continue
		}
		if neighborPropDef.Type == "money_fen" {
			var sum int64
			validCount := 0
			for _, nb := range neighborNodes {
				num, ok := toInt64(nb.Properties[name])
				if !ok || (name == "appraised_value_fen" && num <= 0) || num < 0 {
					complete = false
					break
				}
				var overflow bool
				sum, overflow = addSaturated(sum, num)
				if overflow {
					complete = false
					break
				}
				validCount++
			}
			if validCount == len(neighborNodes) && validCount > 0 {
				resolved[name] = sum
			} else {
				complete = false
			}
			continue
		}
		if name == "lien_rank" {
			var maxRank int64
			validCount := 0
			for _, nb := range neighborNodes {
				num, ok := toInt64(nb.Properties[name])
				if !ok || num <= 0 {
					complete = false
					break
				}
				if num > maxRank {
					maxRank = num
				}
				validCount++
			}
			if validCount == len(neighborNodes) && validCount > 0 {
				resolved[name] = maxRank
			} else {
				complete = false
			}
			continue
		}
		firstVal, ok := neighborNodes[0].Properties[name]
		if !ok || firstVal == nil || firstVal == "" {
			complete = false
			continue
		}
		consistent := true
		for _, nb := range neighborNodes[1:] {
			if nb.Properties[name] != firstVal {
				consistent = false
				break
			}
		}
		if !consistent {
			complete = false
			continue
		}
		resolved[name] = firstVal
	}
	basis.complete = complete
	return resolved, basis
}

func evalActionPrecondition(expr string, node Node, verdicts map[string]NodeRuleVerdict) (bool, string) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return true, ""
	}
	// Rule gate clauses: RULE_ID == true | RULE_ID == false | !RULE_ID | RULE_ID
	if lhs, rhs, ok := strings.Cut(trimmed, "=="); ok {
		key := strings.TrimSpace(lhs)
		val := strings.TrimSpace(rhs)
		if v, isRule := verdicts[key]; isRule {
			want := val == "true"
			if v.State != "violation" && v.State != "pass" {
				return false, key
			}
			return (v.State == "violation") == want, key
		}
		if strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'") && len(val) >= 2 {
			strVal := val[1 : len(val)-1]
			actual, _ := node.Properties[key].(string)
			return actual == strVal, ""
		}
		if numWant, err := strconv.ParseInt(val, 10, 64); err == nil {
			actual, ok := toInt64(node.Properties[key])
			return ok && actual == numWant, ""
		}
		if val == "true" || val == "false" {
			actual, ok := node.Properties[key].(bool)
			return ok && actual == (val == "true"), ""
		}
	}
	if lhs, rhs, ok := strings.Cut(trimmed, "!="); ok {
		key := strings.TrimSpace(lhs)
		val := strings.Trim(strings.TrimSpace(rhs), "'")
		actual := fmt.Sprint(node.Properties[key])
		return actual != val, ""
	}
	for _, op := range []string{">=", "<=", ">", "<"} {
		if lhs, rhs, ok := strings.Cut(trimmed, op); ok {
			key := strings.TrimSpace(lhs)
			want, err := strconv.ParseInt(strings.TrimSpace(rhs), 10, 64)
			if err != nil {
				return false, ""
			}
			actual, hasNum := toInt64(node.Properties[key])
			if !hasNum {
				return false, ""
			}
			switch op {
			case ">=":
				return actual >= want, ""
			case "<=":
				return actual <= want, ""
			case ">":
				return actual > want, ""
			case "<":
				return actual < want, ""
			}
		}
	}
	if strings.HasPrefix(trimmed, "!") {
		key := strings.TrimSpace(strings.TrimPrefix(trimmed, "!"))
		if v, isRule := verdicts[key]; isRule {
			return v.State == "pass", key
		}
		b, _ := node.Properties[key].(bool)
		return !b, ""
	}
	if v, isRule := verdicts[trimmed]; isRule {
		return v.State == "violation", trimmed
	}
	b, _ := node.Properties[trimmed].(bool)
	return b, ""
}

func computeEffectiveMitigationLimit(ctx context.Context, eval Evaluator, bundle *ontologyAssetBundle, fullGraph GraphView, allSteps []step, finance *schema.GraphReasoningFinance) (int64, bool) {
	var limitFn *functions.Definition
	if finance.LimitFunction != "" {
		for i := range bundle.CalcFunctions {
			if bundle.CalcFunctions[i].Spec.ID == finance.LimitFunction {
				limitFn = &bundle.CalcFunctions[i]
				break
			}
		}
		if limitFn == nil || eval == nil || len(limitFn.Spec.Outputs) != 1 {
			return 0, false
		}
	}
	steps := filterStepsByRelations(allSteps, []string{finance.MitigationRelation})
	seen := map[string]bool{}
	var totalLimit int64
	for _, st := range steps {
		if seen[st.next] {
			continue
		}
		asset, ok := fullGraph.node(st.next)
		if !ok || asset.EntityType != finance.MitigantEntity {
			continue
		}
		seen[st.next] = true
		appraised, okA := toInt64(asset.Properties[finance.MitigantValueProperty])
		capBps, okC := toInt64(asset.Properties[finance.MitigantCapProperty])
		if !okA || appraised <= 0 {
			return 0, false
		}
		if !okC {
			if _, present := asset.Properties[finance.MitigantCapProperty]; present {
				return 0, false
			}
			capBps = finance.DefaultCapBps
		}
		if capBps < 0 || capBps > 10000 {
			return 0, false
		}
		var assetLimit int64
		if eval != nil && limitFn != nil {
			out, err := eval.EvaluateFunction(ctx, bundle.Namespace, *limitFn, map[string]any{
				finance.MitigantValueProperty: appraised,
				finance.MitigantCapProperty:   capBps,
			})
			if err != nil {
				return 0, false
			}
			assetLimit, ok = toInt64(out[limitFn.Spec.Outputs[0].Name])
			if !ok || assetLimit < 0 {
				return 0, false
			}
		} else {
			var err error
			assetLimit, err = scaled(appraised, capBps, 10000)
			if err != nil {
				return 0, false
			}
		}
		var overflow bool
		totalLimit, overflow = addSaturated(totalLimit, assetLimit)
		if overflow {
			return 0, false
		}
	}
	return totalLimit, len(seen) > 0
}

func buildActionSuggestedParams(ctx context.Context, eval Evaluator, model *schema.OntologyModel, bundle *ontologyAssetBundle, fullGraph GraphView, allSteps []step, act schema.ActionDef, node Node) map[string]any {
	params := map[string]any{}
	switch act.ID {
	case "confirm_collateral_ltv_margin":
		finance := offeredSimulateFinance(model)
		if finance == nil {
			break
		}
		finance.WarnBps, finance.BreachBps, finance.DefaultCapBps = cmp.Or(finance.WarnBps, defaultWarnBps), cmp.Or(finance.BreachBps, defaultBreachBps), cmp.Or(finance.DefaultCapBps, defaultWarnBps)
		effectiveLimit, ok := computeEffectiveMitigationLimit(ctx, eval, bundle, fullGraph, allSteps, finance)
		if !ok {
			return params
		}
		nominal, _ := toInt64(node.Properties["nominal_amount_fen"])
		currentMargin, _ := toInt64(node.Properties["margin_ratio_bps"])
		adjusted := effectiveLimit
		marginBps := currentMargin
		if nominal > 0 && adjusted < nominal {
			needed, err := scaled(nominal-adjusted, 10000, nominal)
			if err == nil && needed > marginBps {
				marginBps = min(needed, 10000)
			}
		}
		params["adjusted_exposure_fen"] = adjusted
		params["supplement_margin_bps"] = marginBps
	case "freeze_lgfv_redline_facility":
		track, _ := node.Properties["track"].(string)
		params["verified_track"] = cmp.Or(track, "gov_platform")
		params["compliance_opinion"] = "命中政信平台隐性债务红线，冻结自动授信批复并转总行合规双签复核"
	case "request_lease_waiver_supplement":
		capBps, _ := toInt64(node.Properties["discount_cap_bps"])
		targetCap := int64(6000)
		if capBps > 0 && capBps < targetCap {
			targetCap = capBps
		}
		params["adjusted_discount_cap_bps"] = targetCap
		params["waiver_archive_no"] = "M78-SUPPLEMENT-REQ"
	default:
		for _, p := range act.Parameters {
			if _, prop, ok := strings.Cut(p.Source, "."); ok {
				if val, exists := node.Properties[prop]; exists {
					params[p.Name] = val
				}
			}
		}
	}
	return params
}

func (svc *Service) enrichNodeWithAdj(ctx context.Context, scope Scope, model *schema.OntologyModel, bundle *ontologyAssetBundle, fullGraph *graph, allAdj map[string][]step, node Node) Node {
	if fullGraph != nil && fullGraph.truncated {
		initNodeSlices(&node)
		node.RiskStatus = "missing_evidence"
		return node
	}
	initNodeSlices(&node)
	node.Interfaces = []string{}
	node.InterfaceProjections = []NodeInterfaceProjection{}
	node.FunctionMetrics = []NodeFunctionMetric{}
	node.RuleVerdicts = []NodeRuleVerdict{}
	node.CandidateActions = []NodeActionCandidate{}
	node.RiskStatus = "normal"
	node.PrimaryBadge = ""

	if model == nil || bundle == nil {
		return node
	}
	var nodeSteps []step
	if allAdj != nil {
		nodeSteps = allAdj[node.ID]
	} else if fullGraph != nil {
		nodeSteps = fullGraph.adjacency(nil, "both")[node.ID]
	}

	// 1. Project Ontology Interfaces implemented by this node's EntityType.
	for _, iface := range model.Interfaces {
		for _, impl := range iface.Implementations {
			if impl.EntityType != node.EntityType {
				continue
			}
			node.Interfaces = append(node.Interfaces, iface.Name)
			values := map[string]any{}
			for _, sp := range iface.SharedProperties {
				srcField := cmp.Or(impl.PropertyBindings[sp.Name], sp.Name)
				if v, ok := node.Properties[srcField]; ok {
					values[sp.Name] = v
				}
			}
			node.InterfaceProjections = append(node.InterfaceProjections, NodeInterfaceProjection{
				Interface: iface.Name,
				Label:     cmp.Or(iface.Alias, iface.Name),
				Values:    values,
			})
			break
		}
	}
	slices.Sort(node.Interfaces)
	slices.SortFunc(node.InterfaceProjections, func(a, b NodeInterfaceProjection) int {
		return cmp.Compare(a.Interface, b.Interface)
	})

	// 2. Evaluate deterministic Ontology Functions applicable to this node.
	for _, fn := range bundle.CalcFunctions {
		if !functionApplicableToEntity(model, node.EntityType, fn) {
			continue
		}
		inputNames := make([]string, 0, len(fn.Spec.Inputs))
		for _, p := range fn.Spec.Inputs {
			inputNames = append(inputNames, p.Name)
		}
		outPort := fn.Spec.Outputs[0]
		outType := outPort.Type
		formula := strings.TrimSpace(fn.Implementation.Source)
		inputs, basis := resolveNodeInputs(model, fullGraph, nodeSteps, node, inputNames, nil)
		metric := NodeFunctionMetric{basis: basis, version: fn.Spec.Version,
			FunctionID: fn.Spec.ID,
			Name:       cmp.Or(fn.Spec.Name, fn.Spec.ID),
			OutputKey:  outPort.Name,
			OutputType: outType,
			State:      "missing_evidence",
			Display:    "缺证停算",
			Formula:    formula,
			Inputs:     inputs,
		}
		if basis.complete && svc.eval != nil {
			outputs, err := svc.eval.EvaluateFunction(ctx, bundle.Namespace, fn, inputs)
			if err == nil {
				rawVal := outputs[outPort.Name]
				if intVal, ok := toInt64(rawVal); ok {
					metric.Value = intVal
				} else {
					metric.Value = rawVal
				}
				metric.State = "computed"
				metric.Display = formatMetricDisplay(metric.Value, outType)
			}
		}
		node.FunctionMetrics = append(node.FunctionMetrics, metric)
	}

	// 3. Evaluate Ontology Rule Logic applicable to this node (persist=false).
	verdictMap := map[string]NodeRuleVerdict{}
	hasViolation := false
	hasMissing := false
	actor := "user:" + cmp.Or(scope.User, "anonymous")
	for _, r := range bundle.Rules {
		if !ruleApplicableToEntity(model, node.EntityType, r.Meta) {
			continue
		}
		inputs, basis := resolveNodeInputs(model, fullGraph, nodeSteps, node, r.Meta.Inputs, r.Meta.JoinedRelations)
		verdict := NodeRuleVerdict{basis: basis,
			RuleID:     r.Meta.ID,
			Name:       r.Meta.Name,
			Version:    r.Meta.Version,
			State:      "missing_evidence",
			Severity:   r.Meta.Severity,
			ActionRef:  r.Meta.ActionRef,
			Expression: r.Meta.Expression,
			Inputs:     inputs,
		}
		switch {
		case !r.Executable:
			verdict.State = "inactive_draft"
			verdict.Summary = "规则草稿尚未激活发布，仅供建模预审，不参与阻断判决"
		case !basis.complete:
			verdict.State = "missing_evidence"
			verdict.Summary = "缺证停算：缺少必填实体属性或唯一关联事实，禁止按 0 折叠放行"
			hasMissing = true
		case svc.eval == nil:
			verdict.State = "missing_evidence"
			verdict.Summary = "规则求值引擎未装配"
			hasMissing = true
		default:
			matched, err := svc.eval.EvaluateRule(ctx, bundle.Namespace, r.Meta.ID, r.Meta.Version, actor, inputs)
			if err != nil {
				verdict.State = "missing_evidence"
				verdict.Summary = "规则求值异常，已停算复核"
				hasMissing = true
			} else if matched {
				verdict.State = "violation"
				verdict.Summary = cmp.Or(r.Meta.ActionRef, r.Meta.Name+" 命中风险拦截条件")
				hasViolation = true
				if node.PrimaryBadge == "" {
					node.PrimaryBadge = shortViolationBadge(r.Meta, node.FunctionMetrics)
				}
			} else {
				verdict.State = "pass"
				verdict.Summary = r.Meta.Name + " 核验通过"
			}
		}
		verdictMap[verdict.RuleID] = verdict
		node.RuleVerdicts = append(node.RuleVerdicts, verdict)
	}
	if hasViolation {
		node.RiskStatus = "violation"
	} else if hasMissing {
		node.RiskStatus = "missing_evidence"
	}

	// 4. Match Ontology Actions whose target matches this node and preconditions hold.
	sortedActions := slices.Clone(model.Actions)
	slices.SortFunc(sortedActions, func(a, b schema.ActionDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	for _, act := range sortedActions {
		targets := model.ExpandSubjectTypes(act.TargetEntity)
		if act.TargetEntity != node.EntityType && !slices.Contains(targets, node.EntityType) {
			continue
		}
		allReady := true
		triggerRule := ""
		for _, pre := range act.Preconditions {
			ok, ruleRef := evalActionPrecondition(pre, node, verdictMap)
			if ruleRef != "" && triggerRule == "" {
				triggerRule = ruleRef
			}
			if !ok {
				allReady = false
			}
		}
		if !allReady {
			continue
		}
		suggested := buildActionSuggestedParams(ctx, svc.eval, model, bundle, fullGraph, nodeSteps, act, node)
		reason := cmp.Or(act.Description, "满足本体行动前置条件，可发起模拟验证或转办案台审批")
		if triggerRule != "" {
			if v, ok := verdictMap[triggerRule]; ok && v.Summary != "" {
				reason = fmt.Sprintf("因 %s 命中（%s），触发受控修复行动", v.Name, v.Severity)
			}
		}
		node.CandidateActions = append(node.CandidateActions, NodeActionCandidate{
			ActionID:            act.ID,
			Label:               cmp.Or(act.Alias, act.Name, act.ID),
			Description:         act.Description,
			RequiresApproval:    act.Governance.RequiresApproval,
			Ready:               true,
			TriggerRuleID:       triggerRule,
			Reason:              reason,
			SuggestedParameters: suggested,
			SceneViewID:         bundle.SceneByEntity[node.EntityType],
		})
	}

	return node
}

func shortViolationBadge(rule SkeletonRuleMeta, metrics []NodeFunctionMetric) string {
	switch rule.ID {
	case "RULE_FACILITY_COLLATERAL_LTV":
		for _, m := range metrics {
			if m.FunctionID == "calc_collateral_ltv_bps" && m.State == "computed" {
				if bps, ok := toInt64(m.Value); ok {
					return "阻断: LTV " + strings.TrimSuffix(big.NewRat(bps, 100).FloatString(2), ".00") + "%"
				}
			}
		}
		return "阻断: LTV 超限"
	case "RULE_CORP_LGFV_REDLINE":
		return "红线: 政信隐债"
	case "RULE_MFG_NET_ASSETS_GATE":
		return "复核: 净资产准入"
	default:
		switch rule.Severity {
		case "HIGH_REDLINE":
			return "红线拦截"
		case "BLOCK_APPROVAL":
			return "阻断审批"
		default:
			return "待人工复核"
		}
	}
}

func (svc *Service) enrichSubgraph(ctx context.Context, scope Scope, model *schema.OntologyModel, bundle *ontologyAssetBundle, fullGraph *graph, sub *Subgraph) {
	if sub == nil {
		return
	}
	var allAdj map[string][]step
	if fullGraph != nil {
		sub.Truncated = sub.Truncated || fullGraph.truncated
		allAdj = fullGraph.adjacency(nil, "both")
	}
	for i := range sub.Nodes {
		sub.Nodes[i] = svc.enrichNodeWithAdj(ctx, scope, model, bundle, fullGraph, allAdj, sub.Nodes[i])
	}
	for i := range sub.Edges {
		sub.Edges[i].HumanOnly = model != nil && model.IsHumanOnlyRelation(sub.Edges[i].RelationType)
	}
}

func (svc *Service) enrichNodeSlice(ctx context.Context, scope Scope, model *schema.OntologyModel, bundle *ontologyAssetBundle, fullGraph *graph, nodes []Node) []Node {
	if len(nodes) == 0 {
		return nodes
	}
	var allAdj map[string][]step
	if fullGraph != nil {
		allAdj = fullGraph.adjacency(nil, "both")
	}
	for i := range nodes {
		nodes[i] = svc.enrichNodeWithAdj(ctx, scope, model, bundle, fullGraph, allAdj, nodes[i])
	}
	return nodes
}
