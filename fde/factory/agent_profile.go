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

// FactoryAgentProfile is runtime control-plane configuration for an Agent.
// It is intentionally kept outside the ontology TBox: it governs who may use
// a published semantic release and which Actions may be proposed.
type FactoryAgentProfile struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	Model            string   `json:"model,omitempty"`
	Status           string   `json:"status"` // draft | active | disabled
	JourneyRefs      []string `json:"journey_refs,omitempty"`
	AllowedActionIDs []string `json:"allowed_action_ids,omitempty"`
	ObjectScopes     []string `json:"object_scopes,omitempty"` // object type/namespace refs; empty keeps legacy unrestricted behavior
	RiskCeiling      string   `json:"risk_ceiling"`            // low | medium | high | critical
	Revision         string   `json:"revision"`
	UpdatedBy        string   `json:"updated_by,omitempty"`
	UpdatedAt        string   `json:"updated_at"`
}

type FactoryAgentProfileRequest struct {
	ID               string   `json:"id,omitempty"`
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	Model            string   `json:"model,omitempty"`
	Status           string   `json:"status,omitempty"`
	JourneyRefs      []string `json:"journey_refs,omitempty"`
	AllowedActionIDs []string `json:"allowed_action_ids,omitempty"`
	ObjectScopes     []string `json:"object_scopes,omitempty"`
	RiskCeiling      string   `json:"risk_ceiling,omitempty"`
	Actor            string   `json:"-"`
}

type FactoryAgentProfileService struct {
	workspace *workspace.WorkspaceService
}

func NewFactoryAgentProfileService(workspaceService *workspace.WorkspaceService) *FactoryAgentProfileService {
	return &FactoryAgentProfileService{workspace: workspaceService}
}

func (s *FactoryAgentProfileService) Upsert(ctx context.Context, workspaceID string, req FactoryAgentProfileRequest) (*FactoryAgentProfile, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory agent profile service not configured")
	}
	workspaceID = strings.TrimSpace(workspaceID)
	name := strings.TrimSpace(req.Name)
	if workspaceID == "" || name == "" {
		return nil, fmt.Errorf("workspace id and agent name are required")
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		digest := sha256.Sum256([]byte(workspaceID + "|agent|" + strings.ToLower(name)))
		id = "agent:" + hex.EncodeToString(digest[:])[:16]
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "draft"
	}
	if status != "draft" && status != "active" && status != "disabled" {
		return nil, fmt.Errorf("unsupported agent status: %s", status)
	}
	risk := strings.ToLower(strings.TrimSpace(req.RiskCeiling))
	if risk == "" {
		risk = "medium"
	}
	if risk != "low" && risk != "medium" && risk != "high" && risk != "critical" {
		return nil, fmt.Errorf("unsupported risk ceiling: %s", risk)
	}
	profile := &FactoryAgentProfile{
		ID: id, Name: name, Description: strings.TrimSpace(req.Description), Model: strings.TrimSpace(req.Model),
		Status: status, JourneyRefs: cleanAgentRefs(req.JourneyRefs), AllowedActionIDs: cleanAgentRefs(req.AllowedActionIDs), ObjectScopes: cleanAgentRefs(req.ObjectScopes),
		RiskCeiling: risk, Revision: "agent-" + time.Now().UTC().Format("20060102.150405"), UpdatedBy: strings.TrimSpace(req.Actor), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		return nil, fmt.Errorf("encode agent profile: %w", err)
	}
	if err := s.workspace.PutCognition(ctx, workspaceID, "agent", id, "profile", string(encoded)); err != nil {
		return nil, err
	}
	return profile, nil
}

func (s *FactoryAgentProfileService) Get(ctx context.Context, workspaceID, agentID string) (*FactoryAgentProfile, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory agent profile service not configured")
	}
	rows, err := s.workspace.GetCognitions(ctx, strings.TrimSpace(workspaceID), "agent", strings.TrimSpace(agentID))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row == nil || row.Key != "profile" {
			continue
		}
		var profile FactoryAgentProfile
		if err := json.Unmarshal([]byte(row.Value), &profile); err != nil {
			return nil, fmt.Errorf("agent profile %s is invalid: %w", agentID, err)
		}
		return &profile, nil
	}
	return nil, fmt.Errorf("agent profile %s not found", agentID)
}

func (s *FactoryAgentProfileService) List(ctx context.Context, workspaceID string) ([]FactoryAgentProfile, error) {
	if s == nil || s.workspace == nil {
		return nil, fmt.Errorf("factory agent profile service not configured")
	}
	rows, err := s.workspace.ListCognitions(ctx, strings.TrimSpace(workspaceID), "agent")
	if err != nil {
		return nil, err
	}
	items := make([]FactoryAgentProfile, 0)
	for _, row := range rows {
		if row == nil || row.Key != "profile" {
			continue
		}
		var profile FactoryAgentProfile
		if err := json.Unmarshal([]byte(row.Value), &profile); err != nil {
			return nil, fmt.Errorf("agent profile %s is invalid: %w", row.TargetID, err)
		}
		items = append(items, profile)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func cleanAgentRefs(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func agentAllowsAction(profile *FactoryAgentProfile, actionID string) bool {
	if profile == nil || len(profile.AllowedActionIDs) == 0 {
		return true
	}
	for _, allowed := range profile.AllowedActionIDs {
		if allowed == actionID {
			return true
		}
	}
	return false
}

func agentAllowsObject(profile *FactoryAgentProfile, objectRef string) bool {
	if profile == nil || len(profile.ObjectScopes) == 0 || strings.TrimSpace(objectRef) == "" {
		return true
	}
	objectRef = strings.TrimSpace(objectRef)
	for _, allowed := range profile.ObjectScopes {
		if allowed == "*" || allowed == objectRef {
			return true
		}
	}
	return false
}

// AgentAllowsAction reports whether the profile may propose an action.
func AgentAllowsAction(profile *FactoryAgentProfile, actionID string) bool {
	return agentAllowsAction(profile, actionID)
}

// AgentAllowsObject reports whether the profile may access an object scope.
func AgentAllowsObject(profile *FactoryAgentProfile, objectRef string) bool {
	return agentAllowsObject(profile, objectRef)
}
