package transport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/sceneview"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// SealedArtifactReportItem captures a verified material entry in a reconstructed
// sealed due-diligence report.
type SealedArtifactReportItem struct {
	ArtifactID       string `json:"artifact_id"`
	MaterialCode     string `json:"material_code"`
	ContentHash      string `json:"content_hash"`
	Status           string `json:"status"`
	VerifiedBy       string `json:"verified_by,omitempty"`
	ReadbackVerified bool   `json:"readback_verified"`
}

// SealedActionReplayItem captures a formal committed action automatically
// reconstructed and re-evaluated from action_log.decision_basis without any
// caller-supplied inputs.
type SealedActionReplayItem struct {
	LogID                   string                      `json:"log_id"`
	TxSeq                   int64                       `json:"tx_seq"`
	ActionID                string                      `json:"action_id"`
	ActionName              string                      `json:"action_name"`
	ActionVersion           string                      `json:"action_version"`
	PinnedModelVersion      string                      `json:"pinned_model_version"`
	ProposalID              string                      `json:"proposal_id"`
	Approver                string                      `json:"approver"`
	PinnedRuleID            string                      `json:"pinned_rule_id"`
	PinnedRuleVersion       string                      `json:"pinned_rule_version"`
	RecoveredInputsBefore   map[string]any              `json:"recovered_inputs_before"`
	RecoveredInputsAfter    map[string]any              `json:"recovered_inputs_after"`
	HistoricalBeforeMatched bool                        `json:"historical_before_matched"`
	HistoricalAfterMatched  bool                        `json:"historical_after_matched"`
	Evidence                operational.SourceAnchorRef `json:"evidence"`
	Changeset               json.RawMessage             `json:"changeset"`
}

// SealedCaseReport is the deterministic, immutable report body reconstructed
// exclusively from the sealed case ledger, verified artifact blobs, and
// immutable rule snapshots. Its SHA-256 ReportDigest must remain invariant
// across later ontology model-pack or rule upgrades.
type SealedCaseReport struct {
	CaseID               string                     `json:"case_id"`
	TenantID             string                     `json:"tenant_id"`
	BranchOrgID          string                     `json:"branch_org_id"`
	SubjectEntityID      string                     `json:"subject_entity_id"`
	Title                string                     `json:"title"`
	OwnerActorID         string                     `json:"owner_actor_id"`
	ReviewerActorID      string                     `json:"reviewer_actor_id"`
	SealedModelVersion   string                     `json:"sealed_model_version"`
	SealedSnapshotDigest string                     `json:"sealed_snapshot_digest"`
	Artifacts            []SealedArtifactReportItem `json:"artifacts"`
	AcceptedProposalIDs  []string                   `json:"accepted_proposal_ids"`
	Actions              []SealedActionReplayItem   `json:"actions"`
}

// SealedRuleDriftItem explains how the currently active rule version differs
// from the historical version pinned at seal time, without mutating the report.
type SealedRuleDriftItem struct {
	ActionLogID            string               `json:"action_log_id"`
	RuleID                 string               `json:"rule_id"`
	PinnedVersion          string               `json:"pinned_version"`
	ActiveVersion          string               `json:"active_version"`
	HistoricalAfterMatched bool                 `json:"historical_after_matched"`
	ActiveAfterMatched     bool                 `json:"active_after_matched"`
	JudgmentChanged        bool                 `json:"judgment_changed"`
	DefinitionDiffs        []logicassets.Change `json:"definition_diffs,omitempty"`
}

// SealedEnvironmentDrift summarizes post-seal model and rule evolution relative
// to the immutable sealed report.
type SealedEnvironmentDrift struct {
	SealedModelVersion string                `json:"sealed_model_version"`
	ActiveModelVersion string                `json:"active_model_version,omitempty"`
	ModelUpgraded      bool                  `json:"model_upgraded"`
	RuleComparisons    []SealedRuleDriftItem `json:"rule_comparisons,omitempty"`
}

