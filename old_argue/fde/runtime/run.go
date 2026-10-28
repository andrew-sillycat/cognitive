package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	aiplogic "dintal.io/harvest/aip/logic"
	factory "dintal.io/harvest/fde/factory"
	"dintal.io/harvest/fde/workspace"
)

// FactoryRuntimeRunRequest starts a read-only runtime invocation against an
// immutable Release. Domain-specific Action executors can attach later; this
// control-plane run records the Journey progression and evidence boundary
// without pretending an external write happened.
type FactoryRuntimeRunRequest struct {
	ReleaseID   string `json:"release_id"`
	Environment string `json:"environment"`
	Input       string `json:"input"`
	Actor       string `json:"actor"`
	AgentID     string `json:"agent_id,omitempty"`
	TenantID    string `json:"tenant_id,omitempty"`
	OrgID       string `json:"org_id,omitempty"`
}

type FactoryRuntimeEvidence struct {
	EvidenceID string `json:"evidence_id"`
	Kind       string `json:"kind"`
	Summary    string `json:"summary"`
	SourceRef  string `json:"source_ref,omitempty"`
	Verified   bool   `json:"verified"`
	CreatedAt  string `json:"created_at"`
}

type FactoryRuntimeActionProposal struct {
	ActionID        string `json:"action_id"`
	Title           string `json:"title"`
	TargetObjectRef string `json:"target_object_ref,omitempty"`
	GuardStatus     string `json:"guard_status"`
	Risk            string `json:"risk,omitempty"`
	ExternalWrite   bool   `json:"external_write"`
	Status          string `json:"status"`
	IdempotencyKey  string `json:"idempotency_key,omitempty"`
}

// FactoryRuntimeActionDecisionRequest records an explicit human decision for
// one proposal. Approval only records permission to continue; an external
// ResourceBinding executor must still produce the real execution receipt.
type FactoryRuntimeActionDecisionRequest struct {
	Decision string `json:"decision"` // approve | reject
	Actor    string `json:"actor,omitempty"`
	Note     string `json:"note,omitempty"`
}

type FactoryRuntimeActionReceipt struct {
	ReceiptID string `json:"receipt_id"`
	ActionID  string `json:"action_id"`
	Decision  string `json:"decision"`
	Status    string `json:"status"` // approval_recorded | rejection_recorded
	Actor     string `json:"actor,omitempty"`
	Note      string `json:"note,omitempty"`
	CreatedAt string `json:"created_at"`
}

