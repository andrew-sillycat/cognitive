package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"dintal.io/harvest/km"
	"dintal.io/harvest/review"
	"dintal.io/harvest/schema_plan"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

//go:embed index.html
var indexHTML embed.FS

type session struct {
	mu      sync.Mutex
	kernel  *runtime.Kernel
	model   *schema.OntologyModel
	queue   *review.Queue
	assigner *review.Assigner
	km      km.KMClient
	plan    *schema_plan.SchemaPlan
	state   string // "idle" | "confirm" | "review"
}

type msg struct {
	Role string `json:"role"` // "user" | "system"
	Text string `json:"text"`
}

func main() {
	model := &schema.OntologyModel{
		Version: "1.0", Domain: "auto_retail",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleTrim": {
				Description:    "车型配置",
				IdentityFields: []string{"brand", "model_series", "year", "trim_name"},
				Properties: map[string]schema.PropertyDef{
					"brand":        {Type: "string", Required: true, Description: "品牌"},
					"model_series": {Type: "string", Required: true, Description: "车系"},
					"guide_price":  {Type: "float", Required: true, Description: "指导价(万元)"},
				},
			},
			"VehicleRecall": {
				Description:    "召回公告",
				IdentityFields: []string{"recall_id"},
				Properties: map[string]schema.PropertyDef{
					"recall_id": {Type: "string", Required: true},
					"brand":     {Type: "string", Required: true},
				},
			},
		},
	}

	kernel := runtime.NewKernel(model)
	q := review.NewQueue()
	identity := review.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, q)

	var kmClient km.KMClient
	c := km.NewClient("http://localhost:8080/ky", "")
	if err := c.Login("admin", "123456"); err != nil {
		kmClient = km.NewMockClient()
	} else {
		kmClient = c
	}

	s := &session{kernel: kernel, model: model, queue: q, assigner: assigner, km: kmClient, state: "idle"}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data, _ := indexHTML.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})
	http.HandleFunc("/api/chat", s.handleChat)
	http.HandleFunc("/api/status", s.handleStatus)

	fmt.Println("schema-plan web demo: http://localhost:9800")
	http.ListenAndServe(":9800", nil)
}

func (s *session) handleStatus(w http.ResponseWriter, r *http.Request) {
	snap := s.kernel.Current()
	var entities []map[string]any
	for name, et := range snap.Model.EntityTypes {
		props := []string{}
		for p := range et.Properties {
			props = append(props, p)
		}
		entities = append(entities, map[string]any{"name": name, "desc": et.Description, "props": props})
	}
	json.NewEncoder(w).Encode(map[string]any{"entities": entities, "state": s.state})
}

