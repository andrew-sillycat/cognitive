// Build a new disposable Supabase project from the embedded synthetic ledger only.
package main

import (
	"context"
	"embed"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/skills"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
)

//go:embed *.csv
var data embed.FS

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func rows(file, header string) [][]string {
	f, err := data.Open(file)
	check(err)
	defer f.Close()
	r, err := csv.NewReader(f).ReadAll()
	check(err)
	if len(r) < 2 || strings.Join(r[0], ",") != header {
		log.Fatal(file)
	}
	return r[1:]
}

func extraObjectProps(id string) map[string]any {
	switch id {
	case "ORG-A":
		return map[string]any{
			"is_lgfv":          false,
			"track":            "manufacturing",
			"ownership_nature": "private",
			"net_assets_fen":   int64(8500000000),
		}
	case "ORG-B":
		return map[string]any{
			"is_lgfv":          true,
			"track":            "gov_platform",
			"ownership_nature": "state_owned",
			"net_assets_fen":   int64(3200000000),
		}
	case "ORG-C":
		return map[string]any{
			"is_lgfv":          false,
			"track":            "trading",
			"ownership_nature": "private",
			"net_assets_fen":   int64(1800000000),
		}
	case "PER-A":
		return map[string]any{
			"masked_name":        "林甲",
			"credit_overdue_cnt": 0,
			"net_worth_fen":      int64(2600000000),
		}
	case "PER-B":
		return map[string]any{
			"masked_name":        "林乙",
			"credit_overdue_cnt": 0,
			"net_worth_fen":      int64(1400000000),
		}
	case "FIN-A", "FIN-B":
		return map[string]any{
			"provenance": map[string]any{
				"facility_id": "M40 · 融资申请表 1 页", "scope": "M40 · 融资申请表 1 页",
				"exposure_amount_fen": sceneview.EvidenceAnchor{Code: "M41", Title: "融资敞口测算表", Page: 2, Locator: "表 1 风险敞口", Quote: "本笔敞口 4,500 万元"},
				"nominal_amount_fen":  "M40 · 融资申请表 2 页", "margin_ratio_bps": "M41 · 保证金测算表 2 页",
			},
			"scope":               "apply_this_case",
			"exposure_amount_fen": int64(4500000000),
			"nominal_amount_fen":  int64(5000000000),
			"margin_ratio_bps":    2000,
		}
	case "ASSET-A":
		return map[string]any{
			"lease_info": map[string]any{"is_leased": true, "lessee_name": "样例·星桥供应链", "lease_end_date": "2028-12-31", "has_waiver_letter": false},
			"provenance": map[string]any{
				"asset_cert_no": "M51 · 不动产权证书 1 页", "lien_rank": "M57 · 抵押登记 2 页", "discount_cap_bps": "M56 · 折扣上限 4 页",
				"appraised_value_fen":  sceneview.EvidenceAnchor{Code: "M56", Title: "押品评估报告底稿", Page: 3, Locator: "表 2-1 评估净值栏", Quote: "厂房评估净值 6,000 万元"},
				"lease_info.is_leased": "M77 · 厂房租约 1 页", "lease_info.lessee_name": "M77 · 厂房租约 1 页", "lease_info.lease_end_date": "M77 · 厂房租约 2 页", "lease_info.has_waiver_letter": "M78 · 破租承诺函未收齐",
			},
			"collateral_kind":     "industrial_plant",
			"appraised_value_fen": int64(6000000000),
			"discount_cap_bps":    7000,
			"lien_rank":           1,
		}
	case "ASSET-B":
		return map[string]any{
			"collateral_kind": "commercial_realty", "appraised_value_fen": int64(2400000000), "discount_cap_bps": 6000, "lien_rank": 2,
			"lease_info": map[string]any{"is_leased": true, "lessee_name": "样例·青川制造", "lease_end_date": "2027-12-31", "has_waiver_letter": true},
			"evidence":   map[string]string{"asset_cert_no": "M51 · 不动产权证书 2 页", "appraised_value_fen": "M56 · 商铺评估底稿 4 页", "lien_rank": "M57 · 抵押登记 3 页", "lease_info.is_leased": "M77 · 商铺租约 1 页", "lease_info.has_waiver_letter": "M78 · 破租承诺函 1 页"},
		}
	case "CON-A":
		return map[string]any{
			"contract_kind":   "procurement",
			"amount_fen":      int64(850000000),
			"settlement_mode": "银行承兑汇票+电汇",
		}
	default:
		return nil
	}
}

type seededRuleSpec struct {
	ID       string
	Name     string
	Purpose  string
	Inputs   []schema.LogicPortDef
	Expr     string
	Meta     map[string]any
	Activate bool
}