type SealedCaseReportResponse struct {
	ReportDigest     string                  `json:"report_digest"`
	SealVerified     bool                    `json:"seal_verified"`
	Report           SealedCaseReport        `json:"report"`
	EnvironmentDrift *SealedEnvironmentDrift `json:"environment_drift,omitempty"`
}

func (s *server) handleSealedCaseReport(w http.ResponseWriter, r *http.Request, caseID string) {
	ctx := r.Context()
	tenantID := resolveAuthenticatedTenant(r, r.URL.Query().Get("tenant_id"))
	branchID := resolveAuthenticatedBranchOrg(r)

	dossier, actionLogs, err := s.deps.Operational.VerifySealedCaseDossier(ctx, tenantID, branchID, caseID)
	if err != nil {
		writeOperationalError(w, err)
		return
	}

	artifactsByID := make(map[string]*operational.DocumentArtifact, len(dossier.Artifacts))
	rawBlobsByID := make(map[string][]byte, len(dossier.Artifacts))
	reportArtifacts := make([]SealedArtifactReportItem, 0, len(dossier.Artifacts))

	for _, art := range dossier.Artifacts {
		artifactsByID[art.ID] = art
		readbackOK := false
		if art.Status == schema.ArtifactStatusValid && strings.HasPrefix(art.StorageURI, "artifact://pipeline/") && s.deps.ActionArtifacts != nil {
			content, bErr := s.deps.ActionArtifacts.ReadVerifiedBlob(ctx, art.StorageURI, art.ContentHash)
			if bErr != nil {
				writeOperationalError(w, fmt.Errorf("%w: artifact %s blob verification failed: %v", operational.ErrArtifactInvalidOrUnauthorized, art.ID, bErr))
				return
			}
			rawBlobsByID[art.ID] = content
			readbackOK = true
		}
		reportArtifacts = append(reportArtifacts, SealedArtifactReportItem{
			ArtifactID:       art.ID,
			MaterialCode:     art.MaterialCode,
			ContentHash:      art.ContentHash,
			Status:           art.Status,
			VerifiedBy:       art.Metadata["verified_by"],
			ReadbackVerified: readbackOK,
		})
	}

	acceptedIDs := []string{}
	for _, p := range dossier.Proposals {
		if p.Status == schema.ProposalStatusAccepted {
			acceptedIDs = append(acceptedIDs, p.ID)
		}
	}

	space := (sceneview.Scope{Tenant: dossier.Case.TenantID, Org: dossier.Case.BranchOrgID}).Namespace()
	reportActions := make([]SealedActionReplayItem, 0, len(actionLogs))
	ruleDrifts := []SealedRuleDriftItem{}

	for _, rec := range actionLogs {
		parsed, pErr := decodeStoredActionBasis(rec.DecisionBasis)
		if pErr != nil {
			writeOperationalError(w, fmt.Errorf("%w: invalid action_log basis %s: %v", operational.ErrSealedDigestTampered, rec.LogID, pErr))
			return
		}
		if err := parsed.Derivation.Validate(); err != nil {
			writeOperationalError(w, fmt.Errorf("%w: invalid derivation in %s: %v", operational.ErrSealedDigestTampered, rec.LogID, err))
			return
		}
		if !parsed.Evidence.HasCompleteFiveAnchors() {
			writeOperationalError(w, operational.ErrFiveAnchorsRequired)
			return
		}
		art := artifactsByID[parsed.Evidence.ArtifactID]
		if art == nil || art.ContentHash != parsed.Evidence.ContentHash {
			writeOperationalError(w, operational.ErrArtifactInvalidOrUnauthorized)
			return
		}
		if blob, ok := rawBlobsByID[art.ID]; ok && string(blob) != parsed.Evidence.RawQuote {
			writeOperationalError(w, fmt.Errorf("%w: anchor quote mismatch on %s", operational.ErrSealedDigestTampered, art.ID))
			return
		}

		if len(parsed.InputsBefore) == 0 || len(parsed.InputsAfter) == 0 {
			writeOperationalError(w, fmt.Errorf("%w: action %s lacks persisted rule input snapshot", operational.ErrSealedDigestTampered, rec.LogID))
			return
		}

		beforeMatched := parsed.Rule.Matched
		afterMatched := false
		if s.deps.LogicRuntime != nil && parsed.Rule.ID != "" && parsed.Rule.Version != "" {
			histBefore, rErr := s.deps.LogicRuntime.ReplayHistoricalVersion(ctx, space, parsed.Rule.ID, parsed.Rule.Version, "sealed-report", parsed.InputsBefore)
			if rErr != nil || histBefore.Status != "completed" {
				writeOperationalError(w, fmt.Errorf("%w: replay before-inputs for %s@%s failed: %v", operational.ErrSealedDigestTampered, parsed.Rule.ID, parsed.Rule.Version, rErr))
				return
			}
			gotBefore, ok := histBefore.Output.(bool)
			if !ok || gotBefore != parsed.Rule.Matched {
				writeOperationalError(w, fmt.Errorf("%w: historical rule %s@%s output %v disagrees with recorded %v", operational.ErrSealedDigestTampered, parsed.Rule.ID, parsed.Rule.Version, histBefore.Output, parsed.Rule.Matched))
				return
			}
			beforeMatched = gotBefore

			histAfter, aErr := s.deps.LogicRuntime.ReplayHistoricalVersion(ctx, space, parsed.Rule.ID, parsed.Rule.Version, "sealed-report", parsed.InputsAfter)
			if aErr != nil || histAfter.Status != "completed" {
				writeOperationalError(w, fmt.Errorf("%w: replay after-inputs for %s@%s failed: %v", operational.ErrSealedDigestTampered, parsed.Rule.ID, parsed.Rule.Version, aErr))
				return
			}
			gotAfter, ok := histAfter.Output.(bool)
			if !ok {
				writeOperationalError(w, fmt.Errorf("%w: non-boolean output on %s@%s", operational.ErrSealedDigestTampered, parsed.Rule.ID, parsed.Rule.Version))
				return
			}
			afterMatched = gotAfter

			if drift, dOk := s.comparePinnedRuleWithActive(ctx, space, rec.LogID, parsed.Rule.ID, parsed.Rule.Version, parsed.InputsAfter, afterMatched); dOk {
				ruleDrifts = append(ruleDrifts, drift)
			}
		}

		reportActions = append(reportActions, SealedActionReplayItem{
			LogID:                   rec.LogID,
			TxSeq:                   rec.TxSeq,
			ActionID:                rec.ActionID,
			ActionName:              rec.ActionName,
			ActionVersion:           rec.ActionVersion,
			PinnedModelVersion:      rec.ModelVersion,
			ProposalID:              rec.ProposalID,
			Approver:                rec.Approver,
			PinnedRuleID:            parsed.Rule.ID,
			PinnedRuleVersion:       parsed.Rule.Version,
			RecoveredInputsBefore:   parsed.InputsBefore,
			RecoveredInputsAfter:    parsed.InputsAfter,
			HistoricalBeforeMatched: beforeMatched,
			HistoricalAfterMatched:  afterMatched,
			Evidence:                parsed.Evidence,
			Changeset:               rec.AtomicChangeset,
		})
	}

	report := SealedCaseReport{
		CaseID:               dossier.Case.ID,
		TenantID:             dossier.Case.TenantID,
		BranchOrgID:          dossier.Case.BranchOrgID,
		SubjectEntityID:      dossier.Case.SubjectEntityID,
		Title:                dossier.Case.Title,
		OwnerActorID:         dossier.Case.OwnerActorID,
		ReviewerActorID:      dossier.Case.ReviewerActorID,
		SealedModelVersion:   dossier.Case.SealedModelVersion,
		SealedSnapshotDigest: dossier.Case.SealedSnapshotDigest,
		Artifacts:            reportArtifacts,
		AcceptedProposalIDs:  acceptedIDs,
		Actions:              reportActions,
	}
	canonicalReport, err := json.Marshal(report)
	if err != nil {
		writeOperationalError(w, err)
		return
	}
	sum := sha256.Sum256(canonicalReport)
	reportDigest := "sha256:" + hex.EncodeToString(sum[:])

	activeModelVer := ""
	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		activeModelVer = s.deps.Snapshot.CurrentModel().Version
	}
	drift := &SealedEnvironmentDrift{
		SealedModelVersion: dossier.Case.SealedModelVersion,
		ActiveModelVersion: activeModelVer,
		ModelUpgraded:      activeModelVer != "" && dossier.Case.SealedModelVersion != "" && activeModelVer != dossier.Case.SealedModelVersion,
		RuleComparisons:    ruleDrifts,
	}

	writeJSONStatus(w, http.StatusOK, SealedCaseReportResponse{
		ReportDigest:     reportDigest,
		SealVerified:     true,
		Report:           report,
		EnvironmentDrift: drift,
	})
}

