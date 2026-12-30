// Package transport 是平台层的 HTTP 适配层。
//
// 它把已装配的领域服务(纯函数 + store 接口)投影成 /api/cognitive/... 路由,
// 只做路由分发 + JSON 编解码,不持有任何业务逻辑。导出 NewHandler(Deps) 供任意
// 宿主装配:开发期前端 dev 经 vite proxy 代理到挂载本 Handler 的进程,终态由
// DinTalClaw 运行时 mux.Handle 挂载,harvest 自身不自起独立 HTTP 进程。
//
// 注意:页面 serving 与 db ping 等健康检查是宿主关切,不在本包。
package transport

import (
	"context"
	"log"
	"net/http"
	"sync"

	aipask "dintal.io/harvest/aip/ask"
	capruntime "dintal.io/harvest/aip/capability"
	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/eval/decision"
	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/graph"
	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/aip/osdk"
	factory "dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	foundryassets "dintal.io/harvest/foundry/assets"
	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/catalog"
	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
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
	instances "dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/lineage"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/metamodel"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/skills"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/modelcatalog"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
)

// Deps 装配 HTTP 处理所需的服务层依赖。由宿主构造后传入 NewHandler。
type Deps struct {
	History                  *logobject.Reader
	EnforceCasePreconditions bool

	JourneyRuntime     *journeyruntime.Store
	PilotTenant        string
	ActionArtifacts    *pipeline.FilePipelineArtifactStore
	OSDK               *osdk.Runtime
	OSDKDemoTenant     string
	LogicRuntime       *logicruntime.Runtime
	LogicAssets        *logicassets.Store
	Functions          *functions.Service
	Skills             *skills.Service
	FunctionLLM        aipfunction.LLMCompleter
	Groups             *groups.Service
	Skeleton           *businessmap.SkeletonService
	Instance           *instances.InstanceService
	Twin               *businessmap.TwinService
	Analysis           businessmap.AnalysisEngine
	Ask                *aipask.AskService
	Copilot            *copilot.Service
	DSH                *dshbridge.Supervisor
	LocalBrowserDemo   bool // Only for explicitly unauthenticated, loopback-only demos.
	LocalCopilot       bool // Explicit opt-in for a separately configured loopback model.
	Mapping            *foundrydatasupply.MappingService
	SourceSupply       *foundrydatasupply.SourceSupplyService
	MetaModel          *metamodel.Service
	BusinessMap        *businessmap.BusinessMapService
	OntologyDesign     *ontologydesign.Service
	SceneViews         *sceneview.Service
	ObjectSets         *objectset.Service
	OAG                foundryoag.Client
	GraphReasoning     *graphreasoning.Service
	EntityWorkbench    *entityworkbench.EntityWorkbenchService
	DataSource         *foundrydatasupply.DataSourceService
	InstanceGraph      *instances.InstanceGraphService
	DataSupply         *foundrydatasupply.DataSupplyService
	DatasetRepo        datasupplyports.IDatasetRepository
	BusinessResource   *catalog.BusinessResourceService
	SourceGlossary     *glossary.SourceGlossaryService
	Asset              *foundryassets.AssetService
	CapEngine          *capruntime.CapabilityEngine
	CapRuntime         *capruntime.CapabilityRuntime
	AIFoundation       *modelcatalog.AIFoundationService
	GraphTraverse      *graph.TraverseService
	Vocabulary         *glossary.VocabularyService
	ObjectGateway      *foundrygateway.ObjectGateway
	Operational        *operational.Coordinator
	InstanceTimeline   *instances.InstanceTimelineService
	LogicList          *aiplogic.LogicListService
	LogicDryRun        *aiplogic.LogicDryRunService
	RuleShelf          *catalog.RuleShelfService
	CapabilityDryRun   *capruntime.CapabilityDryRunService
	AIWorkbench        *factory.AIWorkbenchService
	LineageView        *lineage.LineageViewService
	Cards              *businessmap.CardService
	Governance         *governance.GovernanceProjectionService
	Ingest             *factingestion.IngestService
	ModelPack          *snapshot.ModelPackService
	FactoryRelease     FactoryReleaseControl
	FactoryCommit      *factory.FactoryCommitService
	FactoryReview      *factory.FactoryReviewService
	FactoryValidation  *factory.FactoryValidationService
	FactoryDiff        *factory.FactoryDiffService
	FactoryMerge       *factory.FactoryMergeService
	FactoryFeedback    *factory.FactoryFeedbackService
	FactoryAgents      *factory.FactoryAgentProfileService
	FactoryEvidence    *factory.FactorySourceEvidenceService
	FactoryBuilder     *factory.FactorySemanticBuilderService
	FactoryCopilot     *factory.FactoryCopilotService
	FactoryPackImport  *factory.FactoryPackImportService
	FactoryRepository  factory.FactoryRepositoryDescriptor
	MarketCatalog      *catalog.MarketCatalogService
	Workspace          *fdeworkspace.WorkspaceService
	KnowledgeEvolution *factingestion.KnowledgeEvolutionService
	Evidence           *evidence.Service
	Snapshot           snapshot.Provider
	ModelDomain        string
	ModelVersion       string
}

