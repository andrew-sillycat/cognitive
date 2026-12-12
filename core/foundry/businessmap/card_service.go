package businessmap

import (
	"context"

	"dintal.io/harvest/foundry/lineage"
	platformcard "dintal.io/harvest/platform/card"
)

// CardService 把已有服务的数据投影成通用 Card 流，按场景组装。
// 它不持有新数据源，只编排已有 service（BusinessMap / LineageView），是卡片底座的「产卡编排层」。
//
// 当前覆盖 S4 探索诊断（只读，零写）：缺口诊断 + 知识溯源 + 推理追踪 + 统计摘要。
// S1/S3/S2 的产卡待对应场景推进时在此追加方法。
type CardService struct {
	businessMap *BusinessMapService
	lineage     *lineage.LineageViewService
}

func NewCardService(businessMap *BusinessMapService, lineage *lineage.LineageViewService) *CardService {
	return &CardService{businessMap: businessMap, lineage: lineage}
}

// ExploreCardsResponse S4 探索诊断卡片流。
type ExploreCardsResponse struct {
	Cards []platformcard.Card `json:"cards"`
}

// ExploreCards 组装 S4 探索诊断场景的卡片流（只读）。
// 顺序：诊断/缺口（先暴露问题）→ 统计摘要 → 知识溯源样本 → 推理追踪样本。
// 任一数据源失败不致命：跳过该卡，其余照常返回（探索诊断不应因局部失败整屏空白）。
func (s *CardService) ExploreCards(ctx context.Context) (*ExploreCardsResponse, error) {
	resp := &ExploreCardsResponse{Cards: []platformcard.Card{}}

	// 业务版图 summary 同时喂诊断 / 缺口 / 统计三张卡。
	if s.businessMap != nil {
		if summary, err := s.businessMap.GetSummary(ctx); err == nil && summary != nil {
			resp.Cards = append(resp.Cards, NewDiagnosisCard(summary))
			if len(summary.Attention) > 0 {
				resp.Cards = append(resp.Cards, NewGapCard(summary))
			}
			resp.Cards = append(resp.Cards, NewStatsCard(summary))
		}
	}

	// 知识溯源样本（取前若干 fact-asset 各成一卡，供 S4 钻取）。
	if s.lineage != nil {
		if assets, err := s.lineage.FactAssets(ctx, lineage.ListKnowledgeAssetsParams{}); err == nil {
			for i, a := range assets {
				if i >= maxSampleCards {
					break
				}
				resp.Cards = append(resp.Cards, NewLineageCard(a))
			}
		}
		// 推理追踪样本。
		if traces, err := s.lineage.ReasoningTraces(ctx); err == nil {
			for i, tr := range traces {
				if i >= maxSampleCards {
					break
				}
				resp.Cards = append(resp.Cards, NewTraceCard(tr))
			}
		}
	}

	// 整屏无任何卡 → 空卡（诚实，不白屏）。
	if len(resp.Cards) == 0 {
		resp.Cards = append(resp.Cards, NewEmptyCard("empty:explore", "当前本体暂无可探索的资产或追踪记录。"))
	}
	return resp, nil
}

// maxSampleCards 探索流里每类样本卡的上限（避免一屏几百张；真正浏览走对应明细页）。
const maxSampleCards = 5