func (s *server) comparePinnedRuleWithActive(
	ctx context.Context,
	space, logID, ruleID, pinnedVersion string,
	afterInputs map[string]any,
	historicalAfter bool,
) (SealedRuleDriftItem, bool) {
	var out SealedRuleDriftItem
	if s.deps.LogicAssets == nil || s.deps.LogicRuntime == nil {
		return out, false
	}
	active, err := s.deps.LogicAssets.GetActive(ctx, space, ruleID)
	if err != nil || active == nil {
		return out, false
	}
	activeRun, err := s.deps.LogicRuntime.ReplayHistoricalVersion(ctx, space, ruleID, active.Version, "sealed-report-compare", afterInputs)
	if err != nil || activeRun.Status != "completed" {
		return out, false
	}
	activeBool, ok := activeRun.Output.(bool)
	if !ok {
		return out, false
	}
	out = SealedRuleDriftItem{
		ActionLogID:            logID,
		RuleID:                 ruleID,
		PinnedVersion:          pinnedVersion,
		ActiveVersion:          active.Version,
		HistoricalAfterMatched: historicalAfter,
		ActiveAfterMatched:     activeBool,
		JudgmentChanged:        activeBool != historicalAfter,
	}
	if active.Version != pinnedVersion {
		oldSnap, err1 := s.deps.LogicAssets.GetVersion(ctx, space, ruleID, pinnedVersion)
		newSnap, err2 := s.deps.LogicAssets.GetVersion(ctx, space, ruleID, active.Version)
		if err1 == nil && err2 == nil {
			if diffs, cErr := logicassets.Compare(oldSnap.Definition, newSnap.Definition); cErr == nil {
				out.DefinitionDiffs = diffs
			}
		}
	}
	return out, true
}

