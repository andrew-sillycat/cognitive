package cognitive

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"dintal.io/harvest/pipeline"
	"dintal.io/ontology/schema"
)

const (
	defaultPipelineDocumentByteLimit = 64 * 1024 * 1024
	documentExtractionBatchSize      = 12
	maxPipelineDocumentBlocks        = 200000
	maxPipelineDOCXXMLBytes          = 64 * 1024 * 1024
)

type PipelineDocumentParseRequest struct {
	MediaType      string
	SourcePath     string
	DocumentDigest string
	Content        []byte
	Config         map[string]any
}

type PipelineDocumentParser interface {
	ParseDocument(ctx context.Context, request PipelineDocumentParseRequest) ([]pipeline.Row, error)
}

type PipelineDocumentOCR interface {
	RecognizeDocument(ctx context.Context, blocks []pipeline.Row, config map[string]any) ([]pipeline.Row, error)
}

type PipelineDocumentExtractRequest struct {
	Target          pipeline.OntologyTarget
	Config          map[string]any
	DocumentContext map[string]any
	Chunks          []pipeline.Row
}

type PipelineDocumentExtractor interface {
	ExtractDocumentCandidates(ctx context.Context, request PipelineDocumentExtractRequest) ([]pipeline.Row, error)
}

type PipelineDocumentChatClient interface {
	Chat(ctx context.Context, prompt string) (string, error)
}

// NewDocumentPipelineRuntimeAdapters 注册文档制品链。内置解析只覆盖文本/Markdown/
// DOCX；PDF/PPTX 必须注入 parser，扫描页必须注入 OCR，知识抽取必须注入 extractor。
func NewDocumentPipelineRuntimeAdapters(store PipelineArtifactStore, tasks IngestTaskStore, parser PipelineDocumentParser, ocr PipelineDocumentOCR, extractor PipelineDocumentExtractor, maxBytes int64) (pipeline.RuntimeAdapterRegistry, error) {
	if store == nil || tasks == nil {
		return nil, fmt.Errorf("document pipeline runtime requires artifact and task stores")
	}
	if maxBytes <= 0 {
		maxBytes = defaultPipelineDocumentByteLimit
	}
	adapters := map[string]pipeline.RuntimeAdapter{
		"runtime://pipeline/source-document@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentSource(ctx, store, tasks, request, maxBytes)
		}),
		"runtime://pipeline/document-parse@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentParse(ctx, store, parser, request)
		}),
		"runtime://pipeline/layout-ocr@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentOCR(ctx, store, ocr, request)
		}),
		"runtime://pipeline/document-layout@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentLayout(ctx, store, request)
		}),
		"runtime://pipeline/document-chunk@1": pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentChunk(ctx, store, request)
		}),
	}
	if extractor != nil {
		adapters["runtime://pipeline/document-extract@1"] = pipeline.RuntimeAdapterFunc(func(ctx context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			return executePipelineDocumentExtract(ctx, store, extractor, request)
		})
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters), nil
}

