package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// Pipeline artifact persistence belongs to the Foundry pipeline boundary.
// These aliases preserve the old Cognitive assembly surface during migration.
type PipelineRowArtifactStore = pipeline.PipelineRowArtifactStore
type PipelineBlobArtifactStore = pipeline.PipelineBlobArtifactStore
type PipelineArtifactStore = pipeline.PipelineArtifactStore
type FilePipelineArtifactStore = pipeline.FilePipelineArtifactStore
type FilePipelineRowArtifactStore = pipeline.FilePipelineRowArtifactStore

func NewFilePipelineRowArtifactStore(root string) (*FilePipelineRowArtifactStore, error) {
	return pipeline.NewFilePipelineRowArtifactStore(root)
}

func NewFilePipelineArtifactStore(root string) (*FilePipelineArtifactStore, error) {
	return pipeline.NewFilePipelineArtifactStore(root)
}
