package cognitive

import platformcard "dintal.io/harvest/platform/card"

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
