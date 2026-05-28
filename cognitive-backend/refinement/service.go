package refinement

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	store      Store
	now        func() time.Time
	seq        int
	dispatcher CollectionDispatcher
}

type CollectionDispatcher interface {
	DispatchCollection(ctx context.Context, task CollectionTask) error
}

type CreateDraftRequest struct {
	Actor       string
	EntityType  string
	Field       string
	FieldType   string
	Description string
	Reason      string
	Source      DraftSource
}

func NewService(store Store, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: store, now: now}
}

func (s *Service) SetCollectionDispatcher(dispatcher CollectionDispatcher) {
	s.dispatcher = dispatcher
}

func (s *Service) CreateDraft(req CreateDraftRequest) (Flow, error) {
	now := s.now()
	flow := Flow{
		ID:    "flow-001",
		Stage: StageDraft,
		Draft: Draft{
			ID:          "draft-001",
			EntityType:  req.EntityType,
			Field:       req.Field,
			FieldType:   req.FieldType,
			Description: req.Description,
			Reason:      req.Reason,
			Source:      req.Source,
			CreatedBy:   req.Actor,
			CreatedAt:   now,
		},
		DataResolution: DataNotRequired,
		CreatedBy:      req.Actor,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	s.appendTransition(&flow, "create_draft", "", StageDraft, req.Actor, req.Reason)
	return flow, s.store.Save(flow)
}

func (s *Service) GeneratePlan(flowID, actor string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StageDraft {
		return Flow{}, fmt.Errorf("generate plan requires stage %s, got %s", StageDraft, flow.Stage)
	}
	flow.Stage = StagePlanned
	flow.Plan = &Plan{
		ID:                 "plan-001",
		FlowID:             flow.ID,
		DraftID:            flow.Draft.ID,
		Risk:               "medium",
		AffectedEntityType: flow.Draft.EntityType,
		AffectedField:      flow.Draft.Field,
		AffectedQueries:    []string{flow.Draft.Source.ID},
		RequiresCollection: true,
		CreatedAt:          s.now(),
	}
	s.touch(&flow)
	s.appendTransition(&flow, "generate_plan", StageDraft, StagePlanned, actor, "规划完成")
	return flow, s.store.Save(flow)
}

func (s *Service) SubmitOntologyReview(flowID, actor string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StagePlanned {
		return Flow{}, fmt.Errorf("submit ontology review requires stage %s, got %s", StagePlanned, flow.Stage)
	}
	flow.Stage = StageOntologyReviewing
	flow.OntologyReviews = append(flow.OntologyReviews, OntologyReview{
		ID:           "ontology-review-001",
		FlowID:       flow.ID,
		Status:       ReviewPending,
		ReviewerRole: "DataArchitect",
		CreatedAt:    s.now(),
	})
	s.touch(&flow)
	s.appendTransition(&flow, "submit_ontology_review", StagePlanned, StageOntologyReviewing, actor, "提交本体审核")
	return flow, s.store.Save(flow)
}

func (s *Service) RecordOntologyVerdict(flowID, actor, role string, verdict ReviewTaskStatus, reason string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if role != "DataArchitect" {
		return Flow{}, fmt.Errorf("ontology review requires DataArchitect, got %s", role)
	}
	if flow.Stage != StageOntologyReviewing {
		return Flow{}, fmt.Errorf("ontology verdict requires stage %s, got %s", StageOntologyReviewing, flow.Stage)
	}
	if len(flow.OntologyReviews) == 0 {
		return Flow{}, fmt.Errorf("ontology review task is missing")
	}
	now := s.now()
	last := len(flow.OntologyReviews) - 1
	flow.OntologyReviews[last].Status = verdict
	flow.OntologyReviews[last].VerdictBy = actor
	flow.OntologyReviews[last].Reason = reason
	flow.OntologyReviews[last].ReviewedAt = &now
	from := flow.Stage
	if verdict == ReviewApproved {
		flow.Stage = StageOntologyApproved
	} else if verdict == ReviewRejected {
		flow.Stage = StageRejected
	} else {
		return Flow{}, fmt.Errorf("unsupported ontology verdict: %s", verdict)
	}
	s.touch(&flow)
	s.appendTransition(&flow, "record_ontology_verdict", from, flow.Stage, actor, reason)
	return flow, s.store.Save(flow)
}

func (s *Service) ApplyApprovedChange(flowID, actor string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StageOntologyApproved {
		return Flow{}, fmt.Errorf("apply approved change requires stage %s, got %s", StageOntologyApproved, flow.Stage)
	}
	from := flow.Stage
	flow.Stage = StageOntologyApplied
	flow.AppliedChangeID = "change-001"
	flow.DataResolution = DataPending
	s.touch(&flow)
	s.appendTransition(&flow, "apply_approved_change", from, flow.Stage, actor, "本体变更已应用")
	return flow, s.store.Save(flow)
}

func (s *Service) GenerateCollectionTasks(flowID, actor string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StageOntologyApplied && flow.Stage != StageDataResolving && flow.Stage != StageBlocked {
		return Flow{}, fmt.Errorf("generate collection tasks requires applied/data resolving/blocked stage, got %s", flow.Stage)
	}
	from := flow.Stage
	flow.Stage = StageDataResolving
	flow.CollectionTasks = append(flow.CollectionTasks, CollectionTask{
		ID:              fmt.Sprintf("collection-%03d", len(flow.CollectionTasks)+1),
		FlowID:          flow.ID,
		AppliedChangeID: flow.AppliedChangeID,
		EntityType:      flow.Draft.EntityType,
		Field:           flow.Draft.Field,
		Status:          CollectionReady,
		CreatedAt:       s.now(),
		UpdatedAt:       s.now(),
	})
	flow.DataResolution = DataPending
	s.touch(&flow)
	s.appendTransition(&flow, "generate_collection_tasks", from, flow.Stage, actor, "生成采集任务")
	return flow, s.store.Save(flow)
}

func (s *Service) DispatchCollectionTask(ctx context.Context, flowID, taskID, actor string) (Flow, error) {
	if s.dispatcher == nil {
		return Flow{}, fmt.Errorf("collection dispatcher is not configured")
	}
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	idx := -1
	for i := range flow.CollectionTasks {
		if flow.CollectionTasks[i].ID == taskID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Flow{}, fmt.Errorf("collection task not found: %s", taskID)
	}
	if flow.CollectionTasks[idx].Status != CollectionReady && flow.CollectionTasks[idx].Status != CollectionFailed {
		return Flow{}, fmt.Errorf("collection dispatch requires ready/failed task, got %s", flow.CollectionTasks[idx].Status)
	}
	from := flow.Stage
	flow.Stage = StageDataResolving
	flow.CollectionTasks[idx].Status = CollectionRunning
	flow.CollectionTasks[idx].UpdatedAt = s.now()
	flow.DataResolution = DataPending
	s.touch(&flow)
	s.appendTransition(&flow, "dispatch_collection_task", from, flow.Stage, actor, "派发采集任务")
	if err := s.store.Save(flow); err != nil {
		return Flow{}, err
	}
	if err := s.dispatcher.DispatchCollection(ctx, flow.CollectionTasks[idx]); err != nil {
		return s.RecordCollectionResult(flowID, taskID, actor, false, err.Error())
	}
	return s.RecordCollectionResult(flowID, taskID, actor, true, "")
}

func (s *Service) RecordCollectionResult(flowID, taskID, actor string, succeeded bool, lastError string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	idx := -1
	for i := range flow.CollectionTasks {
		if flow.CollectionTasks[i].ID == taskID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Flow{}, fmt.Errorf("collection task not found: %s", taskID)
	}
	from := flow.Stage
	flow.CollectionTasks[idx].Attempt++
	flow.CollectionTasks[idx].UpdatedAt = s.now()
	if succeeded {
		flow.CollectionTasks[idx].Status = CollectionSucceeded
		flow.CollectionTasks[idx].LastError = ""
		flow.Stage = StageDataResolving
		flow.DataResolution = DataPending
	} else {
		flow.CollectionTasks[idx].Status = CollectionFailed
		flow.CollectionTasks[idx].LastError = lastError
		flow.Stage = StageBlocked
		flow.DataResolution = DataIncomplete
	}
	s.touch(&flow)
	s.appendTransition(&flow, "record_collection_result", from, flow.Stage, actor, lastError)
	return flow, s.store.Save(flow)
}

func (s *Service) CreateDataReviewTasks(flowID, actor string, entityIDs []string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StageDataResolving {
		return Flow{}, fmt.Errorf("create data reviews requires stage %s, got %s", StageDataResolving, flow.Stage)
	}
	if len(flow.CollectionTasks) == 0 || flow.CollectionTasks[len(flow.CollectionTasks)-1].Status != CollectionSucceeded {
		return Flow{}, fmt.Errorf("succeeded collection task is required before data review")
	}
	collection := flow.CollectionTasks[len(flow.CollectionTasks)-1]
	for _, entityID := range entityIDs {
		flow.DataReviews = append(flow.DataReviews, DataReview{
			ID:               "data-review-" + entityID,
			FlowID:           flow.ID,
			CollectionTaskID: collection.ID,
			AppliedChangeID:  flow.AppliedChangeID,
			EntityID:         entityID,
			Status:           ReviewPending,
			ReviewerRole:     "Reviewer",
			CreatedAt:        s.now(),
		})
	}
	s.touch(&flow)
	s.appendTransition(&flow, "create_data_reviews", flow.Stage, flow.Stage, actor, "创建数据审核任务")
	return flow, s.store.Save(flow)
}

func (s *Service) RecordDataVerdict(flowID, actor, role string, verdict ReviewTaskStatus, reason string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if role != "Reviewer" {
		return Flow{}, fmt.Errorf("data review requires Reviewer, got %s", role)
	}
	if len(flow.DataReviews) == 0 {
		return Flow{}, fmt.Errorf("data review tasks are missing")
	}
	now := s.now()
	for i := range flow.DataReviews {
		flow.DataReviews[i].Status = verdict
		flow.DataReviews[i].VerdictBy = actor
		flow.DataReviews[i].Reason = reason
		flow.DataReviews[i].ReviewedAt = &now
	}
	from := flow.Stage
	if verdict == ReviewApproved {
		flow.DataResolution = DataVerified
	} else if verdict == ReviewRejected {
		flow.DataResolution = DataIncomplete
		flow.Stage = StageBlocked
	} else {
		return Flow{}, fmt.Errorf("unsupported data verdict: %s", verdict)
	}
	s.touch(&flow)
	s.appendTransition(&flow, "record_data_verdict", from, flow.Stage, actor, reason)
	return flow, s.store.Save(flow)
}

func (s *Service) MarkKnownGap(flowID, actor, reason string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.Stage != StageBlocked && flow.Stage != StageDataResolving && flow.Stage != StageOntologyApplied {
		return Flow{}, fmt.Errorf("mark known gap requires blocked/data resolving/applied stage, got %s", flow.Stage)
	}
	from := flow.Stage
	flow.Stage = StageBlocked
	flow.DataResolution = DataIncomplete
	s.touch(&flow)
	s.appendTransition(&flow, "mark_known_gap", from, flow.Stage, actor, reason)
	return flow, s.store.Save(flow)
}

func (s *Service) Close(flowID, actor, reason string) (Flow, error) {
	flow, err := s.store.Get(flowID)
	if err != nil {
		return Flow{}, err
	}
	if flow.DataResolution != DataVerified && flow.DataResolution != DataIncomplete && flow.Stage != StageRejected {
		return Flow{}, fmt.Errorf("close requires verified data, known gap, or rejected flow")
	}
	from := flow.Stage
	flow.Stage = StageClosed
	s.touch(&flow)
	s.appendTransition(&flow, "close", from, flow.Stage, actor, reason)
	return flow, s.store.Save(flow)
}

func (s *Service) GetFlow(flowID string) (Flow, error) {
	return s.store.Get(flowID)
}

func (s *Service) touch(flow *Flow) {
	flow.UpdatedAt = s.now()
}

func (s *Service) appendTransition(flow *Flow, action string, from, to Stage, actor, reason string) {
	s.seq++
	flow.Transitions = append(flow.Transitions, Transition{
		ID:     fmt.Sprintf("tr-%03d", s.seq),
		FlowID: flow.ID,
		Action: action,
		From:   from,
		To:     to,
		Actor:  actor,
		Reason: reason,
		At:     s.now(),
	})
}