type FactoryRuntimeExecutionReceipt struct {
	ReceiptID      string `json:"receipt_id"`
	ActionID       string `json:"action_id"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	Attempts       int    `json:"attempts,omitempty"`
	Status         string `json:"status"` // execution_succeeded | execution_failed
	ExternalRef    string `json:"external_ref,omitempty"`
	Error          string `json:"error,omitempty"`
	CreatedAt      string `json:"created_at"`
}

// FactoryResourceBindingExecutor is the only boundary allowed to cause an
// external side effect. Adapters for BPM/CRM/MCP are injected by the host.
type FactoryResourceBindingExecutor interface {
	Execute(context.Context, FactoryRuntimeRunRecord, FactoryRuntimeActionProposal) (FactoryRuntimeExecutionReceipt, error)
}

// FactoryRuntimeActionAuthorizer is the per-action authorization seam for a
// host identity system (for example Keycloak plus an ABAC/object-scope
// service). Route-level Factory permissions are necessary but insufficient
// for instance-level external writes.
type FactoryRuntimeActionAuthorizer interface {
	Authorize(context.Context, string, FactoryRuntimeRunRecord, FactoryRuntimeActionProposal) error
}

type FactoryRuntimeActionAuthorizerFunc func(context.Context, string, FactoryRuntimeRunRecord, FactoryRuntimeActionProposal) error

func (f FactoryRuntimeActionAuthorizerFunc) Authorize(ctx context.Context, workspaceID string, record FactoryRuntimeRunRecord, proposal FactoryRuntimeActionProposal) error {
	return f(ctx, workspaceID, record, proposal)
}

type FactoryRuntimeRunEvent struct {
	EventID    string `json:"event_id"`
	Type       string `json:"type"`
	Summary    string `json:"summary"`
	EvidenceID string `json:"evidence_id,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type FactoryRuntimeRunRecord struct {
	RunID             string                           `json:"run_id"`
	WorkspaceID       string                           `json:"workspace_id"`
	WorkspaceName     string                           `json:"workspace_name"`
	TenantID          string                           `json:"tenant_id,omitempty"`
	OrgID             string                           `json:"org_id,omitempty"`
	ReleaseID         string                           `json:"release_id"`
	ReleaseDigest     string                           `json:"release_digest"`
	Environment       string                           `json:"environment"`
	JourneyID         string                           `json:"journey_id"`
	AgentID           string                           `json:"agent_id,omitempty"`
	AgentRevision     string                           `json:"agent_revision,omitempty"`
	JourneyState      string                           `json:"journey_state"`
	JourneyStage      string                           `json:"journey_stage"`
	Status            string                           `json:"status"`
	Shadow            bool                             `json:"shadow"`
	Input             string                           `json:"input,omitempty"`
	Actor             string                           `json:"actor,omitempty"`
	Events            []FactoryRuntimeRunEvent         `json:"events"`
	Evidence          []FactoryRuntimeEvidence         `json:"evidence"`
	ActionProposals   []FactoryRuntimeActionProposal   `json:"action_proposals"`
	ActionReceipts    []FactoryRuntimeActionReceipt    `json:"action_receipts,omitempty"`
	ExecutionReceipts []FactoryRuntimeExecutionReceipt `json:"execution_receipts,omitempty"`
	CreatedAt         string                           `json:"created_at"`
	CompletedAt       string                           `json:"completed_at,omitempty"`
}

// FactoryRuntimeRunService owns the minimal runtime instance ledger for
// CognitiveFactory. It is deliberately separate from WorkspaceJourney: the
// latter tracks design progress, while this record is pinned to one Release.
type FactoryRuntimeRunService struct {
	workspace  *workspace.WorkspaceService
	executor   FactoryResourceBindingExecutor
	authorizer FactoryRuntimeActionAuthorizer
	feedback   *factory.FactoryFeedbackService
	logicGuard *aiplogic.LogicGuard
}

func NewFactoryRuntimeRunService(workspaceService *workspace.WorkspaceService) *FactoryRuntimeRunService {
	return &FactoryRuntimeRunService{workspace: workspaceService}
}

func (s *FactoryRuntimeRunService) WithResourceBindingExecutor(executor FactoryResourceBindingExecutor) *FactoryRuntimeRunService {
	if s != nil {
		s.executor = executor
	}
	return s
}

func (s *FactoryRuntimeRunService) WithActionAuthorizer(authorizer FactoryRuntimeActionAuthorizer) *FactoryRuntimeRunService {
	if s != nil {
		s.authorizer = authorizer
	}
	return s
}

// WithFeedbackService enables shadow assessment to create a project feedback
// task when the candidate Release exceeds its declared regression threshold.
func (s *FactoryRuntimeRunService) WithFeedbackService(feedback *factory.FactoryFeedbackService) *FactoryRuntimeRunService {
	if s != nil {
		s.feedback = feedback
	}
	return s
}

// WithLogicGuard enables governance Logic evaluation for proposed Actions.
// Existing hosts may omit it while migrating; the runtime then keeps the
// previous explicit "not_evaluated" status.
func (s *FactoryRuntimeRunService) WithLogicGuard(guard *aiplogic.LogicGuard) *FactoryRuntimeRunService {
	if s != nil {
		s.logicGuard = guard
	}
	return s
}

