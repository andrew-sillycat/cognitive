package cognitive

import (
	"dintal.io/harvest/foundry/factingestion"
)

// KnowledgeEvolution（入图候选评审投影，基于 PipelineProductionRun）已迁入
// foundry/factingestion。本文件仅保留恒等别名与单行委托。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type KnowledgeEvolutionService = factingestion.KnowledgeEvolutionService

type IntoGraphCandidate = factingestion.IntoGraphCandidate

type IntoGraphPendingStats = factingestion.IntoGraphPendingStats

type IntoGraphCandidatesResponse = factingestion.IntoGraphCandidatesResponse

type IntoGraphDecideRequest = factingestion.IntoGraphDecideRequest

func NewKnowledgeEvolutionService(source factingestion.KnowledgeEvolutionReviewSource) *KnowledgeEvolutionService {
	return factingestion.NewKnowledgeEvolutionService(source)
}