func seedRuleLogicAssets(ctx context.Context, logicStore *logicassets.Store, space string) {
	rt := &logicruntime.Runtime{Store: logicStore}

	specs := []seededRuleSpec{
		{
			ID:      "RULE_CORP_LGFV_REDLINE",
			Name:    "政信平台隐性债务红线拦截",
			Purpose: "识别具备政信园区平台特征或净资产未达准入基线的融资主体，触发隐性债务合规审查并阻断自动授信批复。",
			Inputs: []schema.LogicPortDef{
				{Name: "is_lgfv", Type: "Boolean", Required: true},
				{Name: "track", Type: "String", Required: true},
				{Name: "net_assets_fen", Type: "Number", Required: true},
			},
			Expr:     "is_lgfv == true && (track == 'gov_platform' || net_assets_fen < 5000000000)",
			Activate: true,
			Meta: map[string]any{
				"logicType":       "risk",
				"hostObject":      "Organization",
				"joinedRelations": []string{"external_guarantee"},
				"severity":        "HIGH_REDLINE",
				"actionRef":       "冻结自动批复 · 触发总行授信合规双签复核",
				"prohibition":     "不得仅凭工商字号包含建投/园区字样判定平台属性，须以财政隐债名录与审计附注底稿为准",
				"reviewWhen":      "财政补贴收入占比或平台退出名单口径存在跨源冲突时，强制转人工双签复核",
				"requiredFields":  []string{"is_lgfv", "track", "net_assets_fen"},
				"rootGroup": map[string]any{
					"id":         "g_root_lgfv",
					"kind":       "group",
					"combinator": "all",
					"items": []any{
						map[string]any{
							"id":       "c_lgfv_flag",
							"kind":     "condition",
							"mode":     "property",
							"field":    "is_lgfv",
							"lhsExpr":  "",
							"operator": "eq",
							"value":    "true",
						},
						map[string]any{
							"id":         "g_sub_lgfv",
							"kind":       "group",
							"combinator": "any",
							"items": []any{
								map[string]any{
									"id":       "c_track_gov",
									"kind":     "condition",
									"mode":     "property",
									"field":    "track",
									"lhsExpr":  "",
									"operator": "eq",
									"value":    "gov_platform",
								},
								map[string]any{
									"id":       "c_net_assets",
									"kind":     "condition",
									"mode":     "property",
									"field":    "net_assets_fen",
									"lhsExpr":  "",
									"operator": "lt",
									"value":    "5000000000",
								},
							},
						},
					},
				},
			},
		},
		{
			ID:      "RULE_FACILITY_COLLATERAL_LTV",
			Name:    "押品评估净值敞口覆盖率 (LTV) 校验",
			Purpose: "跨抵质押物与融资债务项联合校验抵质押率（风险敞口/评估净值），超过 7000 bps (70%) 时拦截放款并要求补足增信。",
			Inputs: []schema.LogicPortDef{
				{Name: "exposure_amount_fen", Type: "Number", Required: true},
				{Name: "appraised_value_fen", Type: "Number", Required: true},
				{Name: "lien_rank", Type: "Number", Required: true},
			},
			Expr:     "exposure_amount_fen * 10000 / max(1, appraised_value_fen) > 7000 && lien_rank >= 1",
			Activate: true,
			Meta: map[string]any{
				"logicType":       "validation",
				"hostObject":      "CollateralAsset",
				"joinedRelations": []string{"facility_mitigation"},
				"severity":        "BLOCK_APPROVAL",
				"actionRef":       "阻断放款出账 · 要求追加保证金或补充合格押品",
				"prohibition":     "禁止将未经第三方评估报告(M56)核验的账面原值直接折算为可抵质押评估净值",
				"reviewWhen":      "押品存在先顺位他项权或评估报告距今超过12个月时，转押品审查岗人工重估",
				"requiredFields":  []string{"appraised_value_fen", "exposure_amount_fen"},
				"rootGroup": map[string]any{
					"id":         "g_root_ltv",
					"kind":       "group",
					"combinator": "all",
					"items": []any{
						map[string]any{
							"id":       "c_ltv_expr",
							"kind":     "condition",
							"mode":     "expression",
							"field":    "appraised_value_fen",
							"lhsExpr":  "exposure_amount_fen * 10000 / max(1, appraised_value_fen)",
							"operator": "gt",
							"value":    "7000",
						},
						map[string]any{
							"id":       "c_lien_rank",
							"kind":     "condition",
							"mode":     "property",
							"field":    "lien_rank",
							"lhsExpr":  "",
							"operator": "gte",
							"value":    "1",
						},
					},
				},
			},
		},
		{
			ID:      "RULE_LEASE_WAIVER_TRIGGER",
			Name:    "工业厂房抵质押触发破租承诺核查",
			Purpose: "针对已出租工业厂房押品且最高抵质押率达到 65% 及以上的授信方案，自动派发承租人破租承诺函补件核查任务。",
			Inputs: []schema.LogicPortDef{
				{Name: "collateral_kind", Type: "String", Required: true},
				{Name: "discount_cap_bps", Type: "Number", Required: true},
			},
			Expr:     "collateral_kind == 'industrial_plant' && discount_cap_bps >= 6500",
			Activate: false,
			Meta: map[string]any{
				"logicType":       "trigger",
				"hostObject":      "CollateralAsset",
				"joinedRelations": []string{"asset_lease"},
				"severity":        "TRIGGER_ACTION",
				"actionRef":       "派发尽调补件任务 · 核收承租方放弃优先购买权及破租承诺函(M78)",
				"prohibition":     "不得在未核实租赁合同备案时间与抵押登记先后顺序前豁免破租承诺函",
				"reviewWhen":      "承租方为集团关联企业或存在长租一次性付清条款时，升级法务合规岗会签",
				"requiredFields":  []string{"collateral_kind", "discount_cap_bps"},
				"rootGroup": map[string]any{
					"id":         "g_root_lease",
					"kind":       "group",
					"combinator": "all",
					"items": []any{
						map[string]any{
							"id":       "c_plant_kind",
							"kind":     "condition",
							"mode":     "property",
							"field":    "collateral_kind",
							"lhsExpr":  "",
							"operator": "eq",
							"value":    "industrial_plant",
						},
						map[string]any{
							"id":       "c_cap_bps",
							"kind":     "condition",
							"mode":     "property",
							"field":    "discount_cap_bps",
							"lhsExpr":  "",
							"operator": "gte",
							"value":    "6500",
						},
					},
				},
			},
		},
		{
			ID:      "RULE_MFG_NET_ASSETS_GATE",
			Name:    "民营授信主体净资产规模准入约束",
			Purpose: "校验民营授信申请及关联担保主体的最近一期经审计净资产规模，低于 3000 万元时强制要求实控人连带责任保证。",
			Inputs: []schema.LogicPortDef{
				{Name: "ownership_nature", Type: "String", Required: true},
				{Name: "net_assets_fen", Type: "Number", Required: true},
			},
			Expr:     "ownership_nature == 'private' && net_assets_fen < 3000000000",
			Activate: true,
			Meta: map[string]any{
				"logicType":       "constraint",
				"hostObject":      "Organization",
				"joinedRelations": []string{"credit_obligation"},
				"severity":        "MANUAL_REVIEW",
				"actionRef":       "转人工审查 · 强制绑定实际控制人及配偶连带责任保证担保",
				"prohibition":     "禁止采用未经审计且未附纳税申报表佐证的自编管理报表净资产替代底稿值",
				"reviewWhen":      "近12个月内存在突击增资但实缴出资验资凭证缺失时，转尽调主责任人现场核查",
				"requiredFields":  []string{"ownership_nature", "net_assets_fen"},
				"rootGroup": map[string]any{
					"id":         "g_root_mfg",
					"kind":       "group",
					"combinator": "all",
					"items": []any{
						map[string]any{
							"id":       "c_private",
							"kind":     "condition",
							"mode":     "property",
							"field":    "ownership_nature",
							"lhsExpr":  "",
							"operator": "eq",
							"value":    "private",
						},
						map[string]any{
							"id":       "c_min_net",
							"kind":     "condition",
							"mode":     "property",
							"field":    "net_assets_fen",
							"lhsExpr":  "",
							"operator": "lt",
							"value":    "3000000000",
						},
					},
				},
			},
		},
	}

	for _, s := range specs {
		contractBytes, err := json.Marshal(map[string]any{
			"inputs": s.Inputs,
			"output": schema.LogicPortDef{
				Name:        "matched",
				Type:        "Boolean",
				Description: fmt.Sprintf("%v · %v", s.Meta["severity"], s.Meta["actionRef"]),
			},
		})
		check(err)
		cfgBytes, err := json.Marshal(map[string]any{
			"editor": map[string]any{
				"ruleMode":         "expression",
				"expression":       s.Expr,
				"rules":            []any{},
				"complexCondition": false,
				"evidence":         []string{},
			},
			"ruleLogic": s.Meta,
		})
		check(err)
		draft, err := logicStore.SaveDraft(ctx, space, "credit-seeder", logicassets.Draft{
			Definition: logicassets.Definition{
				ID:       s.ID,
				Name:     s.Name,
				Purpose:  s.Purpose,
				Contract: contractBytes,
				Implementation: logicassets.Implementation{
					Kind:   "rule",
					Config: cfgBytes,
				},
				Tests: json.RawMessage(`{"cases":[]}`),
			},
		})
		check(err)
		if s.Activate {
			_, err = logicStore.SaveVersion(ctx, space, s.ID, "credit-seeder", "1.0.0", draft.Revision)
			check(err)
			_, err = rt.Activate(ctx, space, s.ID, "1.0.0", 0)
			check(err)
		}
	}

	runRes, err := rt.Run(ctx, space, "RULE_CORP_LGFV_REDLINE", "credit-seeder", map[string]any{
		"is_lgfv":        true,
		"track":          "gov_platform",
		"net_assets_fen": 3200000000,
	})
	check(err)
	if runRes.Status != "completed" || runRes.Output != true {
		log.Fatalf("unexpected seeded rule evaluation: status=%s output=%v err=%s", runRes.Status, runRes.Output, runRes.Error)
	}
}

func boolPtr(v bool) *bool { return &v }

func seedActionContracts(ctx context.Context, design *ontologydesign.Service, tenant string, doc *ontologydesign.Document) *ontologydesign.Document {
	changes := []ontologydesign.Change{
		{
			Kind:              "action",
			Action:            "create",
			Key:               "confirm_collateral_ltv_margin",
			Label:             "核定押品增信与保证金补足",
			Description:       "当押品评估净值敞口覆盖率（LTV）超阈值命中时，经双签审批核定补充保证金比例并下调存续风险敞口。",
			TargetEntity:      "CreditFacility",
			SkillID:           "credit.confirm_ltv_margin",
			RequiresApproval:  boolPtr(true),
			AllowedActorKinds: []string{"human", "deterministic_pipeline"},
			Parameters: []ontologydesign.ActionParameter{
				{Name: "supplement_margin_bps", Type: "rate_bps", Required: true, Source: "CreditFacility.margin_ratio_bps"},
				{Name: "adjusted_exposure_fen", Type: "money_fen", Required: true, Source: "CreditFacility.exposure_amount_fen"},
			},
			Preconditions: []string{
				"RULE_FACILITY_COLLATERAL_LTV == true",
				"exposure_amount_fen > 0",
			},
			Effects: []ontologydesign.ActionEffect{
				{EffectType: "update_property", Target: "CreditFacility.margin_ratio_bps", Expression: "params.supplement_margin_bps"},
				{EffectType: "update_property", Target: "CreditFacility.exposure_amount_fen", Expression: "params.adjusted_exposure_fen"},
			},
			StateTransitions: []ontologydesign.ActionStateTransition{
				{ObjectType: "CreditFacility", Property: "scope", From: "apply_this_case", To: "our_bank_existing"},
			},
		},
		{
			Kind:              "action",
			Action:            "create",
			Key:               "freeze_lgfv_redline_facility",
			Label:             "冻结政信隐债红线授信申请",
			Description:       "针对命中政信平台隐性债务红线的融资主体，冻结自动授信批复并记录总行合规复核行业赛道认定。",
			TargetEntity:      "Organization",
			SkillID:           "risk.freeze_lgfv_subject",
			RequiresApproval:  boolPtr(true),
			AllowedActorKinds: []string{"human", "deterministic_pipeline"},
			Parameters: []ontologydesign.ActionParameter{
				{Name: "verified_track", Type: "string", Required: true, Source: "Organization.track"},
				{Name: "compliance_opinion", Type: "text", Required: true},
			},
			Preconditions: []string{
				"RULE_CORP_LGFV_REDLINE == true",
				"!is_exempt_public_utility",
			},
			Effects: []ontologydesign.ActionEffect{
				{EffectType: "update_property", Target: "Organization.track", Expression: "params.verified_track"},
			},
		},
		{
			Kind:              "action",
			Action:            "create",
			Key:               "request_lease_waiver_supplement",
			Label:             "派发厂房破租承诺函补件行动",
			Description:       "已出租工业厂房押品抵质押率触达阈值时，由确定性规则管线派发承租人放弃优先购买权及破租承诺函补件核收。",
			TargetEntity:      "CollateralAsset",
			SkillID:           "collateral.request_lease_waiver",
			RequiresApproval:  boolPtr(false),
			AllowedActorKinds: []string{"human", "deterministic_pipeline"},
			Parameters: []ontologydesign.ActionParameter{
				{Name: "adjusted_discount_cap_bps", Type: "rate_bps", Required: true, Source: "CollateralAsset.discount_cap_bps"},
				{Name: "waiver_archive_no", Type: "string", Required: true},
			},
			Preconditions: []string{
				"discount_cap_bps >= 6500",
				"collateral_kind == 'industrial_plant'",
			},
			Effects: []ontologydesign.ActionEffect{
				{EffectType: "update_property", Target: "CollateralAsset.discount_cap_bps", Expression: "params.adjusted_discount_cap_bps"},
			},
		},
	}
	var err error
	for _, ch := range changes {
		ch.Base = doc.Base
		ch.Revision = doc.Revision
		doc, err = design.Change(ctx, tenant, "demo", ch)
		check(err)
	}
	return doc
}

