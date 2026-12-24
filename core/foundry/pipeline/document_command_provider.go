package pipeline

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const defaultDocumentProviderOutputLimit = 64 * 1024 * 1024

// CommandDocumentParser adapts an isolated local process to the stable
// PipelineDocumentParser contract. The process receives an exact copy of the
// artifact bytes, never a mutable user path, and must return one JSON object.
type CommandDocumentParser struct {
	command     string
	workDir     string
	outputLimit int
}

// CommandDocumentOCR sends only explicitly marked OCR image blocks to an
// isolated provider. Images travel as base64 in a bounded JSON request.
type CommandDocumentOCR struct {
	command     string
	workDir     string
	outputLimit int
}

// CommandDocumentExtractor adapts a local, declarative profile implementation
// to PipelineDocumentExtractor. The engine owns target/schema binding and
// provenance; the command may only propose properties for cited chunks.
type CommandDocumentExtractor struct {
	command     string
	workDir     string
	outputLimit int
	snapshot    snapshot.Provider
}

type commandDocumentParseResponse struct {
	Provider        string `json:"provider"`
	ProviderVersion string `json:"provider_version"`
	Blocks          []Row  `json:"blocks"`
}

type commandDocumentOCRRequest struct {
	Lang   string                    `json:"lang"`
	Images []commandDocumentOCRImage `json:"images"`
}

type commandDocumentOCRImage struct {
	ID            string `json:"id"`
	ContentBase64 string `json:"content_base64"`
	Page          any    `json:"page,omitempty"`
}

type commandDocumentOCRResponse struct {
	Provider        string                     `json:"provider"`
	ProviderVersion string                     `json:"provider_version"`
	Results         []commandDocumentOCRResult `json:"results"`
}

type commandDocumentOCRResult struct {
	ID         string           `json:"id"`
	Text       string           `json:"text"`
	Confidence float64          `json:"confidence"`
	Lines      []map[string]any `json:"lines,omitempty"`
}

type commandDocumentExtractRequest struct {
	Target          OntologyTarget `json:"target"`
	Schema          map[string]any `json:"schema"`
	Config          map[string]any `json:"config,omitempty"`
	DocumentContext map[string]any `json:"document_context,omitempty"`
	Chunks          []Row          `json:"chunks"`
}

type commandDocumentExtractCandidate struct {
	ChunkID      string         `json:"chunk_id"`
	Confidence   float64        `json:"confidence"`
	Properties   map[string]any `json:"properties"`
	FromEntityID string         `json:"from_entity_id,omitempty"`
	ToEntityID   string         `json:"to_entity_id,omitempty"`
}

type commandDocumentExtractResponse struct {
	Provider        string                            `json:"provider"`
	ProviderVersion string                            `json:"provider_version"`
	Candidates      []commandDocumentExtractCandidate `json:"candidates"`
	Diagnostics     []map[string]any                  `json:"diagnostics,omitempty"`
}

func NewCommandDocumentParser(command, workDir string) (*CommandDocumentParser, error) {
	resolved, root, err := prepareDocumentProviderCommand(command, workDir)
	if err != nil {
		return nil, err
	}
	return &CommandDocumentParser{command: resolved, workDir: root, outputLimit: defaultDocumentProviderOutputLimit}, nil
}

func NewCommandDocumentOCR(command, workDir string) (*CommandDocumentOCR, error) {
	resolved, root, err := prepareDocumentProviderCommand(command, workDir)
	if err != nil {
		return nil, err
	}
	return &CommandDocumentOCR{command: resolved, workDir: root, outputLimit: defaultDocumentProviderOutputLimit}, nil
}

func NewCommandDocumentExtractor(command, workDir string, snapshot snapshot.Provider) (*CommandDocumentExtractor, error) {
	if snapshot == nil {
		return nil, fmt.Errorf("command document extractor requires an ontology snapshot")
	}
	resolved, root, err := prepareDocumentProviderCommand(command, workDir)
	if err != nil {
		return nil, err
	}
	return &CommandDocumentExtractor{command: resolved, workDir: root, outputLimit: defaultDocumentProviderOutputLimit, snapshot: snapshot}, nil
}