func (s *session) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct{ Input string `json:"input"` }
	json.NewDecoder(r.Body).Decode(&req)
	input := strings.TrimSpace(req.Input)

	s.mu.Lock()
	defer s.mu.Unlock()

	var replies []msg

	switch s.state {
	case "idle":
		replies = s.handleIntent(input)
	case "confirm":
		if input == "y" || input == "Y" || strings.Contains(input, "确认") || strings.Contains(input, "执行") {
			replies = s.doSubmitReview()
		} else {
			s.plan = nil
			s.state = "idle"
			replies = []msg{{Role: "system", Text: "已取消。"}}
		}
	case "review":
		if strings.Contains(input, "approve") || strings.Contains(input, "通过") {
			replies = s.doExecute()
		} else {
			s.plan.Status = schema_plan.PlanRejected
			s.plan = nil
			s.state = "idle"
			replies = []msg{{Role: "system", Text: "✗ 审核被拒绝，计划终止。"}}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(replies)
}

func (s *session) handleIntent(input string) []msg {
	req := parseIntent(input, s.model)
	if req.EntityType == "" || req.PropertyName == "" {
		return []msg{{Role: "system", Text: "无法解析意图，请包含实体类型和属性名。\n示例: \"在 VehicleTrim 上增加 dealer_count，数据来源汽车之家，每天采集\""}}
	}

	planner := schema_plan.NewSchemaPlanner(&accessor{s.kernel}, &connector{})
	plan, err := planner.Plan(req)
	if err != nil {
		return []msg{{Role: "system", Text: fmt.Sprintf("✗ %v", err)}}
	}
	s.plan = plan
	s.state = "confirm"

	understanding := fmt.Sprintf("理解: 在 %s 上增加 %s，来源 %s，%s采集", req.EntityType, req.PropertyName, req.DataSource, req.Schedule)
	if req.Storage == "ragflow" {
		understanding += "，入 RAG"
	}

	planText := renderPlan(plan)
	return []msg{
		{Role: "system", Text: understanding},
		{Role: "system", Text: planText},
		{Role: "system", Text: "确认执行? (y/n)"},
	}
}

func (s *session) doSubmitReview() []msg {
	schema_plan.SubmitForReview(s.plan, s.queue, s.assigner)
	task := s.queue.Get("review-" + s.plan.ID)
	s.state = "review"
	return []msg{
		{Role: "system", Text: fmt.Sprintf("[1/3] 提交审核...\n  → 审核任务已创建，分配给: %s (DataArchitect)", task.Assignee)},
		{Role: "system", Text: "[2/3] DataArchitect 审核决定? (approve/reject)"},
	}
}

func (s *session) doExecute() []msg {
	s.plan.Status = schema_plan.PlanApproved
	executor := schema_plan.NewExecutor(s.kernel)
	executor.SetKMClient(s.km)
	logs, err := executor.Execute(context.Background(), s.plan)
	s.plan = nil
	s.state = "idle"

	if err != nil {
		return []msg{{Role: "system", Text: fmt.Sprintf("✗ 执行失败: %v", err)}}
	}

	var sb strings.Builder
	sb.WriteString("[3/3] 执行计划...\n")
	for _, l := range logs {
		sb.WriteString("  ✓ " + l + "\n")
	}

	snap := s.kernel.Current()
	sb.WriteString("\n验证 — 本体当前状态:\n")
	for name, et := range snap.Model.EntityTypes {
		props := []string{}
		for p := range et.Properties {
			props = append(props, p)
		}
		sb.WriteString(fmt.Sprintf("  %s: [%s]\n", name, strings.Join(props, ", ")))
	}
	return []msg{{Role: "system", Text: "  → 审核通过 ✓"}, {Role: "system", Text: sb.String()}}
}

func renderPlan(plan *schema_plan.SchemaPlan) string {
	var sb strings.Builder
	sb.WriteString("┌─────────────────────────────────────────────┐\n")
	sb.WriteString("│            执 行 计 划                       │\n")
	sb.WriteString("├─────────────────────────────────────────────┤\n")
	for _, step := range plan.Steps {
		sb.WriteString(fmt.Sprintf("│ %d. %-41s│\n", step.Order, step.Title))
		for k, v := range step.Detail {
			sb.WriteString(fmt.Sprintf("│    %-10s %-29v│\n", k, v))
		}
		sb.WriteString("│                                             │\n")
	}
	sb.WriteString("└─────────────────────────────────────────────┘")
	return sb.String()
}

type accessor struct{ kernel *runtime.Kernel }

func (a *accessor) GetEntityType(name string) *schema.EntityTypeDef {
	snap := a.kernel.Current()
	et, ok := snap.Model.EntityTypes[name]
	if !ok {
		return nil
	}
	return &et
}

type connector struct{}

func (c *connector) Match(source, _ string) (string, bool) {
	if strings.Contains(source, "汽车之家") {
		return "autohome-trim", true
	}
	return "", false
}

func parseIntent(input string, model *schema.OntologyModel) *schema_plan.AddPropertyRequest {
	req := &schema_plan.AddPropertyRequest{}
	for name := range model.EntityTypes {
		if strings.Contains(input, name) {
			req.EntityType = name
			break
		}
	}
	if req.EntityType == "" {
		aliases := map[string]string{"车型": "VehicleTrim", "召回": "VehicleRecall"}
		for alias, et := range aliases {
			if strings.Contains(input, alias) {
				req.EntityType = et
				break
			}
		}
	}
	reUnderscore := regexp.MustCompile(`[a-z][a-z0-9]*_[a-z0-9_]+`)
	if m := reUnderscore.FindString(input); m != "" {
		req.PropertyName = m
	} else {
		re := regexp.MustCompile(`[a-z][a-z0-9_]{3,}`)
		for _, m := range re.FindAllString(input, -1) {
			if !strings.Contains(strings.ToLower(req.EntityType), m) {
				req.PropertyName = m
				break
			}
		}
	}
	sources := []string{"汽车之家", "懂车帝", "太平洋汽车", "易车"}
	for _, s := range sources {
		if strings.Contains(input, s) {
			req.DataSource = s
			break
		}
	}
	schedules := map[string]string{"每天": "每天", "24小时": "每天", "每小时": "每小时", "6小时": "6小时", "12小时": "12小时"}
	for keyword, sched := range schedules {
		if strings.Contains(input, keyword) {
			req.Schedule = sched
			break
		}
	}
	if req.Schedule == "" {
		req.Schedule = "每天"
	}
	if strings.Contains(input, "rag") || strings.Contains(input, "向量") || strings.Contains(input, "文档") || strings.Contains(input, "原文") {
		req.Storage = "ragflow"
	}
	req.Description = input
	return req
}
