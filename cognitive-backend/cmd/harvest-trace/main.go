package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"dintal.io/harvest/trace"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

//go:embed index.html
var static embed.FS

type app struct {
	mu     sync.Mutex
	kernel *runtime.Kernel
	tracer *trace.OntologyTracer
}

func main() {
	model := &schema.OntologyModel{Version: "1.0", Domain: "auto_retail", EntityTypes: map[string]schema.EntityTypeDef{
		"VehicleTrim": {Description: "车型配置", IdentityFields: []string{"brand", "model_series", "year", "trim_name"}, Properties: map[string]schema.PropertyDef{
			"brand": {Type: "string", Required: true, Description: "品牌"}, "model_series": {Type: "string", Required: true, Description: "车系"}, "guide_price": {Type: "float", Required: true, Description: "指导价(万元)"},
		}},
		"VehicleRecall": {Description: "召回公告", IdentityFields: []string{"recall_id"}, Properties: map[string]schema.PropertyDef{
			"recall_id": {Type: "string", Required: true, Description: "召回编号"}, "brand": {Type: "string", Required: true, Description: "品牌"},
		}},
		"Dealer": {Description: "经销商", IdentityFields: []string{"dealer_id"}, Properties: map[string]schema.PropertyDef{
			"dealer_id": {Type: "string", Required: true, Description: "经销商ID"}, "name": {Type: "string", Required: true, Description: "名称"}, "city": {Type: "string", Description: "城市"},
		}},
	}}

	a := &app{kernel: runtime.NewKernel(model), tracer: trace.NewOntologyTracer()}
	a.seedEvolutions()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { d, _ := static.ReadFile("index.html"); w.Header().Set("Content-Type", "text/html; charset=utf-8"); w.Write(d) })
	http.HandleFunc("/api/graph", a.apiGraph)
	http.HandleFunc("/api/timeline", a.apiTimeline)

	fmt.Println("本体演进追溯: http://localhost:9901")
	http.ListenAndServe(":9901", nil)
}

func (a *app) seedEvolutions() {
	evolver := runtime.NewEvolver(a.kernel)
	type evo struct {
		entity, field, typ, desc, actor, reason string
		ago                                     time.Duration
	}
	evos := []evo{
		{"VehicleRecall", "model", "string", "车型", "agent:导师", "导师微调: 需要记录具体车型", 72 * time.Hour},
		{"VehicleRecall", "affected_count", "integer", "影响数量", "agent:导师", "导师微调: 召回需要影响数量", 48 * time.Hour},
		{"VehicleRecall", "reason", "text", "召回原因", "agent:导师", "导师微调: 召回原因是核心字段", 24 * time.Hour},
		{"VehicleRecall", "recall_date", "string", "召回日期", "agent:导师", "导师微调: 时间维度必须有", 2 * time.Hour},
		{"VehicleTrim", "actual_price_low", "float", "实际成交价下限", "user:数据架构师", "业务需求: 价格区间分析", 6 * time.Hour},
		{"VehicleTrim", "actual_price_high", "float", "实际成交价上限", "user:数据架构师", "业务需求: 价格区间分析", 6 * time.Hour},
		{"VehicleTrim", "engine_type", "string", "动力类型", "agent:导师", "导师微调: 新能源分类必须字段", 30 * time.Minute},
		{"Dealer", "brand", "string", "代理品牌", "user:数据架构师", "关联车型品牌", 12 * time.Hour},
		{"Dealer", "address", "string", "详细地址", "agent:导师", "导师微调: 地理位置分析", 45 * time.Minute},
	}

	for i, e := range evos {
		req := &runtime.EvolutionRequest{ID: fmt.Sprintf("evo-%03d", i+1), EntityType: e.entity, Field: e.field, Reason: e.reason, Proposed: runtime.ProposedChange{Type: runtime.ChangeAddProperty, NewValue: schema.PropertyDef{Type: e.typ, Description: e.desc}}}
		result := evolver.Evaluate(req)
		result.Verdict = runtime.VerdictApproved
		evolver.ApplyApproved(result)
		ver := fmt.Sprintf("1.%d", i+1)
		a.kernel.Current().Model.Version = ver
		change := trace.OntologyChange{ID: req.ID, VersionFrom: "1.0", VersionTo: ver, ChangeType: runtime.ChangeAddProperty, EntityType: e.entity, Field: e.field, Actor: e.actor, Reason: e.reason, AppliedAt: time.Now().Add(-e.ago)}
		a.tracer.Record(change)
	}
}

type graphNode struct {
	Name        string `json:"name"`
	Desc        string `json:"desc"`
	PropCount   int    `json:"propCount"`
	Version     string `json:"version"`
	LastChanged string `json:"lastChanged"`
}
type graphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Label string `json:"label"`
}

func (a *app) apiGraph(w http.ResponseWriter, r *http.Request) {
	snap := a.kernel.Current()
	changes := a.tracer.List()

	var nodes []graphNode
	for name, et := range snap.Model.EntityTypes {
		lastChanged := ""
		for i := len(changes) - 1; i >= 0; i-- {
			if changes[i].EntityType == name {
				lastChanged = changes[i].AppliedAt.Format(time.RFC3339)
				break
			}
		}
		nodes = append(nodes, graphNode{Name: name, Desc: et.Description, PropCount: len(et.Properties), Version: snap.Model.Version, LastChanged: lastChanged})
	}

	edges := []graphEdge{
		{From: "VehicleTrim", To: "VehicleRecall", Label: "has_recall"},
		{From: "Dealer", To: "VehicleTrim", Label: "sells"},
	}

	json.NewEncoder(w).Encode(map[string]any{"nodes": nodes, "edges": edges, "changes": changes})
}

func (a *app) apiTimeline(w http.ResponseWriter, r *http.Request) {
	entity := r.URL.Query().Get("entity")
	changes := a.tracer.ByEntityType(entity)
	json.NewEncoder(w).Encode(changes)
}
