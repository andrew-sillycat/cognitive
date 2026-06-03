// Package transport 是认知中心 业务版图工作台 的 HTTP 适配层。
//
// 它把 cognitive 服务层(纯函数 + store 接口)投影成 /api/cognitive/... 路由,
// 只做路由分发 + JSON 编解码,不持有任何业务逻辑。导出 NewHandler(Deps) 供任意
// 宿主装配:开发期前端 dev 经 vite proxy 代理到挂载本 Handler 的进程,终态由
// DinTalClaw 运行时 mux.Handle 挂载,harvest 自身不自起独立 HTTP 进程。
//
// 注意:页面 serving 与 db ping 等健康检查是宿主关切,不在本包。
package transport

import (
	"net/http"

	"dintal.io/harvest/cognitive"
)

// Deps 装配 HTTP 处理所需的服务层依赖。由宿主构造后传入 NewHandler。
type Deps struct {
	Skeleton     *cognitive.SkeletonService
	Instance     *cognitive.InstanceService
	Twin         *cognitive.TwinService
	Analysis     cognitive.AnalysisEngine
	Ask          *cognitive.AskService
	Mapping      *cognitive.MappingService
	SourceSupply *cognitive.SourceSupplyService
	ModelDomain  string
	ModelVersion string
}

type server struct {
	deps Deps
}

// NewHandler 把 cognitive 服务层投影成 /api/cognitive/... 路由,返回可挂载的 http.Handler。
func NewHandler(deps Deps) http.Handler {
	s := &server{deps: deps}
	mux := http.NewServeMux()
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
	mux.HandleFunc("/api/cognitive/model/", s.handleModelBindings)
	mux.HandleFunc("/api/cognitive/entity-types/", s.handleEntityTypeSourceCoverage)
	mux.HandleFunc("/api/ask", s.handleAsk)
	return mux
}