// FactoryReleaseControl is the small transport-facing release contract. It
// accepts both the canonical FDE Factory service and the transitional root
// wrapper used by older embedders, so migration does not leak package layout
// into HTTP callers.
type FactoryReleaseControl interface {
	Rollback(context.Context, string, factory.FactoryRollbackRequest) (*factory.FactoryRollbackResponse, error)
	ListDeployments(context.Context, string) ([]factory.FactoryDeploymentRecord, error)
	ListArtifacts(context.Context, string) ([]factory.FactoryArtifactRecord, error)
	RegisterArtifact(context.Context, string, factory.FactoryArtifactRequest) (*factory.FactoryArtifactRecord, error)
	ProjectSemantic(context.Context, string) (*factory.FactorySemanticProjection, error)
	ListReleases(context.Context, string) ([]factory.FactoryReleaseRecord, error)
	Deploy(context.Context, string, factory.FactoryDeploymentRequest) (*factory.FactoryDeploymentResponse, error)
	Release(context.Context, string, factory.FactoryReleaseRequest) (*factory.FactoryReleaseResponse, error)
}

type server struct {
	deps        Deps
	evaluations *decision.Library
	dshOnce     sync.Once
	dshHub      *dshRuntimeHub
}

// GraphService wires the same calculation and pinned rule runtimes for
// the HTTP handlers, Copilot and server-side branch queries.
func (deps Deps) GraphService() *graphreasoning.Service {
	svc := deps.GraphReasoning
	if deps.Functions != nil || deps.LogicAssets != nil {
		svc = svc.WithAssets(deps.Functions, deps.LogicAssets)
	}
	if deps.Functions != nil || deps.LogicRuntime != nil {
		svc = svc.WithEvaluator(graph.Evaluator{Functions: deps.Functions, Runtime: deps.LogicRuntime})
	}
	return svc
}