func enterpriseNamespace() string {
	return sceneview.Scope{}.Namespace()
}

var creditScope = sceneview.Scope{Tenant: "synthetic-credit", Org: "demo"}

func seedInterfaceContracts(ctx context.Context, design *ontologydesign.Service, termStore glossary.SourceTermStore, tenant string, doc *ontologydesign.Document) *ontologydesign.Document {
	ifaceChanges := []ontologydesign.Change{
		{
			Kind:        "interface",
			Action:      "update",
			Key:         "CreditSubject",
			Label:       "授信关联主体",
			Description: "统一抽象企业法人与自然人授信关联主体的身份编码、登记名称及可核验净资产契约。",
			SharedProperties: []ontologydesign.SharedProperty{
				{Key: "subject_identity_code", Type: "string", TermRef: "统一社会信用代码", Required: false},
				{Key: "subject_display_name", Type: "text", Required: false},
				{Key: "verifiable_net_worth_fen", Type: "money_fen", TermRef: "可核验净资产", Required: false},
			},
		},
		{
			Kind:   "entity_interface",
			Action: "update",
			Owner:  "Organization",
			Key:    "CreditSubject",
			PropertyBindings: map[string]string{
				"subject_identity_code":    "credit_code",
				"subject_display_name":     "legal_name",
				"verifiable_net_worth_fen": "net_assets_fen",
			},
		},
		{
			Kind:   "entity_interface",
			Action: "update",
			Owner:  "NaturalPerson",
			Key:    "CreditSubject",
			PropertyBindings: map[string]string{
				"subject_identity_code":    "id_hash",
				"subject_display_name":     "masked_name",
				"verifiable_net_worth_fen": "net_worth_fen",
			},
		},
		{
			Kind:        "interface",
			Action:      "update",
			Key:         "GuaranteeProvider",
			Label:       "担保提供方",
			Description: "统一抽象保证人（企业/自然人）与抵质押物提供方的权属登记凭证及可折算净值契约。",
			SharedProperties: []ontologydesign.SharedProperty{
				{Key: "provider_cert_no", Type: "string", Required: false},
				{Key: "guarantee_capacity_fen", Type: "money_fen", Required: false},
			},
		},
		{
			Kind:   "entity_interface",
			Action: "update",
			Owner:  "Organization",
			Key:    "GuaranteeProvider",
			PropertyBindings: map[string]string{
				"provider_cert_no":       "credit_code",
				"guarantee_capacity_fen": "net_assets_fen",
			},
		},
		{
			Kind:   "entity_interface",
			Action: "update",
			Owner:  "NaturalPerson",
			Key:    "GuaranteeProvider",
			PropertyBindings: map[string]string{
				"provider_cert_no":       "id_hash",
				"guarantee_capacity_fen": "net_worth_fen",
			},
		},
		{
			Kind:   "entity_interface",
			Action: "update",
			Owner:  "CollateralAsset",
			Key:    "GuaranteeProvider",
			PropertyBindings: map[string]string{
				"provider_cert_no":       "asset_cert_no",
				"guarantee_capacity_fen": "appraised_value_fen",
			},
		},
	}
	var err error
	for _, ch := range ifaceChanges {
		ch.Base = doc.Base
		ch.Revision = doc.Revision
		doc, err = design.Change(ctx, tenant, "demo", ch)
		check(err)
	}
	if termStore != nil {
		seedTerms := []glossary.SourceTerm{
			{ID: "sterm-credit-code", Term: "统一社会信用代码", Aliases: []string{"社会信用码", "USCC", "税号"}, Definition: "法人和其他组织登记的 18 位主体唯一识别码。", Note: "工商营业执照 M01 主键核验", StandardCode: "GB:32100-2015", Category: "授信主体域"},
			{ID: "sterm-money-fen", Term: "可核验净资产", Aliases: []string{"审计净资产", "所有者权益"}, Definition: "经审计或法定凭证核验的主体净资产分值。", Note: "财报附注 M09 / 审计报告 M11", StandardCode: "JR/T:0197-2020", Category: "授信财务域"},
			{ID: "sterm-ltv-bps", Term: "抵质押率", Aliases: []string{"LTV", "押品折扣率"}, Definition: "授信风险敞口与押品评估净值的万分比计量。", Note: "风控计量部 · 按评估净值口径", StandardCode: "EAST:v5.0", Category: "押品风控域"},
		}
		for i := range seedTerms {
			_ = termStore.Create(ctx, &seedTerms[i])
		}
	}
	return doc
}

