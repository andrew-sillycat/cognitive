// Command cognitive-server 启动业务版图常驻 Web 服务。
//
// 数据通路（架构 [认知中心] §1.6）：
//   - L0 EntityType / Property / Relation / Rule —— 通过 [本体契约] 加载 model_pack YAML
//   - L1 Entity / RelationInstance               —— 通过 [事实消费] OAG，背后 = PostgreSQL/SQLite `entity` / `entity_relation`
//
// 不再走内存仓库；启动需要可达的 PostgreSQL（或 --store=sqlite）。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"

	aipask "dintal.io/harvest/aip/ask"
	capruntime "dintal.io/harvest/aip/capability"
	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/graph"
	"dintal.io/harvest/aip/intent"
	"dintal.io/harvest/aip/km"
	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/aip/mcp"
	"dintal.io/harvest/aip/observability/agentops"
	aiposdk "dintal.io/harvest/aip/osdk"
	"dintal.io/harvest/aip/reasoning"
	"dintal.io/harvest/aip/recommend"
	"dintal.io/harvest/aip/skill"
	"dintal.io/harvest/aip/trace"
	"dintal.io/harvest/fde/factory"
	"dintal.io/harvest/fde/sopdiscovery"
	foundryassets "dintal.io/harvest/foundry/assets"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/catalog"
	"dintal.io/harvest/foundry/collector"
	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	datasupplyinfra "dintal.io/harvest/foundry/datasupply/infrastructure"
	datasupplyports "dintal.io/harvest/foundry/datasupply/ports"
	"dintal.io/harvest/foundry/entityworkbench"
	"dintal.io/harvest/foundry/evidence"
	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/functions"
	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/governance"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/harvestschedule"
	instances "dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/lineage"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/metamodel"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/harvest/internal/demo/provider"
	"dintal.io/harvest/platform/authn"
	platformcapability "dintal.io/harvest/platform/capability"
	"dintal.io/harvest/platform/jobcenter"
	"dintal.io/harvest/platform/modelcatalog"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/oag"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/schema"
	graphsync "dintal.io/ontology/store/graph"
	memgraphstore "dintal.io/ontology/store/graph/memgraph"
	pgstore "dintal.io/ontology/store/postgres"
	sqlitestore "dintal.io/ontology/store/sqlite"

	_ "modernc.org/sqlite"
)

const (
	defaultDSN                  = "postgres://ontology:ontology@127.0.0.1:5432/dintal_ontology?sslmode=disable"
	defaultModelPack            = "model_packs/futian-oa-drafting-v0.2"
	defaultListenAddr           = ":9902"
	defaultLLMConfig            = "config.yaml"
	defaultSQLiteDSN            = "file:dintal-ontology.sqlite?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	envDSN                      = "HARVEST_POSTGRES_DSN"
	envListenAddr               = "HARVEST_LISTEN_ADDR"
	envModelPack                = "HARVEST_MODEL_PACK"
	envLLMConfig                = "HARVEST_LLM_CONFIG"
	envAgentopsBaseURL          = "HARVEST_AGENTOPS_BASE_URL"
	envAgentopsPubKey           = "HARVEST_AGENTOPS_PUBLIC_KEY"
	envAgentopsSecKey           = "HARVEST_AGENTOPS_SECRET_KEY"
	envStore                    = "HARVEST_STORE"             // postgres | sqlite
	envMCPSecret                = "HARVEST_MCP_BEARER_SECRET" // MCP 共享 bearer；空则 /mcp fail-closed
	envMCPTenant                = "HARVEST_MCP_TENANT"        // MCP 单租户部署的租户 id
	envSQLiteDSN                = "HARVEST_SQLITE_DSN"
	envOperatorPacks            = "HARVEST_OPERATOR_PACKS"
	envPipelineArtifacts        = "HARVEST_PIPELINE_ARTIFACTS"
	envDocumentExtractor        = "HARVEST_DOCUMENT_EXTRACTOR"
	envDocumentExtractorCommand = "HARVEST_DOCUMENT_EXTRACTOR_COMMAND"
	envDocumentParserCommand    = "HARVEST_DOCUMENT_PARSER_COMMAND"
	envDocumentOCRCommand       = "HARVEST_DOCUMENT_OCR_COMMAND"
	envDocumentProviderWorkDir  = "HARVEST_DOCUMENT_PROVIDER_WORKDIR"
	envGiteaURL                 = "HARVEST_GITEA_URL"
	envGiteaToken               = "HARVEST_GITEA_TOKEN"
	envGiteaOwner               = "HARVEST_GITEA_OWNER"
	envGiteaRepo                = "HARVEST_GITEA_REPO"
	envGiteaBranch              = "HARVEST_GITEA_BRANCH"
	envIndustryPackRoot         = "HARVEST_INDUSTRY_PACK_ROOT"
)

