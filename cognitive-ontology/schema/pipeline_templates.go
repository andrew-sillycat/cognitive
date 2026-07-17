package schema

// PipelineTemplateDef 预处理管线模板定义 — 系统预置，FDE 引用 + 参数覆盖
type PipelineTemplateDef struct {
	Name        string              `yaml:"name"`
	Alias       string              `yaml:"alias"`
	Description string              `yaml:"description"`
	MediaType   string              `yaml:"media_type"`  // 该模板适用的媒体类型
	Steps       []PipelineStepDef   `yaml:"steps"`
}

// PipelineStepDef 管线中一个处理步骤
type PipelineStepDef struct {
	Name   string            `yaml:"name"`
	Params map[string]string `yaml:"params,omitempty"`
}

// Pipeline Template 常量
const (
	PipelineImageDefault = "image_default"
	PipelineDocDefault   = "document_default"
	PipelineAVDefault    = "av_default"
)

// BuiltinPipelineTemplates 系统内置管线模板
func BuiltinPipelineTemplates() []PipelineTemplateDef {
	return []PipelineTemplateDef{
		{
			Name:        PipelineImageDefault,
			Alias:       "图片默认管线",
			Description: "图片格式校验 → 缩略图 → 视觉AI识别 → 描述生成",
			MediaType:   AssetMediaImage,
			Steps: []PipelineStepDef{
				{Name: "format_check", Params: map[string]string{"formats": "jpg,png,webp,heic", "max_size": "20MB", "min_edge": "200px"}},
				{Name: "thumbnail", Params: map[string]string{"size": "256x256"}},
				{Name: "vision_ai", Params: map[string]string{"model": "gemini-vision", "tasks": "scene,object,ocr"}},
				{Name: "description_gen", Params: map[string]string{"output": "{key}.txt", "marker": "(AI 生成)"}},
			},
		},
		{
			Name:        PipelineDocDefault,
			Alias:       "文档默认管线",
			Description: "文档解析 → OCR兜底 → 分块 → 向量化 → 摘要",
			MediaType:   AssetMediaDocument,
			Steps: []PipelineStepDef{
				{Name: "format_parse", Params: map[string]string{"formats": "pdf,docx,xlsx,pptx", "max_size": "50MB", "max_pages": "500"}},
				{Name: "ocr_fallback", Params: map[string]string{"lang": "zh,en", "engine": "paddleocr"}},
				{Name: "chunk", Params: map[string]string{"chunk_size": "512", "overlap": "64", "strategy": "paragraph_first"}},
				{Name: "embedding", Params: map[string]string{"model": "text-embedding-3", "dim": "1536"}},
				{Name: "summary", Params: map[string]string{"model": "claude-sonnet", "output": "summary.json"}},
			},
		},
		{
			Name:        PipelineAVDefault,
			Alias:       "音视频默认管线",
			Description: "格式校验 → ASR转写 → 说话人分离 → 分块 → 要点标记 → 摘要",
			MediaType:   AssetMediaAudioVideo,
			Steps: []PipelineStepDef{
				{Name: "format_check", Params: map[string]string{"formats": "mp3,wav,mp4,mov,webm", "max_size": "500MB", "max_duration": "4h"}},
				{Name: "asr", Params: map[string]string{"engine": "whisper-large-v3", "lang": "auto"}},
				{Name: "diarization", Params: map[string]string{"max_speakers": "10"}},
				{Name: "chunk", Params: map[string]string{"strategy": "turn_based", "max_tokens": "300", "overlap_turns": "1"}},
				{Name: "moments", Params: map[string]string{"model": "claude-sonnet", "markers": "decision,commitment,conflict"}},
				{Name: "summary", Params: map[string]string{"model": "claude-sonnet", "output": "summary.json"}},
			},
		},
	}
}