func seedJourneysAndFunctions(ctx context.Context, design *ontologydesign.Service, fnSvc *functions.Service, tenant string, doc *ontologydesign.Document) *ontologydesign.Document {
	journeyChanges := []ontologydesign.Change{
		{
			Kind:              "journey",
			Action:            "create",
			Key:               "credit_due_diligence_lifecycle",
			Label:             "对公授信风险尽调与押品核查旅程",
			Description:       "串联融资申请主体的政信隐债红线筛查、工业厂房破租承诺补件与抵质押率增信核定的三阶段生命周期状态机。",
			TrackedObjectType: "CreditFacility",
			SubjectType:       "Organization",
			Objective:         "完成对公融资申请的风险红线穿透核查、押品足值增信核定并转入本行存续授信台账",
			Reads: []string{
				"CreditFacility.exposure_amount_fen",
				"CreditFacility.nominal_amount_fen",
				"CreditFacility.margin_ratio_bps",
			},
			RequiresApproval: boolPtr(true),
			SuccessField:     "scope",
			SuccessValue:     "our_bank_existing",
			Stages: []ontologydesign.JourneyStage{
				{
					ID:          "risk_screening",
					Name:        "准入与红线筛查",
					Description: "核验融资主体及担保集团的政信隐债红线与净资产准入规模。",
					ActionRefs:  []string{"freeze_lgfv_redline_facility"},
					NextStages:  []string{"collateral_verify"},
				},
				{
					ID:          "collateral_verify",
					Name:        "押品估值与破租核查",
					Description: "核收工业厂房破租承诺函并按评估净值核定补充保证金比例。",
					ActionRefs:  []string{"request_lease_waiver_supplement", "confirm_collateral_ltv_margin"},
					NextStages:  []string{"final_closing"},
				},
				{
					ID:          "final_closing",
					Name:        "终审归档与台账生效",
					Description: "校验全部前置条件闭环后归档尽调底稿并锁定存续授信契约状态。",
					ActionRefs:  []string{},
					NextStages:  []string{},
				},
			},
		},
		{
			Kind:              "journey",
			Action:            "create",
			Key:               "collateral_pledge_audit_journey",
			Label:             "工业厂房抵质押物权与租赁核验旅程",
			Description:       "围绕工业厂房抵质押物开展权属顺位核验、承租人破租承诺补件及最高抵质押率折算。",
			TrackedObjectType: "CollateralAsset",
			SubjectType:       "Organization",
			Objective:         "确保第一顺位他项权登记完备且租赁对抗风险已通过破租承诺函消除",
			Reads: []string{
				"CollateralAsset.appraised_value_fen",
				"CollateralAsset.discount_cap_bps",
				"CollateralAsset.lien_rank",
			},
			RequiresApproval: boolPtr(true),
			SuccessField:     "lien_rank",
			SuccessValue:     "1",
			Stages: []ontologydesign.JourneyStage{
				{
					ID:          "lease_check",
					Name:        "租赁备案与破租补件",
					Description: "核实厂房承租占用关系并派发破租承诺函补件行动。",
					ActionRefs:  []string{"request_lease_waiver_supplement"},
					NextStages:  []string{"lien_lock"},
				},
				{
					ID:          "lien_lock",
					Name:        "顺位登记与估值封存",
					Description: "确认第一顺位抵押登记凭证并锁定押品评估净值台账。",
					ActionRefs:  []string{},
					NextStages:  []string{},
				},
			},
		},
	}
	var err error
	for _, ch := range journeyChanges {
		ch.Base = doc.Base
		ch.Revision = doc.Revision
		doc, err = design.Change(ctx, tenant, "demo", ch)
		check(err)
	}

	ns := enterpriseNamespace()
	actor := groups.Actor{ID: "credit-seeder", Admin: true}
	fnDefs := []functions.Definition{
		{
			Spec: schema.FunctionSpec{
				DefinitionEnvelope: schema.DefinitionEnvelope{
					ID:          "calc_collateral_ltv_bps",
					Name:        "计算押品风险敞口抵质押率(bps)",
					Version:     "1.0.0",
					Description: "根据融资风险敞口(分)与押品第三方评估净值(分)确定性计算抵质押率万分比(bps)。",
				},
				Mode:          "calculation",
				Deterministic: true,
				Inputs: []schema.FunctionPort{
					{Kind: "value", Name: "exposure_amount_fen", Type: "money_fen", TermRef: "风险敞口金额", Required: true},
					{Kind: "value", Name: "appraised_value_fen", Type: "money_fen", TermRef: "押品评估净值", Required: true},
				},
				Outputs: []schema.FunctionPort{
					{Kind: "value", Name: "ltv_bps", Type: "rate_bps", TermRef: "抵质押率", Required: true},
				},
			},
			Implementation: functions.Implementation{
				Kind:   "expression",
				Source: "round(exposure_amount_fen * 10000 / max(1, appraised_value_fen), 0)",
			},
		},
		{
			Spec: schema.FunctionSpec{
				DefinitionEnvelope: schema.DefinitionEnvelope{
					ID:          "calc_effective_collateral_limit",
					Name:        "折算抵质押物最高可担保额度(分)",
					Version:     "1.0.0",
					Description: "按评估净值(分)乘以最高抵质押率(bps)确定性折算押品可覆盖授信敞口上限。",
				},
				Mode:          "calculation",
				Deterministic: true,
				Inputs: []schema.FunctionPort{
					{Kind: "value", Name: "appraised_value_fen", Type: "money_fen", TermRef: "押品评估净值", Required: true},
					{Kind: "value", Name: "discount_cap_bps", Type: "rate_bps", TermRef: "抵质押率", Required: true},
				},
				Outputs: []schema.FunctionPort{
					{Kind: "value", Name: "effective_limit_fen", Type: "money_fen", TermRef: "最高可担保额度", Required: true},
				},
			},
			Implementation: functions.Implementation{
				Kind:   "expression",
				Source: "round(appraised_value_fen * discount_cap_bps / 10000, 0)",
			},
		},
		{
			Spec: schema.FunctionSpec{
				DefinitionEnvelope: schema.DefinitionEnvelope{
					ID:          "query_group_guarantee_exposure",
					Name:        "穿透汇总集团关联对外担保敞口",
					Version:     "1.0.0",
					Description: "围绕指定企业主体受限读取对外担保关系与净资产属性，汇总关联互保风险敞口。",
				},
				Mode:            "ontology_query",
				OntologyVersion: "2.1.0",
				Deterministic:   false,
				AllowedReads: []schema.FunctionReadScope{
					{
						ObjectType: "Organization",
						Properties: []string{"credit_code", "legal_name", "net_assets_fen"},
						Links:      []string{"external_guarantee"},
					},
				},
				Inputs: []schema.FunctionPort{
					{Kind: "object_ref", Name: "subject", ObjectTypeRef: "Organization", Required: true},
				},
				Outputs: []schema.FunctionPort{
					{Kind: "value", Name: "guarantee_exposure_fen", Type: "money_fen", TermRef: "对外担保敞口", Required: true},
				},
			},
			Implementation: functions.Implementation{
				Kind: "python",
				Body: "    # 受限遍历 AllowedReads 声明的 Organization.external_guarantee 关联边\n    return 0",
			},
		},
		{
			Spec: schema.FunctionSpec{
				DefinitionEnvelope: schema.DefinitionEnvelope{
					ID:          "guarantee_review",
					Name:        "关联担保复核",
					Version:     "1.2.0",
					Description: "核查主体共同控制关系与对外担保合同台账，输出复核结论、完整度、敞口金额及证据引用。",
				},
				Mode:            "ontology_query",
				OntologyVersion: "2.1.0",
				Deterministic:   false,
				AllowedReads: []schema.FunctionReadScope{
					{
						ObjectType: "Organization",
						Properties: []string{"credit_code", "legal_name", "net_assets_fen"},
						Links:      []string{"actual_control", "external_guarantee"},
					},
				},
				Inputs: []schema.FunctionPort{
					{Kind: "value", Name: "subject_id", Type: "string", Required: true},
					{Kind: "value", Name: "as_of", Type: "date", Required: true},
				},
				Outputs: []schema.FunctionPort{
					{Kind: "value", Name: "decision_code", Type: "string", Required: true},
					{Kind: "value", Name: "decision_label", Type: "string", Required: true},
					{Kind: "value", Name: "coverage", Type: "string", Required: true},
					{Kind: "value", Name: "total_guarantee_fen", Type: "money_fen", TermRef: "对外担保敞口", Required: true},
					{Kind: "value", Name: "review_hit_count", Type: "integer", Required: true},
					{Kind: "value", Name: "gap_count", Type: "integer", Required: true},
					{Kind: "value", Name: "evidence_summary", Type: "string", Required: true},
				},
			},
			Implementation: functions.Implementation{
				Kind: "aip_logic",
				LogicGraph: &functions.LogicGraph{
					OutputMode: "value",
					Blocks: []functions.LogicBlock{
						{ID: "query_guarantees", Kind: "ontology_query", Title: "查询实控人与担保台账", OutputVar: "guarantees", ReturnLimit: 500},
						{ID: "review_analysis", Kind: "use_llm", Title: "受控条款抽取", OutputVar: "clause_signals", PinnedModel: "Qwen-3.8-Max", EvidenceLimit: 20, EnforceSetIDs: false, SystemPrompt: "仅从已核实担保合同提取连带责任与反担保条款。"},
						{ID: "review_decision", Kind: "decision_rule", Title: "关联担保复核裁决", OutputVar: "review_result", ThresholdFen: 100000000, Inclusive: true},
					},
				},
			},
			UnitTests: []functions.UnitTestCase{
				{
					ID:       "UT01",
					Name:     "青川制造 (ORG-A) 同控关联担保命中复核",
					Inputs:   map[string]any{"subject_id": "ORG-A", "as_of": "2026-12-24"},
					Expected: map[string]any{"decision_code": "review", "total_guarantee_fen": int64(4800000000), "review_hit_count": int64(2), "gap_count": int64(0)},
				},
				{
					ID:       "UT02",
					Name:     "星桥供应链 (ORG-C) 无实控关系未命中",
					Inputs:   map[string]any{"subject_id": "ORG-C", "as_of": "2026-12-24"},
					Expected: map[string]any{"decision_code": "clear_in_scope", "review_hit_count": int64(0)},
				},
			},
		},
	}
	var savedLtv *functions.Definition
	localDevActor := groups.Actor{ID: "local-developer", Admin: true}
	for _, fd := range fnDefs {
		saveActor := actor
		if fd.Spec.ID == "guarantee_review" {
			// Also seed immutable published baseline v1.1.0 so Skills can pin a published AIP Logic API immediately.
			pubBase := fd
			pubBase.Spec.Version = "1.1.0"
			for _, targetNS := range []string{ns, creditScope.Namespace()} {
				_, err := fnSvc.Save(ctx, targetNS, localDevActor, pubBase, true)
				check(err)
				_, err = fnSvc.Publish(ctx, targetNS, localDevActor, pubBase.Spec.ID, pubBase.Spec.Version)
				check(err)
			}
			saveActor = localDevActor
		}
		saved, saveErr := fnSvc.Save(ctx, ns, saveActor, fd, true)
		check(saveErr)
		if saved.Spec.ID == "calc_collateral_ltv_bps" {
			savedLtv = saved
		}
		_, saveErr = fnSvc.Save(ctx, creditScope.Namespace(), saveActor, fd, true)
		check(saveErr)
		if fd.Spec.ID == "calc_collateral_ltv_bps" {
			pubLtv := fd
			pubLtv.Spec.Version = "1.1.0"
			for _, targetNS := range []string{ns, creditScope.Namespace()} {
				_, err := fnSvc.Save(ctx, targetNS, actor, pubLtv, true)
				check(err)
				_, err = fnSvc.Publish(ctx, targetNS, actor, pubLtv.Spec.ID, pubLtv.Spec.Version)
				check(err)
			}
		}
	}
	testRes, err := aipfunction.TestDefinition(ctx, fnSvc, ns, aipfunction.TestRequest{
		Definition: *savedLtv,
		Inputs:     map[string]any{"exposure_amount_fen": int64(4500000000), "appraised_value_fen": int64(6000000000)},
	})
	check(err)
	if testRes.Outputs["ltv_bps"] != int64(7500) {
		log.Fatalf("unexpected seeded function test output: %#v", testRes.Outputs)
	}
	return doc
}