// NewDocumentPipelineSampleExecutors 使用同一组解析、OCR、分块和抽取实现执行有限样本，
// 但只在内存中传递有上限的 rows，sink 仍由 pipeline 核心返回 sample-only receipt。
func NewDocumentPipelineSampleExecutors(parser PipelineDocumentParser, ocr PipelineDocumentOCR, extractor PipelineDocumentExtractor) pipeline.SampleExecutorRegistry {
	executors := map[string]pipeline.SampleExecutor{
		"runtime://pipeline/document-parse@1": pipeline.SampleExecutorFunc(func(ctx context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, _ pipeline.OntologyTarget, inputs map[string][][]pipeline.Row, limit int) (map[string][]pipeline.Row, error) {
			rows := flattenPipelineRows(inputs["document"])
			if len(rows) != 1 {
				return nil, fmt.Errorf("document sample source requires one document, got %d", len(rows))
			}
			content, err := base64.StdEncoding.DecodeString(strings.TrimSpace(fmt.Sprint(rows[0]["_document_content_base64"])))
			if err != nil {
				return nil, fmt.Errorf("decode document sample: %w", err)
			}
			request := PipelineDocumentParseRequest{
				MediaType: strings.TrimSpace(fmt.Sprint(rows[0]["_media_type"])), SourcePath: strings.TrimSpace(fmt.Sprint(rows[0]["_source_path"])),
				DocumentDigest: fmt.Sprintf("sha256:%x", sha256.Sum256(content)), Content: content, Config: node.Config,
			}
			var blocks []pipeline.Row
			switch request.MediaType {
			case "text", "txt", "md", "markdown":
				blocks, err = parsePipelineTextDocument(request)
			case "docx":
				blocks, err = parsePipelineDOCXDocument(request)
			default:
				if parser == nil {
					return nil, fmt.Errorf("document parser for %q is not configured", request.MediaType)
				}
				blocks, err = parser.ParseDocument(ctx, request)
			}
			if err != nil {
				return nil, err
			}
			if err := validatePipelineDocumentBlocks(blocks, request.SourcePath, request.DocumentDigest); err != nil {
				return nil, err
			}
			return map[string][]pipeline.Row{"artifact": blocks}, nil
		}),
		"runtime://pipeline/layout-ocr@1": pipeline.SampleExecutorFunc(func(ctx context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, _ pipeline.OntologyTarget, inputs map[string][][]pipeline.Row, limit int) (map[string][]pipeline.Row, error) {
			blocks := flattenPipelineRows(inputs["artifact"])
			preparePipelineDocumentOCRBlocks(blocks, node.Config)
			required := false
			for _, block := range blocks {
				if value, ok := block["_ocr_required"].(bool); ok && value {
					required = true
				}
			}
			if required {
				if ocr == nil {
					return nil, fmt.Errorf("document sample requires OCR but no provider is configured")
				}
				var err error
				blocks, err = ocr.RecognizeDocument(ctx, blocks, node.Config)
				if err != nil {
					return nil, err
				}
			} else {
				for _, block := range blocks {
					block["_ocr_status"] = "not_required"
					delete(block, "_ocr_image_base64")
				}
			}
			return map[string][]pipeline.Row{"artifact": blocks}, nil
		}),
		"runtime://pipeline/document-layout@1": pipeline.SampleExecutorFunc(func(_ context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, _ pipeline.OntologyTarget, inputs map[string][][]pipeline.Row, limit int) (map[string][]pipeline.Row, error) {
			return map[string][]pipeline.Row{"artifact": normalizePipelineDocumentLayout(flattenPipelineRows(inputs["artifact"]), strings.TrimSpace(fmt.Sprint(node.Config["strategy"])))}, nil
		}),
		"runtime://pipeline/document-chunk@1": pipeline.SampleExecutorFunc(func(_ context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, _ pipeline.OntologyTarget, inputs map[string][][]pipeline.Row, limit int) (map[string][]pipeline.Row, error) {
			chunks := chunkPipelineDocument(flattenPipelineRows(inputs["artifact"]), strings.TrimSpace(fmt.Sprint(node.Config["strategy"])), pipelineConfigInt(node.Config, "max_tokens", 800))
			if len(chunks) > limit {
				chunks = chunks[:limit]
			}
			return map[string][]pipeline.Row{"chunks": chunks}, nil
		}),
	}
	if extractor != nil {
		executors["runtime://pipeline/document-extract@1"] = pipeline.SampleExecutorFunc(func(ctx context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, target pipeline.OntologyTarget, inputs map[string][][]pipeline.Row, limit int) (map[string][]pipeline.Row, error) {
			chunks := flattenPipelineRows(inputs["chunks"])
			documentContext := derivePipelineDocumentContext(chunks)
			documentContext["tenant_id"] = "sample-preview"
			candidates, err := extractor.ExtractDocumentCandidates(ctx, PipelineDocumentExtractRequest{Target: target, Config: node.Config, DocumentContext: documentContext, Chunks: chunks})
			if len(candidates) > limit {
				candidates = candidates[:limit]
			}
			return map[string][]pipeline.Row{"candidates": candidates}, err
		})
	}
	return pipeline.NewStaticSampleExecutorRegistry(executors)
}

func executePipelineDocumentSource(ctx context.Context, store PipelineArtifactStore, tasks IngestTaskStore, request pipeline.RuntimeNodeRequest, maxBytes int64) (map[string][]pipeline.ArtifactRef, error) {
	task, err := tasks.Get(ctx, request.TaskID)
	if err != nil {
		return nil, fmt.Errorf("load document source task: %w", err)
	}
	if task == nil || strings.TrimSpace(task.SourcePath) == "" {
		return nil, fmt.Errorf("document source task %q has no source file", request.TaskID)
	}
	if task.TenantID != request.TenantID {
		return nil, fmt.Errorf("document source task tenant does not match production run")
	}
	expectedRef := "resource://ingest-file/" + request.TaskID
	if strings.TrimSpace(fmt.Sprint(request.Node.Config["resource_ref"])) != expectedRef {
		return nil, fmt.Errorf("document source is not bound to task resource %q", expectedRef)
	}
	file, err := os.Open(task.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("open document source: %w", err)
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read document source: %w", err)
	}
	if int64(len(content)) > maxBytes {
		return nil, fmt.Errorf("document exceeds embedded byte limit %d; use an object-store streaming adapter", maxBytes)
	}
	mediaType := normalizePipelineDocumentMediaType(strings.TrimSpace(fmt.Sprint(request.Node.Config["media_type"])), task.SourcePath)
	artifact, err := store.PutBlob(ctx, request.RunID, request.Node.ID, "document", "document_blob", content)
	if err != nil {
		return nil, err
	}
	artifact.Metadata = runtimeArtifactMetadata(request, "document")
	artifact.Metadata["source_path"] = task.SourcePath
	artifact.Metadata["file_name"] = filepath.Base(task.SourcePath)
	artifact.Metadata["media_type"] = mediaType
	return map[string][]pipeline.ArtifactRef{"document": {artifact}}, nil
}

