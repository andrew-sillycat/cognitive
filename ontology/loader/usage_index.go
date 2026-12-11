package loader

import (
	"fmt"
	"strings"

	"dintal.io/ontology/schema"
)

// BuildUsageIndex 扫描整个 OntologyModel，构建反向引用索引。
// 在加载完成后调用，用于支持影响分析和引用追踪。
func BuildUsageIndex(model *schema.OntologyModel) *schema.UsageIndex {
	idx := schema.NewUsageIndex()

	// 1. 扫描 Actions
	for _, action := range model.Actions {
		actionInfo := idx.EnsureActionUsage(action.ID)

		// Action 应用的 Logic
		for _, applied := range action.AppliedLogics {
			logicInfo := idx.EnsureLogicUsage(applied.LogicID)
			logicInfo.UsedByActions = append(logicInfo.UsedByActions, schema.UsageRef{
				RefererID:   action.ID,
				RefererType: "Action",
				Context:     fmt.Sprintf("stage:%s", applied.Stage),
				Purpose:     applied.Purpose,
			})

			actionInfo.AppliesLogics = append(actionInfo.AppliesLogics, schema.UsageRef{
				RefererID:   applied.LogicID,
				RefererType: "Logic",
				Context:     applied.Stage,
			})
		}

		// Action 产生的 Event
		for _, produced := range action.ProducedEvents {
			eventInfo := idx.EnsureEventUsage(produced.EventType)
			eventInfo.ProducedByActions = append(eventInfo.ProducedByActions, action.ID)

			actionInfo.ProducesEvents = append(actionInfo.ProducesEvents, produced.EventType)
		}

		// Action 的 TargetEntity（支持多态 Interface 展开）
		if action.TargetEntity != "" {
			for _, etName := range expandOrKeepSubject(model, action.TargetEntity) {
				entityInfo := idx.EnsureEntityUsage(etName)
				entityInfo.UsedByActions = appendUniqueString(entityInfo.UsedByActions, action.ID)
			}
		}
	}

	// 2. 扫描 ScenarioPolicies
	for _, cap := range model.LegacyScenarioPolicies {
		capInfo := idx.EnsureScenarioPolicyUsage(cap.ID)

		// ScenarioPolicy 订阅的 Event
		if cap.Activation.TriggerEvent != "" {
			eventInfo := idx.EnsureEventUsage(cap.Activation.TriggerEvent)
			eventInfo.SubscribedByScenarioPolicies = append(eventInfo.SubscribedByScenarioPolicies, schema.UsageRef{
				RefererID:   cap.ID,
				RefererType: "ScenarioPolicy",
				Context:     "activation",
			})

			capInfo.SubscribesToEvents = append(capInfo.SubscribesToEvents, cap.Activation.TriggerEvent)
		}

		// ScenarioPolicy RuleSet 包含的 Logic
		if cap.RuleSet != nil {
			for _, logicID := range cap.RuleSet.Rules {
				logicInfo := idx.EnsureLogicUsage(logicID)
				logicInfo.UsedByScenarioPolicies = append(logicInfo.UsedByScenarioPolicies, schema.UsageRef{
					RefererID:   cap.ID,
					RefererType: "ScenarioPolicy",
					Context:     "rule_set",
				})

				capInfo.ContainsLogics = append(capInfo.ContainsLogics, logicID)
			}
		}

		// ScenarioPolicy Participants 引用的 Entity
		entityInfo := idx.EnsureEntityUsage(cap.Participants.Primary)
		entityInfo.UsedByScenarioPolicies = append(entityInfo.UsedByScenarioPolicies, cap.ID)

		for _, part := range cap.Participants.Related {
			entityInfo := idx.EnsureEntityUsage(part.Entity)
			entityInfo.UsedByScenarioPolicies = append(entityInfo.UsedByScenarioPolicies, cap.ID)
		}
	}

	// 3. 扫描 Orchestrations
	for _, orch := range model.Orchestrations {
		orchInfo := idx.EnsureOrchestrationUsage(orch.ID)

		for i, step := range orch.Pipeline {
			actionInfo := idx.EnsureActionUsage(step.Block)
			actionInfo.UsedByOrchestrations = append(actionInfo.UsedByOrchestrations, schema.UsageRef{
				RefererID:   orch.ID,
				RefererType: "Orchestration",
				Context:     fmt.Sprintf("pipeline:step_%d", i+1),
			})

			orchInfo.ContainsActions = append(orchInfo.ContainsActions, step.Block)
		}

		// Orchestration 触发 Event
		if orch.Trigger != "" {
			eventInfo := idx.EnsureEventUsage(orch.Trigger)
			eventInfo.TriggersOrchestrations = append(eventInfo.TriggersOrchestrations, orch.ID)

			orchInfo.TriggeredByEvent = orch.Trigger
		}
	}

	// 4. 扫描 Journeys
	for _, journey := range model.Journeys {
		journeyInfo := idx.EnsureJourneyUsage(journey.ID)

		// Journey BoundObjectType
		if journey.BoundObjectType != "" {
			entityInfo := idx.EnsureEntityUsage(journey.BoundObjectType)
			entityInfo.UsedByJourneys = append(entityInfo.UsedByJourneys, journey.ID)

			journeyInfo.BoundToEntity = journey.BoundObjectType
		}

		// Journey Stages 引用的 ScenarioPolicy 和 Orchestration
		for _, stage := range journey.Stages {
			for _, capID := range stage.LegacyScenarioPolicies {
				capInfo := idx.EnsureScenarioPolicyUsage(capID)
				capInfo.UsedByJourneys = append(capInfo.UsedByJourneys, schema.UsageRef{
					RefererID:   journey.ID,
					RefererType: "Journey",
					Context:     fmt.Sprintf("stage:%s", stage.ID),
				})

				journeyInfo.UsesScenarioPolicies = append(journeyInfo.UsesScenarioPolicies, capID)
			}

			for _, orchID := range stage.Orchestrations {
				orchInfo := idx.EnsureOrchestrationUsage(orchID)
				orchInfo.UsedByJourneys = append(orchInfo.UsedByJourneys, schema.UsageRef{
					RefererID:   journey.ID,
					RefererType: "Journey",
					Context:     fmt.Sprintf("stage:%s", stage.ID),
				})

				journeyInfo.UsesOrchestrations = append(journeyInfo.UsesOrchestrations, orchID)
			}

			// Journey Stage WaitFor Event
			if stage.WaitFor != nil && stage.WaitFor.EventType != "" {
				eventInfo := idx.EnsureEventUsage(stage.WaitFor.EventType)
				eventInfo.WaitedByJourneys = append(eventInfo.WaitedByJourneys, schema.UsageRef{
					RefererID:   journey.ID,
					RefererType: "Journey",
					Context:     fmt.Sprintf("stage:%s:wait", stage.ID),
				})

				journeyInfo.WaitsForEvents = append(journeyInfo.WaitsForEvents, stage.WaitFor.EventType)
			}
		}
	}

	// 5. 扫描 Relations（支持多态 Interface 与 SourceTypes/TargetTypes 联合端点展开）
	for _, rel := range model.Relations {
		for _, srcRef := range collectRelationEndpoints(rel.SourceEntity, rel.SourceTypes) {
			for _, etName := range expandOrKeepSubject(model, srcRef) {
				sourceInfo := idx.EnsureEntityUsage(etName)
				sourceInfo.UsedByRelations = appendUniqueString(sourceInfo.UsedByRelations, rel.Type)
			}
		}
		for _, dstRef := range collectRelationEndpoints(rel.TargetEntity, rel.TargetTypes) {
			for _, etName := range expandOrKeepSubject(model, dstRef) {
				targetInfo := idx.EnsureEntityUsage(etName)
				targetInfo.UsedByRelations = appendUniqueString(targetInfo.UsedByRelations, rel.Type)
			}
		}
	}

	// 6. 扫描 Logics 的 AppliesTo（支持多态 Interface 展开）和 ActionRef
	for _, logic := range model.Logic {
		if logic.AppliesTo != "" {
			for _, etName := range expandOrKeepSubject(model, logic.AppliesTo) {
				entityInfo := idx.EnsureEntityUsage(etName)
				entityInfo.UsedByLogics = appendUniqueString(entityInfo.UsedByLogics, logic.ID)
			}
		}

		// Logic.ActionRef（直接触发）
		if logic.ActionRef != "" {
			logicInfo := idx.EnsureLogicUsage(logic.ID)
			logicInfo.DirectTriggers = append(logicInfo.DirectTriggers, logic.ActionRef)
		}
	}

	// 7. 扫描最终方案资产。这里使用统一的 asset kind/id 索引，
	// 让分析、指标、方法、报告和可选 Workflow 都能做同一种影响分析。
	for _, analysis := range model.AnalysisSpecs {
		for _, metricID := range analysis.MetricRefs {
			addSolutionReference(idx, "analysis_spec", analysis.ID, "metric_spec", metricID, "metric_refs", "分析输入")
		}
		for _, methodID := range analysis.MethodRefs {
			addSolutionReference(idx, "analysis_spec", analysis.ID, "analysis_method_spec", methodID, "method_refs", "分析方法")
		}
		for _, functionID := range analysis.FunctionRefs {
			addSolutionReference(idx, "analysis_spec", analysis.ID, "function", functionID, "function_refs", "分析计算")
		}
		for _, sectionID := range analysis.SectionRefs {
			addSolutionReference(idx, "analysis_spec", analysis.ID, "report_section_spec", sectionID, "section_refs", "输出章节")
		}
	}
	for _, method := range model.AnalysisMethods {
		if method.FunctionRef != "" {
			addSolutionReference(idx, "analysis_method_spec", method.ID, "function", method.FunctionRef, "function_ref", "方法实现")
		}
	}
	for _, section := range model.ReportSections {
		for _, analysisID := range section.AnalysisRefs {
			addSolutionReference(idx, "report_section_spec", section.ID, "analysis_spec", analysisID, "analysis_refs", "章节内容")
		}
		for _, metricID := range section.MetricRefs {
			addSolutionReference(idx, "report_section_spec", section.ID, "metric_spec", metricID, "metric_refs", "章节指标")
		}
		for _, methodID := range section.MethodRefs {
			addSolutionReference(idx, "report_section_spec", section.ID, "analysis_method_spec", methodID, "method_refs", "章节方法")
		}
	}
	for _, template := range model.ReportTemplates {
		for _, sectionID := range template.SectionOrder {
			addSolutionReference(idx, "report_template", template.ID, "report_section_spec", sectionID, "section_order", "模板章节顺序")
		}
	}
	for _, workflow := range model.Workflows {
		for stepIndex, step := range workflow.Steps {
			context := fmt.Sprintf("steps:%d", stepIndex+1)
			switch {
			case step.Action != "":
				actionInfo := idx.EnsureActionUsage(step.Action)
				actionInfo.UsedByWorkflows = append(actionInfo.UsedByWorkflows, schema.UsageRef{RefererID: workflow.ID, RefererType: "Workflow", Context: context})
				addSolutionReference(idx, "workflow", workflow.ID, "action", step.Action, context, "交付步骤")
			case step.Function != "":
				addSolutionReference(idx, "workflow", workflow.ID, "function", step.Function, context, "交付步骤")
			case step.Analysis != "":
				addSolutionReference(idx, "workflow", workflow.ID, "analysis_spec", step.Analysis, context, "交付步骤")
			}
		}
		for _, resourceID := range workflow.ResourceRefs {
			addSolutionReference(idx, "workflow", workflow.ID, "resource_binding", resourceID, "resource_refs", "外部资源")
		}
	}
	for _, manifest := range model.DeliveryManifests {
		for _, workflowID := range manifest.WorkflowRefs {
			addSolutionReference(idx, "delivery_manifest", manifest.ID, "workflow", workflowID, "workflow_refs", "交付工作流")
		}
		for _, resourceID := range manifest.ResourceRefs {
			addSolutionReference(idx, "delivery_manifest", manifest.ID, "resource_binding", resourceID, "resource_refs", "交付资源")
		}
	}

	return idx
}