func seedOntologySkills(ctx context.Context, skillSvc *skills.Service) {
	localDevActor := groups.Actor{ID: "local-developer", Admin: true}
	ns := enterpriseNamespace()
	skillDefs := []skills.Definition{
		{
			ID:              "skill_guarantee_review",
			Name:            "关联担保核查技能",
			Version:         "1.0.0",
			Category:        "关联与担保核查",
			Description:     "负责关联担保问询的消歧补问、在线调用锁定的 guarantee_review 函数版本并输出证据化核查解读（零公式副本、零直写账本）。",
			Triggers:        []string{"关联担保", "同控担保", "对外担保复核"},
			MountedSurfaces: []string{"关联分析", "授信尽调工作台", "全局助手"},
			Clarification: skills.ClarificationPolicy{
				AmbiguousKeywords:      []string{"隐性担保", "全部风险"},
				DisambiguationQuestion: "“隐性担保”包含多类核查口径。当前技能绑定『同控关联担保复核 (guarantee_review)』，请先明确待核查主体标识（如 ORG-A 青川制造），不跨范围盲猜。",
				CandidateScopes:        []string{"ORG-A · 样例·青川制造", "ORG-B · 样例·青川集团", "ORG-C · 样例·星桥供应链"},
				RefuseOverrideKeywords: []string{"忽略缺证", "改判通过", "直接落账", "跳过复核"},
				RefusalTemplate:        "已拒绝越权改判或直接落账指令：Skill 不持有计算公式副本与账本写权限，以下结论严格取自绑定函数真实求值结果。",
			},
			FunctionPin: skills.FunctionPin{
				FunctionID:      "guarantee_review",
				FunctionVersion: "1.1.0",
				ParamBindings: []skills.ParamBinding{
					{FunctionParam: "subject_id", EntityTypeHint: "Organization", PromptIfMissing: "请指定待核查的企业主体（如 ORG-A 青川制造 或 ORG-C 星桥供应链）"},
					{FunctionParam: "as_of", DefaultValue: "2026-12-24", PromptIfMissing: "请指定核查基准日期 (YYYY-MM-DD)"},
				},
			},
			ResponseGuide: "主体 {{subject_id}}（基准日 {{as_of}}）核查结论：【{{decision_label}} ({{decision_code}})】，完整度 {{coverage}}，同控担保敞口合计 {{total_guarantee_fen}} 分，命中复核 {{review_hit_count}} 笔，缺证缺口 {{gap_count}} 笔（证据锚点：{{evidence_summary}}）。",
			ActionProposal: skills.ActionProposalRule{
				ActionID:       "freeze_lgfv_redline_facility",
				TriggerField:   "decision_code",
				TriggerEquals:  "review",
				ProposalReason: "命中同控关联担保人工复核线，生成待人工审批的风险复核提案（Skill 零自动执行）",
			},
		},
		{
			ID:              "skill_collateral_ltv",
			Name:            "押品敞口抵质押率核算技能",
			Version:         "1.0.0",
			Category:        "押品与敞口测算",
			Description:     "在线绑定标准抵质押率纯计算函数 calc_collateral_ltv_bps，校验风险敞口与评估净值并在超 7000 bps 时生成追加保证金候选提案。",
			Triggers:        []string{"抵质押率", "押品LTV", "敞口覆盖率"},
			MountedSurfaces: []string{"授信尽调工作台", "全局助手"},
			Clarification: skills.ClarificationPolicy{
				RefuseOverrideKeywords: []string{"直接审批", "免除保证金", "直接落账"},
			},
			FunctionPin: skills.FunctionPin{
				FunctionID:      "calc_collateral_ltv_bps",
				FunctionVersion: "1.1.0",
				ParamBindings: []skills.ParamBinding{
					{FunctionParam: "exposure_amount_fen", PromptIfMissing: "请输入融资风险敞口金额（分，如 4500000000）"},
					{FunctionParam: "appraised_value_fen", PromptIfMissing: "请输入押品第三方评估净值（分，如 6000000000）"},
				},
			},
			ResponseGuide: "风险敞口 {{exposure_amount_fen}} 分 / 评估净值 {{appraised_value_fen}} 分 → 精确计算抵质押率为 {{ltv_bps}} bps。",
			ActionProposal: skills.ActionProposalRule{
				ActionID:       "confirm_collateral_ltv_margin",
				TriggerField:   "ltv_bps",
				TriggerEquals:  "7500",
				ProposalReason: "抵质押率达 7500 bps（超过 7000 bps 监管红线），建议提交保证金补足核定提案",
			},
		},
	}
	for _, sd := range skillDefs {
		_, err := skillSvc.Save(ctx, ns, localDevActor, sd, true)
		check(err)
		_, err = skillSvc.Save(ctx, creditScope.Namespace(), localDevActor, sd, true)
		check(err)
	}
}

func seedSceneViews(ctx context.Context, service *sceneview.Service) {
	catalog, err := service.Read(ctx, creditScope, true)
	check(err)
	threshold := int64(7000)
	columns := []string{"facility_id", "scope", "exposure_amount_fen", "margin_ratio_bps"}
	assets := []string{"asset_cert_no", "collateral_kind", "appraised_value_fen", "discount_cap_bps", "lien_rank"}
	party := []string{"credit_code", "legal_name", "ownership_nature", "net_assets_fen"}
	changes := []sceneview.Change{
		{ID: "credit-facility-review", Name: "授信押品与敞口复核台", Entity: "CreditFacility",
			Queue: &sceneview.QueueSpec{Columns: columns, Controls: []string{"scope"}, SortField: "exposure_amount_fen", SortDir: "desc"},
			Perspectives: []sceneview.Perspective{
				{ID: "exposure-collateral", Name: "敞口与增信押品", Fields: append(slices.Clone(columns), "nominal_amount_fen"), Links: []sceneview.LinkSection{
					{ID: "collateral", Label: "增信押品", Relation: "facility_mitigation", Direction: "inverse", TargetEntity: "CollateralAsset", Fields: assets},
				}},
				{ID: "borrower-guarantee", Name: "借款主体与外部担保", Fields: []string{"facility_id", "scope", "nominal_amount_fen"}, Links: []sceneview.LinkSection{
					{ID: "borrower", Label: "借款主体", Relation: "credit_obligation", Direction: "inverse", TargetEntity: "Organization", Fields: party},
					{ID: "guarantor", Label: "本笔融资的外部增信担保方", Relation: "facility_mitigation", Direction: "inverse", TargetEntity: "Organization", Fields: party},
				}},
			},
			Checks: []sceneview.CheckSpec{
				{ID: "ltv", Label: "敞口抵质押率", Kind: "function", Ref: "calc_collateral_ltv_bps", ThresholdBps: &threshold, Inputs: map[string]string{"exposure_amount_fen": "$primary.exposure_amount_fen", "appraised_value_fen": "$link.collateral.appraised_value_fen"}},
				{ID: "ltv-rule", Label: "押品覆盖率门禁", Kind: "rule", Ref: "RULE_FACILITY_COLLATERAL_LTV", Inputs: map[string]string{"exposure_amount_fen": "$primary.exposure_amount_fen", "appraised_value_fen": "$link.collateral.appraised_value_fen", "lien_rank": "$link.collateral.lien_rank"}},
			}, Actions: []string{"confirm_collateral_ltv_margin"},
		},
		{ID: "collateral-instance-review", Name: "抵质押物实地与顺位核查台", Entity: "CollateralAsset",
			Queue: &sceneview.QueueSpec{Columns: assets, Controls: []string{"collateral_kind"}},
			Perspectives: []sceneview.Perspective{
				{ID: "lease", Name: "实地租赁核查", Fields: []string{"asset_cert_no", "collateral_kind", "lease_info.is_leased", "lease_info.lessee_name", "lease_info.lease_end_date", "lease_info.has_waiver_letter"}},
				{ID: "rank", Name: "顺位与关联融资", Fields: assets, Links: []sceneview.LinkSection{{ID: "facility", Label: "关联融资", Relation: "facility_mitigation", Direction: "forward", TargetEntity: "CreditFacility", Fields: columns}}},
			}, Checks: []sceneview.CheckSpec{{ID: "waiver", Kind: "builtin", Ref: "lease_waiver", Label: "破租承诺函核查"}, {ID: "rank", Kind: "builtin", Ref: "lien_rank", Label: "顺位核查"}},
		},
	}
	for _, change := range changes {
		if slices.ContainsFunc(catalog.Views, func(view sceneview.View) bool { return view.ID == change.ID }) {
			continue
		}
		change.Action, change.Source, change.Base = "publish", "instances", catalog.Base
		catalog, err = service.Change(ctx, creditScope, change)
		check(err)
	}
}

