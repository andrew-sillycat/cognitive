// Command cognitive-server 启动业务版图常驻 Web 服务。
//
// 数据通路（架构 [认知中心] §1.6）：
//   - L0 EntityType / Property / Relation / Rule —— 通过 [本体契约] 加载 model_pack YAML
//   - L1 Entity / RelationInstance               —— 通过 [事实消费] OAG，背后 = MySQL `entity` / `entity_relation`
//
// 不再走内存仓库；启动需要可达的 MySQL。
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"

	"dintal.io/harvest/cognitive"
	"dintal.io/harvest/cognitive/transport"
	"dintal.io/harvest/intent"
	"dintal.io/harvest/internal/demo/provider"
	"dintal.io/harvest/observability/agentops"
	"dintal.io/harvest/reasoning"
	"dintal.io/harvest/skill"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
	mysqlstore "dintal.io/ontology/store/mysql"
)

const (
	defaultDSN         = "ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true"
	defaultModelPack   = "model_packs/auto_retail/ontology.yaml"
	defaultListenAddr  = ":9902"
	defaultLLMConfig   = "config.yaml"
	envDSN             = "HARVEST_MYSQL_DSN"
	envListenAddr      = "HARVEST_LISTEN_ADDR"
	envModelPack       = "HARVEST_MODEL_PACK"
	envLLMConfig       = "HARVEST_LLM_CONFIG"
	envAgentopsBaseURL = "HARVEST_AGENTOPS_BASE_URL"
	envAgentopsPubKey  = "HARVEST_AGENTOPS_PUBLIC_KEY"
	envAgentopsSecKey  = "HARVEST_AGENTOPS_SECRET_KEY"
)

