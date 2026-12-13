// Build a new disposable SQLite database from the embedded synthetic ledger only.
package main

import (
	"context"
	"crypto/sha256"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/datasupply/domain"
	"dintal.io/harvest/foundry/datasupply/infrastructure"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlite"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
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
	case "FIN-A":
		return map[string]any{
			"scope":               "apply_this_case",
			"exposure_amount_fen": int64(4500000000),
			"nominal_amount_fen":  int64(5000000000),
			"margin_ratio_bps":    2000,
		}
	case "ASSET-A":
		return map[string]any{
			"collateral_kind":     "industrial_plant",
			"appraised_value_fen": int64(6000000000),
			"discount_cap_bps":    7000,
			"lien_rank":           1,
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

func seedRuleLogicAssets(ctx context.Context, logicStore *logicassets.Store) {
	nsBytes, err := json.Marshal([]string{"", "", "enterprise", ""})
	check(err)
	nsSum := sha256.Sum256(nsBytes)
	space := hex.EncodeToString(nsSum[:])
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

func main() {
	ctx := context.Background()
	m, err := loader.LoadYAML("ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	check(err)
	dir, err := os.MkdirTemp("", "credit-demo-")
	check(err)
	db, err := sqlite.Open(ctx, dir+"/demo.sqlite")
	check(err)
	defer db.Close()
	check(sqlite.Migrate(ctx, db))
	store := sqlite.NewRegistryStore(db)
	repo := infrastructure.NewSQLDatasetRepo(db)
	check(repo.Migrate(ctx))
	logicStore, err := logicassets.NewStore(ctx, db)
	check(err)
	design, err := ontologydesign.New(ctx, db, "sqlite", snapshot.NewLive(m))
	check(err)
	design.WithRelationCatalog(repo)
	const tenant = "synthetic-credit"
	doc, err := design.Read(ctx, tenant)
	check(err)
	types := map[string]string{}
	for _, row := range rows("objects.csv", "id,type,name") {
		id, t, name := row[0], row[1], row[2]
		keys := m.EntityTypes[t].IdentityFields
		if id == "" || types[id] != "" || len(keys) != 1 || !strings.HasPrefix(name, "样例·") {
			log.Fatal(row)
		}
		types[id] = t
		props := map[string]any{keys[0]: id, "name": name}
		maps.Copy(props, extraObjectProps(id))
		check(store.Put(ctx, &registry.Entity{ID: id, EntityType: t, TenantID: tenant, SourceID: "objects.csv", IdentityFields: map[string]any{keys[0]: id}, Props: props, LifecycleState: registry.LifecycleActive}))
	}
	edges := rows("relations.csv", "relation,source,target,decision")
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
	raw, err := design.Export(ctx, tenant, doc.Base, doc.Revision)
	check(err)
	check(os.WriteFile(dir+"/ontology.yaml", raw, 0600))
	for i, row := range edges {
		ref := fmt.Sprintf("relations.csv:%d", i+2)
		check(store.PutRelation(ctx, &registry.RelationInstance{ID: ref, TenantID: tenant, RelationType: row[0], FromEntityID: row[1], ToEntityID: row[2], RunID: ref, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive}))
	}
	seedRuleLogicAssets(ctx, logicStore)
	fmt.Println(dir)
}