func executePipelineDocumentParse(ctx context.Context, store PipelineArtifactStore, parser PipelineDocumentParser, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	artifact, err := singlePipelineArtifact(request.Inputs, "document")
	if err != nil {
		return nil, err
	}
	content, err := store.GetBlob(ctx, artifact)
	if err != nil {
		return nil, err
	}
	mediaType := normalizePipelineDocumentMediaType(strings.TrimSpace(fmt.Sprint(artifact.Metadata["media_type"])), strings.TrimSpace(fmt.Sprint(artifact.Metadata["source_path"])))
	sourcePath := strings.TrimSpace(fmt.Sprint(artifact.Metadata["source_path"]))
	parseRequest := PipelineDocumentParseRequest{MediaType: mediaType, SourcePath: sourcePath, DocumentDigest: artifact.Digest, Content: content, Config: request.Node.Config}
	var blocks []pipeline.Row
	switch mediaType {
	case "text", "txt", "md", "markdown":
		blocks, err = parsePipelineTextDocument(parseRequest)
	case "docx":
		blocks, err = parsePipelineDOCXDocument(parseRequest)
	default:
		if parser == nil {
			return nil, fmt.Errorf("document parser for %q is not configured; install a PDF/PPTX parser adapter", mediaType)
		}
		blocks, err = parser.ParseDocument(ctx, parseRequest)
	}
	if err != nil {
		return nil, err
	}
	if err := validatePipelineDocumentBlocks(blocks, sourcePath, artifact.Digest); err != nil {
		return nil, err
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"artifact": blocks})
}

func executePipelineDocumentOCR(ctx context.Context, store PipelineArtifactStore, provider PipelineDocumentOCR, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	blocks := flattenPipelineRows(inputs["artifact"])
	preparePipelineDocumentOCRBlocks(blocks, request.Node.Config)
	required := false
	for _, block := range blocks {
		if value, ok := block["_ocr_required"].(bool); ok && value {
			required = true
			break
		}
	}
	if required {
		if provider == nil {
			return nil, fmt.Errorf("document contains pages requiring OCR but no OCR provider is configured")
		}
		blocks, err = provider.RecognizeDocument(ctx, blocks, request.Node.Config)
		if err != nil {
			return nil, err
		}
	} else {
		for _, block := range blocks {
			block["_ocr_status"] = "not_required"
			delete(block, "_ocr_image_base64")
		}
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"artifact": blocks})
}

func preparePipelineDocumentOCRBlocks(blocks []pipeline.Row, config map[string]any) {
	onlyIfNeeded := true
	if value, ok := config["only_if_needed"].(bool); ok {
		onlyIfNeeded = value
	}
	if onlyIfNeeded {
		return
	}
	for _, block := range blocks {
		if strings.TrimSpace(fmt.Sprint(block["_ocr_image_base64"])) == "" || fmt.Sprint(block["_ocr_image_base64"]) == "<nil>" {
			continue
		}
		block["_ocr_required"] = true
		block["_ocr_reason"] = "forced_verification"
		block["_ocr_status"] = "required"
	}
}

func executePipelineDocumentLayout(ctx context.Context, store PipelineArtifactStore, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	blocks := normalizePipelineDocumentLayout(flattenPipelineRows(inputs["artifact"]), strings.TrimSpace(fmt.Sprint(request.Node.Config["strategy"])))
	if len(blocks) == 0 {
		return nil, fmt.Errorf("document layout produced no readable blocks")
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"artifact": blocks})
}

func executePipelineDocumentChunk(ctx context.Context, store PipelineArtifactStore, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	maxTokens := pipelineConfigInt(request.Node.Config, "max_tokens", 800)
	if maxTokens < 64 || maxTokens > 8192 {
		return nil, fmt.Errorf("document chunk max_tokens must be between 64 and 8192")
	}
	chunks := chunkPipelineDocument(flattenPipelineRows(inputs["artifact"]), strings.TrimSpace(fmt.Sprint(request.Node.Config["strategy"])), maxTokens)
	if len(chunks) == 0 {
		return nil, fmt.Errorf("document chunking produced no semantic units")
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"chunks": chunks})
}

