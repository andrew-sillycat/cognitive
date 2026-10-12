package cognitive

import (
	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/pipeline"
)

// 文档制品链运行时（内置解析/OCR/抽取适配器注册）已迁入 foundry/pipeline。本文件保留
// 文档契约别名（装配侧沿用旧名）+ 单行委托；IngestTaskStore 经
// factingestion.PipelineSourceTaskStore 适配为 pipeline 的窄 SourceTaskStore 边界。

type PipelineDocumentParseRequest = pipeline.DocumentParseRequest

type PipelineDocumentParser = pipeline.DocumentParser

type PipelineDocumentOCR = pipeline.DocumentOCR

type PipelineDocumentExtractRequest = pipeline.DocumentExtractRequest

type PipelineDocumentExtractor = pipeline.DocumentExtractor

type PipelineDocumentChatClient = pipeline.DocumentChatClient

func NewDocumentPipelineRuntimeAdapters(store PipelineArtifactStore, tasks IngestTaskStore, parser PipelineDocumentParser, ocr PipelineDocumentOCR, extractor PipelineDocumentExtractor, maxBytes int64) (pipeline.RuntimeAdapterRegistry, error) {
	return pipeline.NewDocumentPipelineRuntimeAdapters(store, factingestion.PipelineSourceTaskStore(tasks), parser, ocr, extractor, maxBytes)
}

func NewDocumentPipelineSampleExecutors(parser PipelineDocumentParser, ocr PipelineDocumentOCR, extractor PipelineDocumentExtractor) pipeline.SampleExecutorRegistry {
	return pipeline.NewDocumentPipelineSampleExecutors(parser, ocr, extractor)
}

func NewSchemaBoundChatDocumentExtractor(chat PipelineDocumentChatClient, snapshot SnapshotProvider) PipelineDocumentExtractor {
	return pipeline.NewSchemaBoundChatDocumentExtractor(chat, snapshot)
}