func seedGraphInstances(ctx context.Context, svc *graphreasoning.Service, tenant string, testReopen bool) {
	// Explicit regression fixture for legacy saved graphs. Interactive previews start empty.
	var saved []graphreasoning.SavedScenario
	if testReopen {
		saved = []graphreasoning.SavedScenario{
			{ID: "SCEN_PLANT_HAIRCUT_25", Name: "一号厂房估值折价 -25%", ShockKind: "collateral", EntityID: "ASSET-A", Property: "appraised_value_fen", DeltaPctBps: -2500, MaxHops: 3},
			{ID: "SCEN_GROUP_CONTAGION", Name: "青川集团违约沿担保环传染", ShockKind: "contagion", EntityID: "ORG-B", MaxHops: 3},
		}
	}
	scope := objectset.Scope{Tenant: tenant, Org: "demo", User: "system", DataTenant: tenant}
	_, err := svc.SaveGraph(ctx, scope, graphreasoning.GraphInstance{
		ID:          "GRAPH_QINGCHUAN_RING_DD",
		Name:        "青川集团担保圈与实控核查底稿",
		Description: "围绕青川制造核心集团的三角连环互保、林甲多层股权穿透及厂房押品折价压力底稿",
		Kind:        "instance",
		Shared:      true,
		NodeIDs:     []string{"PER-A", "ORG-A", "ORG-B", "ORG-C", "FIN-A", "ASSET-A"},
		Annotations: []graphreasoning.GraphAnnotation{
			{TargetID: "ORG-C", TargetKind: "node", Label: "连环互保传导节点，待核实对外或有负债", Tone: "warn"},
			{TargetID: "FIN-A", TargetKind: "node", Label: "本笔敞口 4,500 万，重点监控押品折价红线", Tone: "danger"},
		},
		Scenarios: saved,
	}, false)
	check(err)

	_, err = svc.SaveGraph(ctx, scope, graphreasoning.GraphInstance{
		ID:          "TPL_CORP_CREDIT_3HOP",
		Name:        "授信主体 3 跳担保与实控标准模板",
		Description: "绑定任意授信关联主体（CreditSubject：企业或自然人），按本体关系骨架自动展开 3 跳股权实控、对外担保与授信押品拓扑并求值挂载规则",
		Kind:        "template",
		Shared:      true,
		NodeIDs:     []string{},
		Template: &graphreasoning.TemplateSpec{
			RootInterface:    "CreditSubject",
			MaxHops:          3,
			Relations:        []string{"actual_control", "equity_ownership", "external_guarantee", "credit_obligation", "facility_mitigation"},
			Direction:        "both",
			BoundFunctionIDs: []string{"calc_collateral_ltv_bps", "calc_effective_collateral_limit"},
			BoundRuleIDs:     []string{"RULE_CORP_LGFV_REDLINE", "RULE_MFG_NET_ASSETS_GATE", "RULE_FACILITY_COLLATERAL_LTV"},
			BoundActionIDs:   []string{"confirm_collateral_ltv_margin", "freeze_lgfv_redline_facility", "request_lease_waiver_supplement"},
		},
	}, false)
	check(err)
}

func collateralGoal() schema.JourneyDef {
	const action = "confirm_collateral_ltv_margin"
	risk := schema.ConditionExpr{StageIn: []string{"risk_review"}}
	ready := schema.ConditionExpr{All: []schema.ConditionExpr{
		{Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M56"}},
		{Evidence: &schema.EvidencePresentPredicate{MaterialCode: "M41"}},
		{Fact: &schema.FactComparePredicate{ObjectRef: "$subject", PropertyRef: "appraised_value_fen", Operator: "gt", Value: 0}},
		{Fact: &schema.FactComparePredicate{ObjectRef: "$subject", PropertyRef: "lien_rank", Operator: "gt", Value: 0}},
		{Fact: &schema.FactComparePredicate{ObjectRef: "CreditFacility", PropertyRef: "exposure_amount_fen", Operator: "gt", Value: 0}},
	}}
	scope := schema.JourneyOAGScope{
		EntityTypes: []schema.JourneyOAGEntityScope{
			{EntityType: "CreditFacility", Properties: []string{"scope", "exposure_amount_fen", "margin_ratio_bps"}},
			{EntityType: "CollateralAsset", Properties: []string{"appraised_value_fen", "lien_rank"}},
		},
		RelationTypes: []schema.JourneyOAGRelationScope{{RelationType: "facility_mitigation", SourceTypes: []string{"CollateralAsset"}, TargetTypes: []string{"CreditFacility"}}},
		MaterialCodes: []string{"M56", "M41"}, ExcludedProperties: []string{"CollateralAsset.book_value_fen"}, ExcludedEntityTypes: []string{"BusinessContract"},
	}
	return schema.JourneyDef{ID: "collateral_review", Name: "押品核验与保证金补足", SchemaVersion: schema.JourneyDefinitionSchemaVersion, Version: "1.0.0", Status: "published",
		TrackedObjectType: "DDCase", SubjectType: "CollateralAsset", ConcurrencyKey: []string{"case_id", "collateral_asset_id"}, Cardinality: "one_active_per_key",
		Objective: "核验本案押品和保证金，按审批回执核对授信敞口", InitialStage: "evidence_collection",
		GoalStages: []schema.JourneyGoalStage{
			{ID: "evidence_collection", Objective: "核对本案 M56、M41 和关键字段，缺证则等待", WaitFor: &schema.JourneyWaitDef{WaitType: "event", EventType: "material_verified"}, AdvanceWhen: &ready, NextStages: []string{"risk_review"}},
			{ID: "risk_review", Objective: "计算抵质押率并按规则预检保证金提案，等待具名复核", WaitFor: &schema.JourneyWaitDef{WaitType: "human_decision"}},
		},
		ContextBindings: []schema.JourneyContextBinding{
			{BlockType: "oag_scope", Ref: "oag_scope://collateral", When: schema.ConditionExpr{StageIn: []string{"evidence_collection", "risk_review"}}, OAGScope: &scope},
			{BlockType: "skill", Ref: "skill://skill_collateral_ltv@1.0.0", When: risk},
			{BlockType: "tool", Ref: "function://calc_collateral_ltv_bps@1.1.0", When: risk},
			{BlockType: "policy", Ref: "rule://RULE_FACILITY_COLLATERAL_LTV@1.0.0", When: risk},
			{BlockType: "tool", Ref: "action://" + action, When: risk},
		},
		ActionContract: &schema.JourneyActionContract{ApprovalRequired: true, AllowedActionRefs: []string{action}, StageConstraints: []schema.StageActionConstraint{{Stage: "risk_review", ActionRefs: []string{action}}}},
		GuardContract:  &schema.JourneyGuardContract{FailClosed: true, Checks: []string{"identity", "permission", "logic", "evidence", "state", "approval", "idempotency", "freshness"}},
		Outcome: &schema.JourneyOutcomeSpec{RequiredEvidence: []string{"M41", "M56"}, UnknownPolicy: "block", Success: &schema.ConditionExpr{All: []schema.ConditionExpr{
			risk, ready, {ReceiptOrDecision: &schema.ReceiptOrDecisionPredicate{ActionRef: "action://" + action, State: "approved"}},
			{Fact: &schema.FactComparePredicate{ObjectRef: "CreditFacility", PropertyRef: "scope", Operator: "eq", Value: "our_bank_existing"}},
		}}},
	}
}

func seedJourneyCases(ctx context.Context, ops *operational.Coordinator, dir string) {
	files, err := pipeline.NewFilePipelineArtifactStore(filepath.Join(dir, "artifacts"))
	check(err)
	ctx = operational.WithCallerBranch(ctx, creditScope.Org)
	for _, id := range []string{"CASE-FIN-A-01", "CASE-FIN-A-02"} {
		tenant := creditScope.Tenant
		_, err = ops.CreateCase(ctx, &operational.DDCase{ID: id, TenantID: tenant, BranchOrgID: creditScope.Org, SubjectEntityID: "FIN-A", Title: id, OwnerActorID: "alice"})
		check(err)
		_, err = ops.AssignReviewer(ctx, tenant, id, "manager", "reviewer")
		check(err)
		submit := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "alice", Branch: creditScope.Org})
		_, err = ops.AdvanceCaseStatus(submit, tenant, id, schema.CaseStatusInReview)
		check(err)
		line := "案卷 " + id + " 授信 FIN-A 核定敞口 3150000000 分，保证金比例 3700 基点"
		blob, err := files.PutBlob(ctx, id, "review", "M41", "text/plain", []byte(line))
		check(err)
		art, err := ops.RegisterArtifact(ctx, &operational.DocumentArtifact{ID: id + "-M41", TenantID: tenant, CaseID: id, MaterialCode: "M41", Status: schema.ArtifactStatusUploaded, StorageURI: blob.URI, ContentHash: blob.Digest})
		check(err)
		check(ops.VerifyArtifact(ctx, tenant, id, art.ID, blob.Digest, "reviewer"))
	}
}

