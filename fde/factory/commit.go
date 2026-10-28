package factory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/fde/workspace"
)

// FactoryCommitRequest records the current project draft as an immutable
// semantic commit. A commit is a design-time checkpoint; it is not a
// production Release and cannot be deployed by itself.
type FactoryCommitRequest struct {
	Branch  string `json:"branch"`
	Message string `json:"message"`
	Actor   string `json:"actor"`
}

type FactoryCommitRecord struct {
	CommitID       string `json:"commit_id"`
	WorkspaceID    string `json:"workspace_id"`
	Branch         string `json:"branch"`
	ParentCommitID string `json:"parent_commit_id,omitempty"`
	Message        string `json:"message"`
	Actor          string `json:"actor,omitempty"`
	Revision       string `json:"revision"`
	Digest         string `json:"digest"`
	CandidateCount int    `json:"candidate_count"`
	RepositorySHA  string `json:"repository_commit,omitempty"`
	CreatedAt      string `json:"created_at"`
}

type factoryCommitManifest struct {
	SchemaVersion  string                    `json:"schema_version"`
	CommitID       string                    `json:"commit_id"`
	WorkspaceID    string                    `json:"workspace_id"`
	Branch         string                    `json:"branch"`
	ParentCommitID string                    `json:"parent_commit_id,omitempty"`
	Message        string                    `json:"message"`
	Actor          string                    `json:"actor,omitempty"`
	Revision       string                    `json:"revision"`
	Digest         string                    `json:"digest"`
	CreatedAt      string                    `json:"created_at"`
	Goal           string                    `json:"goal,omitempty"`
	Candidates     []factoryReleaseCandidate `json:"candidates"`
}

type factoryCommitHashInput struct {
	WorkspaceID    string                    `json:"workspace_id"`
	Branch         string                    `json:"branch"`
	ParentCommitID string                    `json:"parent_commit_id,omitempty"`
	Message        string                    `json:"message"`
	Actor          string                    `json:"actor,omitempty"`
	Revision       string                    `json:"revision"`
	CreatedAt      string                    `json:"created_at"`
	Goal           string                    `json:"goal,omitempty"`
	Candidates     []factoryReleaseCandidate `json:"candidates"`
}

// FactoryCommitService provides a small local semantic history. A repository
// adapter may mirror the immutable manifest to Gitea, but workspace cognition
// remains the source used by the API and by offline development.
type FactoryCommitService struct {
	workspace  *workspace.WorkspaceService
	repository FactoryRepository
}

func NewFactoryCommitService(workspace *workspace.WorkspaceService) *FactoryCommitService {
	return &FactoryCommitService{workspace: workspace}
}

func (s *FactoryCommitService) WithRepository(repository FactoryRepository) *FactoryCommitService {
	if s != nil {
		s.repository = repository
	}
	return s
}

func (s *FactoryCommitService) Commit(ctx context.Context, workspaceID string, req FactoryCommitRequest) (*FactoryCommitRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory commit service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	branch, err := normalizeFactoryBranch(req.Branch)
	if err != nil {
		return nil, err
	}
	draft, err := s.readDraft(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	rawCandidates, err := normalizeFactoryChanges(draft)
	if err != nil {
		return nil, err
	}
	candidates := make([]factoryReleaseCandidate, 0, len(rawCandidates))
	for index, raw := range rawCandidates {
		var candidate factoryReleaseCandidate
		if err := json.Unmarshal(raw, &candidate); err != nil {
			return nil, fmt.Errorf("candidate %d is invalid: %w", index, err)
		}
		if strings.TrimSpace(candidate.ID) == "" {
			return nil, fmt.Errorf("candidate %d has no id", index)
		}
		candidates = append(candidates, candidate)
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })

	parent, err := s.branchHead(ctx, workspaceID, branch)
	if err != nil {
		return nil, err
	}
	message := strings.TrimSpace(req.Message)
	if message == "" {
		message = "保存语义草稿"
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory"
	}
	createdAt := time.Now().UTC().Format(time.RFC3339Nano)
	hashInput := factoryCommitHashInput{
		WorkspaceID: workspaceID, Branch: branch, ParentCommitID: parent,
		Message: message, Actor: actor, Revision: strings.TrimSpace(draft.Revision),
		CreatedAt: createdAt, Goal: strings.TrimSpace(draft.Goal), Candidates: candidates,
	}
	hashBytes, err := json.Marshal(hashInput)
	if err != nil {
		return nil, fmt.Errorf("encode commit hash input: %w", err)
	}
	digestBytes := sha256.Sum256(hashBytes)
	digest := hex.EncodeToString(digestBytes[:])
	commitID := "commit-" + digest[:16]
	manifest := factoryCommitManifest{
		SchemaVersion: "cognitive-factory-commit/1.0",
		CommitID:      commitID, WorkspaceID: workspaceID, Branch: branch,
		ParentCommitID: parent, Message: message, Actor: actor,
		Revision: strings.TrimSpace(draft.Revision), Digest: digest,
		CreatedAt: createdAt, Goal: strings.TrimSpace(draft.Goal), Candidates: candidates,
	}
	encoded, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("encode commit manifest: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "commit:"+commitID, "commit_manifest", string(encoded)); err != nil {
		return nil, err
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "branch:"+branch, "head_commit", commitID); err != nil {
		return nil, err
	}
	repositorySHA := ""
	if s.repository != nil {
		mirrored, mirrorErr := s.repository.CommitRelease(ctx, FactoryRepositoryCommit{
			WorkspaceID: workspaceID, ReleaseID: commitID, Branch: branch,
			Path: "commits/" + commitID + "/manifest.json", Message: message,
			Actor: actor, Content: encoded,
		})
		if mirrorErr != nil {
			return nil, mirrorErr
		}
		repositorySHA = mirrored.CommitSHA
		if repositorySHA != "" {
			if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "commit:"+commitID, "repository_commit", repositorySHA); err != nil {
				return nil, err
			}
		}
	}
	return &FactoryCommitRecord{
		CommitID: commitID, WorkspaceID: workspaceID, Branch: branch,
		ParentCommitID: parent, Message: message, Actor: actor,
		Revision: manifest.Revision, Digest: digest, CandidateCount: len(candidates),
		RepositorySHA: repositorySHA, CreatedAt: createdAt,
	}, nil
}

