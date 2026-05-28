package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"dintal.io/harvest/changeflow"
)

type demoQuestion struct {
	ID    string
	Title string
}

type demoEntity struct {
	ID      string
	Brand   string
	Model   string
	Reason  string
	Values  map[string]any
	Quality string
}

type demoSession struct {
	machine         *changeflow.StateMachine
	flow            *changeflow.OntologyChangeFlow
	ontologyVersion string
	ontologyFields  map[string]string
	questions       []demoQuestion
	entities        []demoEntity
	seq             int
	now             func() time.Time
}

func newDemoSession() *demoSession {
	fixed := time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
	return &demoSession{
		machine:         changeflow.NewStateMachine(),
		ontologyVersion: "1.0",
		ontologyFields: map[string]string{
			"brand":  "string",
			"model":  "string",
			"reason": "string",
		},
		questions: []demoQuestion{{ID: "qt-001", Title: "宝马X3召回数量是多少？"}},
		entities: []demoEntity{
			{ID: "rc-001", Brand: "宝马", Model: "X3", Reason: "燃油泵缺陷", Values: map[string]any{}, Quality: "verified"},
			{ID: "rc-002", Brand: "宝马", Model: "5系", Reason: "安全气囊故障", Values: map[string]any{}, Quality: "verified"},
			{ID: "rc-003", Brand: "奔驰", Model: "C级", Reason: "转向泄漏", Values: map[string]any{}, Quality: "verified"},
		},
		now: func() time.Time { return fixed },
	}
}

func main() {
	session := newDemoSession()
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("  dintal-harvest ChangeFlow CLI Demo")
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("输入 help 查看命令，输入 quit 退出。")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("changeflow> ")
		if !scanner.Scan() {
			break
		}
		cmd := strings.TrimSpace(scanner.Text())
		if cmd == "" {
			continue
		}
		if cmd == "quit" || cmd == "exit" {
			break
		}
		if err := session.handle(cmd); err != nil {
			fmt.Printf("  ✗ %v\n", err)
		}
		fmt.Println()
	}
}

