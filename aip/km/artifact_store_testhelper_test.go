package km

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"dintal.io/harvest/foundry/pipeline"
)

// memArtifactStore is a test-only PipelineArtifactStore backed by JSON files in a temp dir,
// mirroring cognitive.FilePipelineArtifactStore's PutRows/GetRows contract without the import cycle.
type memArtifactStore struct {
	root string
	mu   sync.Mutex
}

func NewFileArtifactStoreForTest(root string) (PipelineArtifactStore, error) {
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &memArtifactStore{root: root}, nil
}

func (s *memArtifactStore) PutRows(_ context.Context, runID, nodeID, port, artifactType string, rows []pipeline.Row) (pipeline.ArtifactRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rows == nil {
		rows = []pipeline.Row{}
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return pipeline.ArtifactRef{}, err
	}
	dir := filepath.Join(s.root, runID, nodeID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	digest := sha256Bytes(raw)
	name := fmt.Sprintf("%s-%s.json", port, digest)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0o640); err != nil {
		return pipeline.ArtifactRef{}, err
	}
	return pipeline.ArtifactRef{
		URI:    "artifact://pipeline/" + runID + "/" + nodeID + "/" + port + "/" + digest,
		Type:   artifactType,
		Digest: "sha256:" + digest,
		Count:  int64(len(rows)),
	}, nil
}

func (s *memArtifactStore) GetRows(_ context.Context, artifact pipeline.ArtifactRef) ([]pipeline.Row, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	parts := splitArtifactURI(artifact.URI)
	if len(parts) != 4 {
		return nil, fmt.Errorf("bad artifact uri %q", artifact.URI)
	}
	runID, nodeID, port, digest := parts[0], parts[1], parts[2], parts[3]
	path := filepath.Join(s.root, runID, nodeID, port+"-"+digest+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []pipeline.Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func splitArtifactURI(uri string) []string {
	const prefix = "artifact://pipeline/"
	if len(uri) <= len(prefix) {
		return nil
	}
	rest := uri[len(prefix):]
	var parts []string
	start := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '/' {
			parts = append(parts, rest[start:i])
			start = i + 1
		}
	}
	parts = append(parts, rest[start:])
	return parts
}