func executePipelineDocumentExtract(ctx context.Context, store PipelineArtifactStore, extractor PipelineDocumentExtractor, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
	if extractor == nil {
		return nil, fmt.Errorf("schema-bound document knowledge extractor is not configured")
	}
	expectedSchemaRef := request.Target.Kind + "://" + request.Target.Ref
	if configured := strings.TrimSpace(fmt.Sprint(request.Node.Config["target_schema_ref"])); configured != expectedSchemaRef {
		return nil, fmt.Errorf("document extractor target_schema_ref %q does not match pipeline target %q", configured, expectedSchemaRef)
	}
	inputs, err := loadPipelineRowInputs(ctx, store, request.Inputs)
	if err != nil {
		return nil, err
	}
	chunks := flattenPipelineRows(inputs["chunks"])
	documentContext := derivePipelineDocumentContext(chunks)
	documentContext["tenant_id"] = request.TenantID
	candidates := make([]pipeline.Row, 0)
	for offset := 0; offset < len(chunks); offset += documentExtractionBatchSize {
		end := offset + documentExtractionBatchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		batch, err := extractor.ExtractDocumentCandidates(ctx, PipelineDocumentExtractRequest{Target: request.Target, Config: request.Node.Config, DocumentContext: documentContext, Chunks: chunks[offset:end]})
		if err != nil {
			return nil, fmt.Errorf("extract document chunk batch %d: %w", offset/documentExtractionBatchSize+1, err)
		}
		candidates = append(candidates, batch...)
	}
	return storePipelineRowOutputs(ctx, store, request, map[string][]pipeline.Row{"candidates": candidates})
}

type schemaBoundChatDocumentExtractor struct {
	chat     PipelineDocumentChatClient
	snapshot SnapshotProvider
}

func NewSchemaBoundChatDocumentExtractor(chat PipelineDocumentChatClient, snapshot SnapshotProvider) PipelineDocumentExtractor {
	if chat == nil || snapshot == nil {
		return nil
	}
	return &schemaBoundChatDocumentExtractor{chat: chat, snapshot: snapshot}
}

type chatDocumentCandidate struct {
	ChunkID      string         `json:"chunk_id"`
	Confidence   float64        `json:"confidence"`
	Properties   map[string]any `json:"properties"`
	FromEntityID string         `json:"from_entity_id"`
	ToEntityID   string         `json:"to_entity_id"`
}

type chatDocumentExtractionEnvelope struct {
	Candidates []chatDocumentCandidate `json:"candidates"`
}

