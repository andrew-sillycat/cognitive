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
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"

	"dintal.io/harvest/cognitive"
	"dintal.io/harvest/cognitive/recommend"
	"dintal.io/harvest/cognitive/transport"
	"dintal.io/harvest/intent"
	"dintal.io/harvest/internal/demo/provider"
	"dintal.io/harvest/observability/agentops"
	"dintal.io/harvest/reasoning"
	"dintal.io/harvest/skill"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
	graphsync "dintal.io/ontology/store/graph"
	memgraphstore "dintal.io/ontology/store/graph/memgraph"
	mysqlstore "dintal.io/ontology/store/mysql"
)

const (
	defaultDSN         = "ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true"
	defaultModelPack   = "model_packs/futian-oa-drafting-v0.2"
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

	// 连接 Memgraph 图数据库
	graphStore, err := memgraphstore.New(memgraphstore.Config{URI: envOr("HARVEST_GRAPH_URI", "bolt://localhost:7687")})
	if err != nil {
		log.Printf("cognitive-server: memgraph connect: %v (graph features disabled)", err)
	} else {
		if err := graphStore.Ping(ctx); err != nil {
			log.Printf("cognitive-server: memgraph ping: %v (graph features disabled)", err)
			graphStore = nil
		} else {
			log.Println("cognitive-server: memgraph connected")
			defer graphStore.Close(ctx)
		}
	}

	regStore := mysqlstore.NewRegistryStore(db)
	oagService := oag.NewService(model, regStore, regStore)

	// 图同步：MySQL → Memgraph（仅在图库可用时执行）
	if graphStore != nil {
		syncer := graphsync.NewSyncer(graphStore, regStore, regStore, graphsync.SyncConfig{
			MinConfidence: 0.5,
		})
		for entityType := range model.EntityTypes {
			synced, err := syncer.BulkSync(ctx, entityType, "default")
			if err != nil {
				log.Printf("cognitive-server: graph sync %s: %v", entityType, err)
			} else if synced > 0 {
				log.Printf("cognitive-server: graph sync %s: %d nodes", entityType, synced)
			}
		}
	}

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
	aiWorkbenchStore := cognitive.NewMemAIWorkbenchStore()
	// 业务词汇/术语服务(供 Deps 与 AI 工作台 L1 指标类比复用同一实例)
	vocabularyService := cognitive.NewVocabularyService(model, cognitive.NewMySQLTermStore(db), cognitive.NewMySQLBusinessDomainStore(db), chatClient)
	// 推荐引擎 + L2 数据画像缓存 + 周期调度器(指标探查;实时 L0/L1 + 周期 L2)
	// L3 语义精修(P6):chatClient 非 nil 时接框架 LLM 做候选重排/置信度微调;nil 时退化到确定性结果。
	recommendRefiner := cognitive.NewMetricRefiner(chatClient)
	recommendEngine := recommend.NewDefaultEngine(recommendRefiner)
	recommendCache := recommend.NewMemRecommendationStore()
	recommendQuery := cognitive.NewOAGReadOnlyQuery(oagClient, "")
	recommendScheduler := recommend.NewScheduler(recommendEngine, recommendCache, nil)
	// 注册周期目标:对全部实体跑 L2 数据画像(batch)
	recommendScheduler.Register(recommend.ScheduleTarget{
		CapabilityID: recommend.MetricCapabilityID,
		EntityIDs:    sortedModelEntityIDs(model),
		ContextFn: func() *recommend.RecommendContext {
			return &recommend.RecommendContext{
				Model:     snap.CurrentModel(),
				Query:     recommendQuery,
				EntityIDs: sortedModelEntityIDs(snap.CurrentModel()),
			}
		},
	})
	// 每日 03:17 预计算 L2 画像(避开整点);冷启动先跑一次填缓存
	if err := recommendScheduler.Start(ctx, "17 3 * * *"); err != nil {
		log.Printf("cognitive-server: recommend scheduler start: %v", err)
	} else {
		defer recommendScheduler.Stop()
	}
	// 能力级 dry-run(供 Deps 与 AI 工作台卡片生成复用同一实例)
	capabilityDryRun := cognitive.NewCapabilityDryRunService(snap, cognitive.NewLogicDryRunService(snap, chatClient), oagClient)
	// AI 工作台卡片生成的语义匹配:复用 intentRouter(L0/L2/L3),适配成 CardIntentRouter
	cardRouter := cardRouterAdapter{router: intentRouter}

	entityWorkbench := cognitive.NewEntityWorkbenchService(snap, oagClient, bindingStore, overlayStore, proposalStore)
	entityWorkbench.SetEntityTypeProposalStore(entityTypeProposalStore)

	// 治理投影 — 复用与 entity-workbench 同源依赖（snapshot/binding/overlay），只读组合。
	governanceProjection := cognitive.NewGovernanceProjectionService(snap, bindingStore, overlayStore)

	// 能力编排：3 类 executor（det/validate 零 LLM；llm 走框架 chatClient，不 import LLM SDK）。
	orchExecutors := map[string]cognitive.BlockExecutor{
		schema.ActionEvalDeterministic: cognitive.NewDeterministicExecutor(),
		schema.ActionEvalValidate:      cognitive.NewValidateExecutor(),
	}
	if chatClient != nil {
		orchExecutors[schema.ActionEvalLLM] = cognitive.NewLLMExecutor(chatClient, snap)
	}
	orchEngine := cognitive.NewOrchestrationEngine(snap, orchExecutors)
	orchestrationService := cognitive.NewOrchestrationService(
		snap, orchEngine,
		cognitive.NewMemOrchestrationDraftStore(),
		cognitive.NewMemOrchestrationRunStore(),
		proposalStore,
	)

	// 知识入图（T-023）：inbox 本地目录（Phase 1，真实 OBS 待 adapter）。
	ingestInboxDir := envOr("HARVEST_INGEST_INBOX", "")
	ingestService := cognitive.NewIngestService(snap, cognitive.NewMemIngestTaskStore(), proposalStore, ingestInboxDir)

	dataSupplyStore := cognitive.NewMySQLDataSupplyStore(db)
	if err := dataSupplyStore.SeedDucha(ctx); err != nil {
		log.Printf("warning: seed ducha datasources: %v", err)
	}
	dataSupplyService := cognitive.NewDataSupplyService(dataSupplyStore, snap, bindingStore)

	assetStore := cognitive.NewMemAssetStore()
	assetService := cognitive.NewAssetService(snap, assetStore)
	eventStore := mysqlstore.NewEventStore(db)
	instanceTimeline := cognitive.NewInstanceTimelineService(ontologyTimelineStore{store: eventStore})

	// CapabilityRun 落 MySQL（store 用 schema.CapabilityRun，结构化满足 cognitive 接口，无需适配器）。
	capRunStore := mysqlstore.NewCapabilityRunStore(db)
	capEngine := cognitive.NewCapabilityEngine(snap, oagClient, capRunStore)

	// 能力运行时编排（T-020 Phase 2）：路由 → Logic 引擎 → Action 执行器 → 留痕。
	// 复用上面已构造的 capabilityDryRun 内含的 LogicDryRunService 作单条规则评估真相。
	// 留痕落 MySQL（ontology store），cmd 适配器翻译 cognitive 类型 ↔ store row。
	ruleTraceStore := ruleTraceStoreAdapter{store: mysqlstore.NewRuleTraceStore(db)}
	actionLogStore := actionLogStoreAdapter{store: mysqlstore.NewActionLogStore(db)}
	logicEngine := cognitive.NewLogicEngine(snap, cognitive.NewLogicDryRunService(snap, chatClient), ruleTraceStore)
	actionExecutor := cognitive.NewActionExecutor(snap, capEngine, actionLogStore)
	capRuntime := cognitive.NewCapabilityRuntime(capEngine, logicEngine, actionExecutor, capRunStore, ruleTraceStore, actionLogStore)

	aiFoundation := cognitive.NewAIFoundationService()

	graphTraverse := cognitive.NewGraphTraverseService(oagClient)

	twinService := newTwinService(snap, oagClient, dataSupplyStore, bindingStore)

	// 通用 CRUD Gateway — 所有写入操作的统一入口
	gatewayStore := cognitive.NewRegistryGatewayAdapter(regStore)
	objectGateway := cognitive.NewObjectGateway(snap, gatewayStore)

	// 知识溯源 — 双追溯。knowledge 从快照+provenance 派生，reasoning 从内存 trace store seed。
	// 回填 reasoning lookup，让 knowledge 详情能反查 linked_trace_refs（红线 R4 双向穿透）。
	reasoningTraceStore := cognitive.NewMemReasoningTraceStore()
	reasoningLineage := cognitive.NewReasoningLineageService(reasoningTraceStore)
	knowledgeLineage := cognitive.NewKnowledgeLineageService(snap, bindingStore)
	knowledgeLineage.SetReasoningLookup(reasoningLineage)
	// 视图投影层：把双追溯数据层压平成前端 三模式 契约（fact-assets/design-assets/reasoning-traces）。
	lineageView := cognitive.NewLineageViewService(knowledgeLineage, reasoningLineage, snap)

	// 业务版图服务单独命名，供 Deps 与 CardService 复用同一实例。
	businessMap := cognitive.NewBusinessMapService(snap, oagClient, bindingStore)
	// 卡片底座产卡编排层：S4 探索诊断卡片流（诊断/缺口/统计/溯源/追踪），只读。
	cardService := cognitive.NewCardService(businessMap, lineageView)

	// 拟办状态迁移应用（§16，M2）：状态机引擎 + Task 聚合根 + 可插拔路由 + 溯源。
	// 路由用 LogicRoutingPlanner（跑职责匹配规则；本体无规则时返回空链，不伪造）。
	draftingPlanner := cognitive.NewLogicRoutingPlanner(logicEngine)
	draftingService := cognitive.NewDraftingService(
		cognitive.NewMemDraftingTaskStore(), capRunStore, actionLogStore, ruleTraceStore, draftingPlanner)

	cognitiveHandler := transport.NewHandler(transport.Deps{
		Skeleton:         cognitive.NewSkeletonService(snap, oagClient),
		Instance:         cognitive.NewInstanceService(snap, oagClient),
		Twin:             twinService,
		Analysis:         cognitive.NewAnalysisEngineWithTwin(twinService, snap, oagClient),
		Ask:              cognitive.NewAskService(engine, agentopsClient, qaIndex),
		Mapping:          cognitive.NewMappingService(snap, bindingStore, model.Version),
		SourceSupply:     cognitive.NewSourceSupplyService(snap, bindingStore),
		MetaModel:        cognitive.NewMetaModelService(snap),
		BusinessMap:      businessMap,
		EntityWorkbench:  entityWorkbench,
		Governance:       governanceProjection,
		Orchestration:    orchestrationService,
		Ingest:           ingestService,
		DataSource:       cognitive.NewDataSourceService(snap, bindingStore, schemaCache),
		InstanceGraph:    cognitive.NewInstanceGraphService(snap, oagClient, bindingStore),
		InstanceTimeline: instanceTimeline,
		LogicList:        cognitive.NewLogicListService(snap),
		LogicDryRun:      cognitive.NewLogicDryRunService(snap, chatClient),
		CapabilityDryRun: capabilityDryRun,
		AIWorkbench:      cognitive.NewAIWorkbenchService(snap, aiWorkbenchStore, cardRouter, capabilityDryRun).WithVocab(cognitive.NewVocabTermLookup(vocabularyService)).WithRecommendCache(recommendCache).WithEngine(recommendEngine),
		LineageView:      lineageView,
		Cards:            cardService,
		Drafting:         draftingService,
		DataSupply:       dataSupplyService,
		Asset:            assetService,
		CapEngine:        capEngine,
		CapRuntime:       capRuntime,
		AIFoundation:     aiFoundation,
		GraphTraverse:    graphTraverse,
		Vocabulary:       vocabularyService,
		ObjectGateway:    objectGateway,
		ModelDomain:      model.Domain,
		ModelVersion:     model.Version,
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

// sortedModelEntityIDs 返回模型里全部实体类型名（升序，调度器周期画像目标用）。
func sortedModelEntityIDs(model *schema.OntologyModel) []string {
	if model == nil {
		return nil
	}
	ids := make([]string, 0, len(model.EntityTypes))
	for name := range model.EntityTypes {
		ids = append(ids, name)
	}
	sort.Strings(ids)
	return ids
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

// cardRouterAdapter 把 intent.Router 适配成 cognitive.CardIntentRouter。
// AI 工作台卡片生成的语义匹配复用同一套 L0/L2/L3 路由,不重复造。
type cardRouterAdapter struct {
	router *intent.Router
}

func (a cardRouterAdapter) Route(query string) cognitive.CardRouteResult {
	in := a.router.Route(query)
	if in == nil {
		return cognitive.CardRouteResult{}
	}
	return cognitive.CardRouteResult{
		CapabilityID: in.CapabilityID,
		Confidence:   in.Confidence,
		ResolvedBy:   in.ResolvedBy,
	}
}
