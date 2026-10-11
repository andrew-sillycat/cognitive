package businessmap

import (
	"strconv"

	"dintal.io/harvest/foundry/lineage"
	platformcard "dintal.io/harvest/platform/card"
)

// 卡片构造器 —— 把各场景数据投影成通用 Card 信封。
// 通用卡（Error/Empty/NextStep）任何场景可复用；S4 卡（Lineage/Trace…）挂已有溯源数据。
// 拟办（drafting）卡构造器依赖 cognitive 本地的 DraftingTask 聚合，暂留 cognitive 兼容层。

// newMeta 通用 meta：可折叠、恒不可删（PRD 红线 4）。
// 与 cognitive/card_builders.go、fde/factory/ai_workbench.go 中的副本同源，改动需同步。
func newMeta(source string, phase int) platformcard.CardMeta {
	return platformcard.CardMeta{Source: source, Collapsible: true, Deletable: false, Phase: phase}
}

// --- 通用卡（PRD §四）---

// NewErrorCard API 失败/超时/权限不足时的错误卡。
func NewErrorCard(id, summary string, retry *platformcard.CardTarget) platformcard.Card {
	actions := []platformcard.CardAction{}
	if retry != nil {
		actions = append(actions, platformcard.CardAction{ID: "retry", Label: "重试", Kind: platformcard.ActionPrimary, Target: retry})
	}
	actions = append(actions, platformcard.CardAction{ID: "skip", Label: "跳过", Kind: platformcard.ActionDefault})
	return platformcard.Card{
		ID: id, Type: platformcard.CardTypeError, Title: "出错了", Status: platformcard.CardStatusError,
		Summary: summary, Actions: actions, Meta: newMeta("system", 1),
	}
}

// NewEmptyCard 查询无结果时的空卡。
func NewEmptyCard(id, hint string) platformcard.Card {
	return platformcard.Card{
		ID: id, Type: platformcard.CardTypeEmpty, Title: "暂无结果", Status: platformcard.CardStatusDone,
		Summary: hint,
		Actions: []platformcard.CardAction{{ID: "retry", Label: "换个问法", Kind: platformcard.ActionDefault}},
		Meta:    newMeta("system", 1),
	}
}

// NewNextStepCard 关键节点后的下一步推荐（2-3 个动作，PRD §四）。
func NewNextStepCard(id, summary string, steps []platformcard.CardAction) platformcard.Card {
	return platformcard.Card{
		ID: id, Type: platformcard.CardTypeNextStep, Title: "推荐下一步", Status: platformcard.CardStatusPending,
		Summary: summary, Actions: steps, Meta: newMeta("ai", 1),
	}
}

// --- S4 探索诊断卡（挂已有溯源数据，纯只读）---

// NewLineageCard 知识溯源卡：payload 直接挂 T-010 fact-asset。
func NewLineageCard(asset lineage.FactAsset) platformcard.Card {
	return platformcard.Card{
		ID:      "lineage:" + asset.ID,
		Type:    platformcard.CardTypeLineage,
		Title:   "知识溯源 · " + asset.Name,
		Status:  platformcard.CardStatusDone,
		Summary: asset.Summary,
		Payload: map[string]any{"asset": asset},
		Actions: []platformcard.CardAction{
			{ID: "open_business_map", Label: "跳转业务版图", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/business-map"}},
		},
		Meta: newMeta("认知世界 / 知识溯源", 1),
	}
}

// NewTraceCard 推理追踪卡：payload 直接挂 T-020 reasoning trace view。
func NewTraceCard(view lineage.ReasoningTraceView) platformcard.Card {
	return platformcard.Card{
		ID:      "trace:" + view.ID,
		Type:    platformcard.CardTypeTrace,
		Title:   "推理追踪 · " + view.Name,
		Status:  platformcard.CardStatusDone,
		Summary: view.Description,
		Payload: map[string]any{"trace": view},
		Actions: []platformcard.CardAction{
			{ID: "view_detail", Label: "查看命中/未命中/冲突明细", Kind: platformcard.ActionDefault},
		},
		Meta: newMeta("认知世界 / 推理中心", 1),
	}
}

// NewStatsCard 统计摘要卡：payload 挂业务版图 summary 的统计卡 + 分域。
func NewStatsCard(summary *BusinessMapSummary) platformcard.Card {
	return platformcard.Card{
		ID:      "stats:business-map",
		Type:    platformcard.CardTypeStats,
		Title:   "业务版图统计摘要",
		Status:  platformcard.CardStatusDone,
		Summary: "对象 / 关系 / 逻辑 / 动作的规模与覆盖度概览。",
		Payload: map[string]any{
			"cards":   summary.Cards,
			"domains": summary.Domains,
		},
		Actions: []platformcard.CardAction{
			{ID: "open_business_map", Label: "查看明细", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/business-map"}},
		},
		Meta: newMeta("认知世界 / 业务版图", 1),
	}
}

// NewGapCard 缺口报告卡：payload 挂业务版图 summary 的 attention（缺口/警告项）。
// 缺口说明用业务含义（attention.label），不只显示技术字段名（PRD S4 A3）。
func NewGapCard(summary *BusinessMapSummary) platformcard.Card {
	status := platformcard.CardStatusDone
	if len(summary.Attention) > 0 {
		status = platformcard.CardStatusPending // 有缺口待处理
	}
	return platformcard.Card{
		ID:      "gap:business-map",
		Type:    platformcard.CardTypeGap,
		Title:   "缺口报告",
		Status:  status,
		Summary: gapSummaryText(summary),
		Payload: map[string]any{
			"attention": summary.Attention,
			"cards":     summary.Cards, // 含 gap_label / severity
		},
		Actions: []platformcard.CardAction{
			{ID: "open_workbench", Label: "切到本体建模修复", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/ai-workbench"}},
			{ID: "mark_ignored", Label: "标记忽略", Kind: platformcard.ActionDefault},
		},
		Meta: newMeta("认知世界 / 业务版图", 1),
	}
}

// NewDiagnosisCard 诊断结果卡（S1）：从业务版图缺口派生，附「生成 Proposal」入口（PRD S1 A2）。
func NewDiagnosisCard(summary *BusinessMapSummary) platformcard.Card {
	return platformcard.Card{
		ID:      "diagnosis:business-map",
		Type:    platformcard.CardTypeDiagnosis,
		Title:   "本体缺口诊断",
		Status:  platformcard.CardStatusDone,
		Summary: gapSummaryText(summary),
		Payload: map[string]any{
			"attention": summary.Attention,
			"cards":     summary.Cards,
		},
		Actions: []platformcard.CardAction{
			{ID: "generate_proposal", Label: "生成 Proposal", Kind: platformcard.ActionPrimary},
			{ID: "view_detail", Label: "查看详情", Kind: platformcard.ActionDefault},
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
	return "发现 " + strconv.Itoa(n) + " 项需关注，首要：" + first
}