func (e *schemaBoundChatDocumentExtractor) ExtractDocumentCandidates(ctx context.Context, request PipelineDocumentExtractRequest) ([]pipeline.Row, error) {
	model, targetRef, err := resolvePipelineRuntimeTarget(e.snapshot, request.Target)
	if err != nil {
		return nil, err
	}
	prompt, err := buildSchemaBoundDocumentPrompt(model, request.Target.Kind, targetRef, request.Chunks)
	if err != nil {
		return nil, err
	}
	response, err := e.chat.Chat(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var envelope chatDocumentExtractionEnvelope
	if err := json.Unmarshal([]byte(extractJSONObject(response)), &envelope); err != nil {
		return nil, fmt.Errorf("decode schema-bound extraction response: %w", err)
	}
	chunks := make(map[string]pipeline.Row, len(request.Chunks))
	for _, chunk := range request.Chunks {
		chunks[strings.TrimSpace(fmt.Sprint(chunk["_chunk_id"]))] = chunk
	}
	minimum := pipelineConfigFloat(request.Config, "min_confidence", 0.65)
	result := make([]pipeline.Row, 0, len(envelope.Candidates))
	for _, candidate := range envelope.Candidates {
		chunk := chunks[strings.TrimSpace(candidate.ChunkID)]
		row := pipeline.Row{
			"_candidate_kind": request.Target.Kind, "_target_ref": targetRef,
			"_chunk_id": candidate.ChunkID, "_confidence": candidate.Confidence,
		}
		for key, value := range candidate.Properties {
			row[key] = value
		}
		if chunk == nil {
			row["_sample_issue"] = "extractor cited an unknown chunk_id"
		} else {
			copyPipelineDocumentEvidence(row, chunk)
		}
		if request.Target.Kind == schema.TargetKindRelation {
			row["_from_entity_id"] = candidate.FromEntityID
			row["_to_entity_id"] = candidate.ToEntityID
		}
		if candidate.Confidence < minimum {
			row["_sample_issue"] = fmt.Sprintf("candidate confidence %.3f is below %.3f", candidate.Confidence, minimum)
		}
		result = append(result, row)
	}
	return result, nil
}

func buildSchemaBoundDocumentPrompt(model *schema.OntologyModel, kind, targetRef string, chunks []pipeline.Row) (string, error) {
	type promptChunk struct {
		ChunkID string `json:"chunk_id"`
		Page    any    `json:"page,omitempty"`
		Text    string `json:"text"`
	}
	promptChunks := make([]promptChunk, 0, len(chunks))
	for _, chunk := range chunks {
		promptChunks = append(promptChunks, promptChunk{ChunkID: fmt.Sprint(chunk["_chunk_id"]), Page: chunk["_source_page"], Text: firstPipelineRunes(fmt.Sprint(chunk["text"]), 6000)})
	}
	chunkJSON, _ := json.Marshal(promptChunks)
	var schemaJSON []byte
	switch kind {
	case schema.TargetKindEntity:
		definition, ok := model.EntityTypes[targetRef]
		if !ok {
			return "", fmt.Errorf("entity target %q is not declared", targetRef)
		}
		properties := map[string]any{}
		for name, property := range definition.Properties {
			properties[name] = map[string]any{"type": property.Type, "required": property.Required, "description": firstNonEmpty(property.Description, property.DisplayLabel)}
		}
		schemaJSON, _ = json.Marshal(map[string]any{"entity_type": targetRef, "identity_fields": definition.IdentityFields, "properties": properties})
	case schema.TargetKindRelation:
		for _, relation := range model.Relations {
			if relation.Type == targetRef {
				schemaJSON, _ = json.Marshal(relation)
				break
			}
		}
		if len(schemaJSON) == 0 {
			return "", fmt.Errorf("relation target %q is not declared", targetRef)
		}
	default:
		return "", fmt.Errorf("unsupported target kind %q", kind)
	}
	return "你是企业知识工程的结构化抽取器。只能依据给定 chunks，不能补充外部事实。" +
		"输出一个 JSON 对象，格式必须是 {\"candidates\":[{\"chunk_id\":\"原始ID\",\"confidence\":0到1,\"properties\":{}}]}。" +
		"关系候选还必须输出 from_entity_id 和 to_entity_id，且只能使用材料中明确出现的规范 ID。" +
		"properties 只能包含目标 Schema 已声明字段；没有证据就不要输出候选。\n目标 Schema：" + string(schemaJSON) + "\n证据 chunks：" + string(chunkJSON), nil
}

func extractJSONObject(value string) string {
	trimmed := strings.TrimSpace(value)
	start, end := strings.Index(trimmed, "{"), strings.LastIndex(trimmed, "}")
	if start >= 0 && end >= start {
		return trimmed[start : end+1]
	}
	return trimmed
}

func parsePipelineTextDocument(request PipelineDocumentParseRequest) ([]pipeline.Row, error) {
	text := strings.ReplaceAll(string(request.Content), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	blocks := make([]pipeline.Row, 0)
	paragraph := make([]string, 0)
	paragraphLine := 1
	charOffset := 0
	appendBlock := func(kind, content string, line int) {
		content = strings.TrimSpace(content)
		if content == "" {
			return
		}
		blocks = append(blocks, newPipelineDocumentBlock(request, kind, content, len(blocks)+1, line, charOffset))
		charOffset += utf8.RuneCountInString(content) + 1
	}
	flush := func() {
		appendBlock("paragraph", strings.Join(paragraph, "\n"), paragraphLine)
		paragraph = paragraph[:0]
	}
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		if level, title, ok := markdownHeading(trimmed); ok {
			flush()
			block := newPipelineDocumentBlock(request, "heading", title, len(blocks)+1, index+1, charOffset)
			block["heading_level"] = level
			blocks = append(blocks, block)
			charOffset += utf8.RuneCountInString(title) + 1
			continue
		}
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			flush()
			appendBlock("table_row", trimmed, index+1)
			continue
		}
		if len(paragraph) == 0 {
			paragraphLine = index + 1
		}
		paragraph = append(paragraph, trimmed)
		if len(blocks) > maxPipelineDocumentBlocks {
			return nil, fmt.Errorf("text document exceeds block limit %d", maxPipelineDocumentBlocks)
		}
	}
	flush()
	if len(blocks) > maxPipelineDocumentBlocks {
		return nil, fmt.Errorf("text document exceeds block limit %d", maxPipelineDocumentBlocks)
	}
	if len(blocks) == 0 {
		return nil, fmt.Errorf("text document contains no readable content")
	}
	return blocks, nil
}

