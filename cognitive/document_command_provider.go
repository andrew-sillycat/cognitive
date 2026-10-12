package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 外部进程文档解析/OCR/抽取 Provider（实现 foundry/pipeline 的 Document 契约）已迁入
// foundry/pipeline。本文件保留类型别名 + 单行委托。确认仓内外无消费者后随 cognitive 兼容层整体删除。

type CommandDocumentParser = pipeline.CommandDocumentParser

type CommandDocumentOCR = pipeline.CommandDocumentOCR

type CommandDocumentExtractor = pipeline.CommandDocumentExtractor

func NewCommandDocumentParser(command, workDir string) (*CommandDocumentParser, error) {
	return pipeline.NewCommandDocumentParser(command, workDir)
}

func NewCommandDocumentOCR(command, workDir string) (*CommandDocumentOCR, error) {
	return pipeline.NewCommandDocumentOCR(command, workDir)
}

func NewCommandDocumentExtractor(command, workDir string, snapshot SnapshotProvider) (*CommandDocumentExtractor, error) {
	return pipeline.NewCommandDocumentExtractor(command, workDir, snapshot)
}