func (s *demoSession) handle(cmd string) error {
	switch cmd {
	case "help":
		s.printHelp()
	case "status":
		s.printStatus()
	case "ontology":
		s.printOntology()
	case "question":
		s.printQuestion()
	case "draft":
		return s.createDraft()
	case "plan":
		return s.generatePlan()
	case "submit":
		return s.submitReview()
	case "approve-ontology":
		return s.approveOntology()
	case "reject-ontology":
		return s.rejectOntology()
	case "apply":
		return s.applyOntology()
	case "tasks":
		return s.generateCollectionTasks()
	case "collect-ok":
		return s.collectOK()
	case "collect-fail":
		return s.collectFail()
	case "retry":
		return s.retryCollection()
	case "mark-incomplete":
		return s.markIncomplete()
	case "review-data":
		return s.createDataReviews()
	case "verify-data":
		return s.verifyData()
	case "reject-data":
		return s.rejectData()
	case "close":
		return s.closeFlow()
	case "close-gap":
		return s.closeWithKnownGap()
	case "timeline":
		s.printTimeline()
	case "run happy":
		return s.runHappy()
	case "run fail":
		return s.runFail()
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

func (s *demoSession) printHelp() {
	fmt.Println("命令:")
	fmt.Println("  status, ontology, question, timeline")
	fmt.Println("  draft, plan, submit, approve-ontology, reject-ontology, apply")
	fmt.Println("  tasks, collect-ok, collect-fail, retry, mark-incomplete")
	fmt.Println("  review-data, verify-data, reject-data, close, close-gap")
	fmt.Println("  run happy, run fail, quit")
}

func (s *demoSession) printStatus() {
	status := changeflow.ChangeFlowStatus("not_started")
	collections := 0
	reviews := 0
	if s.flow != nil {
		status = s.flow.Status
		collections = len(s.flow.CollectionTasks)
		reviews = len(s.flow.DataReviews)
	}
	fmt.Printf("状态: %s\n", status)
	fmt.Printf("本体版本: %s\n", s.ontologyVersion)
	fmt.Printf("采集任务: %d, 数据审核: %d\n", collections, reviews)
}

func (s *demoSession) printOntology() {
	keys := make([]string, 0, len(s.ontologyFields))
	for k := range s.ontologyFields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("VehicleRecall @ v%s\n", s.ontologyVersion)
	for _, k := range keys {
		fmt.Printf("  - %s: %s\n", k, s.ontologyFields[k])
	}
	if _, ok := s.ontologyFields["affected_count"]; !ok {
		fmt.Println("  affected_count 尚未进入正式本体。")
	}
}

func (s *demoSession) printQuestion() {
	q := s.questions[0]
	fmt.Printf("历史问题 %s: %s\n", q.ID, q.Title)
	if _, ok := s.ontologyFields["affected_count"]; !ok {
		fmt.Println("回答能力: 当前本体不支持 affected_count。")
		return
	}
	verified := 0
	pending := 0
	for _, e := range s.entities {
		if _, ok := e.Values["affected_count"]; !ok {
			continue
		}
		if e.Quality == "verified" {
			verified++
		} else {
			pending++
		}
	}
	switch {
	case verified > 0:
		fmt.Printf("回答能力: 可回答，verified 数据 %d 条。\n", verified)
	case pending > 0:
		fmt.Printf("回答能力: 已采集 %d 条，但尚未通过 Reviewer 审核。\n", pending)
	default:
		fmt.Println("回答能力: 本体已支持，但采集任务失败或未完成，暂无可信数据。")
	}
}

func (s *demoSession) createDraft() error {
	if s.flow != nil {
		return fmt.Errorf("flow already exists: %s", s.flow.ID)
	}
	now := s.now()
	s.flow = &changeflow.OntologyChangeFlow{
		ID:     "flow-001",
		Status: changeflow.StatusDraftCreated,
		Draft: changeflow.OntologyChangeDraft{
			ID:          "draft-001",
			Kind:        changeflow.DraftAddProperty,
			EntityType:  "VehicleRecall",
			Field:       "affected_count",
			FieldType:   "int",
			Description: "召回影响数量",
			Reason:      "历史问题频繁询问召回数量",
			Source: changeflow.DraftSourceContext{
				Type:  "question",
				ID:    s.questions[0].ID,
				Title: s.questions[0].Title,
			},
			CreatedBy: "mentor-001",
			CreatedAt: now,
		},
		CreatedBy: "mentor-001",
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.appendTransition(changeflow.EventCreateDraft, "mentor-001", "导师从历史问题创建草案", "", changeflow.StatusDraftCreated)
	fmt.Println("✓ 草案已创建: VehicleRecall.affected_count")
	return nil
}

func (s *demoSession) generatePlan() error {
	if err := s.transition(changeflow.EventGeneratePlan, "system", "生成任务规划"); err != nil {
		return err
	}
	if err := s.transition(changeflow.EventPlanGenerated, "system", "规划完成"); err != nil {
		return err
	}
	s.flow.Plan = &changeflow.ChangePlan{
		ID:      "plan-001",
		FlowID:  s.flow.ID,
		DraftID: s.flow.Draft.ID,
		Diff: changeflow.OntologyDiff{
			Kind:        changeflow.DraftAddProperty,
			EntityType:  "VehicleRecall",
			Field:       "affected_count",
			FieldType:   "int",
			Description: "召回影响数量",
		},
		Impact: changeflow.ImpactAnalysis{
			AffectedEntityTypes: []string{"VehicleRecall"},
			AffectedQueries:     []string{s.questions[0].ID},
			RequiresCollection:  true,
			Notes:               []string{"需要为历史召回实体补采 affected_count"},
		},
		Risk: changeflow.RiskMedium,
		CollectionSuggestions: []changeflow.CollectionSuggestion{{
			EntityType: "VehicleRecall",
			Field:      "affected_count",
			Source:     "samr",
			Schedule:   "once",
			Reason:     "补齐新增本体字段的数据闭环",
		}},
		CreatedAt: s.now(),
	}
	fmt.Println("✓ 规划完成: risk=medium, requires_collection=true")
	return nil
}

func (s *demoSession) submitReview() error {
	if err := s.transition(changeflow.EventSubmitOntologyReview, "mentor-001", "提交 DataArchitect 审核"); err != nil {
		return err
	}
	s.flow.OntologyReviews = append(s.flow.OntologyReviews, changeflow.OntologyReviewTask{
		ID:           "ontology-review-001",
		FlowID:       s.flow.ID,
		PlanID:       s.flow.Plan.ID,
		Status:       changeflow.OntologyReviewPending,
		ReviewerRole: "DataArchitect",
		CreatedAt:    s.now(),
	})
	fmt.Println("✓ 本体审核任务已创建: ontology-review-001 → DataArchitect")
	return nil
}

func (s *demoSession) approveOntology() error {
	if err := s.transition(changeflow.EventApproveOntologyChange, "data-architect-001", "本体变更合理"); err != nil {
		return err
	}
	now := s.now()
	last := len(s.flow.OntologyReviews) - 1
	s.flow.OntologyReviews[last].Status = changeflow.OntologyReviewApproved
	s.flow.OntologyReviews[last].Verdict = changeflow.VerdictApproved
	s.flow.OntologyReviews[last].ReviewedBy = "data-architect-001"
	s.flow.OntologyReviews[last].ReviewedAt = &now
	fmt.Println("✓ DataArchitect 已批准本体变更")
	return nil
}

func (s *demoSession) rejectOntology() error {
	if err := s.transition(changeflow.EventRejectOntologyChange, "data-architect-001", "需要补充影响分析"); err != nil {
		return err
	}
	now := s.now()
	last := len(s.flow.OntologyReviews) - 1
	s.flow.OntologyReviews[last].Status = changeflow.OntologyReviewRejected
	s.flow.OntologyReviews[last].Verdict = changeflow.VerdictRejected
	s.flow.OntologyReviews[last].ReviewedBy = "data-architect-001"
	s.flow.OntologyReviews[last].ReviewedAt = &now
	fmt.Println("✓ DataArchitect 已拒绝，本体未变更")
	return nil
}

func (s *demoSession) applyOntology() error {
	if err := s.transition(changeflow.EventApplyOntologyChange, "system", "开始应用已批准本体变更"); err != nil {
		return err
	}
	s.ontologyVersion = "1.1"
	s.ontologyFields["affected_count"] = "int"
	s.flow.AppliedChangeID = "change-001"
	if err := s.transition(changeflow.EventOntologyChangeApplied, "system", "正式版本 v1.1 已生效"); err != nil {
		return err
	}
	fmt.Println("✓ 本体变更已应用: VehicleRecall.affected_count @ v1.1")
	return nil
}

func (s *demoSession) generateCollectionTasks() error {
	if err := s.transition(changeflow.EventGenerateCollectionTasks, "system", "根据已批准版本生成采集任务"); err != nil {
		return err
	}
	s.flow.CollectionTasks = append(s.flow.CollectionTasks, changeflow.CollectionTask{
		ID:              "collect-001",
		FlowID:          s.flow.ID,
		AppliedChangeID: s.flow.AppliedChangeID,
		EntityType:      "VehicleRecall",
		Field:           "affected_count",
		Source:          "samr",
		Status:          changeflow.CollectionTaskReady,
		Attempt:         0,
		CreatedAt:       s.now(),
		UpdatedAt:       s.now(),
	})
	if err := s.transition(changeflow.EventCollectionTasksGenerated, "system", "采集任务已生成"); err != nil {
		return err
	}
	fmt.Println("✓ 采集任务已生成: collect-001")
	return nil
}

func (s *demoSession) collectOK() error {
	if err := s.transition(changeflow.EventStartCollection, "collector", "开始采集"); err != nil {
		return err
	}
	for i := range s.entities {
		s.entities[i].Values["affected_count"] = []int{12800, 5300, 2100}[i]
		s.entities[i].Quality = "unverified"
	}
	last := len(s.flow.CollectionTasks) - 1
	s.flow.CollectionTasks[last].Status = changeflow.CollectionTaskSucceeded
	s.flow.CollectionTasks[last].Attempt++
	s.flow.CollectionTasks[last].UpdatedAt = s.now()
	if err := s.transition(changeflow.EventCollectionSucceeded, "collector", "采集成功，等待 Reviewer 审核"); err != nil {
		return err
	}
	fmt.Println("✓ 采集成功: 3 条 affected_count 已入库为 unverified")
	return nil
}

func (s *demoSession) collectFail() error {
	if err := s.transition(changeflow.EventStartCollection, "collector", "开始采集"); err != nil {
		return err
	}
	last := len(s.flow.CollectionTasks) - 1
	s.flow.CollectionTasks[last].Status = changeflow.CollectionTaskFailed
	s.flow.CollectionTasks[last].Attempt++
	s.flow.CollectionTasks[last].LastError = "SAMR 页面结构变化，字段抽取失败"
	s.flow.CollectionTasks[last].UpdatedAt = s.now()
	if err := s.transition(changeflow.EventCollectionFailed, "collector", s.flow.CollectionTasks[last].LastError); err != nil {
		return err
	}
	fmt.Println("✓ 已记录采集失败: SAMR 页面结构变化，字段抽取失败")
	return nil
}

func (s *demoSession) retryCollection() error {
	if err := s.transition(changeflow.EventRetryCollection, "operator", "重试采集"); err != nil {
		return err
	}
	last := len(s.flow.CollectionTasks) - 1
	s.flow.CollectionTasks[last].Status = changeflow.CollectionTaskReady
	s.flow.CollectionTasks[last].UpdatedAt = s.now()
	fmt.Println("✓ 采集任务已回到 ready")
	return nil
}

func (s *demoSession) markIncomplete() error {
	if err := s.transition(changeflow.EventMarkDataIncomplete, "operator", "长期无法补齐，标记已知数据缺口"); err != nil {
		return err
	}
	fmt.Println("✓ 已标记: 本体已支持，但数据未闭环")
	return nil
}

func (s *demoSession) createDataReviews() error {
	if err := s.transition(changeflow.EventCreateDataReviewTasks, "system", "创建 Reviewer 数据审核任务"); err != nil {
		return err
	}
	for _, e := range s.entities {
		s.flow.DataReviews = append(s.flow.DataReviews, changeflow.DataReviewTask{
			ID:               "data-review-" + e.ID,
			FlowID:           s.flow.ID,
			CollectionTaskID: s.flow.CollectionTasks[0].ID,
			AppliedChangeID:  s.flow.AppliedChangeID,
			EntityID:         e.ID,
			EntityType:       "VehicleRecall",
			Status:           changeflow.DataReviewPending,
			ReviewerRole:     "Reviewer",
			CreatedAt:        s.now(),
		})
	}
	fmt.Println("✓ 数据审核任务已创建: 3 个 → Reviewer")
	return nil
}

func (s *demoSession) verifyData() error {
	if err := s.transition(changeflow.EventApproveOrCorrectData, "reviewer-001", "核对官方公告一致"); err != nil {
		return err
	}
	now := s.now()
	for i := range s.flow.DataReviews {
		s.flow.DataReviews[i].Status = changeflow.DataReviewVerified
		s.flow.DataReviews[i].Verdict = changeflow.VerdictApproved
		s.flow.DataReviews[i].ReviewedBy = "reviewer-001"
		s.flow.DataReviews[i].ReviewedAt = &now
	}
	for i := range s.entities {
		s.entities[i].Quality = "verified"
	}
	fmt.Println("✓ Reviewer 已审核通过，数据进入 verified 查询域")
	return nil
}

func (s *demoSession) rejectData() error {
	if err := s.transition(changeflow.EventRejectData, "reviewer-001", "采集值与公告不一致"); err != nil {
		return err
	}
	now := s.now()
	for i := range s.flow.DataReviews {
		s.flow.DataReviews[i].Status = changeflow.DataReviewRejected
		s.flow.DataReviews[i].Verdict = changeflow.VerdictRejected
		s.flow.DataReviews[i].ReviewedBy = "reviewer-001"
		s.flow.DataReviews[i].ReviewedAt = &now
	}
	fmt.Println("✓ Reviewer 已拒绝，需修正并重采集")
	return nil
}

func (s *demoSession) closeFlow() error {
	if err := s.transition(changeflow.EventCloseFlow, "system", "本体和数据闭环完成"); err != nil {
		return err
	}
	fmt.Println("✓ Flow 已闭环关闭")
	return nil
}

func (s *demoSession) closeWithKnownGap() error {
	if err := s.transition(changeflow.EventCloseWithKnownGap, "operator", "带已知数据缺口归档"); err != nil {
		return err
	}
	fmt.Println("✓ Flow 已带已知缺口归档")
	return nil
}

func (s *demoSession) runHappy() error {
	steps := []func() error{s.createDraft, s.generatePlan, s.submitReview, s.approveOntology, s.applyOntology, s.generateCollectionTasks, s.collectOK, s.createDataReviews, s.verifyData, s.closeFlow}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (s *demoSession) runFail() error {
	steps := []func() error{s.createDraft, s.generatePlan, s.submitReview, s.approveOntology, s.applyOntology, s.generateCollectionTasks, s.collectFail, s.markIncomplete, s.closeWithKnownGap}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (s *demoSession) transition(event changeflow.ChangeFlowEvent, actor, reason string) error {
	if s.flow == nil {
		return fmt.Errorf("flow not created; run draft first")
	}
	from := s.flow.Status
	to, err := s.machine.Next(from, event)
	if err != nil {
		return err
	}
	s.flow.Status = to
	s.flow.UpdatedAt = s.now()
	s.appendTransition(event, actor, reason, from, to)
	return nil
}

func (s *demoSession) appendTransition(event changeflow.ChangeFlowEvent, actor, reason string, from, to changeflow.ChangeFlowStatus) {
	s.seq++
	s.flow.Transitions = append(s.flow.Transitions, changeflow.StateTransition{
		ID:     fmt.Sprintf("tr-%03d", s.seq),
		FlowID: s.flow.ID,
		Event:  event,
		From:   from,
		To:     to,
		Actor:  actor,
		Reason: reason,
		At:     s.now(),
	})
}

func (s *demoSession) printTimeline() {
	if s.flow == nil {
		fmt.Println("暂无 flow。")
		return
	}
	for _, tr := range s.flow.Transitions {
		fmt.Printf("%s: %s --%s--> %s (%s)\n", tr.ID, tr.From, tr.Event, tr.To, tr.Actor)
	}
}
