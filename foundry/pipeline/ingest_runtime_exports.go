package pipeline

import (
	"context"
	"io"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// 迁移期导出包装（Slice 2）。下列实现本体保持未导出，与 cognitive 迁出前一致；
// 这里仅以薄导出复用同一实现，供两类调用方使用：
//  1. cognitive 兼容层在 Slice 3 之前的评审/样本编排（跨包引用候选投影与源读取）；
//  2. cognitive 侧既有的白盒测试（executePipelineGraphUpsert / chunk 等内部行为断言）。
// 待认知编排随 IngestService 迁入 factingestion、白盒测试随迁本包后，这些导出可逐一回收。

func ExecutePipelineGraphUpsert(ctx context.Context, store PipelineRowArtifactStore, snapshotProvider snapshot.Provider, gateway *foundrygateway.ObjectGateway, request RuntimeNodeRequest) (map[string][]ArtifactRef, error) {
	return executePipelineGraphUpsert(ctx, store, snapshotProvider, gateway, request)
}

func ValidatePipelineReferenceClosure(ctx context.Context, gateway *foundrygateway.ObjectGateway, snapshotProvider snapshot.Provider, request RuntimeNodeRequest, rows []Row) ([]Row, []Row, error) {
	return validatePipelineReferenceClosure(ctx, gateway, snapshotProvider, request, rows)
}

func PipelineValuePresent(value any) bool {
	return pipelineValuePresent(value)
}

func PipelineCandidateID(row Row, targetKind, targetRef string) string {
	return pipelineCandidateID(row, targetKind, targetRef)
}

func PipelineCandidateProperties(row Row) map[string]any {
	return pipelineCandidateProperties(row)
}

func PipelineCandidateSourceID(row Row) string {
	return pipelineCandidateSourceID(row)
}

func PipelineConfigFloatValue(value any) (float64, bool) {
	return pipelineConfigFloatValue(value)
}

func ReadCSVSample(reader io.Reader, sourcePath string, limit int) ([]Row, error) {
	return readCSVSample(reader, sourcePath, limit)
}

func ReadJSONLSample(reader io.Reader, sourcePath string, limit int) ([]Row, error) {
	return readJSONLSample(reader, sourcePath, limit)
}

func NormalizePipelineDocumentMediaType(configured, sourcePath string) string {
	return normalizePipelineDocumentMediaType(configured, sourcePath)
}

func ChunkPipelineDocument(blocks []Row, strategy string, maxTokens int) []Row {
	return chunkPipelineDocument(blocks, strategy, maxTokens)
}

func NormalizePipelineDocumentLayout(blocks []Row, strategy string) []Row {
	return normalizePipelineDocumentLayout(blocks, strategy)
}

func PipelineAnyInt(value any, fallback int) int {
	return pipelineAnyInt(value, fallback)
}

func ValidatePipelineCandidate(candidate Row, targetKind, targetRef string, model *schema.OntologyModel) (Row, []string) {
	return validatePipelineCandidate(candidate, targetKind, targetRef, model)
}

func PreparePipelineDocumentOCRBlocks(blocks []Row, config map[string]any) {
	preparePipelineDocumentOCRBlocks(blocks, config)
}

func CopyPipelineDocumentEvidence(target, chunk Row) {
	copyPipelineDocumentEvidence(target, chunk)
}
