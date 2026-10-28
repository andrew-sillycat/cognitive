package factingestion

import (
	"time"

	"dintal.io/harvest/foundry/pipeline"
)

// 迁移期导出包装（Slice 3）。实现本体保持未导出，与 cognitive 迁出前一致；这里仅以
// 薄导出复用同一实现，供 cognitive 侧既有白盒测试断言内部行为。待白盒测试随迁本包、
// cognitive 兼容层删除后，这些导出可逐一回收。

func ProjectPipelineReviewCandidate(row pipeline.Row, version *pipeline.PipelineVersion, qualityIssue string) pipeline.PipelineReviewCandidate {
	return projectPipelineReviewCandidate(row, version, qualityIssue)
}

func NewPipelineWriteGrant(actor, versionDigest string, now time.Time) (*pipeline.WriteGrant, error) {
	return newPipelineWriteGrant(actor, versionDigest, now)
}

// EvolutionCandidateID 是入图评审候选的全局 ID 方案（runID~candidateID），导出供
// cognitive 兼容层既有测试断言复用同一实现。
func EvolutionCandidateID(runID, candidateID string) string {
	return evolutionCandidateID(runID, candidateID)
}