func parsePipelineDOCXDocument(request PipelineDocumentParseRequest) ([]pipeline.Row, error) {
	reader, err := zip.NewReader(bytes.NewReader(request.Content), int64(len(request.Content)))
	if err != nil {
		return nil, fmt.Errorf("open docx package: %w", err)
	}
	var document io.ReadCloser
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			if file.UncompressedSize64 > maxPipelineDOCXXMLBytes {
				return nil, fmt.Errorf("docx document.xml exceeds decompressed limit %d", maxPipelineDOCXXMLBytes)
			}
			document, err = file.Open()
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open docx document.xml: %w", err)
	}
	if document == nil {
		return nil, fmt.Errorf("docx package has no word/document.xml")
	}
	defer document.Close()
	decoder := xml.NewDecoder(document)
	blocks := make([]pipeline.Row, 0)
	tooManyBlocks := false
	var paragraph strings.Builder
	style := ""
	inText, inTable, inCell, inRow := false, false, false, false
	cellParagraphs, rowCells := []string{}, []string{}
	charOffset := 0
	appendBlock := func(kind, text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		if len(blocks) >= maxPipelineDocumentBlocks {
			tooManyBlocks = true
			return
		}
		block := newPipelineDocumentBlock(request, kind, text, len(blocks)+1, len(blocks)+1, charOffset)
		if kind == "heading" {
			block["heading_level"] = docxHeadingLevel(style)
		}
		blocks = append(blocks, block)
		charOffset += utf8.RuneCountInString(text) + 1
	}
	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			return nil, fmt.Errorf("parse docx xml: %w", tokenErr)
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "tbl":
				inTable = true
			case "tr":
				inRow, rowCells = true, []string{}
			case "tc":
				inCell, cellParagraphs = true, []string{}
			case "p":
				paragraph.Reset()
				style = ""
			case "pStyle":
				for _, attribute := range value.Attr {
					if attribute.Name.Local == "val" {
						style = attribute.Value
					}
				}
			case "t":
				inText = true
			case "tab":
				paragraph.WriteString("\t")
			case "br":
				paragraph.WriteString("\n")
			}
		case xml.CharData:
			if inText {
				paragraph.Write([]byte(value))
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "t":
				inText = false
			case "p":
				text := strings.TrimSpace(paragraph.String())
				if inCell {
					if text != "" {
						cellParagraphs = append(cellParagraphs, text)
					}
				} else if text != "" {
					kind := "paragraph"
					if docxHeadingLevel(style) > 0 {
						kind = "heading"
					}
					appendBlock(kind, text)
				}
			case "tc":
				inCell = false
				rowCells = append(rowCells, strings.Join(cellParagraphs, " "))
			case "tr":
				inRow = false
				appendBlock("table_row", strings.Join(rowCells, "\t"))
			case "tbl":
				inTable = false
			}
		}
		_ = inTable
		_ = inRow
	}
	if len(blocks) == 0 {
		return nil, fmt.Errorf("docx contains no readable paragraphs or table rows")
	}
	if tooManyBlocks {
		return nil, fmt.Errorf("docx exceeds block limit %d", maxPipelineDocumentBlocks)
	}
	return blocks, nil
}

func newPipelineDocumentBlock(request PipelineDocumentParseRequest, kind, text string, block, sourceRow, charStart int) pipeline.Row {
	return pipeline.Row{
		"block_kind": kind, "text": text,
		"_document_digest": request.DocumentDigest, "_source_path": request.SourcePath,
		"_source_page": 1, "_source_row": sourceRow, "_source_block": block,
		"_char_start": charStart, "_char_end": charStart + utf8.RuneCountInString(text),
		"_ocr_required": false,
	}
}

func validatePipelineDocumentBlocks(blocks []pipeline.Row, sourcePath, digest string) error {
	if len(blocks) == 0 {
		return fmt.Errorf("document parser returned no blocks")
	}
	for index, block := range blocks {
		textMissing := !pipelineValuePresent(block["text"])
		ocrRequired, _ := block["_ocr_required"].(bool)
		ocrEvidence := strings.TrimSpace(fmt.Sprint(block["_ocr_image_base64"]))
		if textMissing && !(ocrRequired && ocrEvidence != "" && ocrEvidence != "<nil>") {
			return fmt.Errorf("document parser returned empty block %d", index)
		}
		if !pipelineValuePresent(block["_source_path"]) {
			block["_source_path"] = sourcePath
		}
		if !pipelineValuePresent(block["_source_page"]) {
			block["_source_page"] = 1
		}
		if !pipelineValuePresent(block["_source_block"]) {
			block["_source_block"] = index + 1
		}
		if !pipelineValuePresent(block["_source_row"]) {
			block["_source_row"] = index + 1
		}
		if !pipelineValuePresent(block["_document_digest"]) {
			block["_document_digest"] = digest
		}
	}
	return nil
}