type storedActionBasis struct {
	Rule         sceneview.RuleRun
	Evidence     operational.SourceAnchorRef
	Derivation   derivation.DerivationRecord
	InputsBefore map[string]any
	InputsAfter  map[string]any
}

func decodeStoredActionBasis(raw json.RawMessage) (storedActionBasis, error) {
	var out storedActionBasis
	var envelope struct {
		Rule         sceneview.RuleRun           `json:"rule"`
		Evidence     operational.SourceAnchorRef `json:"evidence"`
		Derivation   derivation.DerivationRecord `json:"derivation"`
		InputsBefore json.RawMessage             `json:"rule_inputs_before"`
		InputsAfter  json.RawMessage             `json:"rule_inputs_after"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return out, err
	}
	before, err := decodeExactInputMap(envelope.InputsBefore)
	if err != nil {
		return out, err
	}
	after, err := decodeExactInputMap(envelope.InputsAfter)
	if err != nil {
		return out, err
	}
	out.Rule = envelope.Rule
	out.Evidence = envelope.Evidence
	out.Derivation = envelope.Derivation
	out.InputsBefore = before
	out.InputsAfter = after
	return out, nil
}

func decodeExactInputMap(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	for k, v := range m {
		if n, ok := v.(json.Number); ok {
			if i, err := n.Int64(); err == nil {
				m[k] = i
			} else if f, err := n.Float64(); err == nil {
				m[k] = f
			} else {
				return nil, fmt.Errorf("invalid numeric input %q=%s", k, n.String())
			}
		}
	}
	return m, nil
}
