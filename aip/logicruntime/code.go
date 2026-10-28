package logicruntime

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"time"
)

// DockerCodeExecutor is configured by the host, never by a Logic request. Only
// preloaded images pinned to an immutable digest can receive user source code.
type DockerCodeExecutor struct {
	Command string
	Image   string
}
type codeRequest struct {
	Mode   string         `json:"mode"`
	Source string         `json:"source"`
	Entry  string         `json:"entry"`
	Inputs map[string]any `json:"inputs,omitempty"`
}
type codeResponse struct {
	Output any    `json:"output"`
	Error  string `json:"error,omitempty"`
}

var imagePattern = regexp.MustCompile(`^(?:sha256:[a-f0-9]{64}|[A-Za-z0-9][A-Za-z0-9./:_-]*@sha256:[a-f0-9]{64})$`)
var entryPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func NewDockerCodeExecutor(image string) (*DockerCodeExecutor, error) {
	if !imagePattern.MatchString(image) {
		return nil, invalid("code image must use an immutable sha256 digest")
	}
	return &DockerCodeExecutor{Image: image}, nil
}

// cappedBuffer stops draining a process that exceeds the protocol budget.
type cappedBuffer struct {
	bytes.Buffer
	Limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.Limit-b.Len() {
		return 0, fmt.Errorf("code worker output limit exceeded")
	}
	return b.Buffer.Write(p)
}

func (e *DockerCodeExecutor) invoke(ctx context.Context, request codeRequest) (any, error) {
	if e == nil || !imagePattern.MatchString(e.Image) {
		return nil, invalid("a digest-pinned code executor image is required")
	}
	if request.Mode != "validate" && request.Mode != "run" {
		return nil, invalid("unknown code operation")
	}
	if len(request.Source) == 0 || len(request.Source) > 32000 || !entryPattern.MatchString(request.Entry) {
		return nil, invalid("code source or entry is invalid")
	}
	command := e.Command
	if command == "" {
		command = "docker"
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	if len(raw) > 2<<20 {
		return nil, invalid("code request exceeds 2 MiB")
	}
	name := "cognitive-logic-" + rand.Text()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"run", "--rm", "--pull=never", "--name", name, "--interactive", "--network=none", "--read-only", "--user=65534:65534", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=32", "--memory=128m", "--memory-swap=128m", "--cpus=1", "--ulimit", "nofile=64:64", e.Image}
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdin = bytes.NewReader(raw)
	stdout := &cappedBuffer{Limit: 1 << 20}
	stderr := &cappedBuffer{Limit: 8192}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	// Killing the docker client alone does not guarantee container termination.
	defer func() {
		cleanup, done := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer done()
		c := exec.CommandContext(cleanup, command, "rm", "--force", name)
		c.Stdout = io.Discard
		c.Stderr = io.Discard
		_ = c.Run()
	}()
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("code worker failed: %w", ctx.Err())
		}
		return nil, fmt.Errorf("code worker failed: %w", err)
	}
	var result codeResponse
	decoder := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid code worker response: %w", err)
	}
	var trailing any
	if err = decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("code worker returned trailing data")
	}
	if result.Error != "" {
		return nil, fmt.Errorf("code execution: %s", result.Error)
	}
	if err = boundedGraphValue(result.Output); err != nil {
		return nil, err
	}
	return result.Output, nil
}