// DecideAction records a human decision for one proposed Action without
// calling an external system. This keeps the runtime ledger honest: approval
// is not execution, and a ResourceBinding adapter must create a separate
// execution receipt later.
func (s *FactoryRuntimeRunService) DecideAction(ctx context.Context, workspaceID, runID, actionID string, req FactoryRuntimeActionDecisionRequest) (*FactoryRuntimeRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	record, err := s.Get(ctx, workspaceID, runID)
	if err != nil {
		return nil, err
	}
	actionID = strings.TrimSpace(actionID)
	if actionID == "" {
		return nil, fmt.Errorf("action id is required")
	}
	decision := strings.ToLower(strings.TrimSpace(req.Decision))
	if decision != "approve" && decision != "reject" {
		return nil, fmt.Errorf("unsupported action decision: %s", req.Decision)
	}
	proposalIndex := -1
	for i := range record.ActionProposals {
		if strings.TrimSpace(record.ActionProposals[i].ActionID) == actionID {
			proposalIndex = i
			break
		}
	}
	if proposalIndex < 0 {
		return nil, fmt.Errorf("action proposal %s not found", actionID)
	}
	proposal := &record.ActionProposals[proposalIndex]
	if proposal.Status != "proposed" {
		return nil, fmt.Errorf("action proposal %s already has status %s", actionID, proposal.Status)
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "runtime-reviewer"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	status := "rejection_recorded"
	proposal.Status = "rejected"
	verb := "拒绝"
	if decision == "approve" {
		status = "approval_recorded"
		proposal.Status = "approved_pending_execution"
		verb = "批准"
	}
	receipt := FactoryRuntimeActionReceipt{
		ReceiptID: fmt.Sprintf("receipt:%s:%s:%d", runID, actionID, time.Now().UnixNano()),
		ActionID:  actionID, Decision: decision, Status: status, Actor: actor, Note: strings.TrimSpace(req.Note), CreatedAt: now,
	}
	record.ActionReceipts = append(record.ActionReceipts, receipt)
	record.Evidence = append(record.Evidence, FactoryRuntimeEvidence{
		EvidenceID: receipt.ReceiptID, Kind: "action_decision", Summary: proposal.Title + " 的人工" + verb + "已记录",
		SourceRef: "runtime:" + record.RunID + "#receipt=" + receipt.ReceiptID, Verified: true, CreatedAt: now,
	})
	record.Events = append(record.Events, FactoryRuntimeRunEvent{
		EventID:   runID + ":action:" + actionID + ":" + decision,
		Type:      "action_" + decision,
		Summary:   proposal.Title + " 已记录人工" + verb + "；尚未执行外部写入",
		CreatedAt: now,
	})
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode runtime action decision: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, record.WorkspaceID, "runtime", record.RunID, "run_manifest", string(encoded)); err != nil {
		return nil, err
	}
	reportHTML, reportErr := renderFactoryRuntimeReportHTML(record)
	if reportErr != nil {
		return nil, fmt.Errorf("render runtime report after action decision: %w", reportErr)
	}
	if reportErr = s.registerRuntimeHTMLReport(ctx, record, reportHTML); reportErr != nil {
		return nil, fmt.Errorf("register runtime report after action decision: %w", reportErr)
	}
	return record, nil
}