func normalizePipelineDocumentLayout(blocks []pipeline.Row, strategy string) []pipeline.Row {
	sortedPipelineDocumentBlocks(blocks)
	result := make([]pipeline.Row, 0, len(blocks))
	headingPath := []string{}
	for _, block := range blocks {
		text := normalizePipelineDocumentBlockText(fmt.Sprint(block["text"]), fmt.Sprint(block["block_kind"]))
		if text == "" {
			continue
		}
		block["text"] = text
		block["layout_strategy"] = strategy
		if block["block_kind"] == "heading" {
			level := pipelineAnyInt(block["heading_level"], 1)
			if level < 1 {
				level = 1
			}
			if level > len(headingPath)+1 {
				level = len(headingPath) + 1
			}
			if level <= len(headingPath) {
				headingPath = headingPath[:level-1]
			}
			headingPath = append(headingPath, text)
		}
		block["heading_path"] = strings.Join(headingPath, " / ")
		block["reading_order"] = len(result) + 1
		result = append(result, block)
	}
	return result
}

func normalizePipelineDocumentBlockText(value, kind string) string {
	if kind != "table_row" {
		return strings.Join(strings.Fields(value), " ")
	}
	rows := make([]string, 0)
	for _, line := range strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n") {
		cells := strings.Split(line, "\t")
		for index := range cells {
			cells[index] = strings.Join(strings.Fields(cells[index]), " ")
		}
		row := strings.Join(cells, "\t")
		if strings.TrimSpace(row) != "" {
			rows = append(rows, row)
		}
	}
	return strings.Join(rows, "\n")
}

func chunkPipelineDocument(blocks []pipeline.Row, strategy string, maxTokens int) []pipeline.Row {
	type pendingChunk struct {
		texts  []string
		blocks []pipeline.Row
		tokens int
	}
	pending := pendingChunk{}
	chunks := make([]pipeline.Row, 0)
	flush := func() {
		if len(pending.blocks) == 0 {
			return
		}
		first, last := pending.blocks[0], pending.blocks[len(pending.blocks)-1]
		text := strings.Join(pending.texts, "\n")
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(first["_document_digest"])+"|"+fmt.Sprint(first["_source_block"])+"|"+fmt.Sprint(last["_source_block"])+"|"+text)))
		chunk := pipeline.Row{
			"text": text, "heading_path": first["heading_path"], "strategy": strategy,
			"_chunk_id": "chunk-" + digest[:20], "_document_digest": first["_document_digest"],
			"_source_path": first["_source_path"], "_source_page": first["_source_page"], "_source_row": first["_source_row"],
			"_source_page_end": last["_source_page"], "_source_block_start": first["_source_block"], "_source_block_end": last["_source_block"],
			"_char_start": first["_char_start"], "_char_end": last["_char_end"], "_token_estimate": pending.tokens,
		}
		for _, key := range []string{"_document_provider", "_document_provider_version", "_ocr_provider", "_ocr_provider_version"} {
			if value, exists := first[key]; exists {
				chunk[key] = value
			}
		}
		chunk["_evidence_ref"] = fmt.Sprintf("%s#page=%v&blocks=%v-%v", chunk["_source_path"], chunk["_source_page"], chunk["_source_block_start"], chunk["_source_block_end"])
		chunks = append(chunks, chunk)
		pending = pendingChunk{}
	}
	appendBlock := func(block pipeline.Row) {
		text := strings.TrimSpace(fmt.Sprint(block["text"]))
		if text == "" {
			return
		}
		tokens := estimatePipelineTokens(text)
		forceBoundary := block["block_kind"] == "heading" || (strategy == "table-row" && block["block_kind"] == "table_row")
		if len(pending.blocks) > 0 && (forceBoundary || pending.tokens+tokens > maxTokens) {
			flush()
		}
		pending.texts = append(pending.texts, text)
		pending.blocks = append(pending.blocks, block)
		pending.tokens += tokens
		if strategy == "paragraph" || (strategy == "table-row" && block["block_kind"] == "table_row") || pending.tokens >= maxTokens {
			flush()
		}
	}
	for _, block := range blocks {
		text := strings.TrimSpace(fmt.Sprint(block["text"]))
		parts := splitPipelineTextByTokenBudget(text, maxTokens)
		charStart := pipelineAnyInt(block["_char_start"], 0)
		offset := 0
		for _, part := range parts {
			partBlock := clonePipelineRow(block)
			partBlock["text"] = part
			partBlock["_char_start"] = charStart + offset
			offset += utf8.RuneCountInString(part)
			partBlock["_char_end"] = charStart + offset
			appendBlock(partBlock)
		}
	}
	flush()
	return chunks
}

