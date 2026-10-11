package cognitive

import recall "dintal.io/harvest/aip/recall"

type RecallCandidate = recall.RecallCandidate
type RecallArbiter = recall.RecallArbiter
type LexicalCandidate = recall.LexicalCandidate
type HybridRecallService = recall.HybridRecallService
type RecallRequest = recall.RecallRequest

const (
	RecallResolvedLexical  = recall.RecallResolvedLexical
	RecallResolvedSemantic = recall.RecallResolvedSemantic
	RecallResolvedLLM      = recall.RecallResolvedLLM
)

var NewHybridRecallService = recall.NewHybridRecallService
