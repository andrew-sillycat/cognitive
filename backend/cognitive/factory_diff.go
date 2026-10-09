package cognitive

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type FactoryDiffItem struct {
	ID     string                   `json:"id"`
	Title  string                   `json:"title"`
	Kind   string                   `json:"kind"`
	Status string                   `json:"status"` // added | changed | removed
	State  string                   `json:"state,omitempty"`
	Source string                   `json:"source,omitempty"`
	Detail string                   `json:"detail"`
	Before *factoryReleaseCandidate `json:"before,omitempty"`
	After  *factoryReleaseCandidate `json:"after,omitempty"`
}

type FactoryDiffResponse struct {
	WorkspaceID     string            `json:"workspace_id"`
	BaseReleaseID   string            `json:"base_release_id,omitempty"`
	TargetReleaseID string            `json:"target_release_id,omitempty"`
	BaseCommitID    string            `json:"base_commit_id,omitempty"`
	TargetCommitID  string            `json:"target_commit_id,omitempty"`
	BaseRevision    string            `json:"base_revision,omitempty"`
	Revision        string            `json:"revision"`
	Added           int               `json:"added"`
	Changed         int               `json:"changed"`
	Removed         int               `json:"removed"`
	Items           []FactoryDiffItem `json:"items"`
}

type factoryReleaseManifest struct {
	Revision   string                    `json:"revision"`
	Candidates []factoryReleaseCandidate `json:"candidates"`
}

type FactoryDiffService struct {
	workspace *WorkspaceService
}

func NewFactoryDiffService(workspace *WorkspaceService) *FactoryDiffService {
	return &FactoryDiffService{workspace: workspace}
}

func (s *FactoryDiffService) Diff(ctx context.Context, workspaceID string) (*FactoryDiffResponse, error) {
	return s.Compare(ctx, workspaceID, "", "")
}

// Compare reads fixed releases when IDs are supplied. Empty target selects the
// draft; empty base selects its active release. Published pairs never read draft.
func (s *FactoryDiffService) Compare(ctx context.Context, workspaceID, baseReleaseID, targetReleaseID string) (*FactoryDiffResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory diff service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if ws, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	} else if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}

	baseReleaseID = strings.TrimSpace(baseReleaseID)
	targetReleaseID = strings.TrimSpace(targetReleaseID)
	if targetReleaseID != "" && baseReleaseID == "" {
		return nil, fmt.Errorf("base_release_id is required when comparing published releases")
	}
	result := &FactoryDiffResponse{WorkspaceID: workspaceID, BaseReleaseID: baseReleaseID, TargetReleaseID: targetReleaseID, Items: []FactoryDiffItem{}}
	current := map[string]factoryReleaseCandidate{}
	if targetReleaseID != "" {
		manifest, err := s.readManifest(ctx, workspaceID, targetReleaseID)
		if err != nil {
			return nil, err
		}
		result.Revision = manifest.Revision
		for _, candidate := range manifest.Candidates {
			current[candidate.ID] = candidate
		}
	} else {
		draftRows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", "draft")
		if err != nil {
			return nil, err
		}
		var draft factoryReleaseDraft
		var activeReleaseID string
		for _, row := range draftRows {
			if row == nil {
				continue
			}
			switch row.Key {
			case "primitive_draft":
				if err := json.Unmarshal([]byte(row.Value), &draft); err != nil {
					return nil, fmt.Errorf("workspace draft is invalid: %w", err)
				}
			case "active_release":
				activeReleaseID = strings.TrimSpace(row.Value)
			}
		}
		result.Revision = strings.TrimSpace(draft.Revision)

		if strings.TrimSpace(draft.Status) == "" && len(draft.Candidates) == 0 && len(draft.Changes) == 0 {
			// An empty draft is a valid starting point and yields an empty diff.
		} else {
			rawCandidates, normalizeErr := normalizeFactoryChanges(draft)
			if normalizeErr != nil {
				return nil, normalizeErr
			}
			for index, raw := range rawCandidates {
				var candidate factoryReleaseCandidate
				if err := json.Unmarshal(raw, &candidate); err != nil {
					return nil, fmt.Errorf("candidate %d is invalid: %w", index, err)
				}
				id := strings.TrimSpace(candidate.ID)
				if id == "" || strings.EqualFold(strings.TrimSpace(candidate.State), "rejected") {
					continue
				}
				current[id] = candidate
			}
		}
		if result.BaseReleaseID == "" {
			result.BaseReleaseID = activeReleaseID
		}
	}

	base := map[string]factoryReleaseCandidate{}
	if result.BaseReleaseID != "" {
		manifest, err := s.readManifest(ctx, workspaceID, result.BaseReleaseID)
		if err != nil {
			return nil, err
		}
		result.BaseRevision = manifest.Revision
		for _, candidate := range manifest.Candidates {
			base[candidate.ID] = candidate
		}
	}

	for id, candidate := range current {
		previous, exists := base[id]
		if !exists {
			result.Added++
			item := diffItem(candidate, "added", "目标版本新增定义")
			item.After = &candidate
			result.Items = append(result.Items, item)
			continue
		}
		if !reflect.DeepEqual(candidate, previous) {
			result.Changed++
			item := diffItem(candidate, "changed", "定义或来源发生变化")
			item.Before, item.After = &previous, &candidate
			result.Items = append(result.Items, item)
		}
	}
	for id, candidate := range base {
		if _, exists := current[id]; !exists {
			result.Removed++
			item := diffItem(candidate, "removed", "基线定义在目标版本中不存在")
			item.Before = &candidate
			result.Items = append(result.Items, item)
		}
	}
	sort.Slice(result.Items, func(i, j int) bool { return result.Items[i].ID < result.Items[j].ID })
	return result, nil
}

