package factory

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// FactoryRepositoryCommit is the immutable release artifact sent to the
// repository service. The repository owns history; CognitiveFactory owns the
// semantic content and the release decision.
type FactoryRepositoryCommit struct {
	WorkspaceID string
	ReleaseID   string
	Branch      string
	Path        string
	Message     string
	Actor       string
	Content     []byte
}

type FactoryRepositoryCommitResult struct {
	CommitSHA string
	Path      string
	Branch    string
}

// FactoryRepository is deliberately small so a local Git adapter or another
// repository service can be added without changing release semantics.
type FactoryRepository interface {
	CommitRelease(context.Context, FactoryRepositoryCommit) (FactoryRepositoryCommitResult, error)
}

type GiteaRepositoryConfig struct {
	BaseURL string
	Token   string
	Owner   string
	Repo    string
	Branch  string
	Client  *http.Client
}

// FactoryRepositoryStatus is a safe, non-secret projection of the repository
// connection. It intentionally never contains the access token.
type FactoryRepositoryStatus struct {
	Provider   string `json:"provider"`
	Configured bool   `json:"configured"`
	BaseURL    string `json:"base_url,omitempty"`
	Owner      string `json:"owner,omitempty"`
	Repository string `json:"repository,omitempty"`
	Branch     string `json:"branch,omitempty"`
}

// FactoryRepositoryDescriptor is optional control-plane metadata exposed to
// the settings UI. Release and commit paths still depend only on
// FactoryRepository, so a status failure cannot change release semantics.
type FactoryRepositoryDescriptor interface {
	Status() FactoryRepositoryStatus
}

// GiteaRepository writes one canonical release manifest per release through
// Gitea's contents API. Gitea stays an infrastructure service; callers never need to
// know its URL or credentials.
type GiteaRepository struct {
	baseURL *url.URL
	token   string
	owner   string
	repo    string
	branch  string
	client  *http.Client
}

func (r *GiteaRepository) Status() FactoryRepositoryStatus {
	if r == nil || r.baseURL == nil {
		return FactoryRepositoryStatus{Provider: "gitea", Configured: false}
	}
	return FactoryRepositoryStatus{
		Provider:   "gitea",
		Configured: true,
		BaseURL:    strings.TrimRight(r.baseURL.String(), "/"),
		Owner:      r.owner,
		Repository: r.repo,
		Branch:     r.branch,
	}
}

func NewGiteaRepository(config GiteaRepositoryConfig) (*GiteaRepository, error) {
	base := strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("gitea base url is invalid")
	}
	if strings.TrimSpace(config.Token) == "" {
		return nil, fmt.Errorf("gitea token is required")
	}
	if strings.TrimSpace(config.Owner) == "" || strings.TrimSpace(config.Repo) == "" {
		return nil, fmt.Errorf("gitea owner and repo are required")
	}
	branch := strings.TrimSpace(config.Branch)
	if branch == "" {
		branch = "main"
	}
	client := config.Client
	if client == nil {
		client = http.DefaultClient
	}
	return &GiteaRepository{
		baseURL: parsed,
		token:   strings.TrimSpace(config.Token),
		owner:   strings.TrimSpace(config.Owner),
		repo:    strings.TrimSpace(config.Repo),
		branch:  branch,
		client:  client,
	}, nil
}

func (r *GiteaRepository) CommitRelease(ctx context.Context, commit FactoryRepositoryCommit) (FactoryRepositoryCommitResult, error) {
	if r == nil {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("gitea repository is not configured")
	}
	branch := strings.TrimSpace(commit.Branch)
	if branch == "" {
		branch = r.branch
	}
	path := strings.Trim(strings.TrimSpace(commit.Path), "/")
	if path == "" {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("repository path is required")
	}
	message := strings.TrimSpace(commit.Message)
	if message == "" {
		message = "Publish CognitiveFactory release"
	}

	fileURL := r.contentsURL(path)
	file, status, err := r.getFile(ctx, fileURL, branch)
	if err != nil {
		return FactoryRepositoryCommitResult{}, err
	}

	body := map[string]any{
		"branch":  branch,
		"message": message,
		"content": base64.StdEncoding.EncodeToString(commit.Content),
	}
	method := http.MethodPost
	if status == http.StatusOK {
		method = http.MethodPut
		body["sha"] = file.SHA
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("encode gitea contents request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, fileURL, bytes.NewReader(encoded))
	if err != nil {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("create gitea contents request: %w", err)
	}
	req.Header.Set("Authorization", "token "+r.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("gitea contents request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return FactoryRepositoryCommitResult{}, giteaResponseError(resp)
	}
	var result struct {
		Commit struct {
			SHA string `json:"sha"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("decode gitea commit response: %w", err)
	}
	if strings.TrimSpace(result.Commit.SHA) == "" {
		return FactoryRepositoryCommitResult{}, fmt.Errorf("gitea commit response did not contain a commit sha")
	}
	return FactoryRepositoryCommitResult{CommitSHA: result.Commit.SHA, Path: path, Branch: branch}, nil
}

type giteaFile struct {
	SHA string `json:"sha"`
}

func (r *GiteaRepository) getFile(ctx context.Context, fileURL, branch string) (giteaFile, int, error) {
	parsed, err := url.Parse(fileURL)
	if err != nil {
		return giteaFile{}, 0, err
	}
	query := parsed.Query()
	query.Set("ref", branch)
	parsed.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return giteaFile{}, 0, fmt.Errorf("create gitea file request: %w", err)
	}
	req.Header.Set("Authorization", "token "+r.token)
	resp, err := r.client.Do(req)
	if err != nil {
		return giteaFile{}, 0, fmt.Errorf("gitea file request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return giteaFile{}, resp.StatusCode, nil
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return giteaFile{}, resp.StatusCode, giteaResponseError(resp)
	}
	var file giteaFile
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&file); err != nil {
		return giteaFile{}, resp.StatusCode, fmt.Errorf("decode gitea file response: %w", err)
	}
	if strings.TrimSpace(file.SHA) == "" {
		return giteaFile{}, resp.StatusCode, fmt.Errorf("gitea file response did not contain a sha")
	}
	return file, resp.StatusCode, nil
}

func (r *GiteaRepository) contentsURL(path string) string {
	segments := []string{"api", "v1", "repos", r.owner, r.repo, "contents"}
	segments = append(segments, strings.Split(path, "/")...)
	encoded := make([]string, 0, len(segments))
	for _, segment := range segments {
		encoded = append(encoded, url.PathEscape(segment))
	}
	base := *r.baseURL
	base.Path = strings.TrimRight(base.Path, "/") + "/" + strings.Join(encoded, "/")
	base.RawQuery = ""
	return base.String()
}

func giteaResponseError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	message := strings.TrimSpace(string(body))
	if message == "" {
		message = resp.Status
	}
	return fmt.Errorf("gitea api returned %s: %s", resp.Status, message)
}