func prepareDocumentProviderCommand(command, workDir string) (string, string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", "", fmt.Errorf("document provider command is required")
	}
	resolved, err := exec.LookPath(command)
	if err != nil {
		return "", "", fmt.Errorf("document provider command %q is unavailable: %w", command, err)
	}
	if workDir == "" {
		workDir = filepath.Join(os.TempDir(), "cognitive-document-providers")
	}
	root, err := filepath.Abs(workDir)
	if err != nil {
		return "", "", fmt.Errorf("resolve document provider work directory: %w", err)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", "", fmt.Errorf("create document provider work directory: %w", err)
	}
	return resolved, root, nil
}

func (p *CommandDocumentParser) ParseDocument(ctx context.Context, request DocumentParseRequest) ([]Row, error) {
	if p == nil {
		return nil, fmt.Errorf("command document parser is not configured")
	}
	runDir, err := os.MkdirTemp(p.workDir, "parse-")
	if err != nil {
		return nil, fmt.Errorf("create document parser run directory: %w", err)
	}
	defer os.RemoveAll(runDir)
	extension := documentProviderExtension(request.MediaType)
	inputPath := filepath.Join(runDir, "document"+extension)
	if err := os.WriteFile(inputPath, request.Content, 0o600); err != nil {
		return nil, fmt.Errorf("stage document parser input: %w", err)
	}
	outputPath := filepath.Join(runDir, "output")
	method := "auto"
	if parser := strings.TrimSpace(fmt.Sprint(request.Config["parser"])); parser == "pdf-native" {
		method = "txt"
	}
	args := []string{
		"parse", "--input", inputPath, "--output", outputPath,
		"--media-type", request.MediaType, "--document-digest", request.DocumentDigest,
		"--method", method, "--backend", "pipeline", "--lang", "ch",
	}
	if value, ok := request.Config["preserve_tables"].(bool); ok && !value {
		args = append(args, "--no-table")
	}
	stdout, err := runDocumentProviderCommand(ctx, p.command, args, nil, p.outputLimit)
	if err != nil {
		return nil, fmt.Errorf("document parser provider: %w", err)
	}
	var response commandDocumentParseResponse
	if err := json.Unmarshal(stdout, &response); err != nil {
		return nil, fmt.Errorf("decode document parser response: %w", err)
	}
	if strings.TrimSpace(response.Provider) == "" || len(response.Blocks) == 0 {
		return nil, fmt.Errorf("document parser returned an incomplete provider contract")
	}
	for index := range response.Blocks {
		response.Blocks[index]["_source_path"] = request.SourcePath
		response.Blocks[index]["_document_digest"] = request.DocumentDigest
		response.Blocks[index]["_document_provider"] = response.Provider
		response.Blocks[index]["_document_provider_version"] = response.ProviderVersion
	}
	return response.Blocks, nil
}

