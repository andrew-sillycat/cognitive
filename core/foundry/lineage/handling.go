package lineage

import (
	"context"
	"fmt"
	"time"
)

type FindingHandler struct {
	Store Store
}

func (h FindingHandler) Handle(ctx context.Context, cmd FindingHandlingCommand) (FindingHandlingResult, error) {
	finding, err := h.Store.GetFinding(ctx, cmd.FindingID)
	if err != nil {
		return FindingHandlingResult{}, err
	}
	if err := validateHandling(finding, cmd); err != nil {
		return FindingHandlingResult{}, err
	}

	finding.Status = statusForAction(cmd.Action)
	if err := h.Store.UpsertFinding(ctx, finding); err != nil {
		return FindingHandlingResult{}, err
	}
	if err := h.Store.AppendAudit(ctx, AuditLog{
		AuditID:   fmt.Sprintf("audit:%s:%s:%d", finding.FindingID, cmd.Action, time.Now().UnixNano()),
		TenantID:  finding.TenantID,
		Action:    "lineage.finding." + string(cmd.Action),
		Actor:     cmd.Actor,
		TargetRef: finding.TargetRef,
		Reason:    cmd.Reason,
		CreatedAt: time.Now(),
	}); err != nil {
		return FindingHandlingResult{}, err
	}

	return FindingHandlingResult{Finding: finding, EmittedActions: emittedActions(cmd.Action)}, nil
}

func validateHandling(finding LineageHealthFinding, cmd FindingHandlingCommand) error {
	if cmd.Action == FindingActionAcceptRisk && (cmd.Actor.ActorID == "" || cmd.Reason == "") {
		return fmt.Errorf("accept_risk requires actor and reason")
	}
	if cmd.Action == FindingActionIgnore && finding.Severity == SeverityCritical {
		return fmt.Errorf("critical finding cannot be ignored")
	}
	if cmd.Action == FindingActionMarkFixed && !cmd.VerificationPassed {
		return fmt.Errorf("mark_fixed requires verification_passed")
	}
	return nil
}

func statusForAction(action FindingAction) FindingStatus {
	switch action {
	case FindingActionAcknowledge:
		return FindingAcknowledged
	case FindingActionAssign:
		return FindingAssigned
	case FindingActionAcceptRisk:
		return FindingAcceptedRisk
	case FindingActionIgnore:
		return FindingIgnored
	case FindingActionMarkFixed:
		return FindingFixed
	case FindingActionReopen:
		return FindingReopened
	default:
		return FindingOpen
	}
}

func emittedActions(action FindingAction) []string {
	switch action {
	case FindingActionMarkFixed:
		return []string{"verify_lineage_health"}
	case FindingActionAssign:
		return []string{"notify_assignee"}
	default:
		return nil
	}
}