func (s *FactoryRuntimeRunService) ExecuteApprovedAction(ctx context.Context, workspaceID, runID, actionID string) (*FactoryRuntimeRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	if s.executor == nil {
		return nil, fmt.Errorf("resource binding executor not configured")
	}
	record, err := s.Get(ctx, workspaceID, runID)
	if err != nil {
		return nil, err
	}
	proposalIndex := -1
	for i := range record.ActionProposals {
		if strings.TrimSpace(record.ActionProposals[i].ActionID) == strings.TrimSpace(actionID) {
			proposalIndex = i
			break
		}
	}
	if proposalIndex < 0 {
		return nil, fmt.Errorf("action proposal %s not found", actionID)
	}
	proposal := record.ActionProposals[proposalIndex]
	if strings.TrimSpace(proposal.IdempotencyKey) == "" {
		proposal.IdempotencyKey = record.RunID + ":action:" + strings.TrimSpace(actionID)
		record.ActionProposals[proposalIndex].IdempotencyKey = proposal.IdempotencyKey
	}
	for _, prior := range record.ExecutionReceipts {
		if prior.ActionID == proposal.ActionID && prior.Status == "execution_succeeded" && prior.IdempotencyKey == proposal.IdempotencyKey {
			// A repeated click or retried request returns the persisted success
			// without invoking the external adapter a second time.
			return record, nil
		}
	}
	if record.AgentID != "" {
		profile, profileErr := factory.NewFactoryAgentProfileService(s.workspace).Get(ctx, record.WorkspaceID, record.AgentID)
		if profileErr != nil {
			return nil, fmt.Errorf("reload agent profile before action execution: %w", profileErr)
		}
		if profile.Status != "active" {
			return nil, fmt.Errorf("agent %s is no longer active", record.AgentID)
		}
		if !factory.AgentAllowsAction(profile, proposal.ActionID) {
			return nil, fmt.Errorf("action %s is no longer allowed by agent profile", proposal.ActionID)
		}
		if !factory.AgentAllowsObject(profile, proposal.TargetObjectRef) {
			return nil, fmt.Errorf("action %s is outside the current agent object scope", proposal.ActionID)
		}
	}
	if s.authorizer != nil {
		if err := s.authorizer.Authorize(ctx, record.WorkspaceID, *record, proposal); err != nil {
			return nil, fmt.Errorf("action authorization denied: %w", err)
		}
	}
	if proposal.Status != "approved_pending_execution" {
		return nil, fmt.Errorf("action proposal %s is not approved for execution", actionID)
	}
	receipt, execErr := s.executor.Execute(ctx, *record, proposal)
	if strings.TrimSpace(receipt.ReceiptID) == "" {
		receipt.ReceiptID = fmt.Sprintf("execution:%s:%s:%d", runID, actionID, time.Now().UnixNano())
	}
	if strings.TrimSpace(receipt.ActionID) == "" {
		receipt.ActionID = actionID
	}
	if strings.TrimSpace(receipt.IdempotencyKey) == "" {
		receipt.IdempotencyKey = proposal.IdempotencyKey
	}
	if strings.TrimSpace(receipt.CreatedAt) == "" {
		receipt.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if execErr != nil {
		receipt.Status = "execution_failed"
		receipt.Error = execErr.Error()
		record.ActionProposals[proposalIndex].Status = "execution_failed"
		record.Events = append(record.Events, FactoryRuntimeRunEvent{EventID: runID + ":execution_failed:" + actionID, Type: "action_execution_failed", Summary: proposal.Title + " 执行失败：" + execErr.Error(), CreatedAt: receipt.CreatedAt})
	} else {
		if receipt.Status == "" {
			receipt.Status = "execution_succeeded"
		}
		record.ActionProposals[proposalIndex].Status = "executed"
		record.Events = append(record.Events, FactoryRuntimeRunEvent{EventID: runID + ":executed:" + actionID, Type: "action_executed", Summary: proposal.Title + " 已由 ResourceBinding 执行并产生回执", CreatedAt: receipt.CreatedAt})
	}
	record.ExecutionReceipts = append(record.ExecutionReceipts, receipt)
	executionSummary := proposal.Title + " 的 ResourceBinding 执行回执已记录"
	if receipt.Status == "execution_failed" {
		executionSummary = proposal.Title + " 的 ResourceBinding 执行失败回执已记录"
	}
	record.Evidence = append(record.Evidence, FactoryRuntimeEvidence{
		EvidenceID: receipt.ReceiptID, Kind: "action_execution", Summary: executionSummary,
		SourceRef: "runtime:" + record.RunID + "#receipt=" + receipt.ReceiptID, Verified: receipt.Status == "execution_succeeded", CreatedAt: receipt.CreatedAt,
	})
	encoded, marshalErr := json.Marshal(record)
	if marshalErr != nil {
		return nil, fmt.Errorf("encode runtime execution: %w", marshalErr)
	}
	if putErr := s.workspace.PutCognition(ctx, record.WorkspaceID, "runtime", record.RunID, "run_manifest", string(encoded)); putErr != nil {
		return nil, putErr
	}
	if html, reportErr := renderFactoryRuntimeReportHTML(record); reportErr == nil {
		_ = s.registerRuntimeHTMLReport(ctx, record, html)
	}
	if execErr != nil {
		return record, execErr
	}
	return record, nil
}

func (s *FactoryRuntimeRunService) Run(ctx context.Context, workspaceID string, req FactoryRuntimeRunRequest) (*FactoryRuntimeRunRecord, error) {
	return s.run(ctx, workspaceID, req, false)
}

// run is shared by normal runtime and shadow evaluation. Shadow evaluation
// still pins an immutable Release but intentionally does not require changing
// the single active deployment binding for an environment.
func (s *FactoryRuntimeRunService) run(ctx context.Context, workspaceID string, req FactoryRuntimeRunRequest, shadow bool) (*FactoryRuntimeRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" || strings.TrimSpace(req.ReleaseID) == "" {
		return nil, fmt.Errorf("workspace id and release id are required")
	}
	ws, err := s.workspace.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}
	releaseID := strings.TrimSpace(req.ReleaseID)
	manifest, err := s.readReleaseManifest(ctx, workspaceID, releaseID)
	if err != nil {
		return nil, err
	}
	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = strings.ToLower(strings.TrimSpace(fmt.Sprint(manifest["environment"])))
	}
	if environment == "" {
		environment = "staging"
	}
	if !shadow {
		if err := s.requireDeployment(ctx, workspaceID, releaseID, environment); err != nil {
			return nil, err
		}
	}
	var agentProfile *factory.FactoryAgentProfile
	if agentID := strings.TrimSpace(req.AgentID); agentID != "" {
		profileService := factory.NewFactoryAgentProfileService(s.workspace)
		agentProfile, err = profileService.Get(ctx, workspaceID, agentID)
		if err != nil {
			return nil, err
		}
		if agentProfile.Status != "active" {
			return nil, fmt.Errorf("agent %s is not active", agentID)
		}
	}

	now := time.Now().UTC()
	createdAt := now.Format(time.RFC3339)
	input := strings.TrimSpace(req.Input)
	if input == "" {
		input = "人工触发运行"
	}
	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "cognitive-factory"
	}
	digest := strings.TrimSpace(fmt.Sprint(manifest["digest"]))
	journeyID := "journey:" + workspaceID + ":runtime"
	journeyTitle := "固定版本 Journey"
	var evidence []FactoryRuntimeEvidence
	var proposals []FactoryRuntimeActionProposal
	if candidates, ok := manifest["candidates"].([]any); ok {
		for _, raw := range candidates {
			candidate, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			kind := strings.ToLower(strings.TrimSpace(fmt.Sprint(candidate["kind"])))
			id := strings.TrimSpace(fmt.Sprint(candidate["id"]))
			title := strings.TrimSpace(fmt.Sprint(candidate["title"]))
			if title == "" || title == "<nil>" {
				title = id
			}
			if kind == "journey" {
				journeyID = id
				journeyTitle = title
			}
			if kind == "action" {
				status, guard := "proposed", "not_evaluated"
				targetObjectRef := ""
				if payload, ok := candidate["payload"].(map[string]any); ok {
					targetObjectRef = strings.TrimSpace(fmt.Sprint(payload["target_object_ref"]))
					if targetObjectRef == "<nil>" {
						targetObjectRef = ""
					}
				}
				if !factory.AgentAllowsAction(agentProfile, id) {
					status, guard = "blocked_by_agent_profile", "profile_denied"
				} else if !factory.AgentAllowsObject(agentProfile, targetObjectRef) {
					status, guard = "blocked_by_object_scope", "object_scope_denied"
				}
				proposals = append(proposals, FactoryRuntimeActionProposal{ActionID: id, Title: title, TargetObjectRef: targetObjectRef, GuardStatus: guard, Risk: "review", ExternalWrite: true, Status: status})
			}
			source := strings.TrimSpace(fmt.Sprint(candidate["source"]))
			if source != "" && source != "<nil>" {
				evidence = append(evidence, FactoryRuntimeEvidence{
					EvidenceID: "evidence:" + id,
					Kind:       "definition_source",
					Summary:    "Release 中的 " + title + " 来源已绑定",
					SourceRef:  source,
					Verified:   true,
					CreatedAt:  createdAt,
				})
			}
		}
	}
	if invocationID := strings.TrimSpace(fmt.Sprint(manifest["builder_invocation_id"])); invocationID != "" && invocationID != "<nil>" {
		evidence = append(evidence, FactoryRuntimeEvidence{
			EvidenceID: "evidence:" + invocationID,
			Kind:       "model_invocation",
			Summary:    "本次运行引用的语义构建调用已绑定",
			SourceRef:  "audit:" + invocationID,
			Verified:   true,
			CreatedAt:  createdAt,
		})
	}
	if s.logicGuard != nil {
		for i := range proposals {
			if proposals[i].Status != "proposed" {
				continue
			}
			guardDecision, guardErr := s.logicGuard.Evaluate(ctx, aiplogic.GuardInput{
				ProposalRef: runIDForGuard(workspaceID, releaseID, proposals[i].ActionID),
				ActionID:    proposals[i].ActionID,
				JourneyID:   journeyID,
				Input:       input,
			})
			if guardErr != nil {
				return nil, fmt.Errorf("action %s logic guard: %w", proposals[i].ActionID, guardErr)
			}
			if guardDecision.Decision != "allow" {
				proposals[i].Status = "blocked_by_logic_guard"
				proposals[i].GuardStatus = "logic_" + guardDecision.Decision
			} else {
				proposals[i].GuardStatus = "logic_allowed"
			}
		}
	}
	if len(evidence) == 0 {
		evidence = append(evidence, FactoryRuntimeEvidence{
			EvidenceID: "evidence:input",
			Kind:       "runtime_input",
			Summary:    "本次运行输入已记录",
			SourceRef:  "runtime:" + releaseID,
			Verified:   true,
			CreatedAt:  createdAt,
		})
	}
	runSeed := workspaceID + "|" + releaseID + "|" + now.Format(time.RFC3339Nano) + "|" + input
	runDigest := sha256.Sum256([]byte(runSeed))
	runID := "run:" + hex.EncodeToString(runDigest[:])[:20]
	for i := range proposals {
		proposals[i].IdempotencyKey = runID + ":action:" + proposals[i].ActionID
	}
	startedEvent := FactoryRuntimeRunEvent{EventID: runID + ":started", Type: "journey_started", Summary: journeyTitle + " 已按固定 Release 启动", EvidenceID: evidence[0].EvidenceID, CreatedAt: createdAt}
	completedAt := time.Now().UTC().Format(time.RFC3339)
	completedEvent := FactoryRuntimeRunEvent{EventID: runID + ":completed", Type: "journey_evaluated", Summary: "只读运行完成；外部 Action 保留为受控提案", CreatedAt: completedAt}
	record := &FactoryRuntimeRunRecord{
		RunID: runID, WorkspaceID: workspaceID, WorkspaceName: ws.Name, ReleaseID: releaseID, ReleaseDigest: digest,
		TenantID: strings.TrimSpace(req.TenantID), OrgID: strings.TrimSpace(req.OrgID),
		Environment: environment, JourneyID: journeyID, AgentID: strings.TrimSpace(req.AgentID), AgentRevision: profileRevision(agentProfile), JourneyState: "evaluated", JourneyStage: "评估完成", Status: "completed", Shadow: shadow,
		Input: input, Actor: actor, Events: []FactoryRuntimeRunEvent{startedEvent, completedEvent}, Evidence: evidence,
		ActionProposals: proposals, CreatedAt: createdAt, CompletedAt: completedAt,
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("encode runtime run: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "runtime", runID, "run_manifest", string(encoded)); err != nil {
		return nil, err
	}
	if reportHTML, reportErr := renderFactoryRuntimeReportHTML(record); reportErr != nil {
		return nil, fmt.Errorf("render runtime report: %w", reportErr)
	} else if reportErr := s.registerRuntimeHTMLReport(ctx, record, reportHTML); reportErr != nil {
		return nil, fmt.Errorf("register runtime report: %w", reportErr)
	}
	return record, nil
}

