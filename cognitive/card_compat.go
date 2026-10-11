package cognitive

import (
	"dintal.io/harvest/foundry/businessmap"
	platformcard "dintal.io/harvest/platform/card"
)

type Card = platformcard.Card
type CardType = platformcard.CardType
type CardStatus = platformcard.CardStatus
type CardAction = platformcard.CardAction
type CardActionKind = platformcard.CardActionKind
type CardTarget = platformcard.CardTarget
type CardMeta = platformcard.CardMeta

const (
	CardTypeError          = platformcard.CardTypeError
	CardTypeEmpty          = platformcard.CardTypeEmpty
	CardTypeNextStep       = platformcard.CardTypeNextStep
	CardTypeDataAccess     = platformcard.CardTypeDataAccess
	CardTypeScanResult     = platformcard.CardTypeScanResult
	CardTypeContext        = platformcard.CardTypeContext
	CardTypeDiagnosis      = platformcard.CardTypeDiagnosis
	CardTypeChangeProposal = platformcard.CardTypeChangeProposal
	CardTypeDryRun         = platformcard.CardTypeDryRun
	CardTypeReleaseCheck   = platformcard.CardTypeReleaseCheck
	CardTypeAnnotation     = platformcard.CardTypeAnnotation
	CardTypeMetric         = platformcard.CardTypeMetric
	CardTypeLineage        = platformcard.CardTypeLineage
	CardTypeGap            = platformcard.CardTypeGap
	CardTypeTrace          = platformcard.CardTypeTrace
	CardTypeStats          = platformcard.CardTypeStats
	CardTypeTaskSource     = platformcard.CardTypeTaskSource
	CardTypeTaskExtract    = platformcard.CardTypeTaskExtract
	CardTypeApprovalChain  = platformcard.CardTypeApprovalChain
	CardTypeApprovalStep   = platformcard.CardTypeApprovalStep

	CardStatusPending   = platformcard.CardStatusPending
	CardStatusDone      = platformcard.CardStatusDone
	CardStatusConfirmed = platformcard.CardStatusConfirmed
	CardStatusRejected  = platformcard.CardStatusRejected
	CardStatusError     = platformcard.CardStatusError
	CardStatusPhase2    = platformcard.CardStatusPhase2

	ActionPrimary = platformcard.ActionPrimary
	ActionDefault = platformcard.ActionDefault
	ActionWarn    = platformcard.ActionWarn
	ActionLink    = platformcard.ActionLink
)

// --- card 产卡编排（实现已迁入 foundry/businessmap，此处留恒等别名保持 API 表面不变）---

type CardService = businessmap.CardService
type ExploreCardsResponse = businessmap.ExploreCardsResponse

func NewCardService(businessMap *BusinessMapService, lineage *LineageViewService) *CardService {
	return businessmap.NewCardService(businessMap, lineage)
}

func NewErrorCard(id, summary string, retry *CardTarget) Card {
	return businessmap.NewErrorCard(id, summary, retry)
}

func NewEmptyCard(id, hint string) Card {
	return businessmap.NewEmptyCard(id, hint)
}

func NewNextStepCard(id, summary string, steps []CardAction) Card {
	return businessmap.NewNextStepCard(id, summary, steps)
}

func NewLineageCard(asset FactAsset) Card {
	return businessmap.NewLineageCard(asset)
}

func NewTraceCard(view ReasoningTraceView) Card {
	return businessmap.NewTraceCard(view)
}

func NewStatsCard(summary *BusinessMapSummary) Card {
	return businessmap.NewStatsCard(summary)
}

func NewGapCard(summary *BusinessMapSummary) Card {
	return businessmap.NewGapCard(summary)
}

func NewDiagnosisCard(summary *BusinessMapSummary) Card {
	return businessmap.NewDiagnosisCard(summary)
}
