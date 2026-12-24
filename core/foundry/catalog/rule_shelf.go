package catalog

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"dintal.io/harvest/foundry/snapshot"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const (
	RuleAssetLogic  = "logic"
	RuleAssetPolicy = "policy"
	RuleAssetAction = "action"
)

// RuleShelfService projects the active immutable Solution snapshot into the
// Rule Center. Visibility is controlled by SemanticContract exports, not by
// every asset that happened to be included in a DomainRelease.
type RuleShelfService struct {
	snapshot snapshot.Provider
}

func NewRuleShelfService(snapshot snapshot.Provider) *RuleShelfService {
	return &RuleShelfService{snapshot: snapshot}
}

type RuleShelfParams struct {
	AssetType string
	Keyword   string
	Page      int
	PageSize  int
}

type RuleShelfSolutionSource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	ContentHash string `json:"content_hash"`
}

type RuleShelfDomainSource struct {
	Ref      string `json:"ref"`
	Domain   string `json:"domain"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Contract string `json:"contract"`
	Digest   string `json:"digest"`
}

type RuleShelfSource struct {
	Solution RuleShelfSolutionSource `json:"solution"`
	Domains  []RuleShelfDomainSource `json:"domains"`
}

type RuleShelfSummary struct {
	Logic    int `json:"logic"`
	Policies int `json:"policies"`
	Actions  int `json:"actions"`
	Total    int `json:"total"`
}

type RuleShelfItem struct {
	AssetType        string                `json:"asset_type"`
	AssetRef         string                `json:"asset_ref"`
	ID               string                `json:"id"`
	Name             string                `json:"name"`
	Version          string                `json:"version"`
	Status           string                `json:"status"`
	Domain           string                `json:"domain"`
	DomainRef        string                `json:"domain_ref"`
	DomainVersion    string                `json:"domain_version"`
	ReleaseStatus    string                `json:"release_status"`
	Contract         string                `json:"contract"`
	Intent           string                `json:"intent,omitempty"`
	IntentRevision   string                `json:"intent_revision,omitempty"`
	Implementation   string                `json:"implementation,omitempty"`
	Resolution       string                `json:"resolution,omitempty"`
	Expression       string                `json:"expression,omitempty"`
	Inputs           []schema.LogicPortDef `json:"inputs,omitempty"`
	Output           *schema.LogicPortDef  `json:"output,omitempty"`
	AppliesTo        string                `json:"applies_to,omitempty"`
	Runnable         bool                  `json:"runnable"`
	RunnableReason   string                `json:"runnable_reason,omitempty"`
	Rules            []string              `json:"rules,omitempty"`
	TargetEntity     string                `json:"target_entity,omitempty"`
	Preconditions    []string              `json:"preconditions,omitempty"`
	Effects          []string              `json:"effects,omitempty"`
	RequiresApproval bool                  `json:"requires_approval,omitempty"`
}

type RuleShelfResponse struct {
	Source   RuleShelfSource  `json:"source"`
	Summary  RuleShelfSummary `json:"summary"`
	Items    []RuleShelfItem  `json:"items"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

func (s *RuleShelfService) List(_ context.Context, params RuleShelfParams) (*RuleShelfResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("rule shelf: ontology snapshot is nil")
	}
	if model.Source == nil || model.Source.Kind != "solution" || len(model.Source.DomainReleases) == 0 {
		return nil, fmt.Errorf("rule shelf: active snapshot has no verified Solution release provenance")
	}

	assetType := strings.TrimSpace(params.AssetType)
	if assetType == "" {
		assetType = RuleAssetLogic
	}
	if assetType != RuleAssetLogic && assetType != RuleAssetPolicy && assetType != RuleAssetAction {
		return nil, fmt.Errorf("rule shelf: unsupported asset type %q", assetType)
	}

	source := buildRuleShelfSource(model.Source)
	summary := summarizeRuleExports(model.Source.DomainReleases)
	items, err := buildRuleShelfItems(model, assetType)
	if err != nil {
		return nil, err
	}
	keyword := strings.ToLower(strings.TrimSpace(params.Keyword))
	if keyword != "" {
		filtered := make([]RuleShelfItem, 0, len(items))
		for _, item := range items {
			if ruleShelfItemMatches(item, keyword) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name == items[j].Name {
			return items[i].ID < items[j].ID
		}
		return items[i].Name < items[j].Name
	})

	page, pageSize := normalizeRuleShelfPage(params.Page, params.PageSize)
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		items = []RuleShelfItem{}
	} else {
		end := start + pageSize
		if end > total {
			end = total
		}
		items = items[start:end]
	}

	return &RuleShelfResponse{
		Source: source, Summary: summary, Items: items, Total: total, Page: page, PageSize: pageSize,
	}, nil
}

func buildRuleShelfSource(source *schema.ModelSourceDef) RuleShelfSource {
	domains := make([]RuleShelfDomainSource, 0, len(source.DomainReleases))
	for _, release := range source.DomainReleases {
		domains = append(domains, RuleShelfDomainSource{
			Ref: release.Ref, Domain: release.Domain, Version: release.Version, Status: release.Status,
			Contract: release.Contract, Digest: release.Digest,
		})
	}
	return RuleShelfSource{
		Solution: RuleShelfSolutionSource{
			ID: source.SolutionID, Name: source.SolutionName, Version: source.SolutionVersion,
			Status: source.SolutionStatus, ContentHash: source.ContentHash,
		},
		Domains: domains,
	}
}

func summarizeRuleExports(releases []schema.DomainReleaseDef) RuleShelfSummary {
	var summary RuleShelfSummary
	for _, release := range releases {
		summary.Logic += len(release.Exports.Logic)
		summary.Policies += len(release.Exports.Policies)
		summary.Actions += len(release.Exports.Actions)
	}
	summary.Total = summary.Logic + summary.Policies + summary.Actions
	return summary
}

