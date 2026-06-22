package cognitive

// 卡片构造器 —— 把各场景数据投影成通用 Card 信封。
// 通用卡（Error/Empty/NextStep）任何场景可复用；S4 卡（Lineage/Trace…）挂已有溯源数据。

// newMeta 通用 meta：可折叠、恒不可删（PRD 红线 4）。
func newMeta(source string, phase int) CardMeta {
	return CardMeta{Source: source, Collapsible: true, Deletable: false, Phase: phase}
}

// --- 通用卡（PRD §四）---

// NewErrorCard API 失败/超时/权限不足时的错误卡。
func NewErrorCard(id, summary string, retry *CardTarget) Card {
	actions := []CardAction{}
	if retry != nil {
		actions = append(actions, CardAction{ID: "retry", Label: "重试", Kind: ActionPrimary, Target: retry})
	}
	actions = append(actions, CardAction{ID: "skip", Label: "跳过", Kind: ActionDefault})
	return Card{
		ID: id, Type: CardTypeError, Title: "出错了", Status: CardStatusError,
		Summary: summary, Actions: actions, Meta: newMeta("system", 1),
	}
}

// NewEmptyCard 查询无结果时的空卡。
func NewEmptyCard(id, hint string) Card {
	return Card{
		ID: id, Type: CardTypeEmpty, Title: "暂无结果", Status: CardStatusDone,
		Summary: hint,
		Actions: []CardAction{{ID: "retry", Label: "换个问法", Kind: ActionDefault}},
		Meta:    newMeta("system", 1),
	}
}

// NewNextStepCard 关键节点后的下一步推荐（2-3 个动作，PRD §四）。
func NewNextStepCard(id, summary string, steps []CardAction) Card {
	return Card{
		ID: id, Type: CardTypeNextStep, Title: "推荐下一步", Status: CardStatusPending,
		Summary: summary, Actions: steps, Meta: newMeta("ai", 1),
	}
}

// --- S4 探索诊断卡（挂已有溯源数据，纯只读）---

// NewLineageCard 知识溯源卡：payload 直接挂 T-010 fact-asset。
func NewLineageCard(asset FactAsset) Card {
	return Card{
		ID:      "lineage:" + asset.ID,
		Type:    CardTypeLineage,
		Title:   "知识溯源 · " + asset.Name,
		Status:  CardStatusDone,
		Summary: asset.Summary,
		Payload: map[string]any{"asset": asset},
		Actions: []CardAction{
			{ID: "open_business_map", Label: "跳转业务版图", Kind: ActionLink,
				Target: &CardTarget{Route: "/cognitive/business-map"}},
		},
		Meta: newMeta("认知世界 / 知识溯源", 1),
	}
}

// NewTraceCard 推理追踪卡：payload 直接挂 T-020 reasoning trace view。
func NewTraceCard(view ReasoningTraceView) Card {
	return Card{
		ID:      "trace:" + view.ID,
		Type:    CardTypeTrace,
		Title:   "推理追踪 · " + view.Name,
		Status:  CardStatusDone,
		Summary: view.Description,
		Payload: map[string]any{"trace": view},
		Actions: []CardAction{
			{ID: "view_detail", Label: "查看命中/未命中/冲突明细", Kind: ActionDefault},
		},
		Meta: newMeta("认知世界 / 推理中心", 1),
	}
}

// NewStatsCard 统计摘要卡：payload 挂业务版图 summary 的统计卡 + 分域。
func NewStatsCard(summary *BusinessMapSummary) Card {
	return Card{
		ID:      "stats:business-map",
		Type:    CardTypeStats,
		Title:   "业务版图统计摘要",
		Status:  CardStatusDone,
		Summary: "对象 / 关系 / 逻辑 / 动作的规模与覆盖度概览。",
		Payload: map[string]any{
			"cards":   summary.Cards,
			"domains": summary.Domains,
		},
		Actions: []CardAction{
			{ID: "open_business_map", Label: "查看明细", Kind: ActionLink,
				Target: &CardTarget{Route: "/cognitive/business-map"}},
		},
		Meta: newMeta("认知世界 / 业务版图", 1),
	}
}

// NewGapCard 缺口报告卡：payload 挂业务版图 summary 的 attention（缺口/警告项）。
// 缺口说明用业务含义（attention.label），不只显示技术字段名（PRD S4 A3）。
func NewGapCard(summary *BusinessMapSummary) Card {
	status := CardStatusDone
	if len(summary.Attention) > 0 {
		status = CardStatusPending // 有缺口待处理
	}
	return Card{
		ID:      "gap:business-map",
		Type:    CardTypeGap,
		Title:   "缺口报告",
		Status:  status,
		Summary: gapSummaryText(summary),
		Payload: map[string]any{
			"attention": summary.Attention,
			"cards":     summary.Cards, // 含 gap_label / severity
		},
		Actions: []CardAction{
			{ID: "open_workbench", Label: "切到本体建模修复", Kind: ActionLink,
				Target: &CardTarget{Route: "/cognitive/ai-workbench"}},
			{ID: "mark_ignored", Label: "标记忽略", Kind: ActionDefault},
		},
		Meta: newMeta("认知世界 / 业务版图", 1),
	}
}

// NewDiagnosisCard 诊断结果卡（S1）：从业务版图缺口派生，附「生成 Proposal」入口（PRD S1 A2）。
func NewDiagnosisCard(summary *BusinessMapSummary) Card {
	return Card{
		ID:      "diagnosis:business-map",
		Type:    CardTypeDiagnosis,
		Title:   "本体缺口诊断",
		Status:  CardStatusDone,
		Summary: gapSummaryText(summary),
		Payload: map[string]any{
			"attention": summary.Attention,
			"cards":     summary.Cards,
		},
		Actions: []CardAction{
			{ID: "generate_proposal", Label: "生成 Proposal", Kind: ActionPrimary},
			{ID: "view_detail", Label: "查看详情", Kind: ActionDefault},
		},
		Meta: newMeta("认知世界 / 业务版图", 1),
	}
}

