package pipeline

import "context"

// DocumentParseRequest 是文档解析器的稳定边界。解析器只返回带来源坐标的 Row，
// 不负责创建本体候选或写入事实。
type DocumentParseRequest struct {
	MediaType      string
	SourcePath     string
	DocumentDigest string
	Content        []byte
	Config         map[string]any
}

type DocumentParser interface {
	ParseDocument(ctx context.Context, request DocumentParseRequest) ([]Row, error)
}

type DocumentOCR interface {
	RecognizeDocument(ctx context.Context, blocks []Row, config map[string]any) ([]Row, error)
}

type DocumentExtractRequest struct {
	Target          OntologyTarget
	Config          map[string]any
	DocumentContext map[string]any
	Chunks          []Row
}

type DocumentExtractor interface {
	ExtractDocumentCandidates(ctx context.Context, request DocumentExtractRequest) ([]Row, error)
}

type DocumentChatClient interface {
	Chat(ctx context.Context, prompt string) (string, error)
}