func buildRuleShelfItems(model *schema.OntologyModel, assetType string) ([]RuleShelfItem, error) {
	logicByID := make(map[string]schema.LogicDef, len(model.Logic))
	for _, logic := range model.Logic {
		logicByID[logic.ID] = logic
	}
	policyByID := make(map[string]schema.PolicyPack, len(model.PolicyPacks))
	for _, policy := range model.PolicyPacks {
		policyByID[policy.ID] = policy
	}
	actionByID := make(map[string]schema.ActionDef, len(model.Actions))
	for _, action := range model.Actions {
		actionByID[action.ID] = action
	}

	items := []RuleShelfItem{}
	for _, release := range model.Source.DomainReleases {
		switch assetType {
		case RuleAssetLogic:
			for _, id := range release.Exports.Logic {
				logic, ok := logicByID[id]
				if !ok {
					return nil, fmt.Errorf("rule shelf: contract exports missing logic %q", id)
				}
				runnable, reason := ruleShelfLogicRunnable(logic)
				items = append(items, RuleShelfItem{
					AssetType: RuleAssetLogic, AssetRef: versionedRuleRef(RuleAssetLogic, logic.ID, logic.Version),
					ID: logic.ID, Name: logic.Name, Version: logic.Version, Status: defaultRuleShelfString(logic.Status, "active"),
					Domain: release.Domain, DomainRef: release.Ref, DomainVersion: release.Version,
					ReleaseStatus: release.Status, Contract: release.Contract, Intent: logic.Intent,
					IntentRevision: schema.LogicIntentRevision(logic.Intent), Implementation: logic.Implementation,
					Resolution: logic.Resolution.Kind, Expression: logic.Expression, Inputs: nonNilLogicPorts(logic.Inputs),
					Output: logic.Output, AppliesTo: logic.AppliesTo, Runnable: runnable, RunnableReason: reason,
				})
			}
		case RuleAssetPolicy:
			for _, id := range release.Exports.Policies {
				policy, ok := policyByID[id]
				if !ok {
					return nil, fmt.Errorf("rule shelf: contract exports missing policy %q", id)
				}
				items = append(items, RuleShelfItem{
					AssetType: RuleAssetPolicy, AssetRef: versionedRuleRef(RuleAssetPolicy, policy.ID, policy.Version),
					ID: policy.ID, Name: policy.Name, Version: policy.Version, Status: defaultRuleShelfString(policy.Status, "active"),
					Domain: release.Domain, DomainRef: release.Ref, DomainVersion: release.Version,
					ReleaseStatus: release.Status, Contract: release.Contract, Rules: policyPackClauses(policy, logicByID),
				})
			}
		case RuleAssetAction:
			for _, id := range release.Exports.Actions {
				action, ok := actionByID[id]
				if !ok {
					return nil, fmt.Errorf("rule shelf: contract exports missing action %q", id)
				}
				effects := make([]string, 0, len(action.Effects))
				for _, effect := range action.Effects {
					effects = append(effects, effect.Expression)
				}
				items = append(items, RuleShelfItem{
					AssetType: RuleAssetAction, AssetRef: versionedRuleRef(RuleAssetAction, action.ID, action.Version),
					ID: action.ID, Name: action.Name, Version: action.Version, Status: defaultRuleShelfString(action.Status, "active"),
					Domain: release.Domain, DomainRef: release.Ref, DomainVersion: release.Version,
					ReleaseStatus: release.Status, Contract: release.Contract, TargetEntity: action.TargetEntity,
					Preconditions: nonNilRuleShelfSlice(action.Preconditions), Effects: effects,
					RequiresApproval: action.Governance.RequiresApproval,
				})
			}
		}
	}
	return items, nil
}

// policyPackClauses 把策略包成员 Logic 的 intent 还原为可读条款。
func policyPackClauses(pack schema.PolicyPack, logicByID map[string]schema.LogicDef) []string {
	clauses := make([]string, 0, len(pack.LogicRefs))
	for _, ref := range pack.LogicRefs {
		if logic, ok := logicByID[ref]; ok {
			clauses = append(clauses, logic.Intent)
		}
	}
	return clauses
}

func ruleShelfLogicRunnable(logic schema.LogicDef) (bool, string) {
	if logic.Resolution.Kind != schema.ResolutionDeterministic && logic.Resolution.Kind != schema.ResolutionHybrid {
		return false, "requires_reasoning_runtime"
	}
	if logic.LogicType == "calculation" && strings.TrimSpace(logic.Expression) != "" {
		return true, ""
	}
	if logic.Condition != nil {
		return true, ""
	}
	return false, "implementation_not_available"
}

func versionedRuleRef(assetType, id, version string) string {
	ref := assetType + "://" + id
	if version != "" {
		ref += "@" + version
	}
	return ref
}

func normalizeRuleShelfPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize != 10 && pageSize != 20 && pageSize != 30 {
		pageSize = 10
	}
	return page, pageSize
}

func nonNilLogicPorts(ports []schema.LogicPortDef) []schema.LogicPortDef {
	if ports == nil {
		return []schema.LogicPortDef{}
	}
	return ports
}

func ruleShelfItemMatches(item RuleShelfItem, keyword string) bool {
	values := []string{item.ID, item.Name, item.Intent, item.AssetRef, strings.Join(item.Rules, " "), strings.Join(item.Preconditions, " ")}
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), keyword) {
			return true
		}
	}
	return false
}

func defaultRuleShelfString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func nonNilRuleShelfSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
