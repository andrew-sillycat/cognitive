package trace

import "fmt"

type InsightLevel string

const (
	InsightInfo    InsightLevel = "info"
	InsightWarning InsightLevel = "warning"
	InsightError   InsightLevel = "error"
)

type Insight struct {
	Level      InsightLevel `json:"level"`
	Category   string       `json:"category"`
	Message    string       `json:"message"`
	Suggestion string       `json:"suggestion"`
}

// Analyze 基于规则分析查询调用链，返回改进建议
func Analyze(t FullQueryTrace) []Insight {
	var insights []Insight

	// 意图识别置信度
	if t.Intent.Confidence < 0.5 {
		insights = append(insights, Insight{InsightError, "意图识别", "置信度过低 (" + fmt.Sprintf("%.0f%%", t.Intent.Confidence*100) + ")", "为该类问题补充 L1 规则关键词或 L2 语义训练样本"})
	} else if t.Intent.Confidence < 0.7 {
		insights = append(insights, Insight{InsightWarning, "意图识别", "置信度偏低 (" + fmt.Sprintf("%.0f%%", t.Intent.Confidence*100) + ")", "检查是否有歧义实体或缺失属性关键词映射"})
	}

	// 路由层级
	if t.Intent.Method == "llm" {
		insights = append(insights, Insight{InsightWarning, "路由效率", "回退到 L3(LLM) 才完成意图识别", "为该模式添加 L1 规则或 L2 向量索引，降低延迟和成本"})
	}

	// 命中率
	if t.Stats.TotalEntities > 0 && t.Stats.FilteredEntities > 0 {
		filterRate := float64(t.Stats.FilteredEntities) / float64(t.Stats.TotalEntities)
		if filterRate > 0.5 {
			insights = append(insights, Insight{InsightWarning, "数据质量", fmt.Sprintf("%.0f%% 实体被质量过滤", filterRate*100), "推进数据审核流程，提升 verified 比例"})
		}
	}

	// 无结果
	if t.Stats.ReturnedEntities == 0 && t.Stats.TotalEntities == 0 {
		insights = append(insights, Insight{InsightError, "数据覆盖", "查询无命中结果", "检查是否缺少该类型数据，或约束条件过严"})
	}

	// 属性覆盖率
	if t.Stats.PropertyCoverage > 0 && t.Stats.PropertyCoverage < 0.5 {
		insights = append(insights, Insight{InsightInfo, "属性覆盖", fmt.Sprintf("属性覆盖率仅 %.0f%%", t.Stats.PropertyCoverage*100), "考虑补充缺失属性的采集源或 RAG 文档"})
	}

	// 执行耗时
	for _, step := range t.Execution {
		if step.Duration > 500_000_000 { // >500ms
			insights = append(insights, Insight{InsightWarning, "执行性能", fmt.Sprintf("步骤 %s (%s.%s) 耗时 %.0fms", step.StepID, step.Storage, step.Operation, float64(step.Duration)/1e6), "考虑添加缓存或优化查询索引"})
		}
	}

	// 多存储未并行
	if t.Plan.Batches == 1 && len(t.Plan.Steps) > 1 {
		hasDeps := false
		for _, s := range t.Plan.Steps {
			if len(s.DependsOn) > 0 {
				hasDeps = true
				break
			}
		}
		if !hasDeps {
			insights = append(insights, Insight{InsightInfo, "执行优化", "多步骤无依赖但未并行执行", "检查 Planner 是否正确标记了步骤依赖关系"})
		}
	}

	// 无改进点
	if len(insights) == 0 {
		insights = append(insights, Insight{InsightInfo, "整体评估", "调用链路正常，无明显改进点", ""})
	}

	return insights
}