func (p *CommandDocumentOCR) RecognizeDocument(ctx context.Context, blocks []Row, config map[string]any) ([]Row, error) {
	if p == nil {
		return nil, fmt.Errorf("command document OCR is not configured")
	}
	engine := strings.ToLower(strings.TrimSpace(fmt.Sprint(config["engine"])))
	if engine != "" && engine != "<nil>" && engine != "auto" && engine != "paddleocr" {
		return nil, fmt.Errorf("configured OCR engine %q is not served by the PaddleOCR provider", engine)
	}
	request := commandDocumentOCRRequest{Lang: paddleOCRLanguage(strings.TrimSpace(fmt.Sprint(config["languages"])))}
	rowByID := map[string]int{}
	result := make([]Row, len(blocks))
	for index, block := range blocks {
		result[index] = clonePipelineRow(block)
		required, _ := block["_ocr_required"].(bool)
		if !required {
			result[index]["_ocr_status"] = "not_required"
			delete(result[index], "_ocr_image_base64")
			continue
		}
		encoded := strings.TrimSpace(fmt.Sprint(block["_ocr_image_base64"]))
		if encoded == "" || encoded == "<nil>" {
			return nil, fmt.Errorf("OCR block %d has no _ocr_image_base64 evidence", index)
		}
		if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
			return nil, fmt.Errorf("OCR block %d has invalid image base64: %w", index, err)
		}
		id := strings.TrimSpace(fmt.Sprint(block["_source_block"]))
		if id == "" || id == "<nil>" {
			id = strconv.Itoa(index + 1)
		}
		if _, duplicate := rowByID[id]; duplicate {
			return nil, fmt.Errorf("OCR block id %q is duplicated", id)
		}
		rowByID[id] = index
		request.Images = append(request.Images, commandDocumentOCRImage{ID: id, ContentBase64: encoded, Page: block["_source_page"]})
	}
	if len(request.Images) == 0 {
		return result, nil
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	stdout, err := runDocumentProviderCommand(ctx, p.command, []string{"ocr"}, bytes.NewReader(payload), p.outputLimit)
	if err != nil {
		return nil, fmt.Errorf("document OCR provider: %w", err)
	}
	var response commandDocumentOCRResponse
	if err := json.Unmarshal(stdout, &response); err != nil {
		return nil, fmt.Errorf("decode document OCR response: %w", err)
	}
	seen := map[string]bool{}
	for _, item := range response.Results {
		index, ok := rowByID[item.ID]
		if !ok {
			return nil, fmt.Errorf("document OCR returned unknown block id %q", item.ID)
		}
		if strings.TrimSpace(item.Text) == "" {
			return nil, fmt.Errorf("document OCR returned no text for block %q", item.ID)
		}
		existing := strings.TrimSpace(fmt.Sprint(result[index]["text"]))
		if existing == "<nil>" {
			existing = ""
		}
		if existing == "" {
			result[index]["text"] = item.Text
		} else {
			// Forced OCR is a verification projection. Keep MinerU/native table
			// structure authoritative and expose OCR text beside it for review.
			result[index]["text"] = existing
			result[index]["_ocr_text"] = item.Text
		}
		result[index]["_ocr_status"] = "recognized"
		result[index]["_ocr_provider"] = response.Provider
		result[index]["_ocr_provider_version"] = response.ProviderVersion
		result[index]["_ocr_confidence"] = item.Confidence
		result[index]["ocr_lines"] = item.Lines
		delete(result[index], "_ocr_image_base64")
		seen[item.ID] = true
	}
	if len(seen) != len(request.Images) {
		return nil, fmt.Errorf("document OCR returned %d of %d required blocks", len(seen), len(request.Images))
	}
	return result, nil
}

func (p *CommandDocumentExtractor) ExtractDocumentCandidates(ctx context.Context, request DocumentExtractRequest) ([]Row, error) {
	if p == nil || p.snapshot == nil {
		return nil, fmt.Errorf("command document extractor is not configured")
	}
	model, targetRef, err := resolvePipelineRuntimeTarget(p.snapshot, request.Target)
	if err != nil {
		return nil, err
	}
	target := request.Target
	target.Ref = targetRef
	schemaContract, err := pipelineTargetSchemaContract(model, target.Kind, targetRef)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(commandDocumentExtractRequest{
		Target: target, Schema: schemaContract, Config: request.Config,
		DocumentContext: request.DocumentContext, Chunks: request.Chunks,
	})
	if err != nil {
		return nil, fmt.Errorf("encode document extractor request: %w", err)
	}
	stdout, err := runDocumentProviderCommand(ctx, p.command, []string{"extract"}, bytes.NewReader(payload), p.outputLimit)
	if err != nil {
		return nil, fmt.Errorf("document candidate extractor provider: %w", err)
	}
	var response commandDocumentExtractResponse
	if err := json.Unmarshal(stdout, &response); err != nil {
		return nil, fmt.Errorf("decode document candidate extractor response: %w", err)
	}
	if strings.TrimSpace(response.Provider) == "" || strings.TrimSpace(response.ProviderVersion) == "" {
		return nil, fmt.Errorf("document candidate extractor returned an incomplete provider contract")
	}
	chunks := make(map[string]Row, len(request.Chunks))
	for _, chunk := range request.Chunks {
		chunks[strings.TrimSpace(fmt.Sprint(chunk["_chunk_id"]))] = chunk
	}
	minimum := pipelineConfigFloat(request.Config, "min_confidence", 0.65)
	result := make([]Row, 0, len(response.Candidates))
	for _, candidate := range response.Candidates {
		chunkID := strings.TrimSpace(candidate.ChunkID)
		row := Row{
			"_candidate_kind": target.Kind, "_target_ref": targetRef,
			"_chunk_id": chunkID, "_confidence": candidate.Confidence,
			"_extractor_provider": response.Provider, "_extractor_provider_version": response.ProviderVersion,
		}
		for key, value := range candidate.Properties {
			if strings.HasPrefix(strings.TrimSpace(key), "_") {
				return nil, fmt.Errorf("document extractor candidate property %q is reserved", key)
			}
			row[key] = value
		}
		chunk, ok := chunks[chunkID]
		if !ok {
			row["_sample_issue"] = "extractor cited an unknown chunk_id"
		} else {
			copyPipelineDocumentEvidence(row, chunk)
		}
		if target.Kind == "relation" {
			row["_from_entity_id"] = candidate.FromEntityID
			row["_to_entity_id"] = candidate.ToEntityID
		}
		if candidate.Confidence < 0 || candidate.Confidence > 1 {
			row["_sample_issue"] = "candidate confidence must be between 0 and 1"
		} else if candidate.Confidence < minimum {
			row["_sample_issue"] = fmt.Sprintf("candidate confidence %.3f is below %.3f", candidate.Confidence, minimum)
		}
		if len(response.Diagnostics) > 0 {
			row["_extractor_diagnostics"] = response.Diagnostics
		}
		result = append(result, row)
	}
	return result, nil
}

