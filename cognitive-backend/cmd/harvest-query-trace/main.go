package main

import (
	"embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/intent"
	"dintal.io/harvest/intent/planner"
	"dintal.io/harvest/lineage"
	"dintal.io/harvest/reasoning"
	"dintal.io/harvest/trace"
	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
)

//go:embed dashboard.html ontology.html query.html schema.html entities.html workbench.html demo.html
var static embed.FS

type app struct {
	mu             sync.Mutex
	model          *schema.OntologyModel
	index          *intent.MatchIndex
	router         *intent.Router
	planner        *planner.Planner
	store          *memReg
	prov           *memProv
	tracer         *trace.QueryTracer
	ontTrace       *trace.OntologyTracer
	demo           *refinementDemo
	reasoning      *reasoning.Engine
	lineageStore   *lineage.MemoryStore
	lineageQuery   *lineage.TraceQueryService
	lineageHealth  *lineage.HealthChecker
	lineageHandler *lineage.FindingHandler
}

func main() {
	model := &schema.OntologyModel{Version: "1.0", Domain: "auto_retail",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleRecall": {Description: "召回公告", IdentityFields: []string{"recall_id"}, Properties: map[string]schema.PropertyDef{
				"recall_id":   {Type: "string", Required: true, Description: "召回编号"},
				"brand":       {Type: "string", Required: true, Description: "品牌"},
				"model":       {Type: "string", Description: "车型"},
				"reason":      {Type: "text", Description: "召回原因"},
				"recall_date": {Type: "string", Description: "召回日期"},
			}},
			"VehicleTrim": {Description: "车型配置", IdentityFields: []string{"brand", "model_series", "trim_name"}, Properties: map[string]schema.PropertyDef{
				"brand":        {Type: "string", Required: true, Description: "品牌"},
				"model_series": {Type: "string", Required: true, Description: "车系"},
				"series":       {Type: "string", Description: "车系别名"},
				"trim_name":    {Type: "string", Description: "配置名称"},
				"guide_price":  {Type: "float", Description: "指导价"},
				"engine_type":  {Type: "string", Description: "动力类型"},
				"energy_type":  {Type: "string", Description: "能源类型"},
			}},
			"SubsidyPolicy": {Description: "补贴政策", IdentityFields: []string{"region", "policy_id"}, Properties: map[string]schema.PropertyDef{
				"policy_id":    {Type: "string", Required: true, Description: "政策编号"},
				"region":       {Type: "string", Required: true, Description: "地区"},
				"status":       {Type: "string", Description: "状态"},
				"amount":       {Type: "float", Description: "补贴金额"},
				"policy_basis": {Type: "text", Description: "政策依据"},
			}},
			"Dealer": {Description: "经销商", IdentityFields: []string{"dealer_id"}, Properties: map[string]schema.PropertyDef{
				"dealer_id": {Type: "string", Required: true, Description: "经销商ID"},
				"name":      {Type: "string", Required: true, Description: "名称"},
				"city":      {Type: "string", Description: "城市"},
				"brand":     {Type: "string", Description: "代理品牌"},
			}},
		},
		Relations: []schema.RelationDef{
			{Type: "has_recall", SourceEntity: "VehicleTrim", TargetEntity: "VehicleRecall", Alias: "召回"},
			{Type: "sells", SourceEntity: "Dealer", TargetEntity: "VehicleTrim", Alias: "销售"},
		},
	}

	idx := intent.BuildMatchIndex(model)
	router := intent.NewRouter(idx, nil, nil)
	ontAccessor := &modelAccessor{model: model}
	p := planner.NewPlanner(ontAccessor)
	store := newMemReg()
	prov := newMemProv()
	oagService := oag.NewService(model, store, store)
	reasoningEngine := reasoning.NewEngine(reasoning.EngineConfig{
		Extractor: demoReasoningExtractor{},
		OAG:       reasoning.ServiceOAGClient{Service: oagService},
	})

	lineageStore := lineage.NewMemoryStore()
	lineageQuery := &lineage.TraceQueryService{Registry: store, Provenance: prov, Store: lineageStore}
	lineageHealth := &lineage.HealthChecker{Registry: store, Provenance: prov, Store: lineageStore}
	lineageHandler := &lineage.FindingHandler{Store: lineageStore}

	a := &app{model: model, index: idx, router: router, planner: p, store: store, prov: prov, tracer: trace.NewQueryTracer(), ontTrace: trace.NewOntologyTracer(), reasoning: reasoningEngine, lineageStore: lineageStore, lineageQuery: lineageQuery, lineageHealth: lineageHealth, lineageHandler: lineageHandler}
	a.demo = newRefinementDemo(a)
	a.seedData()
	a.seedLineageDemoData(time.Now())
	a.seedTraces()
	a.seedOntologyChanges()

	http.HandleFunc("/api/demo/state", a.apiDemoState)
	http.HandleFunc("/api/demo/advance", a.apiDemoAdvance)
	http.HandleFunc("/api/demo/reset", a.apiDemoReset)
	http.HandleFunc("/api/traces", a.apiTraces)
	http.HandleFunc("/api/trace/", a.apiTraceByID)
	http.HandleFunc("/api/analyze", a.apiAnalyze)
	http.HandleFunc("/api/ontology-changes", a.apiOntologyChanges)
	http.HandleFunc("/api/stats", a.apiStats)
	http.HandleFunc("/api/schema", a.apiSchema)
	http.HandleFunc("/api/entities", a.apiEntities)
	http.HandleFunc("/api/cognitive-graph", a.apiCognitiveGraph)
	http.HandleFunc("/api/capability-insights", a.apiCapabilityInsights)
	http.HandleFunc("/api/reasoning/ask", a.apiReasoningAsk)
	http.HandleFunc("/api/lineage/health", a.apiLineageHealth)
	http.HandleFunc("/api/lineage/fact", a.apiLineageFact)
	http.HandleFunc("/api/lineage/finding/handle", a.apiLineageFindingHandle)
	http.HandleFunc("/api/node/", a.apiNodeDetail)
	http.HandleFunc("/demo", serveFile("demo.html"))
	http.HandleFunc("/ontology", serveFile("ontology.html"))
	http.HandleFunc("/query", serveFile("query.html"))
	http.HandleFunc("/schema", serveFile("schema.html"))
	http.HandleFunc("/entities", serveFile("entities.html"))
	http.HandleFunc("/", serveFile("workbench.html"))

	addr := queryTraceAddr()
	fmt.Printf("harvest 溯源服务: http://%s\n", displayAddr(addr))
	http.ListenAndServe(addr, nil)
}

func queryTraceAddr() string {
	if addr := strings.TrimSpace(os.Getenv("HARVEST_QUERY_TRACE_ADDR")); addr != "" {
		return addr
	}
	return ":9902"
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
