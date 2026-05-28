package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"dintal.io/harvest/km"
	"dintal.io/harvest/review"
	"dintal.io/harvest/schema_plan"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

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

var reader = bufio.NewReader(os.Stdin)

func prompt(label string) string {
	fmt.Printf("%s: ", label)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func wait(msg string) {
	fmt.Printf("\n%s [回车继续]", msg)
	reader.ReadString('\n')
}

// parseIntent 从自然语言中解析意图
func parseIntent(input string, model *schema.OntologyModel) *schema_plan.AddPropertyRequest {
	req := &schema_plan.AddPropertyRequest{}

	// 匹配实体类型
	for name := range model.EntityTypes {
		if strings.Contains(input, name) {
			req.EntityType = name
			break
		}
	}
	// 中文别名匹配
	if req.EntityType == "" {
		aliases := map[string]string{"车型": "VehicleTrim", "召回": "VehicleRecall"}
		for alias, et := range aliases {
			if strings.Contains(input, alias) {
				req.EntityType = et
				break
			}
		}
	}

	// 匹配属性名（含下划线的英文标识符优先）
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

	// 匹配数据来源
	sources := []string{"汽车之家", "懂车帝", "太平洋汽车", "易车"}
	for _, s := range sources {
		if strings.Contains(input, s) {
			req.DataSource = s
			break
		}
	}

	// 匹配调度周期
	schedules := map[string]string{
		"每天": "每天", "24小时": "每天", "每小时": "每小时",
		"6小时": "6小时", "12小时": "12小时",
	}
	for keyword, sched := range schedules {
		if strings.Contains(input, keyword) {
			req.Schedule = sched
			break
		}
	}
	if req.Schedule == "" {
		req.Schedule = "每天"
	}

	// 匹配存储路由
	if strings.Contains(input, "rag") || strings.Contains(input, "向量") || strings.Contains(input, "文档") || strings.Contains(input, "原文") {
		req.Storage = "ragflow"
	}

	// 描述 = 原始输入
	req.Description = input

	return req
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
	queue := review.NewQueue()
	identity := review.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)

	// 初始化 KM 客户端
	var kmClient km.KMClient
	kmURL := os.Getenv("KM_URL")
	if kmURL == "" {
		kmURL = "http://localhost:8080/ky"
	}
	c := km.NewClient(kmURL, "")
	if err := c.Login("admin", "123456"); err != nil {
		kmClient = km.NewMockClient()
	} else {
		kmClient = c
	}

	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("  harvest 本体演化 — 对话式 Demo")
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println()
	fmt.Println("当前本体:")
	snap := kernel.Current()
	for name, et := range snap.Model.EntityTypes {
		props := []string{}
		for p := range et.Properties {
			props = append(props, p)
		}
		fmt.Printf("  %s (%s): [%s]\n", name, et.Description, strings.Join(props, ", "))
	}
	fmt.Println()
	fmt.Println("示例: \"在 VehicleTrim 上增加 dealer_count，数据来源汽车之家，每天采集一次\"")
	fmt.Println()

	// 对话输入
	input := prompt("你")
	req := parseIntent(input, model)

	// 补全缺失字段
	if req.EntityType == "" {
		req.EntityType = prompt("  → 请确认实体类型")
	}
	if req.PropertyName == "" {
		req.PropertyName = prompt("  → 请确认属性名(英文)")
	}
	if req.DataSource == "" {
		req.DataSource = prompt("  → 数据来源")
	}

	fmt.Printf("\n理解: 在 %s 上增加 %s，来源 %s，%s采集", req.EntityType, req.PropertyName, req.DataSource, req.Schedule)
	if req.Storage == "ragflow" {
		fmt.Print("，入 RAG")
	}
	fmt.Println()

	// 生成计划
	planner := schema_plan.NewSchemaPlanner(&accessor{kernel}, &connector{})
	plan, err := planner.Plan(req)
	if err != nil {
		fmt.Printf("\n✗ 错误: %v\n", err)
		return
	}

	// 展示计划
	fmt.Println("\n┌─────────────────────────────────────────────┐")
	fmt.Println("│            执 行 计 划                       │")
	fmt.Println("├─────────────────────────────────────────────┤")
	for _, step := range plan.Steps {
		fmt.Printf("│ %d. %-41s│\n", step.Order, step.Title)
		for k, v := range step.Detail {
			fmt.Printf("│    %-10s %-29v│\n", k, v)
		}
		fmt.Println("│                                             │")
	}
	fmt.Println("└─────────────────────────────────────────────┘")

	confirm := prompt("\n确认执行? (y/n)")
	if confirm != "y" && confirm != "Y" {
		fmt.Println("已取消。")
		return
	}

	// 提交审核
	fmt.Println("\n[1/3] 提交审核...")
	schema_plan.SubmitForReview(plan, queue, assigner)
	task := queue.Get("review-" + plan.ID)
	fmt.Printf("  → 审核任务已创建，分配给: %s (DataArchitect)\n", task.Assignee)

	// 模拟审核
	wait("[2/3] 模拟 DataArchitect 审核")
	verdict := prompt("审核决定 (approve/reject)")
	if verdict == "reject" {
		plan.Status = schema_plan.PlanRejected
		fmt.Println("\n✗ 审核被拒绝，计划终止。")
		return
	}
	plan.Status = schema_plan.PlanApproved
	fmt.Println("  → 审核通过 ✓")

	// 执行
	fmt.Println("\n[3/3] 执行计划...")
	executor := schema_plan.NewExecutor(kernel)
	executor.SetKMClient(kmClient)
	logs, err := executor.Execute(context.Background(), plan)
	if err != nil {
		fmt.Printf("  ✗ 执行失败: %v\n", err)
		return
	}
	for _, log := range logs {
		fmt.Printf("  ✓ %s\n", log)
	}

	// 验证
	fmt.Println("\n─────────────────────────────────────────────")
	fmt.Println("验证: 本体当前状态")
	snap = kernel.Current()
	for name, et := range snap.Model.EntityTypes {
		props := []string{}
		for p := range et.Properties {
			props = append(props, p)
		}
		fmt.Printf("  %s: [%s]\n", name, strings.Join(props, ", "))
	}
	fmt.Println("═══════════════════════════════════════════════")
}