func pipelineTargetSchemaContract(model *schema.OntologyModel, kind, targetRef string) (map[string]any, error) {
	switch kind {
	case schema.TargetKindEntity:
		definition, ok := model.EntityTypes[targetRef]
		if !ok {
			return nil, fmt.Errorf("entity target %q is not declared", targetRef)
		}
		properties := make(map[string]any, len(definition.Properties))
		for name, property := range definition.Properties {
			properties[name] = map[string]any{
				"type": property.Type, "required": property.Required,
				"description": firstNonEmpty(property.Description, property.DisplayLabel),
			}
		}
		return map[string]any{
			"kind": "entity", "ref": targetRef, "identity_fields": definition.IdentityFields,
			"properties": properties,
		}, nil
	case schema.TargetKindRelation:
		for _, relation := range model.Relations {
			if relation.Type != targetRef {
				continue
			}
			properties := make(map[string]any, len(relation.Properties))
			for _, property := range relation.Properties {
				properties[property.Name] = map[string]any{
					"type": property.Type, "required": property.Required, "description": property.Description,
				}
			}
			return map[string]any{
				"kind": "relation", "ref": targetRef, "source_entity": relation.SourceEntity,
				"target_entity": relation.TargetEntity, "properties": properties,
			}, nil
		}
		return nil, fmt.Errorf("relation target %q is not declared", targetRef)
	default:
		return nil, fmt.Errorf("unsupported target kind %q", kind)
	}
}

func runDocumentProviderCommand(ctx context.Context, command string, args []string, stdin io.Reader, maxOutput int) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdin = stdin
	stdout := &boundedDocumentProviderBuffer{limit: maxOutput}
	stderr := &boundedDocumentProviderBuffer{limit: 64 * 1024}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return nil, fmt.Errorf("%s", detail)
	}
	if stdout.exceeded {
		return nil, fmt.Errorf("provider response exceeds %d bytes", maxOutput)
	}
	return append([]byte{}, stdout.Bytes()...), nil
}

type boundedDocumentProviderBuffer struct {
	bytes.Buffer
	limit    int
	exceeded bool
}

func (b *boundedDocumentProviderBuffer) Write(value []byte) (int, error) {
	if b.limit <= 0 {
		return b.Buffer.Write(value)
	}
	remaining := b.limit - b.Len()
	if remaining <= 0 {
		b.exceeded = true
		return len(value), nil
	}
	toWrite := value
	if len(value) > remaining {
		toWrite = value[:remaining]
		b.exceeded = true
	}
	_, err := b.Buffer.Write(toWrite)
	return len(value), err
}

func documentProviderExtension(mediaType string) string {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "pdf", "docx", "pptx", "xlsx", "png", "jpg", "jpeg":
		return "." + strings.ToLower(strings.TrimSpace(mediaType))
	default:
		return ".bin"
	}
}

func paddleOCRLanguage(value string) string {
	value = strings.ToLower(value)
	if strings.Contains(value, "zh") || strings.Contains(value, "ch") {
		return "ch"
	}
	return "en"
}