// CompareCommits compares two immutable design-time commits. Commits are
// separate from Releases: a commit can be reviewed and compared, while only a
// validated and approved Release can be deployed.
func (s *FactoryDiffService) CompareCommits(ctx context.Context, workspaceID, baseCommitID, targetCommitID string) (*FactoryDiffResponse, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory diff service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	baseCommitID = strings.TrimSpace(baseCommitID)
	targetCommitID = strings.TrimSpace(targetCommitID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if baseCommitID == "" || targetCommitID == "" {
		return nil, fmt.Errorf("base_commit_id and target_commit_id are required")
	}
	if ws, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	} else if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	base, err := s.readCommitManifest(ctx, workspaceID, baseCommitID)
	if err != nil {
		return nil, err
	}
	target, err := s.readCommitManifest(ctx, workspaceID, targetCommitID)
	if err != nil {
		return nil, err
	}
	result := &FactoryDiffResponse{
		WorkspaceID: workspaceID, BaseCommitID: baseCommitID, TargetCommitID: targetCommitID,
		BaseRevision: base.Revision, Revision: target.Revision, Items: []FactoryDiffItem{},
	}
	compareFactoryCandidates(result, base.Candidates, target.Candidates)
	return result, nil
}

func compareFactoryCandidates(result *FactoryDiffResponse, baseCandidates, targetCandidates []factoryReleaseCandidate) {
	base := make(map[string]factoryReleaseCandidate, len(baseCandidates))
	for _, candidate := range baseCandidates {
		base[candidate.ID] = candidate
	}
	current := make(map[string]factoryReleaseCandidate, len(targetCandidates))
	for _, candidate := range targetCandidates {
		current[candidate.ID] = candidate
	}
	for id, candidate := range current {
		previous, exists := base[id]
		if !exists {
			result.Added++
			item := diffItem(candidate, "added", "目标提交新增定义")
			item.After = &candidate
			result.Items = append(result.Items, item)
			continue
		}
		if !reflect.DeepEqual(candidate, previous) {
			result.Changed++
			item := diffItem(candidate, "changed", "提交中的定义或来源发生变化")
			item.Before, item.After = &previous, &candidate
			result.Items = append(result.Items, item)
		}
	}
	for id, candidate := range base {
		if _, exists := current[id]; !exists {
			result.Removed++
			item := diffItem(candidate, "removed", "基线提交中的定义在目标提交中不存在")
			item.Before = &candidate
			result.Items = append(result.Items, item)
		}
	}
	sort.Slice(result.Items, func(i, j int) bool { return result.Items[i].ID < result.Items[j].ID })
}

func (s *FactoryDiffService) readCommitManifest(ctx context.Context, workspaceID, commitID string) (*factoryCommitManifest, error) {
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

func (s *FactoryDiffService) readManifest(ctx context.Context, workspaceID, releaseID string) (*factoryReleaseManifest, error) {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", releaseID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "release_manifest" {
			continue
		}
		var manifest factoryReleaseManifest
		if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
			return nil, fmt.Errorf("release %s manifest is invalid: %w", releaseID, err)
		}
		return &manifest, nil
	}
	return nil, fmt.Errorf("release %s not found in workspace %s", releaseID, workspaceID)
}

func diffItem(candidate factoryReleaseCandidate, status, detail string) FactoryDiffItem {
	return FactoryDiffItem{ID: candidate.ID, Title: candidate.Title, Kind: candidate.Kind, Status: status, State: candidate.State, Source: candidate.Source, Detail: detail}
}