func main() {
	dsn := flag.String("dsn", envOr(envDSN, defaultDSN), "MySQL DSN, env "+envDSN)
	addr := flag.String("addr", envOr(envListenAddr, defaultListenAddr), "Listen address, env "+envListenAddr)
	modelPack := flag.String("model-pack", envOr(envModelPack, defaultModelPack), "Path to model_pack ontology.yaml, env "+envModelPack)
	llmConfig := flag.String("llm-config", envOr(envLLMConfig, defaultLLMConfig), "Path to LLM config.yaml, env "+envLLMConfig)
	migrate := flag.Bool("migrate", true, "Run MySQL DDL migrations on startup")
	agentopsBaseURL := flag.String("agentops-base-url", envOr(envAgentopsBaseURL, ""), "agentops/Langfuse base URL, empty disables upload, env "+envAgentopsBaseURL)
	agentopsPubKey := flag.String("agentops-public-key", envOr(envAgentopsPubKey, ""), "agentops public key, env "+envAgentopsPubKey)
	agentopsSecKey := flag.String("agentops-secret-key", envOr(envAgentopsSecKey, ""), "agentops secret key, env "+envAgentopsSecKey)
	flag.Parse()

	ctx := context.Background()

	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		log.Fatalf("cognitive-server: open mysql: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("cognitive-server: ping mysql %s: %v", *dsn, err)
	}

	if *migrate {
		if err := mysqlstore.Migrate(ctx, db); err != nil {
			log.Fatalf("cognitive-server: migrate: %v", err)
		}
	}

	model, err := loadModel(*modelPack)
	if err != nil {
		log.Fatalf("cognitive-server: load model_pack %s: %v", *modelPack, err)
	}

	// 同步本体定义（含 bound_sources）到 L0 表（幂等 UPSERT）
	if err := mysqlstore.SyncModelToDB(ctx, db, model); err != nil {
		log.Fatalf("cognitive-server: sync model to db: %v", err)
	}

	regStore := mysqlstore.NewRegistryStore(db)
	oagService := oag.NewService(model, regStore, regStore)

	snap := cognitive.StaticSnapshot{Model: model}
	oagClient := cognitive.ServiceOAGClient{Service: oagService}

	reasoningOAG := reasoning.ServiceOAGClient{Service: oagService}

	// L0: AC 同义词索引
	synonymIndex := intent.BuildSynonymIndex(model)
	if err := synonymIndex.LoadInstances(ctx, model, regStore, "", 500); err != nil {
		log.Printf("warning: load entity instances into synonym index: %v", err)
	}
	synonymIndex.CompileIfDirty()

	// 加载业务能力（SkillPack）
	skillEngine := skill.NewEngine()
	skillPackDir := filepath.Join(filepath.Dir(os.Args[0]), "skill_packs")
	if info, err := os.Stat("skill_packs"); err == nil && info.IsDir() {
		skillPackDir = "skill_packs"
	}
	if err := skillEngine.Load(skillPackDir); err != nil {
		log.Printf("warning: load skill_packs from %s: %v", skillPackDir, err)
	} else if skillEngine.PackCount() > 0 {
		// 注入 triggers 到同义词索引
		for id, pack := range skillEngine.Packs() {
			synonymIndex.AddSkillTriggers(id, pack.Triggers)
		}
		synonymIndex.CompileIfDirty()
		log.Printf("SkillEngine loaded (%d packs)", skillEngine.PackCount())
	}

	// 加载 LLM 配置，接入 L2 语义匹配 + L3 LLM 意图理解
	var semanticIndex *intent.SemanticIndex
	var llmResolver intent.LLMResolver
	llmCfg, llmCfgErr := loadLLMConfig(*llmConfig)
	if llmCfgErr != nil {
		log.Printf("warning: load llm config %s: %v (L2/L3 intent disabled)", *llmConfig, llmCfgErr)
	} else {
		emb, llm := provider.NewFromConfig(llmCfg)
		llmResolver = llm
		if emb != nil {
			if encoder, ok := emb.(intent.Encoder); ok {
				semanticIndex = intent.NewSemanticIndex(encoder, intent.SemanticIndexConfig{})
				intent.LoadSemanticEntries(semanticIndex, model)
				log.Printf("L2 semantic index loaded (embedding=%s)", llmCfg.Embedding.Model)
			}
		}
		if llm != nil {
			log.Printf("L3 LLM resolver enabled (model=%s)", llmCfg.LLM.Model)
		}
	}

	intentRouter := intent.NewRouter(synonymIndex, semanticIndex, llmResolver)
	log.Printf("L0 synonym index loaded (%d terms)", synonymIndex.Size())

	// 构建 chat fallback client（闲聊/低置信意图走 LLM 直接回复）
	var chatClient reasoning.ChatClient
	if llmCfgErr == nil && llmCfg.LLM.BaseURL != "" && llmCfg.LLM.APIKey != "" {
		chatClient = &reasoning.OpenAIChatClient{
			BaseURL:   llmCfg.LLM.BaseURL,
			APIKey:    llmCfg.LLM.APIKey,
			Model:     llmCfg.LLM.Model,
			MaxTokens: llmCfg.LLM.MaxTokens,
		}
		log.Printf("Chat fallback enabled (model=%s)", llmCfg.LLM.Model)
	}

	engine := reasoning.NewEngine(reasoning.EngineConfig{
		Extractor: reasoning.RouterIntentExtractor{Router: intentRouter},
		OAG:       reasoningOAG,
		Schema:    snap,
		Answers:   reasoning.AnswerBuilder{},
		Chat:      chatClient,
		Skill:     skillEngine,
	})
	agentopsClient := agentops.NewClient(*agentopsBaseURL, *agentopsPubKey, *agentopsSecKey)
	if agentopsClient != nil {
		log.Printf("agentops upload enabled: %s", *agentopsBaseURL)
	}
	qaIndex := mysqlstore.NewQAIndexStore(db)

	// 装配 cognitive 服务层，投影成 /api/cognitive/... 路由（transport 层）。
	// cmd 只做装配 + 宿主关切（健康检查、页面 serving），不持有业务 handler。
	// 单个 BindingStore 实例供 Mapping 与 SourceSupply 复用，避免两 service 的 store 行为分叉。
	bindingStore := mysqlstore.NewBindingStore(db)
	overlayStore := cognitive.NewMemOverlayStore()
	proposalStore := cognitive.NewMemProposalStore()
	schemaCache := cognitive.NewMemSchemaCache()
	entityTypeProposalStore := cognitive.NewMemEntityTypeProposalStore()

	entityWorkbench := cognitive.NewEntityWorkbenchService(snap, oagClient, bindingStore, overlayStore, proposalStore)
	entityWorkbench.SetEntityTypeProposalStore(entityTypeProposalStore)

	dataSupplyStore := cognitive.NewMySQLDataSupplyStore(db)
	if err := dataSupplyStore.SeedDucha(ctx); err != nil {
		log.Printf("warning: seed ducha datasources: %v", err)
	}
	dataSupplyService := cognitive.NewDataSupplyService(dataSupplyStore, snap, bindingStore)

	assetStore := cognitive.NewMemAssetStore()
	assetService := cognitive.NewAssetService(snap, assetStore)

	capRunStore := cognitive.NewMemCapabilityRunStore()
	capEngine := cognitive.NewCapabilityEngine(snap, oagClient, capRunStore)

	aiFoundation := cognitive.NewAIFoundationService()

	graphTraverse := cognitive.NewGraphTraverseService(oagClient)

	twinService := newTwinService(snap, oagClient, dataSupplyStore, bindingStore)

	// 通用 CRUD Gateway — 所有写入操作的统一入口
	gatewayStore := cognitive.NewRegistryGatewayAdapter(regStore)
	objectGateway := cognitive.NewObjectGateway(snap, gatewayStore)

	cognitiveHandler := transport.NewHandler(transport.Deps{
		Skeleton:        cognitive.NewSkeletonService(snap, oagClient),
		Instance:        cognitive.NewInstanceService(snap, oagClient),
		Twin:            twinService,
		Analysis:        cognitive.NewAnalysisEngineWithTwin(twinService, snap, oagClient),
		Ask:             cognitive.NewAskService(engine, agentopsClient, qaIndex),
		Mapping:         cognitive.NewMappingService(snap, bindingStore, model.Version),
		SourceSupply:    cognitive.NewSourceSupplyService(snap, bindingStore),
		MetaModel:       cognitive.NewMetaModelService(snap),
		BusinessMap:     cognitive.NewBusinessMapService(snap, oagClient, bindingStore),
		EntityWorkbench: entityWorkbench,
		DataSource:      cognitive.NewDataSourceService(snap, bindingStore, schemaCache),
		InstanceGraph:   cognitive.NewInstanceGraphService(snap, oagClient, bindingStore),
		DataSupply:      dataSupplyService,
		Asset:           assetService,
		CapEngine:       capEngine,
		AIFoundation:    aiFoundation,
		GraphTraverse:   graphTraverse,
		Vocabulary:      cognitive.NewVocabularyService(model, cognitive.NewMySQLTermStore(db), cognitive.NewMySQLBusinessDomainStore(db), chatClient),
		ObjectGateway:   objectGateway,
		ModelDomain:     model.Domain,
		ModelVersion:    model.Version,
	})

	mux := http.NewServeMux()
	mux.Handle("/api/", cognitiveHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})

	httpSrv := &http.Server{Addr: *addr, Handler: mux}
	log.Printf("业务版图工作台: http://%s/  (model_pack=%s@%s, mysql=%s)", displayAddr(*addr), model.Domain, model.Version, redactDSN(*dsn))
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("cognitive-server: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadModel 自动适配单文件 ontology.yaml 和多文件 model_pack 目录两种形态。
func loadModel(path string) (*schema.OntologyModel, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		pack, err := loader.LoadPack(path)
		if err != nil {
			return nil, err
		}
		return pack.Model, nil
	}
	if filepath.Ext(path) != ".yaml" && filepath.Ext(path) != ".yml" {
		return nil, fmt.Errorf("unsupported model_pack path: %s (expect dir or *.yaml)", path)
	}
	return loader.LoadYAML(path)
}

func displayAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

// redactDSN 隐藏密码字段，只回显 user@host/db。
func redactDSN(dsn string) string {
	at := strings.Index(dsn, "@")
	colon := strings.Index(dsn, ":")
	if at == -1 || colon == -1 || colon >= at {
		return dsn
	}
	return dsn[:colon+1] + "***" + dsn[at:]
}

func newTwinService(snap cognitive.SnapshotProvider, oagClient cognitive.OAGClient, ds cognitive.DataSupplyStore, bs cognitive.BindingStore) *cognitive.TwinService {
	svc := cognitive.NewTwinService(snap, oagClient)
	svc.SetDataSupply(ds, bs)
	return svc
}

// loadLLMConfig 加载 LLM config.yaml（OpenAI 兼容协议配置）
func loadLLMConfig(path string) (provider.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return provider.Config{}, err
	}
	var cfg provider.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return provider.Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}
