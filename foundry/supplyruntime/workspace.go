package supplyruntime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	RequestFileName  = "request.json"
	ResultFileName   = "result.json"
	ArtifactsDirName = "artifacts"
)

type RunWorkspace struct {
	Root string
}

func NewRunWorkspace(root string) RunWorkspace {
	return RunWorkspace{Root: root}
}

func (w RunWorkspace) RequestPath() string {
	return filepath.Join(w.Root, RequestFileName)
}

func (w RunWorkspace) ResultPath() string {
	return filepath.Join(w.Root, ResultFileName)
}

func (w RunWorkspace) ArtifactsDir() string {
	return filepath.Join(w.Root, ArtifactsDirName)
}

func (w RunWorkspace) Prepare() error {
	if w.Root == "" {
		return fmt.Errorf("run workspace root is required")
	}
	if err := os.MkdirAll(w.ArtifactsDir(), 0o755); err != nil {
		return fmt.Errorf("prepare run workspace: %w", err)
	}
	return nil
}

func (w RunWorkspace) WriteRequest(req SkillRunRequest) error {
	if err := w.Prepare(); err != nil {
		return err
	}
	return writeJSON(w.RequestPath(), req)
}

func (w RunWorkspace) ReadResult() (SkillRunResult, error) {
	payload, err := os.ReadFile(w.ResultPath())
	if err != nil {
		return SkillRunResult{}, fmt.Errorf("read result.json: %w", err)
	}
	var result SkillRunResult
	if err := json.Unmarshal(payload, &result); err != nil {
		return SkillRunResult{}, fmt.Errorf("decode result.json: %w", err)
	}
	return result, nil
}

func writeJSON(path string, v any) error {
	payload, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	if err := os.WriteFile(path, append(payload, '\n'), 0o644); err != nil {
		return fmt.Errorf("write json %s: %w", path, err)
	}
	return nil
}