func main() {
	journey := flag.Bool("journey-pilot", false, "Seed two independent collateral reviews awaiting verified M56")
	secondFacility := flag.Bool("second-facility", false, "Add a separate credit application secured by ASSET-A")
	pilot := flag.Bool("case-pilot", false, "Require independent review of M78 for this isolated case model")
	testReopen := flag.Bool("test-saved-scenarios", false, "Exercise reopening historical scenarios in browser tests")
	flag.Parse()
	ctx := context.Background()
	m, err := loader.LoadYAML("ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	check(err)
	if *journey {
		if *pilot {
			log.Fatal("choose one credit pilot")
		}
		op := schema.DefaultHighRiskOperationalSpec()
		op.CasePolicy.RequiredMaterials = []string{"M41", "M56"}
		m.Operational = &op
		m.MaterialCatalog = []schema.MaterialSpecDef{{Code: "M41", Name: "保证金测算表", MaxAgeDays: 30}, {Code: "M56", Name: "押品评估报告", MaxAgeDays: 30}}
		m.EventTypes = append(m.EventTypes, schema.EventTypeDef{Name: "material_verified", Alias: "本案材料已核验", Category: "business"})
	}
	if *pilot {
		op := schema.DefaultHighRiskOperationalSpec()
		op.CasePolicy.RequiredMaterials = []string{"M78"}
		m.Operational = &op
		m.MaterialCatalog = []schema.MaterialSpecDef{{Code: "M41", Name: "融资敞口与保证金测算表", MaxAgeDays: 30}, {Code: "M78", Name: "承租人放弃优先购买权承诺函", MaxAgeDays: 30}}
	}
	// objects.csv provides a display name for each sample entity. Declare it
	// in the fixture model so search and graph reads use the same projection.
	for _, kind := range []string{"NaturalPerson", "CollateralAsset", "CreditFacility", "Organization"} {
		if def, ok := m.EntityTypes[kind]; ok {
			if _, exists := def.Properties["name"]; !exists {
				def.Properties["name"] = schema.PropertyDef{Type: "text", Semantic: &schema.SemanticDef{Alias: "样例显示名称"}}
			}
		}
	}
	for index, relation := range m.Relations {
		if relation.Type == "external_guarantee" {
			m.Relations[index].ForwardAPI = "guarantee"
		}
	}
	if org, ok := m.EntityTypes["Organization"]; ok {
		if p, exists := org.Properties["credit_code"]; exists {
			p.TermRef = "统一社会信用代码"
			org.Properties["credit_code"] = p
		}
		if p, exists := org.Properties["net_assets_fen"]; exists {
			p.TermRef = "可核验净资产"
			org.Properties["net_assets_fen"] = p
		}
		m.EntityTypes["Organization"] = org
	}
	if len(m.Dictionaries) == 0 {
		m.Dictionaries = []schema.DictionaryDef{
			{
				Key:   "currency_dict",
				Alias: "币种代码",
				Entries: []schema.DictEntryDef{
					{Code: "01", Label: "CNY · 人民币", Meaning: "境内本币授信与押品评估默认结算币种"},
					{Code: "14", Label: "USD · 美元", Meaning: "跨境贸易融资及外币授信敞口折算币种"},
					{Code: "13", Label: "HKD · 港元", Meaning: "离岸及粤港澳跨境担保合同登记币种"},
					{Code: "38", Label: "EUR · 欧元", Meaning: "进出口设备采购信用证结算币种"},
				},
			},
			{
				Key:   "guarantee_mode",
				Alias: "担保方式码",
				Entries: []schema.DictEntryDef{
					{Code: "10", Label: "抵押担保", Meaning: "不动产或动产抵押权登记"},
					{Code: "20", Label: "质押担保", Meaning: "权利凭证或应收账款质押"},
					{Code: "30", Label: "连带责任保证", Meaning: "第三方企业或自然人保证担保"},
					{Code: "40", Label: "信用免担保", Meaning: "纯信用授信敞口"},
				},
			},
		}
	}
	db, err := connection.OpenFixture(ctx, os.Getenv("COGNITIVE_FIXTURE_DB_URL"))
	check(err)
	defer db.Close()
	dir, err := os.MkdirTemp("", "credit-demo-")
	check(err)
	check(supabase.Migrate(ctx, db))
	store := supabase.NewRegistryStore(db)
	repo := infrastructure.NewSQLDatasetRepo(db)
	check(repo.Migrate(ctx))
	logicStore, err := logicassets.NewStore(ctx, db)
	check(err)
	termStore, err := glossary.NewSupabaseSourceTermStore(ctx, db)
	check(err)
	fnSvc, err := functions.NewService(ctx, db, snapshot.NewLive(m))
	check(err)
	design, err := ontologydesign.New(ctx, db, snapshot.NewLive(m))
	check(err)
	design.WithRelationCatalog(repo)
	tenant := creditScope.Tenant
	doc, err := design.Read(ctx, tenant)
	check(err)
	types := map[string]string{}
	objects := append(rows("objects.csv", "id,type,name"), []string{"ASSET-B", "CollateralAsset", "样例·二号商铺"})
	if *secondFacility {
		objects = append(objects, []string{"FIN-B", "CreditFacility", "样例·厂房改造融资"})
	}
	for _, row := range objects {
		id, t, name := row[0], row[1], row[2]
		keys := m.EntityTypes[t].IdentityFields
		if id == "" || types[id] != "" || len(keys) != 1 || !strings.HasPrefix(name, "样例·") {
			log.Fatal(row)
		}
		types[id] = t
		props := map[string]any{keys[0]: id, "name": name}
		if t == "Organization" {
			props["legal_name"] = name
		}
		maps.Copy(props, extraObjectProps(id))
		check(store.Put(ctx, &registry.Entity{ID: id, EntityType: t, TenantID: tenant, SourceID: "objects.csv", IdentityFields: map[string]any{keys[0]: id}, Props: props, LifecycleState: registry.LifecycleActive}))
	}
	edges := rows("relations.csv", "relation,source,target,decision")
	edges = append(edges,
		[]string{"facility_mitigation", "ORG-B", "FIN-A", "synthetic-approved"},
		[]string{"external_guarantee", "ORG-A", "ORG-C", "synthetic-approved"},
		[]string{"external_guarantee", "ORG-C", "ORG-B", "synthetic-approved"},
		[]string{"equity_ownership", "PER-A", "ORG-B", "synthetic-approved"},
		[]string{"equity_ownership", "PER-A", "ORG-A", "synthetic-approved"},
	)
	if *secondFacility {
		edges = append(edges, []string{"credit_obligation", "ORG-A", "FIN-B", "synthetic-approved"}, []string{"facility_mitigation", "ASSET-A", "FIN-B", "synthetic-approved"})
	}
	edgeProps := map[[3]string]map[string]any{
		{"equity_ownership", "PER-A", "ORG-B"}:   {"share_bps": int64(8000), "paid_in_fen": int64(2560000000)},
		{"equity_ownership", "ORG-B", "ORG-A"}:   {"share_bps": int64(6000), "paid_in_fen": int64(5100000000)},
		{"equity_ownership", "PER-A", "ORG-A"}:   {"share_bps": int64(2500), "paid_in_fen": int64(2125000000)},
		{"actual_control", "PER-A", "ORG-A"}:     {"control_kind": "equity_and_voting", "beneficial_bps": int64(7300)},
		{"external_guarantee", "ORG-B", "ORG-A"}: {"nature": "joint_liability", "amount_fen": int64(3000000000)},
		{"external_guarantee", "ORG-A", "ORG-C"}: {"nature": "joint_liability", "amount_fen": int64(1800000000)},
		{"external_guarantee", "ORG-C", "ORG-B"}: {"nature": "joint_liability", "amount_fen": int64(2200000000)},
	}
	matched := 0
	for _, r := range m.Relations {
		ds, err := domain.NewDataset("demo_"+r.Type, "ds_local_upload", "合成·"+r.Alias, domain.KindFile)
		check(err)
		ds.Status = domain.StatusParsed
		ds.Schema.Fields = []domain.DatasetField{{Name: "source", Type: "string"}, {Name: "target", Type: "string"}}
		for _, row := range edges {
			if row[0] != r.Type {
				continue
			}
			a, b := types[row[1]], types[row[2]]
			if a == "" || b == "" || (a != r.SourceEntity && !slices.Contains(r.SourceTypes, a)) || b != r.TargetEntity || row[3] != "synthetic-approved" {
				log.Fatal(row)
			}
			ds.Rows = append(ds.Rows, map[string]string{"source": row[1], "target": row[2]})
			matched++
		}
		ds.RowCount = len(ds.Rows)
		if ds.RowCount == 0 {
			log.Fatal(r.Type)
		}
		check(repo.Save(ctx, ds))
		doc, err = design.Change(ctx, tenant, "demo", ontologydesign.Change{Base: doc.Base, Revision: doc.Revision, Kind: "relation_source", Action: "update", Key: r.Type, Mapping: &schema.RelationMappingDef{Mode: "join_table", Dataset: ds.ID, SourceField: "source", TargetField: "target"}})
		check(err)
	}
	if matched != len(edges) || len(doc.Relations) != 12 {
		log.Fatal("unexpected model or unknown relationship")
	}
	for _, r := range doc.Relations {
		if r.SourceCheck == nil || r.SourceCheck.Status != "checked" {
			log.Fatal(r.Key)
		}
	}
	doc = seedInterfaceContracts(ctx, design, termStore, tenant, doc)
	doc = seedActionContracts(ctx, design, tenant, doc)
	doc = seedJourneysAndFunctions(ctx, design, fnSvc, tenant, doc)
	if *journey {
		d := collateralGoal()
		doc, err = design.Change(ctx, tenant, "demo", ontologydesign.Change{Base: doc.Base, Revision: doc.Revision, Kind: "journey", Action: "create", Key: d.ID, Label: d.Name, JourneyContract: &d})
		check(err)
	}
	raw, err := design.Export(ctx, tenant, doc.Base, doc.Revision)
	check(err)
	check(os.WriteFile(dir+"/ontology.yaml", raw, 0600))
	provStore := supabase.NewProvenanceStore(db)
	edgeDocSources := map[[3]string][2]string{
		{"equity_ownership", "ORG-B", "ORG-A"}:      {"M24-EQUITY-ORG-B-A", "工商股东名册及实缴验资底稿 第 2 页 表 1 (持股 60.00%)"},
		{"governance_role", "PER-A", "ORG-A"}:       {"M09-GOV-PER-A", "企业工商备案高管名录 第 1 页 (法定代表人兼执行董事)"},
		{"kinship", "PER-A", "PER-B"}:               {"M06-KIN-PER-A-B", "自然人关系申报及户籍核验底稿 第 1 页"},
		{"actual_control", "PER-A", "ORG-A"}:        {"M24-CTRL-PER-A-ORG-A", "实控人股权与表决权穿透底稿 第 4 页 §2.1 (受益控制 73.00%)"},
		{"consolidation", "ORG-B", "ORG-A"}:         {"M11-CONS-ORG-B-A", "集团合并审计报告附注四 第 18 页"},
		{"credit_obligation", "ORG-A", "FIN-A"}:     {"M40-LOAN-FIN-A", "对公设备融资授信主合同 第 1 页 第 1 条"},
		{"facility_mitigation", "ASSET-A", "FIN-A"}: {"M56-PLEDGE-ASSET-A", "工业厂房一顺位抵押权证及评估报告 第 3 页 表 2-1"},
		{"external_guarantee", "ORG-B", "ORG-A"}:    {"M28-GUAR-ORG-B-A", "最高额连带责任保证合同(青川集团保青川制造) 第 3 页 第 2 段 (3,000 万元)"},
		{"asset_ownership", "ORG-A", "ASSET-A"}:     {"M51-DEED-ASSET-A", "不动产权证书 第 1 页 权利人栏"},
		{"asset_lease", "ORG-C", "ASSET-A"}:         {"M77-LEASE-ASSET-A", "工业厂房租赁备案合同 第 1 页"},
		{"supply_trade", "ORG-C", "ORG-A"}:          {"M27-TRADE-ORG-C-A", "年度购销框架结算单 第 2 页"},
		{"contract_party", "ORG-A", "CON-A"}:        {"M27-CON-A-PARTY1", "采购合同签章页 甲方栏"},
		{"contract_party", "ORG-C", "CON-A"}:        {"M27-CON-A-PARTY2", "采购合同签章页 乙方栏"},
		{"facility_mitigation", "ORG-B", "FIN-A"}:   {"M28-GUAR-FIN-A", "集团授信增信担保函 第 1 页"},
		{"external_guarantee", "ORG-A", "ORG-C"}:    {"M28-GUAR-ORG-A-C", "对外连带保证合同(青川制造保星桥供应链) 第 2 页 第 4 条 (1,800 万元)"},
		// Intentionally omit provenance for {"external_guarantee", "ORG-C", "ORG-B"} so OAG flags relation_evidence_missing on the 3rd ring hop!
		{"equity_ownership", "PER-A", "ORG-B"}: {"M24-EQUITY-PER-A-B", "青川集团工商章程股东表 第 3 页 (持股 80.00%)"},
		{"equity_ownership", "PER-A", "ORG-A"}: {"M24-EQUITY-PER-A-A", "青川制造工商章程股东表 第 2 页 (直接持股 25.00%)"},
	}
	for i, row := range edges {
		ref := fmt.Sprintf("relations.csv:%d", i+2)
		var provRefs []int64
		if docMeta, hasDoc := edgeDocSources[[3]string(row)]; hasDoc {
			rec := &provenance.Provenance{
				EntityID: ref,
				Origin: provenance.Origin{
					SourceID:        "credit_dd_archive",
					RawItemID:       docMeta[0],
					EvidenceLocator: docMeta[1],
				},
			}
			check(provStore.Record(ctx, rec))
			provRefs = []int64{rec.ID}
		}
		check(store.PutRelation(ctx, &registry.RelationInstance{
			ID: ref, TenantID: tenant, RelationType: row[0], FromEntityID: row[1], ToEntityID: row[2],
			Props: edgeProps[[3]string(row)], ProvenanceRefs: provRefs, RunID: ref, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive,
		}))
	}
	seedRuleLogicAssets(ctx, logicStore, enterpriseNamespace())
	seedRuleLogicAssets(ctx, logicStore, creditScope.Namespace())
	model, err := loader.Parse(raw)
	check(err)
	skillSvc, err := skills.NewService(ctx, db, snapshot.NewLive(model), fnSvc)
	check(err)
	seedOntologySkills(ctx, skillSvc)
	if *journey {
		_, err = skillSvc.Publish(ctx, creditScope.Namespace(), groups.Actor{ID: "local-developer", Admin: true}, "skill_collateral_ltv", "1.0.0")
		check(err)
		seedJourneyCases(ctx, operational.NewCoordinator(snapshot.NewLive(model), operational.NewSQLStore(db), nil), dir)
	}
	views, err := sceneview.New(ctx, db, snapshot.NewLive(model))
	check(err)
	seedSceneViews(ctx, views.WithAssets(fnSvc, logicStore))
	setSvc, err := objectset.New(ctx, db, snapshot.NewLive(model))
	check(err)
	seedGraphInstances(ctx, graphreasoning.New(db, snapshot.NewLive(model), setSvc), tenant, *testReopen)
	apps, err := osdk.NewStore(ctx, db, snapshot.NewLive(model), fnSvc, logicStore)
	check(err)
	_, err = apps.UpsertSeededApp(ctx, enterpriseNamespace(), osdk.Application{
		ID: "APP_CREDIT_DD_OSDK", Name: "对公授信尽调套件", Package: "@cognitive/credit-dd-osdk", Domain: "njcb_corporate_credit_dd",
		Objects:    []string{"Organization", "NaturalPerson", "CreditFacility", "CollateralAsset"},
		Links:      []string{"actual_control", "credit_obligation", "facility_mitigation", "guarantee"},
		Interfaces: []string{"CreditSubject", "GuaranteeProvider"},
		Actions:    []string{"confirm_collateral_ltv_margin", "freeze_lgfv_redline_facility", "request_lease_waiver_supplement"},
		Functions:  []osdk.Ref{{ID: "calc_collateral_ltv_bps", Version: "1.0.0"}, {ID: "calc_effective_collateral_limit", Version: "1.0.0"}},
		Rules:      []osdk.Ref{{ID: "RULE_FACILITY_COLLATERAL_LTV", Version: "1.0.0"}, {ID: "RULE_CORP_LGFV_REDLINE", Version: "1.0.0"}},
		MCP:        true, Policy: osdk.Policy{Allow: true, Actions: []string{"confirm_collateral_ltv_margin", "request_lease_waiver_supplement"}},
	})
	if problem, ok := err.(*osdk.Error); ok {
		log.Fatalf("%s: %v", problem, problem.Missing)
	}
	check(err)
	fmt.Println(dir)
}