// NewHandler 把 cognitive 服务层投影成 /api/cognitive/... 路由,返回可挂载的 http.Handler。
func NewHandler(deps Deps) http.Handler {
	if deps.Skills == nil && deps.Functions != nil && deps.Functions.RawDB() != nil {
		deps.Skills, _ = skills.NewService(context.Background(), deps.Functions.RawDB(), deps.Snapshot, deps.Functions)
	}
	if deps.SceneViews != nil && (deps.Functions != nil || deps.LogicAssets != nil) {
		deps.SceneViews = deps.SceneViews.WithAssets(deps.Functions, deps.LogicAssets)
	}
	if deps.OntologyDesign != nil {
		deps.OntologyDesign = deps.OntologyDesign.WithJourneyAssets(deps.journeyAssetPublished)
	}
	deps.GraphReasoning = deps.GraphService()
	if deps.GraphReasoning != nil && deps.Copilot != nil {
		deps.Copilot = deps.Copilot.WithGraph(deps.GraphReasoning, deps.PilotTenant)
	}
	s := &server{deps: deps}
	if db := deps.Functions.RawDB(); db != nil {
		var err error
		s.evaluations, err = decision.NewLibrary(context.Background(), db)
		if err != nil {
			log.Printf("evaluation library unavailable: %v", err)
		}
	}
	mux := http.NewServeMux()
	if deps.OSDK != nil {
		s.registerOSDK(mux)
	}
	mux.HandleFunc("/api/cognitive/ontology/schema-graph", s.handleSchemaGraph)
	mux.HandleFunc("/api/cognitive/groups", s.handleGroups)
	mux.HandleFunc("/api/cognitive/groups/", s.handleGroups)
	mux.HandleFunc("/api/cognitive/value-types", s.handleValueTypes)
	mux.HandleFunc("/api/cognitive/functions", s.handleFunctions)
	mux.HandleFunc("GET /api/cognitive/evaluations/catalog", s.evaluationCatalog)
	mux.HandleFunc("POST /api/cognitive/evaluations/run", s.runEvaluation)
	mux.HandleFunc("GET /api/cognitive/evaluations/library", s.evaluationLibrary)
	mux.HandleFunc("GET /api/cognitive/evaluations/{kind}/{id}", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/datasets", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/plans", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/plans/{id}/run", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/evaluators", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/reviews", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/reviews/{id}/promote", s.evaluationLibrary)
	mux.HandleFunc("POST /api/cognitive/evaluations/{kind}/{id}/archive", s.evaluationLibrary)
	mux.HandleFunc("/api/cognitive/skills", s.handleSkills)
	mux.HandleFunc("/api/cognitive/skills/", s.handleSkills)
	mux.HandleFunc("/api/cognitive/dsh/compile-task", s.handleDSHCompileTask)
	mux.HandleFunc("POST /api/cognitive/dsh/mcp", s.handleDSHMCP)
	mux.HandleFunc("GET /api/cognitive/dsh/agent/status", s.handleDSHAgentStatus)
	mux.HandleFunc("GET /api/cognitive/dsh/agent/sessions/{id}", s.handleDSHAgentSessionDetail)
	mux.HandleFunc("POST /api/cognitive/dsh/agent/turns", s.handleDSHAgentTurns)
	mux.HandleFunc("/api/cognitive/logic-assets/drafts/", s.handleLogicAssetDraft)
	mux.HandleFunc("/api/cognitive/logic-assets/drafts", s.handleLogicAssetDraft)
	mux.HandleFunc("/api/cognitive/logic-assets/versions/", s.handleLogicAssetVersion)
	mux.HandleFunc("/api/cognitive/logic-assets/compare/", s.handleLogicAssetVersion)
	mux.HandleFunc("/api/cognitive/logic-assets/active/", s.handleLogicAssetExecution)
	mux.HandleFunc("/api/cognitive/logic-assets/run/", s.handleLogicAssetExecution)
	mux.HandleFunc("/api/cognitive/logic-assets/runs/", s.handleLogicAssetExecution)
	mux.HandleFunc("/api/cognitive/logic-assets/dependencies/", s.handleLogicAssetExecution)
	mux.HandleFunc("/api/cognitive/logic-assets/impact/", s.handleLogicAssetExecution)
	mux.HandleFunc("/api/cognitive/logic-assets/capabilities", s.handleLogicAssetCapabilities)
	mux.HandleFunc("/api/cognitive/logic-assets/migrate", s.handleLogicAssetMigration)
	mux.HandleFunc("/api/cognitive/functions/", s.handleFunctions)
	mux.HandleFunc("/api/home/twin", s.handleTwin)
	mux.HandleFunc("/api/cognitive/home-twin", s.handleCognitiveHomeTwin)
	mux.HandleFunc("/api/cognitive/scenarios", s.handleCognitiveScenarios)
	mux.HandleFunc("/api/cognitive/scenarios/", s.handleCognitiveScenarioDetail)
	mux.HandleFunc("/api/cognitive/platform-capabilities", s.handleCognitivePlatformCapabilities)
	mux.HandleFunc("/api/cognitive/capabilities/", s.handleCognitiveCapability)
	mux.HandleFunc("/api/cognitive/objects", s.handleObjects)
	mux.HandleFunc("/api/cognitive/objects/", s.handleObjectDetail)
	mux.HandleFunc("/api/cognitive/entities/", s.handleCognitiveEntity)
	mux.HandleFunc("/api/cognitive/instance/", s.handleInstance)
	mux.HandleFunc("/api/cognitive/model/validate", s.handleModelValidate)
	mux.HandleFunc("/api/cognitive/model/", s.handleModelMappings)
	mux.HandleFunc("/api/cognitive/data-sources", s.handleDataSources)
	mux.HandleFunc("/api/cognitive/data-sources/", s.handleDataSourceSchema)
	mux.HandleFunc("/api/cognitive/instance-graph/timeline", s.handleInstanceGraphTimeline)
	mux.HandleFunc("/api/cognitive/instance-graph", s.handleInstanceGraph)
	mux.HandleFunc("/api/cognitive/datasources/summary", s.handleDatasourcesSummary)
	mux.HandleFunc("/api/cognitive/datasources", s.handleDatasources)
	mux.HandleFunc("/api/cognitive/datasources/", s.handleDatasourcesDetail)
	mux.HandleFunc("/api/cognitive/datasets", s.handleDatasetCatalog)
	mux.HandleFunc("/api/cognitive/datasets/import", s.handleDatasetImport)
	mux.HandleFunc("/api/cognitive/datasets/", s.handleDatasetDetail)
	mux.HandleFunc("/api/cognitive/resources/summary", s.handleBusinessResourcesSummary)
	mux.HandleFunc("/api/cognitive/resources", s.handleBusinessResources)
	// 源域术语库 (Glossary, T-029 / v2)
	mux.HandleFunc("/api/source/glossary/stats", s.handleGlossaryStats)
	mux.HandleFunc("/api/source/glossary/terms", s.handleGlossaryTerms)
	mux.HandleFunc("/api/source/glossary/terms/", s.handleGlossaryTermDetail)
	mux.HandleFunc("/api/source/glossary/synonyms", s.handleGlossarySynonyms)
	mux.HandleFunc("/api/source/glossary/dictionaries/import", s.handleGlossaryDictionaryImport)
	mux.HandleFunc("/api/source/glossary/dictionaries", s.handleGlossaryDictionaries)
	mux.HandleFunc("/api/source/glossary/dictionaries/", s.handleGlossaryDictEntries)
	mux.HandleFunc("/api/source/glossary/categories", s.handleGlossaryCategories)
	mux.HandleFunc("/api/source/glossary/taxonomy", s.handleGlossaryTaxonomy)
	mux.HandleFunc("/api/source/glossary/bindings", s.handleGlossaryBindings)
	mux.HandleFunc("/api/cognitive/capability/route", s.handleCapabilityRoute)
	mux.HandleFunc("/api/cognitive/capability/action", s.handleCapabilityAction)
	mux.HandleFunc("/api/capabilities/", s.handleCapabilityRuntime)
	mux.HandleFunc("/api/cognitive/ai-foundation/", s.handleAIFoundation)
	mux.HandleFunc("/api/cognitive/ai-foundation", s.handleAIFoundation)
	mux.HandleFunc("/api/cognitive/entity-types", s.handleEntityTypesRoot)
	s.registerOntologyDesign(mux)
	s.registerJourneys(mux)
	s.registerSceneViews(mux)
	mux.HandleFunc("GET /api/cognitive/graph-reasoning/overview", s.handleGraphReasoning)
	mux.HandleFunc("POST /api/cognitive/graph-reasoning/query", s.handleGraphReasoning)
	mux.HandleFunc("POST /api/cognitive/graph-reasoning/preview", s.handleGraphPreview)
	mux.HandleFunc("GET /api/cognitive/graph-reasoning/graphs", s.handleGraphInstances)
	mux.HandleFunc("POST /api/cognitive/graph-reasoning/graphs", s.handleGraphInstances)
	mux.HandleFunc("GET /api/cognitive/graph-reasoning/nodes", s.handleGraphNodeSearch)
	mux.HandleFunc("GET /api/cognitive/graph-reasoning/neighborhood", s.handleGraphNeighborhood)
	mux.HandleFunc("GET /api/cognitive/graph-reasoning/scenario-inputs", s.handleGraphScenarioInputs)
	mux.HandleFunc("GET /api/cognitive/object-sets", s.handleObjectSets)
	mux.HandleFunc("POST /api/cognitive/object-sets", s.handleObjectSets)
	mux.HandleFunc("/api/cognitive/entity-types/", s.handleEntityTypes)
	mux.HandleFunc("/api/cognitive/projections/entity-workbench/", s.handleProjectionEntityWorkbench)
	mux.HandleFunc("/api/cognitive/projections/metadata-governance", s.handleProjectionMetadataGovernance)
	mux.HandleFunc("/api/cognitive/projections/metadata-governance/", s.handleProjectionMetadataGovernance)
	mux.HandleFunc("/api/cognitive/model-packs", s.handleModelPacks)
	mux.HandleFunc("/api/cognitive/model-packs/", s.handleModelPacks)
	mux.HandleFunc("/api/ingest/", s.handleIngest)
	mux.HandleFunc("/api/cognitive/meta-models", s.handleMetaModels)
	mux.HandleFunc("/api/cognitive/meta-models/", s.handleMetaModelDetail)
	mux.HandleFunc("/api/cognitive/meta-models-topology", s.handleMetaModelTopology)
	mux.HandleFunc("/api/cognitive/logic/", s.handleLogicDryRun)
	mux.HandleFunc("/api/cognitive/logic", s.handleLogicList)
	mux.HandleFunc("/api/cognitive/rule-shelf", s.handleRuleShelf)
	mux.HandleFunc("/api/cognitive/business-map/summary", s.handleBusinessMapSummary)
	mux.HandleFunc("/api/cognitive/factory/repository", s.handleFactoryRepository)
	mux.HandleFunc("/api/cognitive/market/packages", s.handleMarketPackages)
	mux.HandleFunc("/api/cognitive/capabilities/providers", s.handleCapabilityProviders)
	mux.HandleFunc("/api/cognitive/business-map/entities", s.handleBusinessMapEntities)
	mux.HandleFunc("/api/cognitive/business-map/relations", s.handleBusinessMapRelations)
	mux.HandleFunc("/api/cognitive/business-map/logics", s.handleBusinessMapLogics)
	mux.HandleFunc("/api/cognitive/business-map/actions", s.handleBusinessMapActions)
	mux.HandleFunc("POST /api/cognitive/oag/query", s.handleOAGQuery)
	mux.HandleFunc("/api/cognitive/graph/traverse", s.handleGraphTraverse)
	mux.HandleFunc("/api/cognitive/vocabulary/summary", s.handleVocabularySummary)
	mux.HandleFunc("/api/cognitive/vocabulary", s.handleVocabulary)
	mux.HandleFunc("/api/cognitive/terms/polish", s.handleTermPolish)
	mux.HandleFunc("/api/cognitive/terms/", s.handleTermDetail)
	mux.HandleFunc("/api/cognitive/terms", s.handleTerms)
	mux.HandleFunc("/api/cognitive/business-domains", s.handleBusinessDomains)
	mux.HandleFunc("/api/objects/", s.handleObjectGateway)
	mux.HandleFunc("/api/objects/{object}/history/{log}", s.handleObjectHistory)
	mux.HandleFunc("/api/objects", s.handleObjectGatewayRoot)
	mux.HandleFunc("/api/relations", s.handleRelationGateway)
	mux.HandleFunc("/api/operational/", s.handleOperational)
	mux.HandleFunc("/api/ai-workbench/sessions", s.handleAIWorkbenchSessionsRoot)
	mux.HandleFunc("/api/ai-workbench/sessions/", s.handleAIWorkbenchSessions)
	mux.HandleFunc("/api/cognitive/lineage/fact-assets", s.handleLineageFactAssets)
	mux.HandleFunc("/api/cognitive/lineage/design-assets", s.handleLineageDesignAssets)
	mux.HandleFunc("/api/cognitive/lineage/reasoning-traces", s.handleLineageReasoningTraces)
	mux.HandleFunc("/api/cognitive/cards/explore", s.handleExploreCards)
	mux.HandleFunc("/api/cognitive/cluster/spec", s.handleClusterSpec)
	mux.HandleFunc("/api/cognitive/cluster/by-embedding", s.handleClusterByEmbedding)
	mux.HandleFunc("/api/cognitive/cluster/by-rule", s.handleClusterByRule)
	mux.HandleFunc("/api/workspace", s.handleWorkspaces)
	mux.HandleFunc("/api/workspace/", s.handleWorkspaceDetail)
	mux.HandleFunc("/api/knowledge-evolution/into-graph/", s.handleKnowledgeEvolution)
	mux.HandleFunc("/api/ontology/model-pack/active/", s.handleOntologyModelPackActive)
	mux.HandleFunc("/api/ask", s.handleAsk)
	mux.HandleFunc("/api/copilot/conversations", s.handleCopilot)
	mux.HandleFunc("/api/copilot/conversations/{id}", s.handleCopilot)
	mux.HandleFunc("/api/cognitive/evidence/nodes", s.handleEvidenceNodes)
	mux.HandleFunc("/api/cognitive/evidence/link", s.handleEvidenceLink)
	mux.HandleFunc("/api/cognitive/evidence/", s.handleEvidenceQuery)
	// 将宿主已验证的 Principal 投影为 user/org/tenant；trusted_header 模式才读旧 Header。
	return withIdentity(mux)
}