func main() {
	dsn := flag.String("dsn", envOr(envDSN, defaultDSN), "PostgreSQL DSN, env "+envDSN)
	addr := flag.String("addr", envOr(envListenAddr, defaultListenAddr), "Listen address, env "+envListenAddr)
	demoTenant := flag.String("osdk-demo-tenant", "", "OSDK local demo instance tenant (loopback with disabled auth only)")
	modelPack := flag.String("model-pack", envOr(envModelPack, defaultModelPack), "Path to model_pack, ontology.yaml, or declarative solution directory, env "+envModelPack)
	llmConfig := flag.String("llm-config", envOr(envLLMConfig, defaultLLMConfig), "Path to LLM config.yaml, env "+envLLMConfig)
	migrate := flag.Bool("migrate", true, "Run DB DDL migrations on startup")
	storeKind := flag.String("store", envOr(envStore, "postgres"), "Storage driver: postgres|sqlite (sqlite for local testing without PostgreSQL), env "+envStore)
	sqliteDSN := flag.String("sqlite-dsn", envOr(envSQLiteDSN, defaultSQLiteDSN), "SQLite DSN when --store=sqlite, env "+envSQLiteDSN)
	operatorPacks := flag.String("operator-packs", envOr(envOperatorPacks, "operator_packs"), "Path to declarative pipeline operator packs, env "+envOperatorPacks)
	pipelineArtifacts := flag.String("pipeline-artifacts", envOr(envPipelineArtifacts, "pipeline_artifacts"), "Path to immutable pipeline row artifacts, env "+envPipelineArtifacts)
	logicCodeImage := flag.String("logic-code-image", envOr("HARVEST_LOGIC_CODE_IMAGE", ""), "Optional digest-pinned Docker image for Python Logic execution")
	documentExtractorMode := flag.String("document-extractor", envOr(envDocumentExtractor, "auto"), "Document extraction runtime: auto|disabled|command|chat, env "+envDocumentExtractor)
	documentExtractorCommand := flag.String("document-extractor-command", envOr(envDocumentExtractorCommand, ""), "Schema-bound candidate extractor command; empty auto-detects local provider, env "+envDocumentExtractorCommand)
	documentParserCommand := flag.String("document-parser-command", envOr(envDocumentParserCommand, ""), "MinerU-compatible document parser command; empty auto-detects local provider, env "+envDocumentParserCommand)
	documentOCRCommand := flag.String("document-ocr-command", envOr(envDocumentOCRCommand, ""), "PaddleOCR-compatible OCR command; empty auto-detects local provider, env "+envDocumentOCRCommand)
	documentProviderWorkDir := flag.String("document-provider-workdir", envOr(envDocumentProviderWorkDir, ""), "Private document provider staging directory, env "+envDocumentProviderWorkDir)
	giteaURL := flag.String("gitea-url", envOr(envGiteaURL, ""), "Optional Gitea API base URL for immutable Factory releases, env "+envGiteaURL)
	giteaToken := flag.String("gitea-token", envOr(envGiteaToken, ""), "Gitea API token, env "+envGiteaToken)
	giteaOwner := flag.String("gitea-owner", envOr(envGiteaOwner, ""), "Gitea repository owner, env "+envGiteaOwner)
	giteaRepo := flag.String("gitea-repo", envOr(envGiteaRepo, ""), "Gitea repository name, env "+envGiteaRepo)
	giteaBranch := flag.String("gitea-branch", envOr(envGiteaBranch, "main"), "Gitea release branch, env "+envGiteaBranch)
	industryPackRoot := flag.String("industry-pack-root", envOr(envIndustryPackRoot, filepath.Join("..", "CognitiveFactory", "runtime", "data", "industries")), "Industry pack root for project imports, env "+envIndustryPackRoot)
	agentopsBaseURL := flag.String("agentops-base-url", envOr(envAgentopsBaseURL, ""), "agentops/Langfuse base URL, empty disables upload, env "+envAgentopsBaseURL)
	agentopsPubKey := flag.String("agentops-public-key", envOr(envAgentopsPubKey, ""), "agentops public key, env "+envAgentopsPubKey)
	agentopsSecKey := flag.String("agentops-secret-key", envOr(envAgentopsSecKey, ""), "agentops secret key, env "+envAgentopsSecKey)
	flag.Parse()
	if *demoTenant != "" && (!allowLocalBrowserDemo(*addr, os.Getenv(envAuthMode)) || strings.TrimSpace(*demoTenant) == "") {
		log.Fatal("-osdk-demo-tenant requires a non-empty tenant, loopback listener and disabled authentication")
	}

	ctx := context.Background()

	// 装配存储后端。postgres = 生产路径；sqlite = 本地单文件端到端测试。
	storage := newStorageAdapter(*storeKind)
	db, err := storage.open(ctx, *dsn, *sqliteDSN)
	if err != nil {
		log.Fatalf("cognitive-server: open db (%s): %v", *storeKind, err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("cognitive-server: ping db (%s): %v", *storeKind, err)
	}

	if *migrate {
		if err := storage.migrate(ctx, db); err != nil {
			log.Fatalf("cognitive-server: migrate: %v", err)
		}
	}

	model, err := loadModel(*modelPack)
	if err != nil {
		log.Fatalf("cognitive-server: load model_pack %s: %v", *modelPack, err)
	}
	solutionPipelineTemplates, err := pipeline.LoadSolutionDefinitionTemplates(*modelPack)
	if err != nil {
		log.Fatalf("cognitive-server: load solution pipeline templates %s: %v", *modelPack, err)
	}
	if len(solutionPipelineTemplates) > 0 {
		log.Printf("Solution Pipeline Registry loaded (%d templates)", len(solutionPipelineTemplates))
	}

	// 同步本体定义（含 bound_mappings）到 L0 表（幂等 UPSERT）
	if err := storage.syncModel(ctx, db, model); err != nil {
		log.Fatalf("cognitive-server: sync model to db: %v", err)
	}

	// 连接 Memgraph 图数据库（SQLite/无图库时软禁用，不 fatal —— T-025 端点不依赖图）。
	var graphStore *memgraphstore.Store
	if !storage.supportsGraph() {
		log.Printf("cognitive-server: graph features disabled (%s storage adapter)", *storeKind)
	} else {
		var err error
		graphStore, err = memgraphstore.New(memgraphstore.Config{URI: envOr("HARVEST_GRAPH_URI", "bolt://localhost:7687")})
		if err != nil {
			log.Printf("cognitive-server: memgraph connect: %v (graph features disabled)", err)
			graphStore = nil
		} else {
			if err := graphStore.Ping(ctx); err != nil {
				log.Printf("cognitive-server: memgraph ping: %v (graph features disabled)", err)
				graphStore = nil
			} else {
				log.Println("cognitive-server: memgraph connected")
				defer graphStore.Close(ctx)
			}
		}
	}

	regStore := storage.registryStore(db)
	oagService := oag.NewService(model, regStore, regStore)

	// 图同步：PostgreSQL → Memgraph（仅在图库可用时执行）
	if graphStore != nil {
		syncer := graphsync.NewSyncer(graphStore, regStore, regStore, graphsync.SyncConfig{
			MinConfidence: 0.5,
			Ontology:      model,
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

	// LiveSnapshot 是可热换的 SnapshotProvider：T-025 换包经 SetModel 原子提交，
	// 全域依赖 CurrentModel() 的认知服务下次请求即见新模型（红线 2）。
	snap := snapshot.NewLive(model)
	resourceRuntimeRegistry := catalog.NewRuntimeBusinessResourceRegistry()
	oagClient := foundryoag.ServiceClient{Service: oagService}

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
			if pack.Runtime.Invocation == "explicit" {
				continue
			}
			synonymIndex.AddSkillTriggers(id, pack.Triggers)
		}
		synonymIndex.CompileIfDirty()
		log.Printf("SkillEngine loaded (%d packs)", skillEngine.PackCount())
	}

	// Operator Registry：平台内置契约 + 显式声明的 API/MCP/Skill 扩展。
	// YAML 只声明可见契约，运行代码仍需由宿主注入，不能靠配置获得执行权限。
	operatorRegistry := pipeline.OperatorRegistry(pipeline.BuiltinOperatorRegistry())
	operatorPackDir := resolveRuntimeDir(*operatorPacks)
	if extensionRegistry, err := pipeline.LoadOperatorPacks(operatorPackDir); err != nil {
		log.Printf("warning: load operator_packs from %s: %v", operatorPackDir, err)
	} else if composed, err := pipeline.ComposeOperatorRegistries(operatorRegistry, extensionRegistry); err != nil {
		log.Printf("warning: compose operator registry: %v (extensions disabled)", err)
	} else {
		operatorRegistry = composed
		log.Printf("Operator Registry loaded (%d descriptors)", len(operatorRegistry.List()))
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
				// 注入向量持久化缓存:命中则跳过远程 embedding,本体 reload 时同步刷新。
				if vc := newSemanticVecCache(*storeKind, db); vc != nil {
					if err := vc.Migrate(ctx); err != nil {
						log.Printf("warning: vec cache migrate: %v (cache disabled)", err)
					} else {
						semanticIndex.WithCache(vc)
					}
				}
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
	if chatClient != nil {
		structuredModel := sopdiscovery.ChatStructuredModel{Client: chatClient}
		discoveryService := sopdiscovery.NewService(
			sopdiscovery.ModelEvidenceExtractor{Model: structuredModel},
			sopdiscovery.ModelProcedureSynthesizer{Model: structuredModel},
		)
		if err := skillEngine.RegisterNativeHandler(sopdiscovery.NativeHandlerName, sopdiscovery.SkillHandler{Service: discoveryService}); err != nil {
			log.Printf("warning: register SOP discovery Skill handler: %v", err)
		} else {
			log.Printf("SOP discovery Skill handler registered")
		}
	}
	registerSkillBusinessResources(resourceRuntimeRegistry, skillEngine)

	// Logic 求值器（本体函数）：让 skill 的 logic_eval 步骤落到本体 Logic 的确定性求值。
	logicEvaluator := aiplogic.NewLogicEvaluatorAdapter(aiplogic.NewLogicDryRunService(snap, chatClient))

	engine := reasoning.NewEngine(reasoning.EngineConfig{
		Extractor: reasoning.RouterIntentExtractor{Router: intentRouter},
		OAG:       reasoningOAG,
		Schema:    snap,
		Answers:   reasoning.AnswerBuilder{},
		Chat:      chatClient,
		Skill:     skillEngine,
		Logic:     logicEvaluator,
	})
	agentopsClient := agentops.NewClient(*agentopsBaseURL, *agentopsPubKey, *agentopsSecKey)
	if agentopsClient != nil {
		log.Printf("agentops upload enabled: %s", *agentopsBaseURL)
	}
	var qaIndex aipask.QAIndexWriter
	if storage.kind() == "sqlite" {
		qaIndex = noopQAIndexWriter{}
	} else {
		qaIndex = &postgresQAIndexAdapter{store: pgstore.NewQAIndexStore(db)}
	}

	bindingStore := storage.bindingStore(db)
	overlayStore := entityworkbench.NewMemOverlayStore()
	proposalStore := entityworkbench.NewMemProposalStore()
	var schemaCache foundrydatasupply.DataSourceSchemaCache = foundrydatasupply.NewMemSchemaCache()
	if storage.kind() == "sqlite" {
		if sc, err := foundrydatasupply.NewSQLiteSchemaCache(ctx, db); err != nil {
			log.Printf("warning: sqlite schema cache init failed, falling back to in-memory: %v", err)
		} else {
			schemaCache = sc
		}
	} else {
		if sc, err := foundrydatasupply.NewPostgresSchemaCache(ctx, db); err != nil {
			log.Printf("warning: postgres schema cache init failed, falling back to in-memory: %v", err)
		} else {
			schemaCache = sc
		}
	}
	entityTypeProposalStore, err := entityworkbench.NewSQLEntityTypeProposalStore(ctx, db, storage.kind())
	if err != nil {
		log.Fatalf("cognitive-server: entity type proposal store: %v", err)
	}
	aiWorkbenchStore := factory.NewMemAIWorkbenchStore()
	var termStore glossary.TermStore
	var domainStore glossary.BusinessDomainStore
	if storage.kind() != "sqlite" {
		termStore = glossary.NewPostgresTermStore(db)
		domainStore = glossary.NewPostgresBusinessDomainStore(db)
	}
	vocabularyService := glossary.NewVocabularyService(snap, termStore, domainStore, chatClient)
	// 推荐引擎 + L2 数据画像缓存 + 周期调度器(指标探查;实时 L0/L1 + 周期 L2)
	// L3 语义精修(P6):chatClient 非 nil 时接框架 LLM 做候选重排/置信度微调;nil 时退化到确定性结果。
	recommendRefiner := recommend.NewMetricRefiner(chatClient)
	recommendEngine := recommend.NewDefaultEngine(recommendRefiner)
	recommendCache := recommend.NewMemRecommendationStore()
	recommendQuery := recommend.NewOAGReadOnlyQuery(oagClient, "")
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
	capabilityDryRun := capruntime.NewCapabilityDryRunService(snap, aiplogic.NewLogicDryRunService(snap, chatClient), oagClient)
	// AI 工作台卡片生成的语义匹配:复用 intentRouter(L0/L2/L3),适配成 CardIntentRouter
	cardRouter := cardRouterAdapter{router: intentRouter}

	entityWorkbench := entityworkbench.NewEntityWorkbenchService(snap, oagClient, bindingStore, overlayStore, proposalStore)
	entityWorkbench.SetEntityTypeProposalStore(entityTypeProposalStore)

	// 治理投影 — 复用与 entity-workbench 同源依赖（snapshot/binding/overlay），只读组合。
	governanceProjection := governance.NewGovernanceProjectionService(snap, bindingStore, overlayStore)
	if chatClient != nil {
		governanceProjection.WithChat(chatClient) // recommend-biz 接框架 LLM；nil 时返回空建议
	}

	// 知识入图（T-023）：inbox 本地目录（Phase 1，真实 OBS 待 adapter）。
	ingestInboxDir := envOr("HARVEST_INGEST_INBOX", "")
	ingestTasks, err := factingestion.NewSQLIngestTaskStore(ctx, db, storage.kind())
	if err != nil {
		log.Fatalf("cognitive-server: initialize ingest task store: %v", err)
	}
	ingestService := factingestion.NewIngestService(snap, ingestTasks, proposalStore, ingestInboxDir).
		WithPipelineOperatorRegistry(operatorRegistry).
		WithPipelineDefinitionTemplates(solutionPipelineTemplates)
	if pipelineDraftStore, err := pipeline.NewSQLPipelineDefinitionStore(ctx, db, storage.kind()); err != nil {
		log.Printf("warning: pipeline definition store init failed, falling back to in-memory: %v", err)
	} else {
		ingestService.WithPipelineDefinitionStore(pipelineDraftStore).
			WithPipelineVersionStore(pipelineDraftStore).
			WithPipelineSampleRunStore(pipelineDraftStore).
			WithPipelineProductionRunStore(pipelineDraftStore)
	}
	if backfillStore, err := pipeline.NewSQLPipelineBackfillStore(ctx, db, storage.kind()); err != nil {
		log.Printf("warning: pipeline backfill store init failed, falling back to in-memory: %v", err)
	} else {
		ingestService.WithPipelineBackfillStore(backfillStore)
	}

	var dataSupplyStore foundrydatasupply.DataSupplyStore
	if storage.kind() == "sqlite" {
		sqliteDS := foundrydatasupply.NewSQLiteDataSupplyStore(db)
		if err := sqliteDS.SeedDucha(ctx); err != nil {
			log.Printf("warning: seed ducha datasources: %v", err)
		}
		dataSupplyStore = sqliteDS
	} else {
		pgDS := foundrydatasupply.NewPostgresDataSupplyStore(db)
		if err := pgDS.SeedDucha(ctx); err != nil {
			log.Printf("warning: seed ducha datasources: %v", err)
		}
		dataSupplyStore = pgDS
	}
	dataSupplyService := foundrydatasupply.NewDataSupplyService(dataSupplyStore, snap, bindingStore)
	businessResourceService := catalog.NewBusinessResourceService(dataSupplyStore, snap, resourceRuntimeRegistry)
	classificationStore, err := governance.NewSQLGovernanceClassificationStore(ctx, db, storage.kind())
	if err != nil {
		log.Printf("warning: governance classification store init failed, falling back to in-memory: %v", err)
		governanceProjection.WithClassificationStore(governance.NewMemGovernanceClassificationStore())
	} else {
		governanceProjection.WithClassificationStore(classificationStore)
	}
	governanceProjection.WithDataSupply(dataSupplyStore)
	registerHTTPBusinessResource(resourceRuntimeRegistry, model.Version)

	var sourceTermStore glossary.SourceTermStore
	if storage.kind() == "sqlite" {
		if st, err := glossary.NewSQLiteSourceTermStore(ctx, db); err != nil {
			log.Printf("warning: source_term sqlite store, fallback to mem: %v", err)
			sourceTermStore = glossary.NewMemSourceTermStore()
		} else {
			sourceTermStore = st
		}
	} else {
		if st, err := glossary.NewPostgresSourceTermStore(ctx, db); err != nil {
			log.Printf("warning: source_term postgres store, fallback to mem: %v", err)
			sourceTermStore = glossary.NewMemSourceTermStore()
		} else {
			sourceTermStore = st
		}
	}
	groupService, err := groups.NewService(ctx, db)
	if err != nil {
		log.Fatalf("Groups repository: %v", err)
	}
	valueTypeService, err := valuetypes.NewService(ctx, db)
	if err != nil {
		log.Fatalf("Value Types repository: %v", err)
	}
	functionService, err := functions.NewService(ctx, db, valueTypeService, snap)
	if err != nil {
		log.Fatalf("Functions repository: %v", err)
	}
	logicAssetStore, err := logicassets.NewStore(ctx, db)
	if err != nil {
		log.Fatalf("Logic asset repository: %v", err)
	}
	logicRuntime := &logicruntime.Runtime{Store: logicAssetStore, Values: valueTypeService}
	if *logicCodeImage != "" {
		logicRuntime.Code, err = logicruntime.NewDockerCodeExecutor(*logicCodeImage)
		if err != nil {
			log.Fatalf("Logic code executor: %v", err)
		}
	}
	sourceGlossaryService := glossary.NewSourceGlossaryService(snap, sourceTermStore, glossary.NewMemSynonymStore(), glossary.NewMemDictionaryStore())

	assetStore := foundryassets.NewMemAssetStore()
	assetService := foundryassets.NewAssetService(snap, assetStore)
	// 实例时间线 / 能力运行 / 留痕：postgres 落 ontology store；sqlite 下软禁用为内存 noop
	// （这些功能路径在本地换包测试中不被 T-025 八端点触碰；保持 Deps 可装配、进程可启动）。
	var instanceTimeline *instances.InstanceTimelineService
	var capRunStore capruntime.CapabilityRunStore
	var ruleTraceStore trace.RuleTraceStore
	var actionLogStore trace.ActionLogStore
	if storage.kind() == "sqlite" {
		instanceTimeline = instances.NewInstanceTimelineService(noopTimelineStore{})
		capRunStore = capruntime.NewMemCapabilityRunStore()
		ruleTraceStore = trace.NewMemRuleTraceStore()
		actionLogStore = trace.NewMemActionLogStore()
	} else {
		instanceTimeline = instances.NewInstanceTimelineService(ontologyTimelineStore{store: pgstore.NewEventStore(db)})
		capRunStore = pgstore.NewCapabilityRunStore(db)
		ruleTraceStore = ruleTraceStoreAdapter{store: pgstore.NewRuleTraceStore(db)}
		actionLogStore = actionLogStoreAdapter{store: pgstore.NewActionLogStore(db)}
	}
	capEngine := capruntime.NewCapabilityEngine(snap, oagClient, capRunStore)

	logicEngine := aiplogic.NewLogicEngine(snap, aiplogic.NewLogicDryRunService(snap, chatClient), ruleTraceStore)
	actionExecutor := capruntime.NewActionExecutor(snap, capEngine, actionLogStore)
	capRuntime := capruntime.NewCapabilityRuntime(capEngine, logicEngine, actionExecutor, capRunStore, ruleTraceStore, actionLogStore)

	aiFoundation := modelcatalog.NewAIFoundationService()

	graphTraverse := graph.NewTraverseService(oagClient)

	twinService := newTwinService(snap, oagClient, dataSupplyStore, bindingStore)

	// 通用 CRUD Gateway 与作业运营对象空间受控提案协调器（严肃核验域唯一合法写门禁）
	gatewayStore := foundrygateway.NewRegistryGatewayAdapter(regStore)
	objectGateway := foundrygateway.NewObjectGateway(snap, gatewayStore)
	if storage.kind() == "sqlite" {
		objectGateway.SetProvenanceRecorder(sqlitestore.NewProvenanceStore(db))
	} else {
		objectGateway.SetProvenanceRecorder(pgstore.NewProvenanceStore(db))
	}
	operationalCoordinator := operational.NewCoordinator(
		snap,
		operational.NewSQLStore(db),
		foundrygateway.NewGatewayProposalApplier(objectGateway),
	)
	pipelineArtifactStore, err := pipeline.NewFilePipelineArtifactStore(*pipelineArtifacts)
	if err != nil {
		log.Fatalf("cognitive-server: initialize pipeline artifact store: %v", err)
	}
	pipelineRuntime, err := pipeline.NewStructuredPipelineRuntimeAdapters(pipelineArtifactStore, factingestion.PipelineSourceTaskStore(ingestTasks), snap, objectGateway, 0)
	if err != nil {
		log.Fatalf("cognitive-server: initialize pipeline runtime adapters: %v", err)
	}
	var documentExtractor pipeline.DocumentExtractor
	extractorCommand := resolveOptionalProviderCommand(*documentExtractorCommand, filepath.Join("doc-providers", "schema-extractor", "run"))
	switch strings.ToLower(strings.TrimSpace(*documentExtractorMode)) {
	case "disabled":
		log.Printf("cognitive-server: document model extraction disabled; DOCX/text parsing and chunking remain available")
	case "", "auto":
		if extractorCommand == "" {
			log.Printf("cognitive-server: schema-bound document extraction unavailable; parsing and chunking remain available")
			break
		}
		provider, providerErr := pipeline.NewCommandDocumentExtractor(extractorCommand, *documentProviderWorkDir, snap)
		if providerErr != nil {
			log.Fatalf("cognitive-server: initialize document candidate extractor: %v", providerErr)
		}
		documentExtractor = provider
		log.Printf("cognitive-server: schema-bound document candidate extractor enabled (%s)", extractorCommand)
	case "command":
		if extractorCommand == "" {
			log.Fatalf("cognitive-server: document-extractor=command requires --document-extractor-command or a local provider")
		}
		provider, providerErr := pipeline.NewCommandDocumentExtractor(extractorCommand, *documentProviderWorkDir, snap)
		if providerErr != nil {
			log.Fatalf("cognitive-server: initialize document candidate extractor: %v", providerErr)
		}
		documentExtractor = provider
		log.Printf("cognitive-server: schema-bound document candidate extractor enabled (%s)", extractorCommand)
	case "chat":
		if chatClient == nil {
			log.Fatalf("cognitive-server: document-extractor=chat requires an approved chat provider")
		}
		documentExtractor = pipeline.NewSchemaBoundChatDocumentExtractor(chatClient, snap)
	default:
		log.Fatalf("cognitive-server: unsupported document extractor mode %q", *documentExtractorMode)
	}
	if documentExtractor != nil {
		ingestService.WithPipelineOperatorAvailability("document.extract@1", pipeline.PipelineOperatorAvailability{
			State: "ready", RuntimeAvailable: true, SampleAvailable: true,
			Note: "Schema-bound 候选抽取 Provider 已装配；结果保留证据并进入人工确认门禁",
		})
	}
	parserCommand := resolveOptionalProviderCommand(*documentParserCommand, filepath.Join("doc-providers", "mineru", "run"))
	if parserCommand == "" && strings.TrimSpace(*documentParserCommand) == "" {
		// Keep a deterministic local fallback in the repository. Deployments
		// can still select MinerU explicitly; the fallback covers PDF text,
		// PPTX text and XLSX rows without allowing an LLM to invent locations.
		parserCommand = resolveOptionalProviderCommand("", filepath.Join("doc-providers", "local-parser", "run"))
	}
	ocrCommand := resolveOptionalProviderCommand(*documentOCRCommand, filepath.Join("doc-providers", "paddleocr", "run"))
	var documentParser pipeline.DocumentParser
	if parserCommand != "" {
		provider, providerErr := pipeline.NewCommandDocumentParser(parserCommand, *documentProviderWorkDir)
		if providerErr != nil {
			log.Fatalf("cognitive-server: initialize document parser provider: %v", providerErr)
		}
		documentParser = provider
		ingestService.WithPipelineOperatorAvailability("document.parse@1", pipeline.PipelineOperatorAvailability{
			State: "ready", RuntimeAvailable: true, SampleAvailable: true,
			Note: "文档解析 Provider 已装配；支持 PDF/PPTX/XLSX 基础文本和来源坐标",
		})
		log.Printf("cognitive-server: document parser provider enabled (%s)", parserCommand)
	} else {
		log.Printf("cognitive-server: PDF/PPTX parser provider unavailable; TXT/Markdown/DOCX remain available")
	}
	var documentOCR pipeline.DocumentOCR
	if ocrCommand != "" {
		provider, providerErr := pipeline.NewCommandDocumentOCR(ocrCommand, *documentProviderWorkDir)
		if providerErr != nil {
			log.Fatalf("cognitive-server: initialize document OCR provider: %v", providerErr)
		}
		documentOCR = provider
		ingestService.WithPipelineOperatorAvailability("document.ocr@1", pipeline.PipelineOperatorAvailability{
			State: "ready", RuntimeAvailable: true, SampleAvailable: true,
			Note: "PaddleOCR Provider 已装配（CPU）；默认仅处理缺失文本的图像，可配置强制复核",
		})
		log.Printf("cognitive-server: document OCR provider enabled (%s, CPU)", ocrCommand)
	} else {
		log.Printf("cognitive-server: scanned-page OCR provider unavailable")
	}
	documentRuntime, err := pipeline.NewDocumentPipelineRuntimeAdapters(pipelineArtifactStore, factingestion.PipelineSourceTaskStore(ingestTasks), documentParser, documentOCR, documentExtractor, 0)
	if err != nil {
		log.Fatalf("cognitive-server: initialize document pipeline runtime adapters: %v", err)
	}
	// cognitive-km 证据检索 sink（RAGFlow 后端，可选）。disabled 时 kmRegistry 为 nil，
	// sink.knowledge-rag@1 不可运行，但进程其余功能不受影响。
	kmRegistry, err := buildKnowledgeRAGRegistry(ctx, kmRuntimeConfig{
		Provider:       envOr("HARVEST_KM_PROVIDER", envOr("HARVEST_KM_BACKEND", "disabled")), // HARVEST_KM_BACKEND is a legacy alias.
		RagflowBaseURL: envOr("HARVEST_KM_RAGFLOW_BASE_URL", "http://127.0.0.1:9380"),
		RagflowAPIKey:  envOr("HARVEST_KM_RAGFLOW_API_KEY", ""),
		BindingDBPath:  envOr("HARVEST_KM_BINDING_DSN", filepath.Join(*pipelineArtifacts, "km_bindings.db")),
	})
	if err != nil {
		log.Fatalf("cognitive-server: initialize cognitive-km: %v", err)
	}
	// 注入 artifact store 到 km sink adapter，使其能读写 chunk/receipt 制品。
	if kmRegistry != nil {
		resolved, found := kmRegistry.ResolveRuntimeAdapter("runtime://pipeline/knowledge-rag-sink@1")
		if !found {
			log.Fatalf("cognitive-server: cognitive-km registry missing sink.knowledge-rag@1 adapter")
		}
		adapter, ok := resolved.(*km.KnowledgeRAGSinkAdapter)
		if !ok {
			log.Fatalf("cognitive-server: cognitive-km sink adapter has unexpected type %T", resolved)
		}
		adapter.WithArtifactStore(pipelineArtifactStore)
	}
	pipelineRuntimeRegistry := pipeline.ChainRuntimeAdapterRegistries(pipelineRuntime, documentRuntime, kmRegistry)
	ingestService.WithPipelineRuntimeAdapters(pipelineRuntimeRegistry).
		WithPipelineSampleExecutors(pipeline.NewDocumentPipelineSampleExecutors(documentParser, documentOCR, documentExtractor)).
		WithPipelineArtifactStore(pipelineArtifactStore)
	registerOperatorBusinessResources(resourceRuntimeRegistry, operatorRegistry, pipelineRuntimeRegistry)
	if recovered, err := ingestService.RecoverPipelineProductionRuns(ctx); err != nil {
		log.Fatalf("cognitive-server: recover pipeline production runs: %v", err)
	} else if recovered > 0 {
		log.Printf("cognitive-server: resumed %d interrupted pipeline production runs", recovered)
	}

	// 知识溯源 — 双追溯。knowledge 从快照+provenance 派生，reasoning 从内存 trace store seed。
	// 回填 reasoning lookup，让 knowledge 详情能反查 linked_trace_refs（红线 R4 双向穿透）。
	reasoningTraceStore := trace.NewMemReasoningTraceStore()
	reasoningLineage := trace.NewReasoningLineageService(reasoningTraceStore)
	knowledgeLineage := lineage.NewKnowledgeLineageService(snap, bindingStore)
	knowledgeLineage.SetReasoningLookup(reasoningLineage)
	// 视图投影层：把双追溯数据层压平成前端 三模式 契约（fact-assets/design-assets/reasoning-traces）。
	lineageView := lineage.NewLineageViewService(knowledgeLineage, reasoningLineage, snap)

	// 业务版图服务单独命名，供 Deps 与 CardService 复用同一实例。
	businessMap := businessmap.NewBusinessMapService(snap, oagClient, bindingStore)
	ontologyDesign, err := ontologydesign.New(ctx, db, storage.kind(), snap)
	if err != nil {
		log.Fatalf("cognitive-server: initialize ontology design: %v", err)
	}
	objectSets, err := objectset.New(ctx, db, snap)
	if err != nil {
		log.Fatalf("object sets: %v", err)
	}
	sceneViews, err := sceneview.New(ctx, db, storage.kind(), snap)
	if err != nil {
		log.Fatalf("cognitive-server: initialize scene views: %v", err)
	}
	ontologyDesign.WithViewStore(designViewStore{views: sceneViews})
	ontologyDesign.WithValueTypes(valueTypeService)
	// 卡片底座产卡编排层：S4 探索诊断卡片流（诊断/缺口/统计/溯源/追踪），只读。
	cardService := businessmap.NewCardService(businessMap, lineageView)

	// T-025 模型包装载工作台（8 端点）：依赖 model_pack 表（驱动无关）+ LiveSnapshot（热换）+
	// 当前 model-pack 目录作导入导出的本地落点。SQLite/PostgreSQL 均可装配。
	modelPackService := snapshot.NewModelPackService(db, snap, *modelPack)

	dataSourceSvc := foundrydatasupply.NewDataSourceService(snap, bindingStore, schemaCache)

	// Workspace 存储层(SQLite/PostgreSQL 共用主 db)
	workspaceService := newWorkspaceService(ctx, storage.kind(), db)
	var datasetRepo datasupplyports.IDatasetRepository
	sqlDatasetRepo := datasupplyinfra.NewSQLDatasetRepo(db)
	if err := sqlDatasetRepo.Migrate(ctx); err != nil {
		log.Fatalf("cognitive-server: migrate dataset catalog: %v", err)
	}
	datasetRepo = sqlDatasetRepo
	modelPackService.WithRelationCatalog(datasetRepo)
	ontologyDesign.WithRelationCatalog(datasetRepo)
	factoryReviewService := factory.NewFactoryReviewService(workspaceService)
	factoryCommitService := factory.NewFactoryCommitService(workspaceService)
	factoryReleaseService := factory.NewFactoryReleaseService(workspaceService, modelPackService).
		WithSnapshot(snap).
		WithValidationRequired(true).
		WithReviewService(factoryReviewService).
		WithReviewRequired(true)
	factoryValidationService := factory.NewFactoryValidationService(workspaceService, modelPackService).
		WithSnapshot(snap).
		WithLogicDryRun(aiplogic.NewLogicDryRunService(snap, chatClient)).
		WithDatasetRepo(datasetRepo)
	factoryDiffService := factory.NewFactoryDiffService(workspaceService)
	factoryMergeService := factory.NewFactoryMergeService(workspaceService, factoryCommitService)
	factoryFeedbackService := factory.NewFactoryFeedbackService(workspaceService)
	factoryAgentProfileService := factory.NewFactoryAgentProfileService(workspaceService)
	factorySourceEvidenceService := factory.NewFactorySourceEvidenceService(workspaceService).WithDocumentParser(documentParser).WithDocumentOCR(documentOCR)
	factoryBuilderService := factory.NewFactorySemanticBuilderService(workspaceService, snap, chatClient).
		WithDatasetRepo(datasetRepo)
	factoryCopilotService := factory.NewFactoryCopilotService(workspaceService, snap, chatClient)
	localBrowserDemo := allowLocalBrowserDemo(*addr, os.Getenv(envAuthMode))
	var copilotModel, sceneModel copilot.Model
	if chat, ok := chatClient.(*reasoning.OpenAIChatClient); ok && strings.TrimSpace(chat.Model) != "" && !authDisabled(os.Getenv(envAuthMode)) {
		client := *chat
		client.SystemPrompt = copilot.SystemPrompt
		copilotModel = &client
		sceneClient := *chat
		sceneClient.SystemPrompt = copilot.SceneSystemPrompt
		sceneModel = &sceneClient
	}
	globalCopilot, err := copilot.New(ctx, db, snap, copilotModel)
	if err != nil {
		log.Printf("warning: global Copilot unavailable: %v", err)
	} else {
		globalCopilot = globalCopilot.WithSceneModel(sceneModel)
	}
	factoryPackImportService := factory.NewFactoryPackImportService(workspaceService, resolveRuntimeDir(*industryPackRoot))
	var factoryRepository factory.FactoryRepositoryDescriptor
	if strings.TrimSpace(*giteaURL) != "" {
		giteaRepository, giteaErr := factory.NewGiteaRepository(factory.GiteaRepositoryConfig{
			BaseURL: *giteaURL,
			Token:   *giteaToken,
			Owner:   *giteaOwner,
			Repo:    *giteaRepo,
			Branch:  *giteaBranch,
		})
		if giteaErr != nil {
			log.Fatalf("cognitive-server: configure gitea repository: %v", giteaErr)
		}
		factoryReleaseService.WithRepository(giteaRepository)
		factoryCommitService.WithRepository(giteaRepository)
		factoryRepository = giteaRepository
		log.Printf("cognitive-server: Factory releases commit to Gitea %s/%s", *giteaOwner, *giteaRepo)
	}

	osdkStore, err := osdk.NewStore(ctx, db, snap, functionService, logicAssetStore, valueTypeService)
	if err != nil {
		log.Fatalf("OSDK repository: %v", err)
	}
	osdkRuntime := aiposdk.New(osdkStore, instances.NewScopedReader(db), logicRuntime, operationalCoordinator)
	cognitiveHandler := transport.NewHandler(transport.Deps{
		OSDK:               osdkRuntime,
		OSDKDemoTenant:     *demoTenant,
		Skeleton:           businessmap.NewSkeletonService(snap, oagClient),
		Instance:           instances.NewInstanceService(snap, oagClient),
		Twin:               twinService,
		Analysis:           businessmap.NewAnalysisEngineWithTwin(twinService, snap, oagClient, platformcapability.NewPlatformCapabilityService(snap, oagClient).WithRecommendEngine(recommend.NewDefaultEngine(nil))),
		Ask:                aipask.NewAskService(engine, agentopsClient, qaIndex),
		Mapping:            foundrydatasupply.NewMappingService(snap, bindingStore, model.Version),
		SourceSupply:       foundrydatasupply.NewSourceSupplyService(snap, bindingStore),
		MetaModel:          metamodel.NewService(snap),
		BusinessMap:        businessMap,
		OntologyDesign:     ontologyDesign,
		SceneViews:         sceneViews,
		ObjectSets:         objectSets,
		GraphReasoning:     graphreasoning.New(db, snap, objectSets),
		EntityWorkbench:    entityWorkbench,
		Governance:         governanceProjection,
		Ingest:             ingestService,
		ModelPack:          modelPackService,
		FactoryRelease:     factoryReleaseService,
		FactoryCommit:      factoryCommitService,
		FactoryReview:      factoryReviewService,
		FactoryValidation:  factoryValidationService,
		FactoryDiff:        factoryDiffService,
		FactoryMerge:       factoryMergeService,
		FactoryFeedback:    factoryFeedbackService,
		FactoryAgents:      factoryAgentProfileService,
		FactoryEvidence:    factorySourceEvidenceService,
		FactoryBuilder:     factoryBuilderService,
		FactoryCopilot:     factoryCopilotService,
		Copilot:            globalCopilot,
		LocalBrowserDemo:   localBrowserDemo,
		FactoryPackImport:  factoryPackImportService,
		MarketCatalog:      catalog.NewMarketCatalogService(envOr("COGNITIVE_SOLUTIONS_ROOT", "../solutions")),
		FactoryRepository:  factoryRepository,
		DataSource:         dataSourceSvc,
		InstanceGraph:      instances.NewInstanceGraphService(snap, oagClient, bindingStore),
		InstanceTimeline:   instanceTimeline,
		LogicList:          aiplogic.NewLogicListService(snap),
		LogicDryRun:        aiplogic.NewLogicDryRunService(snap, chatClient),
		RuleShelf:          catalog.NewRuleShelfService(snap),
		CapabilityDryRun:   capabilityDryRun,
		AIWorkbench:        factory.NewAIWorkbenchService(snap, aiWorkbenchStore, cardRouter, capabilityDryRun).WithVocab(recommend.NewVocabularyTermLookup(vocabularyService)).WithRecommendCache(recommendCache).WithEngine(recommendEngine),
		LineageView:        lineageView,
		Cards:              cardService,
		DataSupply:         dataSupplyService,
		DatasetRepo:        datasetRepo,
		BusinessResource:   businessResourceService,
		SourceGlossary:     sourceGlossaryService,
		Groups:             groupService,
		ValueTypes:         valueTypeService,
		Functions:          functionService,
		LogicAssets:        logicAssetStore,
		LogicRuntime:       logicRuntime,
		Asset:              assetService,
		CapEngine:          capEngine,
		CapRuntime:         capRuntime,
		AIFoundation:       aiFoundation,
		GraphTraverse:      graphTraverse,
		Vocabulary:         vocabularyService,
		ObjectGateway:      objectGateway,
		Operational:        operationalCoordinator,
		Workspace:          workspaceService,
		KnowledgeEvolution: factingestion.NewKnowledgeEvolutionService(ingestService),
		Evidence:           evidence.NewService(&evidenceStoreAdapter{db: db}),
		Snapshot:           snap,
		ModelDomain:        model.Domain,
		ModelVersion:       model.Version,
	})

	mux := http.NewServeMux()
	mux.Handle("/api/auth/me", authn.MeHandler())
	mux.Handle("/api/", cognitiveHandler)

	// MCP Server：把本体能力暴露为 MCP（Claw 等 MCP host 接入）。
	// 见 architecture/30-interface/mcp/。
	//
	// MCP 暂用单个静态共享 bearer 与下游通信。浏览器 API 已接 OIDC，但 Agent 仍应
	// 作为独立主体申请受限委托后再切换到 Keycloak service account/token exchange。
	// 当前用 StaticTokenVerifier：bearer 匹配配置 secret 才放行，
	// tenant 来自部署配置（HARVEST_MCP_TENANT），绝不取自请求参数（AUTH-2）。
	// secret/tenant 任一未配 → fail-closed，/mcp 拒一切（AUTH-4）。绝无匿名/dev 绕过。
	// 后续给 Agent 上带 tenant 的 JWT 时，替换 TokenVerifier 实现即可。
	mcpVerifier := mcp.NewStaticTokenVerifier(
		os.Getenv(envMCPSecret),
		os.Getenv(envMCPTenant),
		"claw",
	)
	mcpServer := mcp.NewServer(mcp.ServerInfo{
		Name:         "harvest-mcp",
		Version:      "0.1",
		ModelDomain:  model.Domain,
		ModelVersion: model.Version,
	}, mcpVerifier)
	askService := aipask.NewAskService(engine, agentopsClient, qaIndex)
	metaModelService := metamodel.NewService(snap)
	mcp.RegisterCommon(mcpServer, mcp.Deps{
		Ask: mcp.AskFunc(func(ctx context.Context, req mcp.AskRequest) (any, error) {
			return askService.Ask(ctx, aipask.AskRequest{TenantID: req.TenantID, UserID: req.UserID, Query: req.Query})
		}),
		MetaModel: mcp.MetaModelReader{
			ListFunc: func(ctx context.Context) (any, error) {
				return metaModelService.List(ctx)
			},
			TopologyFunc: func(ctx context.Context) (any, error) {
				return metaModelService.Topology(ctx)
			},
		},
	})
	// Logic-as-tool：把确定性 Logic 暴露成 MCP 动态 tool（本体函数）。
	// 换 model pack 后应重建并再次 ReplaceDynamic（热换接缝，后续接 SwitchActive 回调）。
	if logicTools, logicHandlers := mcp.BuildLogicTools(snap.CurrentModel(), logicEvaluator); len(logicTools) > 0 {
		mcpServer.Registry().ReplaceDynamic(logicTools, logicHandlers)
		log.Printf("MCP logic tools registered: %d", len(logicTools))
	}
	registerMCPBusinessResources(
		resourceRuntimeRegistry, mcpServer, "harvest-mcp", "0.1",
		os.Getenv(envMCPSecret) != "" && os.Getenv(envMCPTenant) != "",
	)
	mux.Handle("/mcp", mcpServer)

	// 作业中心（T-028）+ 文件目录采集器：自底向上四块地基的装配。
	// 注入点现状：TaxonomyProvider←GetTaxonomy、LLMProfiler←chatClient 接真实现；
	// FileLister/StructuredParser 待 OBS connector，先用 unconfigured（路由在、profile fail-closed）。
	jobIDGen := func() string { return fmt.Sprintf("run-%d", time.Now().UnixNano()) }
	jobStore := jobcenter.NewMemStore()
	jobCenter := jobcenter.NewCenter(jobStore, jobIDGen)
	collectorStore := collector.NewMemCollectorStore()
	// 播种 col-001 演示采集器（仅设计态配置，供前端契约 header/config 端点投影）。
	// files/dashboard 仍走实时 profile，未接 OBS connector 时为空态，不伪造文件数据。
	if err := collectorStore.Save(context.Background(), collector.DemoCollector()); err != nil {
		log.Printf("collector: seed demo collector failed: %v", err)
	}
	collectorTax := collector.NewGlossaryTaxonomy(sourceGlossaryService)
	collectorSvc := collector.NewService(
		collector.NewUnconfiguredLister(), // 待接 T-026 OBS connector
		collector.NewUnconfiguredParser(), // 待接 blob 取文件 + AnalyzeFile
		collector.NewChatLLMProfiler(chatClient),
		datasetRepo, // PostgreSQL / SQLite 持久化 Dataset 目录
		collectorTax,
		func() string { return fmt.Sprintf("ds-%d", time.Now().UnixNano()) },
	)
	if err := collector.RegisterAsJob(jobCenter, collectorSvc, func(ctx context.Context, id string) (collector.Collector, error) {
		c, err := collectorStore.Get(ctx, id)
		if err != nil || c == nil {
			return collector.Collector{}, fmt.Errorf("collector %s not found", id)
		}
		return *c, nil
	}); err != nil {
		log.Printf("collector: register job failed: %v", err)
	}
	jobcenter.NewHandler(jobCenter, jobStore).Routes(mux)
	collector.NewHandler(collectorSvc, collectorStore, collectorTax, jobIDGen).Routes(mux)
	// 前端展示契约投影（/api/harvest/collector/:id/{header,dashboard,files,config}）。
	collector.NewPresentationHandler(collectorSvc, collectorStore).Routes(mux)

	// 采集调度（前端 harvestSchedule.api.ts 对接）：使用持久化计划和数据源注册表的真实对象范围。
	var scheduleStore harvestschedule.ScheduleStore
	if sqlStore, err := harvestschedule.NewSQLScheduleStore(ctx, db); err != nil {
		log.Printf("warning: harvest schedule store init failed, falling back to memory: %v", err)
		scheduleStore = harvestschedule.NewMemScheduleStore()
	} else {
		scheduleStore = sqlStore
	}
	scheduleSvc := harvestschedule.NewService(scheduleStore, jobCenter, jobStore, dataSupplyScheduleInfoProvider{store: dataSupplyStore}, jobIDGen)
	// source_profile is the durable classification-image executor used by
	// harvest schedules. It reads the same real source registry as the HTTP
	// endpoint and returns the persisted run id in the job envelope.
	if err := jobCenter.RegisterType(jobcenter.JobTypeDescriptor{
		JobType: string(harvestschedule.TaskTypeSourceProfile), DisplayName: "来源分类画像", OwnerModule: "cognitive-governance",
		ScheduleModes: []jobcenter.ScheduleMode{jobcenter.ModeCron, jobcenter.ModeOnce, jobcenter.ModeTriggered},
		Metrics:       []string{"cards_total", "tables", "files"},
	}, func(execCtx context.Context, params map[string]any) (jobcenter.ExecResult, error) {
		sourceIDs := []string{}
		if sourceID, ok := params["src_id"].(string); ok && sourceID != "" {
			sourceIDs = []string{sourceID}
		}
		run, runErr := governanceProjection.RunClassification(execCtx, governance.GovernanceClassificationRunRequest{SourceIDs: sourceIDs})
		if runErr != nil {
			return jobcenter.ExecResult{}, runErr
		}
		tables, files := 0, 0
		for _, card := range run.Cards {
			if card.SrcType == "file" || card.SrcType == "upload" {
				files++
			} else {
				tables++
			}
		}
		return jobcenter.ExecResult{
			Metrics:   map[string]any{"cards_total": len(run.Cards), "tables": tables, "files": files},
			Artifacts: []string{"governance-classification-run:" + run.ID}, ProvenanceRef: "governance:" + run.ID,
		}, nil
	}); err != nil {
		log.Printf("governance: register source_profile job failed: %v", err)
	}
	cronRunner := harvestschedule.NewCronRunner(scheduleSvc)
	scheduleSvc.WithCronRunner(cronRunner)
	if err := scheduleSvc.Restore(ctx); err != nil {
		log.Printf("warning: restore harvest schedules: %v", err)
	}
	cronRunner.Start()
	defer cronRunner.Stop()
	harvestschedule.NewHandler(scheduleSvc, jobIDGen).Routes(mux)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})

	serverHandler, authMode, err := configureAPIAuthentication(ctx, mux)
	if err != nil {
		log.Fatalf("cognitive-server: configure API authentication: %v", err)
	}
	httpSrv := &http.Server{Addr: *addr, Handler: splitOSDK(serverHandler, transport.NewOSDKHandler(osdkRuntime))}
	log.Printf("业务版图工作台: http://%s/  (model_pack=%s@%s, store=%s, dsn=%s, auth=%s)", displayAddr(*addr), model.Domain, model.Version, storage.kind(), redactDSN(*dsn), authMode)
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

func resolveRuntimeDir(configured string) string {
	configured = strings.TrimSpace(configured)
	if configured == "" || filepath.IsAbs(configured) {
		return configured
	}
	if info, err := os.Stat(configured); err == nil && info.IsDir() {
		return configured
	}
	return filepath.Join(filepath.Dir(os.Args[0]), configured)
}

// resolveOptionalProviderCommand honors an explicit production command and
// otherwise finds the repository-local wrapper from either the repository root,
// the legacy service directory, or the installed server binary directory. Auto-detection
// returns an absolute executable path so later working-directory changes cannot
// redirect provider execution.
func resolveOptionalProviderCommand(configured, relative string) string {
	if configured = strings.TrimSpace(configured); configured != "" {
		return configured
	}
	candidates := []string{
		relative,
		filepath.Join("..", relative),
		filepath.Join(filepath.Dir(os.Args[0]), relative),
		filepath.Join(filepath.Dir(os.Args[0]), "..", relative),
	}
	seen := map[string]bool{}
	for _, candidate := range candidates {
		absolute, err := filepath.Abs(candidate)
		if err != nil || seen[absolute] {
			continue
		}
		seen[absolute] = true
		info, err := os.Stat(absolute)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return absolute
		}
	}
	return ""
}

// loadModel 自动适配单文件 ontology.yaml、多文件 model_pack，以及
// ../solutions 中带 domains.lock.yaml 的声明式 Solution。
func loadModel(path string) (*schema.OntologyModel, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.IsDir() {
		if _, solutionErr := os.Stat(filepath.Join(path, "solution.yaml")); solutionErr == nil {
			solution, err := loader.LoadSolution(path)
			if err != nil {
				return nil, err
			}
			return solution.Model, nil
		}
		pack, err := loader.LoadPack(path)
		if err != nil {
			return nil, err
		}
		return pack.Model, nil
	}
	if filepath.Ext(path) != ".yaml" && filepath.Ext(path) != ".yml" {
		return nil, fmt.Errorf("unsupported model_pack path: %s (expect dir or *.yaml)", path)
	}
	if filepath.Base(path) == "solution.yaml" {
		solution, err := loader.LoadSolution(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
		return solution.Model, nil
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

// redactDSN 隐藏密码字段，支持 postgres://user:pass@host/db 与传统 DSN。
func redactDSN(dsn string) string {
	if u, err := url.Parse(dsn); err == nil && u.Scheme != "" {
		return u.Redacted()
	}
	at := strings.Index(dsn, "@")
	colon := strings.Index(dsn, ":")
	if at == -1 || colon == -1 || colon >= at {
		return dsn
	}
	return dsn[:colon+1] + "***" + dsn[at:]
}

func newTwinService(snap snapshot.Provider, oagClient foundryoag.Client, ds foundrydatasupply.DataSupplyStore, bs foundrydatasupply.MappingStore) *businessmap.TwinService {
	svc := businessmap.NewTwinService(snap, oagClient)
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

// cardRouterAdapter 把 intent.Router 适配成 factory.CardIntentRouter。
// AI 工作台卡片生成的语义匹配复用同一套 L0/L2/L3 路由,不重复造。
type cardRouterAdapter struct {
	router *intent.Router
}

func (a cardRouterAdapter) Route(query string) factory.CardRouteResult {
	in := a.router.Route(query)
	if in == nil {
		return factory.CardRouteResult{}
	}
	return factory.CardRouteResult{
		CapabilityID: in.CapabilityID,
		Confidence:   in.Confidence,
		ResolvedBy:   in.ResolvedBy,
	}
}
