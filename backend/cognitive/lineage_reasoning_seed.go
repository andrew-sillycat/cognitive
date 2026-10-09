package cognitive

import "fmt"

func errReasoningTraceNotFound(id string) error {
	return fmt.Errorf("cognitive: reasoning trace %q not found", id)
}

// seedFutian 灌入福田拟办的样例推理记录。
//
// reads[].asset_id 必须对齐 knowledge asset id（obj:/rel:/logic: 前缀），
// 这样推理 → 知识、知识 → 推理双向跳转才能命中真实本体资产（红线 R4）。
// 未来这些记录由 capability runtime / dry-run 执行后写入，此处仅为 Phase 1 演示种子。
func (s *MemReasoningTraceStore) seedFutian() {
	s.put(&ReasoningTraceRecord{
		ID:            "trace_industry_route",
		EventSummary:  "电子信息产业来文拟办",
		Event:         "WorkEvent / 来文事件 · 大力发展电子信息产业",
		Input:         "大力发展电子信息产业，加大政策支持和资源投入力度，主动对接电子信息产业企业发展需求，支持企业增资扩产，推动形成更多工业投资新增量。",
		Marks:         []string{"大力发展电子信息产业", "支持企业增资扩产"},
		CapabilityRef: "capability_oa_drafting",
		Confidence:    "0.80",
		Status:        "processed",
		Reads: []ReasoningRead{
			{AssetType: "object", AssetID: knowledgeObjectPrefix + "Unit", FieldPath: "Unit.name", Value: "区科技和工业信息化局", ProvenanceRef: ""},
			{AssetType: "object", AssetID: knowledgeObjectPrefix + "Person", FieldPath: "Person.name", Value: "余枫", ProvenanceRef: ""},
			{AssetType: "logic", AssetID: knowledgeLogicPrefix + "rule_responsibility_match", FieldPath: "ResponsibilityItem.keywords", Value: "电子信息产业 / 工业投资", ProvenanceRef: "PROV-rule_responsibility_match"},
		},
		LogicEvals: []LogicEval{
			{LogicID: "rule_responsibility_match", Name: "职责匹配规则", Matched: true, Status: "matched", Reason: "输入涉及电子信息产业发展、企业增资扩产，符合区科工局产业促进职责。", Score: "P85 · hard · 88%"},
			{LogicID: "rule_keyword_match_department", Name: "业务关键词匹配科室规则", Matched: true, Status: "matched", Reason: "原文包含“电子信息产业”“工业投资”等关键词，路由到区科工局。", Score: "P80 · firm · 84%"},
			{LogicID: "rule_global_work_all_departments", Name: "全局性工作转所有科室规则", Matched: false, Status: "not_matched", Reason: "事项聚焦电子信息产业，由特定单位推进，不是全员路由。"},
			{LogicID: "rule_sender_must_from_original_document", Name: "来文单位真实性规则", Matched: false, Status: "blocked", Reason: "正文未出现可支撑 sender 的原文证据，context 里的责任单位不能替代原始来文证据。", Score: "P100 · hard"},
		},
		Decision:    "8 条命中规则 → higher_priority_wins → 胜出：内容真实性规则。投递：区科技和工业信息化局 / 余枫。",
		Outputs:     []string{"拟请区科技和工业信息化局余枫同志阅处。"},
		ReviewFlags: []string{"sender 原文证据缺失，建议人工复核。"},
		Conflict:    "内容真实性规则(P100·hard) 与 关键词匹配规则(P80) 竞争 → higher_priority_wins 裁决保留 sender 复核要求。",
		Routing:     "区科技和工业信息化局 / 余枫",
		Opinion:     "拟请区科技和工业信息化局余枫同志阅处。",
		Review:      "sender 缺原文证据，建议人工复核来文单位。",
	})

	s.put(&ReasoningTraceRecord{
		ID:            "trace_deadline_block",
		EventSummary:  "模糊时限不生成 deadline",
		Event:         "WorkEvent / 来文事件 · 收到后尽快反馈",
		Input:         "请收到后尽快反馈有关工作进展，并结合实际提出下一步安排。",
		Marks:         []string{"收到后尽快反馈"},
		CapabilityRef: "capability_oa_drafting",
		Confidence:    "0.74",
		Status:        "review",
		Reads: []ReasoningRead{
			{AssetType: "object", AssetID: knowledgeObjectPrefix + "IncomingDocument", FieldPath: "IncomingDocument.body", Value: "收到后尽快反馈", ProvenanceRef: ""},
			{AssetType: "logic", AssetID: knowledgeLogicPrefix + "rule_feedback_deadline_calendar_date", FieldPath: "Task.requires_feedback", Value: "true", ProvenanceRef: "PROV-rule_feedback_deadline_calendar_date"},
		},
		LogicEvals: []LogicEval{
			{LogicID: "rule_feedback_deadline_calendar_date", Name: "明确日期反馈时限规则", Matched: false, Status: "blocked", Reason: "输入没有明确日历日期，不能生成 due_at。", Score: "P90 · hard · 91%"},
			{LogicID: "rule_ambiguous_deadline_review", Name: "模糊时限需人工复核", Matched: true, Status: "matched", Reason: "存在“尽快”这类模糊时限表达，需要 ReviewFlag。", Score: "P70 · firm · 78%"},
		},
		Decision:    "deadline 生成规则未命中，强约束规则胜出，不生成 due_at。",
		Outputs:     []string{"添加 ReviewFlag.deadline_ambiguous，拟办意见不写具体截止日期。"},
		ReviewFlags: []string{"需人工判断是否补充明确截止日期。"},
		Conflict:    "明确日期规则(blocked) 与 模糊时限复核规则(matched) → 强约束优先，不生成 due_at。",
		Routing:     "保持原承办路径，不新增时限路由。",
		Opinion:     "拟办意见不写具体截止日期，附 deadline_ambiguous 复核标记。",
		Review:      "需人工判断是否补充明确截止日期。",
	})

	s.put(&ReasoningTraceRecord{
		ID:            "trace_global_route",
		EventSummary:  "全局性工作转所有科室",
		Event:         "WorkEvent / 来文事件 · 各科室梳理重点工作",
		Input:         "请各科室全面梳理本年度重点工作推进情况，形成汇总材料报办公室。",
		Marks:         []string{"各科室", "汇总材料报办公室"},
		CapabilityRef: "capability_oa_drafting",
		Confidence:    "0.86",
		Status:        "processed",
		Reads: []ReasoningRead{
			{AssetType: "object", AssetID: knowledgeObjectPrefix + "IncomingDocument", FieldPath: "IncomingDocument.document_type", Value: "全局性工作", ProvenanceRef: ""},
			{AssetType: "object", AssetID: knowledgeObjectPrefix + "Department", FieldPath: "Department.name", Value: "办公室", ProvenanceRef: ""},
			{AssetType: "logic", AssetID: knowledgeLogicPrefix + "rule_global_work_all_departments", FieldPath: "Task.task_type", Value: "全局性工作", ProvenanceRef: "PROV-rule_global_work_all_departments"},
		},
		LogicEvals: []LogicEval{
			{LogicID: "rule_global_work_all_departments", Name: "全局性工作转所有科室规则", Matched: true, Status: "matched", Reason: "原文明确要求各科室全面梳理，属于全局性工作。", Score: "P95 · hard · 90%"},
			{LogicID: "rule_keyword_match_department", Name: "业务关键词匹配科室规则", Matched: false, Status: "not_matched", Reason: "不是特定业务领域办理，不按单科室关键词路由。"},
		},
		Decision:    "全局性工作规则优先于单科室关键词匹配。投递：所有科室 / 办公室汇总。",
		Outputs:     []string{"拟请各科室按要求梳理报送，办公室统一汇总。"},
		ReviewFlags: []string{},
		Conflict:    "全局性工作规则(P95) 优先于 单科室关键词规则 → 全员路由胜出。",
		Routing:     "所有科室 / 办公室汇总",
		Opinion:     "拟请各科室按要求梳理报送，办公室统一汇总。",
		Review:      "",
	})
}