func addSolutionReference(idx *schema.UsageIndex, ownerKind, ownerID, targetKind, targetID, context, purpose string) {
	owner := idx.EnsureSolutionAssetUsage(ownerKind, ownerID)
	target := idx.EnsureSolutionAssetUsage(targetKind, targetID)
	owner.References = append(owner.References, schema.UsageRef{
		RefererID: targetID, RefererType: targetKind, Context: context, Purpose: purpose,
	})
	target.UsedBy = append(target.UsedBy, schema.UsageRef{
		RefererID: ownerID, RefererType: ownerKind, Context: context, Purpose: purpose,
	})
}

func expandOrKeepSubject(model *schema.OntologyModel, ref string) []string {
	if model == nil || ref == "" {
		return nil
	}
	if _, isEntity := model.EntityTypes[ref]; isEntity {
		return []string{ref}
	}
	if _, isIface := model.InterfaceByName(ref); isIface {
		// 多态接口展开为具体实现实体；若接口尚无实现实体，返回空切片而非将接口名伪造为幽灵 EntityUsage。
		return model.ExpandSubjectTypes(ref)
	}
	return []string{ref}
}

func collectRelationEndpoints(single string, multi []string) []string {
	if len(multi) > 0 {
		return multi
	}
	if single != "" {
		return []string{single}
	}
	return nil
}

