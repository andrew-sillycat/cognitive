package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 候选评审契约 DTO 已迁入 foundry/pipeline，此处保留恒等别名。评审编排
// （IngestService 方法 + 投影 helper）已迁入 foundry/factingestion。

type PipelineCandidateDecision = pipeline.PipelineCandidateDecision

type PipelineCandidateDecisionEvent = pipeline.PipelineCandidateDecisionEvent

type PipelineCandidateWriteReceipt = pipeline.PipelineCandidateWriteReceipt

type PipelineReviewSource = pipeline.PipelineReviewSource

type PipelineReviewCandidate = pipeline.PipelineReviewCandidate

type PipelineRunReview = pipeline.PipelineRunReview

type DecidePipelineCandidateRequest = pipeline.DecidePipelineCandidateRequest

type PipelineCandidateDecisionInput = pipeline.PipelineCandidateDecisionInput

type DecidePipelineCandidatesRequest = pipeline.DecidePipelineCandidatesRequest
