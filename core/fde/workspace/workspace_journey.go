package workspace

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	storeworkspace "github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

const fdeDeliveryJourneyID = "fde-project-delivery"

// WorkspaceJourney is the small, persisted project Journey used by the
// Factory workbench. It is deliberately derived from the workspace draft and
// release records; it does not duplicate ontology definitions or runtime
// instances.
type WorkspaceJourney struct {
	JourneyID    string                  `json:"journey_id"`
	DefinitionID string                  `json:"definition_id"`
	WorkspaceID  string                  `json:"workspace_id"`
	State        string                  `json:"state"`
	StageLabel   string                  `json:"stage_label"`
	Progress     int                     `json:"progress"`
	Blocked      []string                `json:"blocked"`
	NextActions  []string                `json:"next_actions"`
	Revision     string                  `json:"revision,omitempty"`
	Events       []WorkspaceJourneyEvent `json:"events"`
}

type WorkspaceJourneyEvent struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Note        string `json:"note,omitempty"`
	EvidenceRef string `json:"evidence_ref,omitempty"`
	CreatedAt   string `json:"created_at"`
}

type WorkspaceJourneyEventRequest struct {
	Type        string `json:"type"`
	Note        string `json:"note"`
	EvidenceRef string `json:"evidence_ref"`
}

type workspaceJourneyState struct {
	State  string                  `json:"state"`
	Events []WorkspaceJourneyEvent `json:"events"`
}

var workspaceJourneyStages = map[string]struct {
	Label    string
	Progress int
}{
	"intake":             {"立项", 8},
	"research":           {"调研", 24},
	"opportunity_review": {"机会确认", 42},
	"solution":           {"方案设计", 60},
	"delivery":           {"任务与交付", 80},
	"evaluation":         {"评估与复用", 100},
}

var workspaceJourneyEventState = map[string]string{
	"goal_defined":            "research",
	"research_material_added": "opportunity_review",
	"opportunity_reviewed":    "solution",
	"solution_verified":       "delivery",
	"release_published":       "delivery",
	"evaluation_recorded":     "evaluation",
}

var workspaceJourneyTransitions = map[string]map[string]bool{
	"intake":             {"research": true},
	"research":           {"opportunity_review": true},
	"opportunity_review": {"solution": true},
	"solution":           {"delivery": true},
	"delivery":           {"delivery": true, "evaluation": true},
	"evaluation":         {"evaluation": true},
}

func (s *WorkspaceService) GetJourney(ctx context.Context, workspaceID string) (*WorkspaceJourney, error) {
	ws, err := s.Get(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, fmt.Errorf("workspace %s not found", workspaceID)
	}

	cognitions, err := s.GetCognitions(ctx, workspaceID, "solution", "draft")
	if err != nil {
		return nil, err
	}
	values := cognitionValues(cognitions)
	journeyCognitions, err := s.GetCognitions(ctx, workspaceID, "journey", fdeDeliveryJourneyID)
	if err != nil {
		return nil, err
	}
	journeyValues := cognitionValues(journeyCognitions)

	state := strings.TrimSpace(journeyValues["state"])
	if state == "" {
		state = inferWorkspaceJourneyState(values)
	}
	if _, ok := workspaceJourneyStages[state]; !ok {
		state = "intake"
	}

	events := []WorkspaceJourneyEvent{}
	if raw := strings.TrimSpace(journeyValues["events"]); raw != "" {
		_ = json.Unmarshal([]byte(raw), &events)
	}
	stage := workspaceJourneyStages[state]
	journey := &WorkspaceJourney{
		JourneyID:    fmt.Sprintf("journey:%s:%s", workspaceID, fdeDeliveryJourneyID),
		DefinitionID: fdeDeliveryJourneyID,
		WorkspaceID:  workspaceID,
		State:        state,
		StageLabel:   stage.Label,
		Progress:     stage.Progress,
		Blocked:      workspaceJourneyBlocked(state, values),
		NextActions:  workspaceJourneyNextActions(state, values),
		Revision:     workspaceJourneyRevision(values, journeyValues),
		Events:       events,
	}
	return journey, nil
}

