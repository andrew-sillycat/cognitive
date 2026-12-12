package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/runtime"
	pgstore "dintal.io/ontology/store/postgres"
	"dintal.io/ontology/store/sqlutil"
)

//go:embed templates/*.html
var templateFS embed.FS

var (
	tmpl      *template.Template
	kernel    *runtime.Kernel
	store     registry.RegistryStore
	provStore *pgstore.ProvenanceStore
	db        *sql.DB
)

func main() {
	var err error
	db, err = sql.Open(pgstore.DriverName, "postgres://ontology:ontology@127.0.0.1:5432/dintal_ontology?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	model, err := loader.LoadYAML("testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		log.Fatal(err)
	}
	kernel = runtime.NewKernel(model)
	store = pgstore.NewRegistryStore(db)
	provStore = pgstore.NewProvenanceStore(db)

	seedData()

	funcMap := template.FuncMap{
		"join": strings.Join,
		"mul":  func(a float64, b float64) float64 { return a * b },
	}
	tmpl = template.Must(template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html"))

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/types/", handleType)
	http.HandleFunc("/entities", handleEntities)
	http.HandleFunc("/entity/", handleEntity)
	http.HandleFunc("/graph", handleGraph)
	http.HandleFunc("/schema-graph", handleSchemaGraph)
	http.HandleFunc("/provenance/", handleProvenance)

	fmt.Println("ontology-viewer running at http://localhost:8080 (PostgreSQL)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func seedData() {
	ctx := context.Background()

	// Brands
	brands := []map[string]any{
		{"name": "比亚迪", "country": "中国", "category": "主流", "parent_group": "比亚迪集团"},
		{"name": "特斯拉", "country": "美国", "category": "新势力", "parent_group": "Tesla Inc"},
		{"name": "理想", "country": "中国", "category": "新势力", "parent_group": "理想汽车"},
		{"name": "小米", "country": "中国", "category": "新势力", "parent_group": "小米集团"},
		{"name": "蔚来", "country": "中国", "category": "新势力", "parent_group": "蔚来汽车"},
		{"name": "宝马", "country": "德国", "category": "豪华", "parent_group": "BMW Group"},
		{"name": "奔驰", "country": "德国", "category": "豪华", "parent_group": "Daimler"},
	}
	for _, b := range brands {
		putEntity(ctx, "Brand", map[string]any{"name": b["name"]}, b)
	}

	// Vehicles
	vehicles := []map[string]any{
		{"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV旗舰版", "guide_price": 25.98, "engine_type": "纯电", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "比亚迪", "model_series": "海豹", "year": 2024, "trim_name": "长续航版", "guide_price": 20.98, "engine_type": "纯电", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "比亚迪", "model_series": "仰望U9", "year": 2024, "trim_name": "标准版", "guide_price": 168.0, "engine_type": "纯电", "body_type": "跑车", "segment": "D级", "status": "预售"},
		{"brand": "比亚迪", "model_series": "宋PLUS", "year": 2024, "trim_name": "DM-i旗舰", "guide_price": 15.98, "engine_type": "插混", "body_type": "SUV", "segment": "A级", "status": "在售"},
		{"brand": "特斯拉", "model_series": "Model Y", "year": 2024, "trim_name": "长续航版", "guide_price": 26.39, "engine_type": "纯电", "body_type": "SUV", "segment": "B级", "status": "在售"},
		{"brand": "特斯拉", "model_series": "Model 3", "year": 2024, "trim_name": "焕新版", "guide_price": 24.59, "engine_type": "纯电", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "理想", "model_series": "L9", "year": 2024, "trim_name": "Max版", "guide_price": 45.98, "engine_type": "增程", "body_type": "SUV", "segment": "C级", "status": "在售"},
		{"brand": "理想", "model_series": "L7", "year": 2024, "trim_name": "Air版", "guide_price": 31.98, "engine_type": "增程", "body_type": "SUV", "segment": "B级", "status": "在售"},
		{"brand": "小米", "model_series": "SU7", "year": 2024, "trim_name": "Pro版", "guide_price": 24.59, "engine_type": "纯电", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "小米", "model_series": "SU7", "year": 2024, "trim_name": "Ultra版", "guide_price": 52.99, "engine_type": "纯电", "body_type": "轿车", "segment": "C级", "status": "在售"},
		{"brand": "蔚来", "model_series": "ET5", "year": 2024, "trim_name": "标准版", "guide_price": 29.80, "engine_type": "纯电", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "蔚来", "model_series": "ES6", "year": 2024, "trim_name": "标准版", "guide_price": 33.80, "engine_type": "纯电", "body_type": "SUV", "segment": "B级", "status": "在售"},
		{"brand": "宝马", "model_series": "3系", "year": 2024, "trim_name": "325Li", "guide_price": 32.99, "engine_type": "燃油", "body_type": "轿车", "segment": "B级", "status": "在售"},
		{"brand": "宝马", "model_series": "iX3", "year": 2024, "trim_name": "领先型", "guide_price": 39.99, "engine_type": "纯电", "body_type": "SUV", "segment": "B级", "status": "在售"},
		{"brand": "奔驰", "model_series": "C级", "year": 2024, "trim_name": "C260L", "guide_price": 33.48, "engine_type": "燃油", "body_type": "轿车", "segment": "B级", "status": "在售"},
	}
	for _, v := range vehicles {
		identity := map[string]any{"brand": v["brand"], "model_series": v["model_series"], "year": v["year"], "trim_name": v["trim_name"]}
		putEntity(ctx, "VehicleTrim", identity, v)
	}

	// Dealers
	dealers := []map[string]any{
		{"dealer_code": "BYD-SH-001", "name": "比亚迪上海浦东旗舰店", "brand": "比亚迪", "city": "上海", "level": "4S", "monthly_sales": 320},
		{"dealer_code": "BYD-BJ-001", "name": "比亚迪北京朝阳店", "brand": "比亚迪", "city": "北京", "level": "4S", "monthly_sales": 280},
		{"dealer_code": "TSLA-SH-001", "name": "特斯拉上海体验中心", "brand": "特斯拉", "city": "上海", "level": "城市展厅", "monthly_sales": 150},
		{"dealer_code": "LI-SH-001", "name": "理想上海嘉定交付中心", "brand": "理想", "city": "上海", "level": "城市展厅", "monthly_sales": 95},
		{"dealer_code": "NIO-SH-001", "name": "蔚来上海NIO House", "brand": "蔚来", "city": "上海", "level": "城市展厅", "monthly_sales": 80},
		{"dealer_code": "BMW-SH-001", "name": "宝马上海宝诚4S店", "brand": "宝马", "city": "上海", "level": "4S", "monthly_sales": 120},
	}
	for _, d := range dealers {
		putEntity(ctx, "Dealer", map[string]any{"dealer_code": d["dealer_code"]}, d)
	}

	// Campaigns
	campaigns := []map[string]any{
		{"campaign_id": "CP-2024-001", "name": "比亚迪夏季钜惠", "brand": "比亚迪", "type": "降价", "discount_amount": 2.0},
		{"campaign_id": "CP-2024-002", "name": "特斯拉引荐奖励", "brand": "特斯拉", "type": "赠品", "discount_amount": 0.0},
		{"campaign_id": "CP-2024-003", "name": "理想置换补贴", "brand": "理想", "type": "置换", "discount_amount": 1.5},
	}
	for _, c := range campaigns {
		putEntity(ctx, "Campaign", map[string]any{"campaign_id": c["campaign_id"]}, c)
	}

	// Compete Relations
	competes := []map[string]any{
		{"source_model": "比亚迪汉", "target_model": "特斯拉Model 3", "compete_type": "直接竞品", "overlap_score": 0.72, "price_gap": 1.39},
		{"source_model": "比亚迪汉", "target_model": "小米SU7", "compete_type": "直接竞品", "overlap_score": 0.68, "price_gap": 1.39},
		{"source_model": "比亚迪海豹", "target_model": "小米SU7", "compete_type": "直接竞品", "overlap_score": 0.81, "price_gap": 3.61},
		{"source_model": "特斯拉Model Y", "target_model": "蔚来ES6", "compete_type": "直接竞品", "overlap_score": 0.65, "price_gap": 7.41},
		{"source_model": "特斯拉Model Y", "target_model": "宝马iX3", "compete_type": "直接竞品", "overlap_score": 0.58, "price_gap": 13.6},
		{"source_model": "理想L9", "target_model": "蔚来ES6", "compete_type": "间接竞品", "overlap_score": 0.35, "price_gap": 12.18},
		{"source_model": "宝马3系", "target_model": "奔驰C级", "compete_type": "直接竞品", "overlap_score": 0.85, "price_gap": 0.49},
		{"source_model": "宝马3系", "target_model": "蔚来ET5", "compete_type": "潜在替代", "overlap_score": 0.42, "price_gap": 3.19},
		{"source_model": "小米SU7", "target_model": "蔚来ET5", "compete_type": "直接竞品", "overlap_score": 0.71, "price_gap": 5.21},
	}
	for _, c := range competes {
		identity := map[string]any{"source_model": c["source_model"], "target_model": c["target_model"]}
		putEntity(ctx, "CompeteRelation", identity, c)
	}

	// Seed L0 tables: schema_version, model_pack, source_registry, entity_relation
	db.ExecContext(ctx, `INSERT INTO schema_version (version,domain,ontology_hash,compatible_from,changes_summary) VALUES
		('1.0','auto_retail','abc123','1.0','["initial release"]'::jsonb),
		('1.1','auto_retail','def456','1.0','["added Campaign entity","added CompeteRelation"]'::jsonb),
		('1.2','auto_retail','ghi789','1.1','["added Affordance","added CognitiveRule","added Plasticity"]'::jsonb)
		ON CONFLICT (version) DO NOTHING`)

	db.ExecContext(ctx, `INSERT INTO model_pack (id,name,domain,version) VALUES
		('auto_retail_v1','汽车零售本体','auto_retail','1.2')
		ON CONFLICT (id) DO NOTHING`)

	db.ExecContext(ctx, `INSERT INTO source_registry (id,name,url,source_type,trust_level,freshness_class,connector_type,target_entity) VALUES
		('src_official','厂商官网API','https://api.example.com','api','official','7d','api_extract','VehicleTrim'),
		('src_autohome','汽车之家','https://www.autohome.com.cn','web_static','industry','24h','playwright_extract','VehicleTrim'),
		('src_dealer','经销商系统','https://dealer.example.com','api','official','1h','api_extract','Dealer'),
		('src_social','懂车帝UGC','https://www.dongchedi.com','social','ugc','24h','playwright_extract','VehicleTrim')
		ON CONFLICT (id) DO NOTHING`)

	// Seed business_event
	db.ExecContext(ctx, `INSERT INTO business_event (id,event_type,occurred_at,detected_at,source_mode,confidence,properties,related_entities) VALUES
		(1,'PriceChanged','2024-11-01 10:00:00Z','2024-11-01 10:05:00Z','explicit',1.0,'{"old_price":25.98,"new_price":23.98,"change_reason":"官方降价"}'::jsonb,'[{"role":"subject","entity_type":"VehicleTrim","id":"比亚迪汉"}]'::jsonb),
		(2,'CampaignStarted','2024-11-15 00:00:00Z','2024-11-15 08:00:00Z','explicit',1.0,'{"discount_amount":2.0}'::jsonb,'[{"role":"subject","entity_type":"Campaign","id":"CP-2024-001"},{"role":"context","entity_type":"Brand","id":"比亚迪"}]'::jsonb),
		(3,'NewModelLaunched','2024-12-28 10:00:00Z','2024-12-28 10:30:00Z','explicit',1.0,'{"launch_date":"2024-12-28"}'::jsonb,'[{"role":"subject","entity_type":"VehicleTrim","id":"小米SU7 Ultra"},{"role":"context","entity_type":"Brand","id":"小米"}]'::jsonb)
		ON CONFLICT (id) DO NOTHING`)

	// entity_relation: brand→vehicle, vehicle→dealer relationships
	for _, v := range vehicles {
		brand := v["brand"].(string)
		series := v["model_series"].(string)
		brandID := registry.ComputeEntityID("Brand", map[string]any{"name": brand})
		vehID := registry.ComputeEntityID("VehicleTrim", map[string]any{"brand": brand, "model_series": series, "year": v["year"], "trim_name": v["trim_name"]})
		relID := registry.ComputeRelationID("produces", brandID, vehID)
		if _, err := sqlutil.ExecPostgres(ctx, db, `INSERT INTO entity_relation (relation_id,from_entity_id,relation_type,to_entity_id,confidence) VALUES (?,?,?,?,?) ON CONFLICT (relation_id) DO NOTHING`,
			relID, brandID, "produces", vehID, 1.0); err != nil {
			log.Printf("seed produces relation: %v", err)
		}
	}
	for _, d := range dealers {
		brand := d["brand"].(string)
		brandID := registry.ComputeEntityID("Brand", map[string]any{"name": brand})
		dealerID := registry.ComputeEntityID("Dealer", map[string]any{"dealer_code": d["dealer_code"]})
		relID := registry.ComputeRelationID("authorizes", brandID, dealerID)
		if _, err := sqlutil.ExecPostgres(ctx, db, `INSERT INTO entity_relation (relation_id,from_entity_id,relation_type,to_entity_id,confidence) VALUES (?,?,?,?,?) ON CONFLICT (relation_id) DO NOTHING`,
			relID, brandID, "authorizes", dealerID, 1.0); err != nil {
			log.Printf("seed authorizes relation: %v", err)
		}
	}
	// compete relations
	for _, c := range competes {
		src := c["source_model"].(string)
		tgt := c["target_model"].(string)
		srcID, tgtID := "", ""
		for _, v := range vehicles {
			series := v["model_series"].(string)
			brand := v["brand"].(string)
			if strings.Contains(src, series) {
				srcID = registry.ComputeEntityID("VehicleTrim", map[string]any{"brand": brand, "model_series": series, "year": v["year"], "trim_name": v["trim_name"]})
			}
			if strings.Contains(tgt, series) {
				tgtID = registry.ComputeEntityID("VehicleTrim", map[string]any{"brand": brand, "model_series": series, "year": v["year"], "trim_name": v["trim_name"]})
			}
		}
		if srcID != "" && tgtID != "" {
			ctype := c["compete_type"].(string)
			score := c["overlap_score"].(float64)
			relID := registry.ComputeRelationID("competes_with", srcID, tgtID)
			if _, err := sqlutil.ExecPostgres(ctx, db, `INSERT INTO entity_relation (relation_id,from_entity_id,relation_type,to_entity_id,properties,confidence) VALUES (?,?,?,?,?,?) ON CONFLICT (relation_id) DO NOTHING`,
				relID, srcID, "competes_with", tgtID, fmt.Sprintf(`{"compete_type":"%s"}`, ctype), score); err != nil {
				log.Printf("seed competes_with relation: %v", err)
			}
		}
	}
}

func putEntity(ctx context.Context, entityType string, identity map[string]any, props map[string]any) {
	e := &registry.Entity{
		ID:             registry.ComputeEntityID(entityType, identity),
		EntityType:     entityType,
		TenantID:       "default",
		IdentityFields: identity,
		Props:          props,
		LifecycleState: registry.LifecycleActive,
		SyncState:      registry.SyncSynced,
		SchemaVersion:  "1.0",
	}
	store.Put(ctx, e)
	provStore.Record(ctx, &provenance.Provenance{
		EntityID:     e.ID,
		PropertyName: "",
		Origin:       provenance.Origin{SourceID: "seed_data"},
		Derivation:   provenance.Derivation{Pipeline: "manual_import", Confidence: 0.9},
	})
}