// gapSummaryText 把 attention 列表汇成一句人话摘要；无缺口时给正向结论。
func gapSummaryText(summary *BusinessMapSummary) string {
	if summary == nil || len(summary.Attention) == 0 {
		return "未发现需要关注的缺口。"
	}
	n := len(summary.Attention)
	first := summary.Attention[0].Label
	if n == 1 {
		return "发现 1 项需关注：" + first
	}
	return "发现 " + itoa(n) + " 项需关注，首要：" + first
}

// --- 拟办状态迁移卡（§16，投影真实 Task）---

// DraftingTaskCards 把一个 Task 投影成四种卡：来源 / 提炼 / 审批链路 / 审批步骤。
// 按 Task 当前状态决定出哪些卡（pending 无链路则不出链路/步骤卡）。
func DraftingTaskCards(task *DraftingTask) []Card {
	cards := []Card{NewTaskSourceCard(task), NewTaskExtractCard(task)}
	if len(task.Chain) > 0 {
		cards = append(cards, NewApprovalChainCard(task))
		if cur := task.CurrentApprover(); cur != nil {
			cards = append(cards, NewApprovalStepCard(task, cur))
		}
	}
	return cards
}

// NewTaskSourceCard 来源卡：来文元信息（M2：纯 txt，展示正文 + 接收时间）。
func NewTaskSourceCard(task *DraftingTask) Card {
	return Card{
		ID:      "task_source:" + task.TaskID,
		Type:    CardTypeTaskSource,
		Title:   "来文来源",
		Status:  CardStatusDone,
		Summary: task.Title,
		Payload: map[string]any{
			"text":        task.Source.Text,
			"received_at": task.Source.ReceivedAt,
		},
		Meta: newMeta("拟办 / 来文接入", 1),
	}
}

// NewTaskExtractCard 提炼卡：AI 摘要/要点/识别单位（M2：不调 LLM，extract 多为空，诚实展示）。
func NewTaskExtractCard(task *DraftingTask) Card {
	status := CardStatusDone
	summary := task.Extract.Summary
	if summary == "" {
		status = CardStatusPending
		summary = "尚未提炼（AI 提炼归外部 runtime，未接入）"
	}
	return Card{
		ID:      "task_extract:" + task.TaskID,
		Type:    CardTypeTaskExtract,
		Title:   "来文提炼",
		Status:  status,
		Summary: summary,
		Payload: map[string]any{
			"summary":         task.Extract.Summary,
			"points":          task.Extract.Points,
			"recognized_unit": task.Extract.RecognizedUnit,
		},
		Actions: []CardAction{
			{ID: "re_extract", Label: "重新提炼", Kind: ActionDefault},
		},
		Meta: newMeta("拟办 / AI 提炼", 1),
	}
}

// NewApprovalChainCard 审批链路卡：整条链路 + cursor，附"查看路由依据"（钻 RuleTrace）。
func NewApprovalChainCard(task *DraftingTask) Card {
	return Card{
		ID:      "approval_chain:" + task.TaskID,
		Type:    CardTypeApprovalChain,
		Title:   "审批链路",
		Status:  CardStatus(task.Status),
		Summary: chainSummary(task),
		Payload: map[string]any{
			"routing_chain": task.Chain,
			"cursor":        task.Cursor,
		},
		Actions: []CardAction{
			{ID: "view_routing_basis", Label: "查看路由依据", Kind: ActionLink,
				Target: &CardTarget{Method: "GET", API: "/api/cognitive/drafting/tasks/" + task.TaskID + "/trace"}},
		},
		Meta: newMeta("拟办 / 路由规划", 1),
	}
}

// NewApprovalStepCard 审批步骤卡：当前待批人 + 通过/退回入口（唯一状态迁移写入口）。
func NewApprovalStepCard(task *DraftingTask, cur *ApprovalPerson) Card {
	base := "/api/cognitive/drafting/tasks/" + task.TaskID
	return Card{
		ID:      "approval_step:" + task.TaskID + ":" + cur.PersonID,
		Type:    CardTypeApprovalStep,
		Title:   "待办：" + cur.Name + " 审批",
		Status:  CardStatusPending,
		Summary: "当前由 " + cur.Name + " 处理，可通过或退回（退回须填原因，整体打回重办）。",
		Payload: map[string]any{
			"current_person": cur,
			"dept_index":     task.Cursor.DeptIndex,
			"approver_index": task.Cursor.ApproverIndex,
		},
		Actions: []CardAction{
			{ID: "approve", Label: "通过", Kind: ActionPrimary,
				Target: &CardTarget{Method: "POST", API: base + "/approve"}},
			{ID: "return", Label: "退回（打回重办）", Kind: ActionWarn,
				Target: &CardTarget{Method: "POST", API: base + "/return"}},
		},
		Meta: newMeta("拟办 / 审批", 1),
	}
}

// chainSummary 一句话概括链路：N 个部门、当前在第几环。
func chainSummary(task *DraftingTask) string {
	if len(task.Chain) == 0 {
		return "尚未生成审批链路"
	}
	if task.Status == "completed" {
		return "审批链路已全部通过"
	}
	cur := task.CurrentApprover()
	if cur == nil {
		return itoa(len(task.Chain)) + " 个部门"
	}
	return itoa(len(task.Chain)) + " 个部门，当前待 " + cur.Name + " 审批"
}