func (s *WorkspaceService) RecordJourneyEvent(ctx context.Context, workspaceID string, req WorkspaceJourneyEventRequest) (*WorkspaceJourney, error) {
	if strings.TrimSpace(req.Type) == "" {
		return nil, fmt.Errorf("journey event type is required")
	}
	nextState, ok := workspaceJourneyEventState[strings.TrimSpace(req.Type)]
	if !ok {
		return nil, fmt.Errorf("unsupported journey event type: %s", req.Type)
	}
	current, err := s.GetJourney(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if !workspaceJourneyTransitions[current.State][nextState] {
		return nil, fmt.Errorf("journey cannot move from %s to %s", current.State, nextState)
	}
	event := WorkspaceJourneyEvent{
		ID:          fmt.Sprintf("event:%d", time.Now().UnixNano()),
		Type:        strings.TrimSpace(req.Type),
		Note:        strings.TrimSpace(req.Note),
		EvidenceRef: strings.TrimSpace(req.EvidenceRef),
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	events := append(append([]WorkspaceJourneyEvent{}, current.Events...), event)
	encoded, err := json.Marshal(events)
	if err != nil {
		return nil, fmt.Errorf("encode journey state: %w", err)
	}
	if err := s.PutCognition(ctx, workspaceID, "journey", fdeDeliveryJourneyID, "state", nextState); err != nil {
		return nil, err
	}
	if err := s.PutCognition(ctx, workspaceID, "journey", fdeDeliveryJourneyID, "events", string(encoded)); err != nil {
		return nil, err
	}
	return s.GetJourney(ctx, workspaceID)
}

func cognitionValues(items []*storeworkspace.Cognition) map[string]string {
	values := make(map[string]string, len(items))
	for _, item := range items {
		if item != nil {
			values[item.Key] = item.Value
		}
	}
	return values
}

func inferWorkspaceJourneyState(values map[string]string) string {
	raw := strings.TrimSpace(values["primitive_draft"])
	if raw == "" {
		return "intake"
	}
	var draft struct {
		Goal       string            `json:"goal"`
		Candidates []json.RawMessage `json:"candidates"`
	}
	if json.Unmarshal([]byte(raw), &draft) != nil || strings.TrimSpace(draft.Goal) == "" {
		return "intake"
	}
	if len(draft.Candidates) == 0 {
		return "research"
	}
	for _, rawCandidate := range draft.Candidates {
		var candidate struct {
			State string `json:"state"`
		}
		if json.Unmarshal(rawCandidate, &candidate) == nil && strings.EqualFold(candidate.State, "pending") {
			return "opportunity_review"
		}
	}
	if strings.TrimSpace(values["active_release"]) != "" {
		return "delivery"
	}
	return "solution"
}

func workspaceJourneyBlocked(state string, values map[string]string) []string {
	switch state {
	case "intake":
		return []string{"尚未填写业务目标"}
	case "research":
		return []string{"尚未导入调研材料或来源"}
	case "opportunity_review":
		return []string{"仍有 AI 候选等待业务确认"}
	case "solution":
		return []string{"方案尚未通过结构、引用和运行契约检查"}
	case "delivery":
		if strings.TrimSpace(values["active_release"]) == "" {
			return []string{"尚未发布运行版本"}
		}
	}
	return []string{}
}

func workspaceJourneyNextActions(state string, values map[string]string) []string {
	switch state {
	case "intake":
		return []string{"填写业务目标", "选择调研材料"}
	case "research":
		return []string{"导入材料", "生成 AI 机会候选"}
	case "opportunity_review":
		return []string{"确认或驳回候选", "补充证据来源"}
	case "solution":
		return []string{"运行结构与引用检查", "组合 Journey 与 Skill"}
	case "delivery":
		return []string{"生成 SOW/PLAN", "记录运行反馈"}
	case "evaluation":
		return []string{"发布改进草稿", "复用到下一个项目"}
	}
	return []string{}
}

func workspaceJourneyRevision(values, journeyValues map[string]string) string {
	if raw := strings.TrimSpace(values["primitive_draft"]); raw != "" {
		var draft struct {
			Revision string `json:"revision"`
		}
		if json.Unmarshal([]byte(raw), &draft) == nil && strings.TrimSpace(draft.Revision) != "" {
			return draft.Revision
		}
	}
	return strings.TrimSpace(journeyValues["revision"])
}
