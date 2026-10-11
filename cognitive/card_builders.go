package cognitive

// 卡片构造器 —— 拟办（drafting）部分。
// 通用卡（Error/Empty/NextStep）与 S4 卡（Lineage/Trace/Stats/Gap/Diagnosis）
// 已迁入 foundry/businessmap（card 产卡编排归属业务版图域）；本文件只保留
// 依赖 cognitive 本地 DraftingTask 聚合的拟办卡构造器，cognitive 经
// card_compat.go 的类型别名继续导出迁入符号，API 表面不变。

// newMeta 通用 meta：可折叠、恒不可删（PRD 红线 4）。
// 与 foundry/businessmap/card_builders.go、fde/factory/ai_workbench.go 中的副本同源，改动需同步。
func newMeta(source string, phase int) CardMeta {
	return CardMeta{Source: source, Collapsible: true, Deletable: false, Phase: phase}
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
