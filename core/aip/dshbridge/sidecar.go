// Package dshbridge supervises and communicates with the local DeepSeek Harness
// (@deepseek-ai/dsh / Cordis) Ontology Agent runtime process.
//
// Cognitive retains 100% ownership of Ontology definitions, Function/Rule evaluation,
// compiled SKILL.md contracts, and Action validation gates; DeepSeek Harness runs the
// Agent Core Runtime (AgentLoop + SessionStore + SkillFileSystem + MCP JSON-RPC client)
// in an isolated loopback child process with zero shell or filesystem-write tools.
package dshbridge

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var (
	ErrDSHUnavailable = errors.New("deepseek harness runtime unavailable")
	ErrNoApprovedLLM  = errors.New("no approved non-floating LLM route configured for DSH")
)

type ApprovedModel struct {
	Provider       string `json:"provider"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	BaseURL        string `json:"baseURL"`
	APIKey         string `json:"apiKey,omitempty"`
	ContextWindow  int    `json:"contextWindow,omitempty"`
	MaxTokens      int    `json:"maxTokens,omitempty"`
	TimeoutMS      int    `json:"timeoutMs,omitempty"`
	EnableThinking bool   `json:"enableThinking,omitempty"`
	Live           bool   `json:"-"`
}

type PublicModelInfo struct {
	Provider      string `json:"provider"`
	ID            string `json:"id"`
	Name          string `json:"name"`
	ModelRef      string `json:"model_ref"`
	ContextWindow int    `json:"context_window,omitempty"`
	Live          bool   `json:"live"`
}

type CompiledSkillPack struct {
	SkillID      string `json:"skillId"`
	DSHSkillName string `json:"dshSkillName"`
	SkillMD      string `json:"skillMd"`
	BundleDigest string `json:"bundleDigest"`
}

type PriorTurn struct {
	User      string `json:"user"`
	Assistant string `json:"assistant"`
}

type TurnRequest struct {
	SessionID          string              `json:"sessionId"`
	Provider           string              `json:"provider"`
	Model              string              `json:"model"`
	MCPEndpointURL     string              `json:"mcpEndpointUrl"`
	MCPBearerToken     string              `json:"mcpBearerToken"`
	MCPServerName      string              `json:"mcpServerName,omitempty"`
	AllowedMCPTools    []string            `json:"allowedMcpTools,omitempty"`
	SkillPacks         []CompiledSkillPack `json:"skillPacks,omitempty"`
	PriorTurns         []PriorTurn         `json:"priorTurns,omitempty"`
	PageContextSummary string              `json:"pageContextSummary,omitempty"`
	Message            string              `json:"message"`
	MaxSteps           int                 `json:"maxSteps,omitempty"`
	TimeoutMS          int                 `json:"timeoutMs,omitempty"`
}

type TrajectoryStep struct {
	Step          int    `json:"step"`
	CallID        string `json:"callId"`
	DSHToolName   string `json:"dshToolName"`
	RawToolName   string `json:"rawToolName"`
	Kind          string `json:"kind"`
	ArgumentsJSON string `json:"argumentsJson"`
	OutputText    string `json:"outputText"`
	IsError       bool   `json:"isError"`
	DurationMS    int64  `json:"durationMs"`
}

type TokenUsage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
	TotalTokens  int `json:"totalTokens"`
}

type TurnResult struct {
	SessionID        string           `json:"sessionId"`
	Runtime          string           `json:"runtime"`
	Engine           string           `json:"engine"`
	Provider         string           `json:"provider"`
	Model            string           `json:"model"`
	TurnEndKind      string           `json:"turnEndKind"`
	ErrorMessage     string           `json:"errorMessage,omitempty"`
	Answer           string           `json:"answer"`
	Reasoning        string           `json:"reasoning,omitempty"`
	StepCount        int              `json:"stepCount"`
	MountedMCPTools  []string         `json:"mountedMcpTools"`
	DiscoveredSkills []string         `json:"discoveredSkills"`
	ActivatedSkills  []string         `json:"activatedSkills"`
	Trajectory       []TrajectoryStep `json:"trajectory"`
	Usage            TokenUsage       `json:"usage"`
	DurationMS       int64            `json:"durationMs"`
}

type Config struct {
	DSHRoot     string
	NodePath    string
	ToolsDir    string
	ExternalURL string
	Secret      string
	Models      []ApprovedModel
	ProbeLive   bool
}

type Supervisor struct {
	mu          sync.Mutex
	dshRoot     string
	nodePath    string
	toolsDir    string
	externalURL string
	secret      string
	models      []ApprovedModel
	client      *http.Client

	cmd     *exec.Cmd
	baseURL string
	closed  bool
}

func IsFloatingModelID(id string) bool {
	clean := strings.ToLower(strings.TrimSpace(id))
	return clean == "" || clean == "auto" || clean == "latest" ||
		strings.HasSuffix(clean, "/auto") || strings.HasSuffix(clean, ":latest")
}

func NewSupervisor(cfg Config) *Supervisor {
	dshRoot := strings.TrimSpace(cfg.DSHRoot)
	if dshRoot == "" {
		dshRoot = discoverDSHRoot()
	}
	nodePath := strings.TrimSpace(cfg.NodePath)
	if nodePath == "" {
		nodePath = discoverNodeBinary()
	}
	toolsDir := strings.TrimSpace(cfg.ToolsDir)
	if toolsDir == "" {
		toolsDir = discoverToolsDir()
	}
	secret := strings.TrimSpace(cfg.Secret)
	if secret == "" {
		var raw [32]byte
		_, _ = rand.Read(raw[:])
		secret = hex.EncodeToString(raw[:])
	}

	var filtered []ApprovedModel
	seen := map[string]bool{}
	for _, m := range cfg.Models {
		m.Provider = strings.TrimSpace(m.Provider)
		m.ID = strings.TrimSpace(m.ID)
		m.BaseURL = strings.TrimRight(strings.TrimSpace(m.BaseURL), "/")
		if m.Provider == "" {
			m.Provider = "cognitive-gateway"
		}
		if IsFloatingModelID(m.ID) || m.BaseURL == "" {
			continue
		}
		key := m.Provider + "/" + m.ID
		if seen[key] {
			continue
		}
		seen[key] = true
		if m.Name == "" {
			m.Name = m.ID
		}
		m.Live = true
		filtered = append(filtered, m)
	}

	if cfg.ProbeLive && len(filtered) > 0 {
		probeEndpointLiveness(filtered)
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Supervisor{
		dshRoot:     dshRoot,
		nodePath:    nodePath,
		toolsDir:    toolsDir,
		externalURL: strings.TrimRight(strings.TrimSpace(cfg.ExternalURL), "/"),
		secret:      secret,
		models:      filtered,
		client:      &http.Client{Transport: transport, Timeout: 180 * time.Second},
	}
}

func probeEndpointLiveness(models []ApprovedModel) {
	byBase := map[string]bool{}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	probeClient := &http.Client{Transport: transport, Timeout: 1500 * time.Millisecond}

	for i := range models {
		base := models[i].BaseURL
		live, checked := byBase[base]
		if !checked {
			req, err := http.NewRequest(http.MethodGet, base+"/models", nil)
			if err == nil {
				if models[i].APIKey != "" {
					req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(models[i].APIKey))
				}
				resp, doErr := probeClient.Do(req)
				if doErr == nil {
					_ = resp.Body.Close()
					live = resp.StatusCode >= 200 && resp.StatusCode < 500
				}
			}
			byBase[base] = live
		}
		models[i].Live = live
	}
}

func (s *Supervisor) RuntimeAvailable() bool {
	if s == nil {
		return false
	}
	if s.externalURL != "" {
		return true
	}
	if s.dshRoot == "" || s.nodePath == "" || s.toolsDir == "" {
		return false
	}
	_, err1 := os.Stat(filepath.Join(s.dshRoot, "package.json"))
	_, err2 := os.Stat(filepath.Join(s.toolsDir, "server.mts"))
	return err1 == nil && err2 == nil
}

func (s *Supervisor) PublicModels() []PublicModelInfo {
	if s == nil {
		return nil
	}
	out := make([]PublicModelInfo, 0, len(s.models))
	for _, m := range s.models {
		out = append(out, PublicModelInfo{
			Provider:      m.Provider,
			ID:            m.ID,
			Name:          m.Name,
			ModelRef:      m.Provider + "/" + m.ID,
			ContextWindow: m.ContextWindow,
			Live:          m.Live,
		})
	}
	return out
}

func (s *Supervisor) DefaultModel() (ApprovedModel, bool) {
	if s == nil || len(s.models) == 0 {
		return ApprovedModel{}, false
	}
	for _, m := range s.models {
		if m.Live {
			return m, true
		}
	}
	return s.models[0], true
}

func (s *Supervisor) ResolveModel(requested string) (ApprovedModel, bool) {
	if s == nil || len(s.models) == 0 {
		return ApprovedModel{}, false
	}
	clean := strings.TrimSpace(requested)
	if clean == "" {
		return s.DefaultModel()
	}
	if IsFloatingModelID(clean) {
		return ApprovedModel{}, false
	}
	for _, m := range s.models {
		if clean == m.ID || clean == m.Provider+"/"+m.ID {
			return m, true
		}
	}
	return ApprovedModel{}, false
}

func (s *Supervisor) ModelAvailable() bool {
	if s == nil || !s.RuntimeAvailable() || len(s.models) == 0 {
		return false
	}
	for _, m := range s.models {
		if m.Live {
			return true
		}
	}
	return false
}

func (s *Supervisor) ensureStarted(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return "", ErrDSHUnavailable
	}
	if s.externalURL != "" {
		return s.externalURL, nil
	}
	if s.baseURL != "" && s.cmd != nil && s.cmd.ProcessState == nil {
		if s.healthLocked(ctx, s.baseURL) {
			return s.baseURL, nil
		}
		_ = s.cmd.Process.Kill()
		_, _ = s.cmd.Process.Wait()
		s.cmd = nil
		s.baseURL = ""
	}

	if !s.RuntimeAvailable() {
		return "", ErrDSHUnavailable
	}

	cfgFile, err := os.CreateTemp("", "cog-dsh-bridge-*.json")
	if err != nil {
		return "", err
	}
	cfgPath := cfgFile.Name()
	_ = os.Chmod(cfgPath, 0o600)
	startupPayload := map[string]any{
		"port":         0,
		"bridgeSecret": s.secret,
		"models":       s.models,
	}
	encErr := json.NewEncoder(cfgFile).Encode(startupPayload)
	_ = cfgFile.Close()
	if encErr != nil {
		_ = os.Remove(cfgPath)
		return "", encErr
	}
	defer os.Remove(cfgPath)

	loaderScript := filepath.Join(s.toolsDir, "dsh-loader.mjs")
	serverScript := filepath.Join(s.toolsDir, "server.mts")
	cmd := exec.Command(
		s.nodePath,
		"--import", loaderScript,
		"--import", "tsx/esm",
		serverScript,
	)
	cmd.Dir = s.dshRoot
	cmd.Env = append(os.Environ(),
		"COGNITIVE_DSH_ROOT="+s.dshRoot,
		"COGNITIVE_DSH_CONFIG_FILE="+cfgPath,
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("%w: start DSH node sidecar: %v", ErrDSHUnavailable, err)
	}

	type readyMsg struct {
		Ready bool `json:"ready"`
		Port  int  `json:"port"`
	}
	readyCh := make(chan readyMsg, 1)
	errCh := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.HasPrefix(line, "{") {
				continue
			}
			var msg readyMsg
			if json.Unmarshal([]byte(line), &msg) == nil && msg.Ready && msg.Port > 0 {
				readyCh <- msg
				// Keep draining stdout so child never blocks on pipe writes
				_, _ = io.Copy(io.Discard, stdout)
				return
			}
		}
		errCh <- fmt.Errorf("DSH sidecar exited before handshake: %s", strings.TrimSpace(stderrBuf.String()))
	}()

	select {
	case msg := <-readyCh:
		s.cmd = cmd
		s.baseURL = fmt.Sprintf("http://127.0.0.1:%d", msg.Port)
		return s.baseURL, nil
	case err := <-errCh:
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return "", fmt.Errorf("%w: %v", ErrDSHUnavailable, err)
	case <-time.After(15 * time.Second):
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return "", fmt.Errorf("%w: DSH sidecar startup timed out", ErrDSHUnavailable)
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return "", ctx.Err()
	}
}

func (s *Supervisor) healthLocked(ctx context.Context, baseURL string) bool {
	hCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(hCtx, http.MethodGet, baseURL+"/v1/health", nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-DSH-Bridge-Secret", s.secret)
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (s *Supervisor) RunTurn(ctx context.Context, req TurnRequest) (*TurnResult, error) {
	if s == nil {
		return nil, ErrDSHUnavailable
	}
	baseURL, err := s.ensureStarted(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/turns", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-DSH-Bridge-Secret", s.secret)

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDSHUnavailable, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		var errPayload struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &errPayload)
		return nil, fmt.Errorf("%w: status %d: %s", ErrDSHUnavailable, resp.StatusCode, errPayload.Message)
	}
	var out TurnResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Supervisor) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_, _ = s.cmd.Process.Wait()
		s.cmd = nil
		s.baseURL = ""
	}
	return nil
}

func discoverDSHRoot() string {
	candidates := []string{
		os.Getenv("COGNITIVE_DSH_ROOT"),
		os.Getenv("DSH_ROOT"),
		"../../harness/deepseek-harness",
		"../../../3RD项目/harness/deepseek-harness",
		"../../3RD项目/harness/deepseek-harness",
		"/Users/andredw/workspace/3RD项目/harness/deepseek-harness",
	}
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if info, statErr := os.Stat(filepath.Join(abs, "package.json")); statErr == nil && !info.IsDir() {
			return abs
		}
	}
	return ""
}

func discoverNodeBinary() string {
	candidates := []string{
		os.Getenv("COGNITIVE_DSH_NODE"),
		os.Getenv("DSH_NODE"),
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".local", "bin", "node"))
	}
	candidates = append(candidates, "/opt/homebrew/bin/node", "/usr/local/bin/node")
	if lp, err := exec.LookPath("node"); err == nil {
		candidates = append(candidates, lp)
	}
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func discoverToolsDir() string {
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		// core/aip/dshbridge/sidecar.go -> core/tools/deepseek-harness
		candidate := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", "..", "tools", "deepseek-harness"))
		if info, err := os.Stat(filepath.Join(candidate, "server.mts")); err == nil && !info.IsDir() {
			return candidate
		}
	}
	if abs, err := filepath.Abs("tools/deepseek-harness"); err == nil {
		if info, statErr := os.Stat(filepath.Join(abs, "server.mts")); statErr == nil && !info.IsDir() {
			return abs
		}
	}
	return ""
}