func splitPipelineTextByTokenBudget(text string, maxTokens int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if estimatePipelineTokens(text) <= maxTokens {
		return []string{text}
	}
	budgetUnits := maxTokens * 4
	parts := make([]string, 0)
	current := make([]rune, 0, maxTokens)
	units := 0
	flush := func() {
		if len(current) == 0 {
			return
		}
		parts = append(parts, string(current))
		current = current[:0]
		units = 0
	}
	for _, char := range text {
		cost := 1
		if unicode.Is(unicode.Han, char) {
			cost = 4
		}
		if len(current) > 0 && units+cost > budgetUnits {
			flush()
		}
		current = append(current, char)
		units += cost
	}
	flush()
	return parts
}

func estimatePipelineTokens(text string) int {
	han, ascii := 0, 0
	for _, char := range text {
		if unicode.Is(unicode.Han, char) {
			han++
		} else {
			ascii++
		}
	}
	return han + (ascii+3)/4
}

func copyPipelineDocumentEvidence(target, chunk pipeline.Row) {
	for _, key := range []string{"_source_path", "_source_page", "_source_page_end", "_source_row", "_source_block_start", "_source_block_end", "_char_start", "_char_end", "_evidence_ref", "_document_digest", "_document_provider", "_document_provider_version", "_ocr_provider", "_ocr_provider_version"} {
		if value, exists := chunk[key]; exists {
			target[key] = value
		}
	}
	target["_evidence_excerpt"] = firstPipelineRunes(fmt.Sprint(chunk["text"]), 400)
}

// derivePipelineDocumentContext gives every bounded extraction batch the same
// document-level evidence needed to resolve title, period and source identity.
// It is deliberately evidence-only: tenant_id is injected by the runtime and
// no authoritative ontology identifiers are inferred here.
func derivePipelineDocumentContext(chunks []pipeline.Row) map[string]any {
	context := map[string]any{}
	if len(chunks) == 0 {
		return context
	}
	first := chunks[0]
	context["first_chunk_id"] = first["_chunk_id"]
	for _, key := range []string{"_source_path", "_document_digest", "_document_provider", "_document_provider_version"} {
		if value, exists := first[key]; exists {
			context[strings.TrimPrefix(key, "_")] = value
		}
	}
	var text strings.Builder
	for _, chunk := range chunks {
		if text.Len() >= 24000 {
			break
		}
		value := strings.TrimSpace(fmt.Sprint(chunk["text"]))
		if value == "" || value == "<nil>" {
			continue
		}
		remaining := 24000 - text.Len()
		value = firstPipelineRunes(value, remaining)
		if text.Len() > 0 {
			text.WriteByte('\n')
		}
		text.WriteString(value)
	}
	context["text"] = text.String()
	context["chunk_count"] = len(chunks)
	return context
}

func singlePipelineArtifact(inputs map[string][]pipeline.ArtifactRef, port string) (pipeline.ArtifactRef, error) {
	items := inputs[port]
	if len(items) != 1 {
		return pipeline.ArtifactRef{}, fmt.Errorf("document port %s requires exactly one artifact, got %d", port, len(items))
	}
	return items[0], nil
}

func normalizePipelineDocumentMediaType(configured, sourcePath string) string {
	mediaType := strings.ToLower(strings.TrimSpace(configured))
	if mediaType == "" || mediaType == "auto" {
		mediaType = strings.TrimPrefix(strings.ToLower(filepath.Ext(sourcePath)), ".")
	}
	switch mediaType {
	case "txt", "md", "markdown":
		return "text"
	default:
		return mediaType
	}
}

func markdownHeading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level == 0 || level > 6 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(line[level:]), true
}

func docxHeadingLevel(style string) int {
	lower := strings.ToLower(style)
	for level := 1; level <= 9; level++ {
		if strings.Contains(lower, "heading"+strconv.Itoa(level)) || strings.Contains(lower, "标题"+strconv.Itoa(level)) {
			return level
		}
	}
	if strings.Contains(lower, "title") || strings.Contains(lower, "标题") {
		return 1
	}
	return 0
}

func pipelineConfigInt(config map[string]any, key string, fallback int) int {
	return pipelineAnyInt(config[key], fallback)
}

func pipelineAnyInt(value any, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
	if err != nil {
		if number, ok := value.(float64); ok {
			return int(number)
		}
		return fallback
	}
	return parsed
}

func pipelineConfigFloat(config map[string]any, key string, fallback float64) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(config[key])), 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func firstPipelineRunes(value string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}

func sortedPipelineDocumentBlocks(blocks []pipeline.Row) {
	sort.SliceStable(blocks, func(i, j int) bool {
		return pipelineAnyInt(blocks[i]["_source_block"], i+1) < pipelineAnyInt(blocks[j]["_source_block"], j+1)
	})
}