func appendUniqueString(slice []string, item string) []string {
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}

// GetLogicImpact 获取修改某个 Logic 的影响分析
func GetLogicImpact(idx *schema.UsageIndex, logicID string) *schema.ImpactAnalysisResult {
	usage, exists := idx.LogicUsage[logicID]
	if !exists {
		return &schema.ImpactAnalysisResult{
			ElementType:     "Logic",
			ElementID:       logicID,
			RiskLevel:       schema.RiskLevelLow,
			Recommendations: []string{"此 Logic 未被任何元素引用，可以安全删除"},
		}
	}

	result := &schema.ImpactAnalysisResult{
		ElementType: "Logic",
		ElementID:   logicID,
	}

	// 直接影响：被哪些 Action 使用
	for _, ref := range usage.UsedByActions {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Action",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     determineSeverity(ref),
		})
	}

	// 直接影响：被哪些 ScenarioPolicy 使用
	for _, ref := range usage.UsedByScenarioPolicies {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "ScenarioPolicy",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	// 间接影响：通过 Action 影响的 Orchestration 和 Journey
	for _, ref := range usage.UsedByActions {
		actionUsage := idx.ActionUsage[ref.RefererID]
		if actionUsage != nil {
			for _, orchRef := range actionUsage.UsedByOrchestrations {
				result.IndirectImpacts = append(result.IndirectImpacts, schema.ImpactEntry{
					AffectedType: "Orchestration",
					AffectedID:   orchRef.RefererID,
					ImpactType:   schema.ImpactTypeTransitive,
					Context:      fmt.Sprintf("via %s", ref.RefererID),
					Severity:     schema.SeverityWarning,
				})
			}

			for _, journeyRef := range actionUsage.UsedByJourneys {
				result.IndirectImpacts = append(result.IndirectImpacts, schema.ImpactEntry{
					AffectedType: "Journey",
					AffectedID:   journeyRef.RefererID,
					ImpactType:   schema.ImpactTypeTransitive,
					Context:      fmt.Sprintf("via %s", ref.RefererID),
					Severity:     schema.SeverityWarning,
				})
			}
		}
	}

	// 风险等级评估
	result.RiskLevel = assessRiskLevel(result)

	// 建议
	result.Recommendations = generateRecommendations(result)

	return result
}