func (s *FactoryCommitService) Get(ctx context.Context, workspaceID, commitID string) (*FactoryCommitRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory commit service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	commitID = strings.TrimSpace(commitID)
	if workspaceID == "" || commitID == "" {
		return nil, fmt.Errorf("workspace id and commit id are required")
	}
	manifest, err := s.readManifest(ctx, workspaceID, commitID)
	if err != nil {
		return nil, err
	}
	return s.recordFromManifest(ctx, workspaceID, manifest)
}

func (s *FactoryCommitService) List(ctx context.Context, workspaceID, branch string) ([]FactoryCommitRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory commit service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if _, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	}
	branch = strings.TrimSpace(branch)
	rows, err := s.workspace.ListCognitions(ctx, workspaceID, "solution")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryCommitRecord, 0)
	for _, row := range rows {
		if row == nil || !strings.HasPrefix(row.TargetID, "commit:") || row.Key != "commit_manifest" {
			continue
		}
		var manifest factoryCommitManifest
		if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
			return nil, fmt.Errorf("commit %s manifest is invalid: %w", row.TargetID, err)
		}
		if branch != "" && manifest.Branch != branch {
			continue
		}
		record, err := s.recordFromManifest(ctx, workspaceID, &manifest)
		if err != nil {
			return nil, err
		}
		items = append(items, *record)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

func (s *FactoryCommitService) readDraft(ctx context.Context, workspaceID string) (factoryReleaseDraft, error) {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return factoryReleaseDraft{}, err
	}
	for _, row := range rows {
		if row != nil && row.Key == "primitive_draft" {
			var draft factoryReleaseDraft
			if err := json.Unmarshal([]byte(row.Value), &draft); err != nil {
				return factoryReleaseDraft{}, fmt.Errorf("workspace draft is invalid: %w", err)
			}
			return draft, nil
		}
	}
	return factoryReleaseDraft{}, fmt.Errorf("workspace draft is empty")
}

func (s *FactoryCommitService) readManifest(ctx context.Context, workspaceID, commitID string) (*factoryCommitManifest, error) {
	if !strings.HasPrefix(commitID, "commit-") {
		return nil, fmt.Errorf("commit id %s is invalid", commitID)
	}
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "commit:"+commitID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "commit_manifest" {
			continue
		}
		var manifest factoryCommitManifest
		if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
			return nil, fmt.Errorf("commit %s manifest is invalid: %w", commitID, err)
		}
		if manifest.CommitID != commitID || manifest.WorkspaceID != workspaceID {
			return nil, fmt.Errorf("commit %s does not belong to workspace %s", commitID, workspaceID)
		}
		return &manifest, nil
	}
	return nil, fmt.Errorf("commit %s not found in workspace %s", commitID, workspaceID)
}

func (s *FactoryCommitService) recordFromManifest(ctx context.Context, workspaceID string, manifest *factoryCommitManifest) (*FactoryCommitRecord, error) {
	repositorySHA := ""
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "commit:"+manifest.CommitID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row != nil && row.Key == "repository_commit" {
			repositorySHA = row.Value
		}
	}
	return &FactoryCommitRecord{
		CommitID: manifest.CommitID, WorkspaceID: manifest.WorkspaceID,
		Branch: manifest.Branch, ParentCommitID: manifest.ParentCommitID,
		Message: manifest.Message, Actor: manifest.Actor, Revision: manifest.Revision,
		Digest: manifest.Digest, CandidateCount: len(manifest.Candidates),
		RepositorySHA: repositorySHA, CreatedAt: manifest.CreatedAt,
	}, nil
}

func (s *FactoryCommitService) branchHead(ctx context.Context, workspaceID, branch string) (string, error) {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "branch:"+branch)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row != nil && row.Key == "head_commit" {
			return strings.TrimSpace(row.Value), nil
		}
	}
	return "", nil
}

func normalizeFactoryBranch(branch string) (string, error) {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return "main", nil
	}
	if len(branch) > 100 || strings.Contains(branch, "..") || strings.ContainsAny(branch, " ~^:?*[\\\\") || strings.HasPrefix(branch, "/") || strings.HasSuffix(branch, "/") {
		return "", fmt.Errorf("branch name is invalid")
	}
	return branch, nil
}
