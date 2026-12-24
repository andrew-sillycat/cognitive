package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type PipelineRowArtifactStore interface {
	PutRows(ctx context.Context, runID, nodeID, port, artifactType string, rows []Row) (ArtifactRef, error)
	GetRows(ctx context.Context, artifact ArtifactRef) ([]Row, error)
}

type PipelineBlobArtifactStore interface {
	PutBlob(ctx context.Context, runID, nodeID, port, artifactType string, content []byte) (ArtifactRef, error)
	GetBlob(ctx context.Context, artifact ArtifactRef) ([]byte, error)
}

type PipelineArtifactStore interface {
	PipelineRowArtifactStore
	PipelineBlobArtifactStore
}

type FilePipelineArtifactStore struct {
	root string
}

// FilePipelineRowArtifactStore 保留旧构造名的源码兼容；实现已经同时承载 Row 与 Blob。
type FilePipelineRowArtifactStore = FilePipelineArtifactStore

var artifactSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func NewFilePipelineRowArtifactStore(root string) (*FilePipelineRowArtifactStore, error) {
	return NewFilePipelineArtifactStore(root)
}

func NewFilePipelineArtifactStore(root string) (*FilePipelineArtifactStore, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("pipeline artifact root is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, fmt.Errorf("create pipeline artifact root: %w", err)
	}
	return &FilePipelineArtifactStore{root: absolute}, nil
}

func (s *FilePipelineArtifactStore) PutRows(_ context.Context, runID, nodeID, port, artifactType string, rows []Row) (ArtifactRef, error) {
	if rows == nil {
		rows = []Row{}
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return ArtifactRef{}, fmt.Errorf("encode pipeline row artifact: %w", err)
	}
	artifact, err := s.putArtifact(runID, nodeID, port, artifactType, ".json", raw)
	if err != nil {
		return ArtifactRef{}, err
	}
	artifact.Count = int64(len(rows))
	return artifact, nil
}

func (s *FilePipelineArtifactStore) PutBlob(_ context.Context, runID, nodeID, port, artifactType string, content []byte) (ArtifactRef, error) {
	if content == nil {
		content = []byte{}
	}
	artifact, err := s.putArtifact(runID, nodeID, port, artifactType, ".blob", content)
	if err != nil {
		return ArtifactRef{}, err
	}
	artifact.Count = int64(len(content))
	return artifact, nil
}

func (s *FilePipelineArtifactStore) putArtifact(runID, nodeID, port, artifactType, extension string, content []byte) (ArtifactRef, error) {
	if s == nil {
		return ArtifactRef{}, fmt.Errorf("pipeline artifact store is nil")
	}
	for label, value := range map[string]string{"run_id": runID, "node_id": nodeID, "port": port} {
		if !artifactSegmentPattern.MatchString(value) {
			return ArtifactRef{}, fmt.Errorf("pipeline artifact %s contains unsafe characters", label)
		}
	}
	if strings.TrimSpace(artifactType) == "" {
		return ArtifactRef{}, fmt.Errorf("pipeline artifact type is required")
	}
	digestBytes := sha256.Sum256(content)
	digestHex := hex.EncodeToString(digestBytes[:])
	dir := filepath.Join(s.root, runID, nodeID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return ArtifactRef{}, fmt.Errorf("create pipeline artifact directory: %w", err)
	}
	finalPath := filepath.Join(dir, port+"-"+digestHex+extension)
	temporary, err := os.CreateTemp(dir, ".artifact-*.tmp")
	if err != nil {
		return ArtifactRef{}, err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o640); err != nil {
		temporary.Close()
		return ArtifactRef{}, err
	}
	if _, err := temporary.Write(content); err != nil {
		temporary.Close()
		return ArtifactRef{}, err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return ArtifactRef{}, err
	}
	if err := temporary.Close(); err != nil {
		return ArtifactRef{}, err
	}
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		return ArtifactRef{}, fmt.Errorf("commit pipeline artifact: %w", err)
	}
	return ArtifactRef{
		URI:  "artifact://pipeline/" + runID + "/" + nodeID + "/" + port + "/" + digestHex,
		Type: artifactType, Digest: "sha256:" + digestHex,
	}, nil
}

func (s *FilePipelineArtifactStore) GetRows(_ context.Context, artifact ArtifactRef) ([]Row, error) {
	raw, err := s.getArtifact(artifact, ".json")
	if err != nil {
		return nil, err
	}
	var rows []Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("decode pipeline artifact: %w", err)
	}
	if int64(len(rows)) != artifact.Count {
		return nil, fmt.Errorf("pipeline artifact count mismatch: got %d want %d", len(rows), artifact.Count)
	}
	return rows, nil
}

func (s *FilePipelineArtifactStore) GetBlob(_ context.Context, artifact ArtifactRef) ([]byte, error) {
	content, err := s.getArtifact(artifact, ".blob")
	if err != nil {
		return nil, err
	}
	if int64(len(content)) != artifact.Count {
		return nil, fmt.Errorf("pipeline artifact byte count mismatch: got %d want %d", len(content), artifact.Count)
	}
	return content, nil
}

// ReadVerifiedBlob reads a pipeline artifact .blob and verifies its path safety
// and SHA-256 content digest without requiring a pre-known byte length.
func (s *FilePipelineArtifactStore) ReadVerifiedBlob(_ context.Context, uri, digest string) ([]byte, error) {
	return s.getArtifact(ArtifactRef{URI: uri, Digest: digest}, ".blob")
}

func (s *FilePipelineArtifactStore) getArtifact(artifact ArtifactRef, extension string) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("pipeline artifact store is nil")
	}
	parsed, err := url.Parse(artifact.URI)
	if err != nil || parsed.Scheme != "artifact" || parsed.Host != "pipeline" {
		return nil, fmt.Errorf("unsupported pipeline artifact uri %q", artifact.URI)
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) != 4 {
		return nil, fmt.Errorf("invalid pipeline artifact uri %q", artifact.URI)
	}
	for _, part := range parts {
		if !artifactSegmentPattern.MatchString(part) {
			return nil, fmt.Errorf("unsafe pipeline artifact uri %q", artifact.URI)
		}
	}
	runID, nodeID, port, digestHex := parts[0], parts[1], parts[2], parts[3]
	if artifact.Digest != "sha256:"+digestHex {
		return nil, fmt.Errorf("pipeline artifact digest does not match uri")
	}
	path := filepath.Join(s.root, runID, nodeID, port+"-"+digestHex+extension)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read pipeline artifact: %w", err)
	}
	digestBytes := sha256.Sum256(content)
	if hex.EncodeToString(digestBytes[:]) != digestHex {
		return nil, fmt.Errorf("pipeline artifact digest verification failed")
	}
	return content, nil
}