// GetActionImpact 获取修改某个 Action 的影响分析
func GetActionImpact(idx *schema.UsageIndex, actionID string) *schema.ImpactAnalysisResult {
	usage, exists := idx.ActionUsage[actionID]
	if !exists {
		return &schema.ImpactAnalysisResult{
			ElementType:     "Action",
			ElementID:       actionID,
			RiskLevel:       schema.RiskLevelLow,
			Recommendations: []string{"此 Action 未被任何元素引用，可以安全删除"},
		}
	}

	result := &schema.ImpactAnalysisResult{
		ElementType: "Action",
		ElementID:   actionID,
	}

	// 直接影响
	for _, ref := range usage.UsedByOrchestrations {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Orchestration",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	for _, ref := range usage.UsedByWorkflows {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Workflow",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	for _, ref := range usage.UsedByJourneys {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Journey",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	for _, ref := range usage.UsedByScenarioPolicies {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "ScenarioPolicy",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityWarning,
		})
	}

	result.RiskLevel = assessRiskLevel(result)
	result.Recommendations = generateRecommendations(result)

	return result
}

// GetEventImpact 获取修改某个 Event 的影响分析
func GetEventImpact(idx *schema.UsageIndex, eventType string) *schema.ImpactAnalysisResult {
	usage, exists := idx.EventUsage[eventType]
	if !exists {
		return &schema.ImpactAnalysisResult{
			ElementType:     "EventType",
			ElementID:       eventType,
			RiskLevel:       schema.RiskLevelLow,
			Recommendations: []string{"此 EventType 未被使用，可能是孤儿事件"},
		}
	}

	result := &schema.ImpactAnalysisResult{
		ElementType: "EventType",
		ElementID:   eventType,
	}

	// 直接影响：谁订阅了这个事件
	for _, ref := range usage.SubscribedByScenarioPolicies {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "ScenarioPolicy",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	for _, ref := range usage.WaitedByJourneys {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Journey",
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}

	for _, orchID := range usage.TriggersOrchestrations {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: "Orchestration",
			AffectedID:   orchID,
			ImpactType:   schema.ImpactTypeTriggers,
			Context:      "trigger",
			Severity:     schema.SeverityBreaking,
		})
	}

	result.RiskLevel = assessRiskLevel(result)
	result.Recommendations = generateRecommendations(result)

	return result
}

