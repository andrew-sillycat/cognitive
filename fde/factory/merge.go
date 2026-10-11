package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/fde/workspace"
)

type FactoryMergeRequest struct {
	BaseCommitID   string `json:"base_commit_id"`
	OursCommitID   string `json:"ours_commit_id"`
	TheirsCommitID string `json:"theirs_commit_id"`
	Apply          bool   `json:"apply"`
	Actor          string `json:"actor"`
}

type FactoryMergeConflict struct {
	CandidateID string                   `json:"candidate_id"`
	Reason      string                   `json:"reason"`
	Base        *factoryReleaseCandidate `json:"base,omitempty"`
	Ours        *factoryReleaseCandidate `json:"ours,omitempty"`
	Theirs      *factoryReleaseCandidate `json:"theirs,omitempty"`
}

type FactoryMergeResponse struct {
	WorkspaceID      string                    `json:"workspace_id"`
	BaseCommitID     string                    `json:"base_commit_id"`
	OursCommitID     string                    `json:"ours_commit_id"`
	TheirsCommitID   string                    `json:"theirs_commit_id"`
	Status           string                    `json:"status"` // clean | conflicted
	Applied          bool                      `json:"applied"`
	AppliedAt        string                    `json:"applied_at,omitempty"`
	Actor            string                    `json:"actor,omitempty"`
	MergedCandidates []factoryReleaseCandidate `json:"merged_candidates,omitempty"`
	Conflicts        []FactoryMergeConflict    `json:"conflicts,omitempty"`
}

// FactoryMergeService performs a three-way merge over semantic candidates.
// It never edits a published Release; Apply only updates the design draft.
type FactoryMergeService struct {
	workspace *workspace.WorkspaceService
	commits   *FactoryCommitService
}

func NewFactoryMergeService(workspace *workspace.WorkspaceService, commits *FactoryCommitService) *FactoryMergeService {
	return &FactoryMergeService{workspace: workspace, commits: commits}
}

func (s *FactoryMergeService) Merge(ctx context.Context, workspaceID string, req FactoryMergeRequest) (*FactoryMergeResponse, error) {
	if s == nil || s.workspace == nil || s.commits == nil {
		return nil, fmt.Errorf("factory merge service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		return nil, fmt.Errorf("workspace id is required")
	}
	if _, err := s.workspace.Get(ctx, workspaceID); err != nil {
		return nil, err
	}
	base, err := s.commits.readManifest(ctx, workspaceID, strings.TrimSpace(req.BaseCommitID))
	if err != nil {
		return nil, err
	}
	ours, err := s.commits.readManifest(ctx, workspaceID, strings.TrimSpace(req.OursCommitID))
	if err != nil {
		return nil, err
	}
	theirs, err := s.commits.readManifest(ctx, workspaceID, strings.TrimSpace(req.TheirsCommitID))
	if err != nil {
		return nil, err
	}
	response := &FactoryMergeResponse{
		WorkspaceID: workspaceID, BaseCommitID: base.CommitID, OursCommitID: ours.CommitID, TheirsCommitID: theirs.CommitID,
		Status: "clean", Actor: strings.TrimSpace(req.Actor), MergedCandidates: []factoryReleaseCandidate{}, Conflicts: []FactoryMergeConflict{},
	}
	if response.Actor == "" {
		response.Actor = "cognitive-factory"
	}
	baseByID := candidateIndex(base.Candidates)
	oursByID := candidateIndex(ours.Candidates)
	theirsByID := candidateIndex(theirs.Candidates)
	ids := make(map[string]struct{}, len(baseByID)+len(oursByID)+len(theirsByID))
	for id := range baseByID {
		ids[id] = struct{}{}
	}
	for id := range oursByID {
		ids[id] = struct{}{}
	}
	for id := range theirsByID {
		ids[id] = struct{}{}
	}
	sortedIDs := make([]string, 0, len(ids))
	for id := range ids {
		sortedIDs = append(sortedIDs, id)
	}
	sort.Strings(sortedIDs)
	for _, id := range sortedIDs {
		baseCandidate, baseOK := baseByID[id]
		oursCandidate, oursOK := oursByID[id]
		theirsCandidate, theirsOK := theirsByID[id]
		if candidateEqual(oursOK, &oursCandidate, baseOK, &baseCandidate) {
			if theirsOK {
				response.MergedCandidates = append(response.MergedCandidates, theirsCandidate)
			}
			continue
		}
		if candidateEqual(theirsOK, &theirsCandidate, baseOK, &baseCandidate) {
			if oursOK {
				response.MergedCandidates = append(response.MergedCandidates, oursCandidate)
			}
			continue
		}
		if candidateEqual(oursOK, &oursCandidate, theirsOK, &theirsCandidate) {
			if oursOK {
				response.MergedCandidates = append(response.MergedCandidates, oursCandidate)
			}
			continue
		}
		response.Status = "conflicted"
		response.Conflicts = append(response.Conflicts, FactoryMergeConflict{
			CandidateID: id, Reason: "双方都修改了同一个语义原语，结果不同，需要人工决定",
			Base: candidatePtr(baseOK, baseCandidate), Ours: candidatePtr(oursOK, oursCandidate), Theirs: candidatePtr(theirsOK, theirsCandidate),
		})
	}
	if response.Status == "conflicted" || !req.Apply {
		return response, nil
	}
	mergedDraft := factoryReleaseDraft{Goal: strings.TrimSpace(fmt.Sprint(ours.Goal)), Request: strings.TrimSpace(fmt.Sprint(ours.Goal)), Status: "draft", Revision: ours.Revision}
	if mergedDraft.Goal == "" {
		mergedDraft.Goal = strings.TrimSpace(fmt.Sprint(theirs.Goal))
		mergedDraft.Request = mergedDraft.Goal
	}
	mergedDraft.Candidates = make([]json.RawMessage, 0, len(response.MergedCandidates))
	for _, candidate := range response.MergedCandidates {
		raw, marshalErr := json.Marshal(candidate)
		if marshalErr != nil {
			return nil, fmt.Errorf("encode merged candidate %s: %w", candidate.ID, marshalErr)
		}
		mergedDraft.Candidates = append(mergedDraft.Candidates, raw)
	}
	encoded, err := json.Marshal(mergedDraft)
	if err != nil {
		return nil, fmt.Errorf("encode merged draft: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "solution", "draft", "primitive_draft", string(encoded)); err != nil {
		return nil, err
	}
	response.Applied = true
	response.AppliedAt = time.Now().UTC().Format(time.RFC3339)
	return response, nil
}

func candidateIndex(candidates []factoryReleaseCandidate) map[string]factoryReleaseCandidate {
	result := make(map[string]factoryReleaseCandidate, len(candidates))
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.ID) != "" {
			result[candidate.ID] = candidate
		}
	}
	return result
}

func candidateEqual(leftOK bool, left *factoryReleaseCandidate, rightOK bool, right *factoryReleaseCandidate) bool {
	if leftOK != rightOK {
		return false
	}
	if !leftOK {
		return true
	}
	leftRaw, leftErr := json.Marshal(left)
	rightRaw, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftRaw) == string(rightRaw)
}

func candidatePtr(ok bool, candidate factoryReleaseCandidate) *factoryReleaseCandidate {
	if !ok {
		return nil
	}
	copy := candidate
	return &copy
}