func runIDForGuard(workspaceID, releaseID, actionID string) string {
	return "proposal:" + workspaceID + ":" + releaseID + ":" + actionID
}

func profileRevision(profile *factory.FactoryAgentProfile) string {
	if profile == nil {
		return ""
	}
	return profile.Revision
}

func (s *FactoryRuntimeRunService) Get(ctx context.Context, workspaceID, runID string) (*FactoryRuntimeRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	rows, err := s.workspace.GetCognitions(ctx, strings.TrimSpace(workspaceID), "runtime", strings.TrimSpace(runID))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "run_manifest" {
			continue
		}
		var record FactoryRuntimeRunRecord
		if err := json.Unmarshal([]byte(row.Value), &record); err != nil {
			return nil, fmt.Errorf("runtime run %s is invalid: %w", runID, err)
		}
		return &record, nil
	}
	return nil, fmt.Errorf("runtime run %s not found", runID)
}

func (s *FactoryRuntimeRunService) List(ctx context.Context, workspaceID string) ([]FactoryRuntimeRunRecord, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory runtime run service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "runtime")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryRuntimeRunRecord, 0)
	for _, row := range rows {
		if row == nil || row.Key != "run_manifest" || !strings.HasPrefix(row.TargetID, "run:") {
			continue
		}
		var record FactoryRuntimeRunRecord
		if err := json.Unmarshal([]byte(row.Value), &record); err != nil {
			return nil, fmt.Errorf("runtime run %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, record)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

func (s *FactoryRuntimeRunService) readReleaseManifest(ctx context.Context, workspaceID, releaseID string) (map[string]any, error) {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "solution", releaseID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "release_manifest" {
			continue
		}
		var manifest map[string]any
		if err := json.Unmarshal([]byte(row.Value), &manifest); err != nil {
			return nil, fmt.Errorf("release %s is invalid: %w", releaseID, err)
		}
		return manifest, nil
	}
	return nil, fmt.Errorf("release %s not found", releaseID)
}

func (s *FactoryRuntimeRunService) requireDeployment(ctx context.Context, workspaceID, releaseID, environment string) error {
	rows, err := s.workspace.GetCognitions(ctx, workspaceID, "runtime", "deployment:"+environment)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row == nil || row.Key != "deployment_record" {
			continue
		}
		var deployment factory.FactoryDeploymentRecord
		if err := json.Unmarshal([]byte(row.Value), &deployment); err != nil {
			return fmt.Errorf("deployment %s is invalid: %w", environment, err)
		}
		if deployment.ReleaseID != releaseID || deployment.Status != "ready" {
			return fmt.Errorf("release %s is not the ready deployment for %s", releaseID, environment)
		}
		return nil
	}
	return fmt.Errorf("release %s must be deployed to %s before running", releaseID, environment)
}