// GetSolutionAssetImpact 获取最终方案资产的影响分析。
func GetSolutionAssetImpact(idx *schema.UsageIndex, kind, id string) *schema.ImpactAnalysisResult {
	usage, exists := idx.SolutionAssetUsage[kind+":"+id]
	if !exists {
		return &schema.ImpactAnalysisResult{
			ElementType:     kind,
			ElementID:       id,
			RiskLevel:       schema.RiskLevelLow,
			Recommendations: []string{"此方案资产未被索引，可能尚未加载或没有引用"},
		}
	}
	result := &schema.ImpactAnalysisResult{ElementType: kind, ElementID: id}
	for _, ref := range usage.UsedBy {
		result.DirectImpacts = append(result.DirectImpacts, schema.ImpactEntry{
			AffectedType: ref.RefererType,
			AffectedID:   ref.RefererID,
			ImpactType:   schema.ImpactTypeUsedBy,
			Context:      ref.Context,
			Severity:     schema.SeverityBreaking,
		})
	}
	result.RiskLevel = assessRiskLevel(result)
	result.Recommendations = generateRecommendations(result)
	return result
}

// determineSeverity 根据引用上下文判断影响严重性
func determineSeverity(ref schema.UsageRef) string {
	// 如果是 pre_validation 且 required=true，修改会 breaking
	if strings.Contains(ref.Context, "pre_validation") {
		return schema.SeverityBreaking
	}
	return schema.SeverityWarning
}

// assessRiskLevel 评估风险等级
func assessRiskLevel(result *schema.ImpactAnalysisResult) string {
	breakingCount := 0
	for _, impact := range result.DirectImpacts {
		if impact.Severity == schema.SeverityBreaking {
			breakingCount++
		}
	}

	if breakingCount > 5 {
		return schema.RiskLevelCritical
	} else if breakingCount > 0 {
		return schema.RiskLevelHigh
	} else if len(result.DirectImpacts) > 3 {
		return schema.RiskLevelMedium
	}
	return schema.RiskLevelLow
}

// generateRecommendations 生成建议
func generateRecommendations(result *schema.ImpactAnalysisResult) []string {
	var recs []string

	if result.RiskLevel == schema.RiskLevelCritical {
		recs = append(recs, "警告：此修改影响超过 5 个关键模块，建议分阶段迁移")
		recs = append(recs, "建议：先创建新版本，逐步迁移引用者，再废弃旧版本")
	}

	if len(result.DirectImpacts) > 0 {
		recs = append(recs, fmt.Sprintf("需要通知 %d 个直接依赖方", len(result.DirectImpacts)))
	}

	if len(result.IndirectImpacts) > 0 {
		recs = append(recs, fmt.Sprintf("注意 %d 个间接影响，建议做集成测试", len(result.IndirectImpacts)))
	}

	if len(recs) == 0 {
		recs = append(recs, "影响范围较小，可以谨慎修改")
	}

	return recs
}
