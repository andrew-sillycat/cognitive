package cognitive

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DraftingTask 拟办件聚合根（架构 §16）。把一段来文 txt 抽象成可追溯、可流转的 Task。
//
// 复用 capability_run（A 方案）：Task 持有 RunID，路由留痕(RuleTrace)与审批留痕(ActionLog)
// 都挂这个 run_id，溯源经 CapabilityRuntime.Trace(run_id) 聚合。Task 不另造留痕维度。
type DraftingTask struct {
	TaskID    string          `json:"task_id"`
	Title     string          `json:"title"`
	Status    string          `json:"status"` // 状态机当前态（pending/processing/completed/returned）
	RunID     string          `json:"run_id"` // 关联的 capability_run，溯源聚合键
	Source    DraftingSource  `json:"source"`
	Extract   DraftingExtract `json:"extract"`
	Chain     []ApprovalDept  `json:"routing_chain"`
	Cursor    ApprovalCursor  `json:"cursor"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// DraftingSource 来文来源（M1：纯 txt，不解析文档）。
type DraftingSource struct {
	Text       string `json:"text"` // 来文正文纯文本
	ReceivedAt string `json:"received_at"`
}

// DraftingExtract AI 提炼结果（M1：不调 LLM，留空或截断占位）。
type DraftingExtract struct {
	Summary        string   `json:"summary,omitempty"`
	Points         []string `json:"points,omitempty"`
	RecognizedUnit string   `json:"recognized_unit,omitempty"`
}

// ApprovalDept 审批链路里的一个部门（串行）。
type ApprovalDept struct {
	DeptID    string           `json:"dept_id"`
	DeptName  string           `json:"dept_name"`
	Order     int              `json:"order"`
	Approvers []ApprovalPerson `json:"approvers"`
}

// ApprovalPerson 部门内一个审批人（串行）。
type ApprovalPerson struct {
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Order    int    `json:"order"`
	Status   string `json:"status"` // pending/approved/returned
	Reason   string `json:"reason,omitempty"`
	ActedAt  string `json:"acted_at,omitempty"`
}

// ApprovalCursor 指向当前待批人（processing 态有效）。
type ApprovalCursor struct {
	DeptIndex     int `json:"dept_index"`
	ApproverIndex int `json:"approver_index"`
}

// 审批人状态常量。
const (
	ApproverPending  = "pending"
	ApproverApproved = "approved"
	ApproverReturned = "returned"
)

// CurrentApprover 返回 cursor 指向的待批人指针；越界返回 nil（链路已走完）。
func (t *DraftingTask) CurrentApprover() *ApprovalPerson {
	if t.Cursor.DeptIndex < 0 || t.Cursor.DeptIndex >= len(t.Chain) {
		return nil
	}
	dept := &t.Chain[t.Cursor.DeptIndex]
	if t.Cursor.ApproverIndex < 0 || t.Cursor.ApproverIndex >= len(dept.Approvers) {
		return nil
	}
	return &dept.Approvers[t.Cursor.ApproverIndex]
}

// AdvanceCursor 把 cursor 前移一位；返回是否已走完整条链（true=链尾越界）。
func (t *DraftingTask) AdvanceCursor() bool {
	dept := &t.Chain[t.Cursor.DeptIndex]
	if t.Cursor.ApproverIndex+1 < len(dept.Approvers) {
		t.Cursor.ApproverIndex++
		return false
	}
	// 本部门批完，进下一部门
	if t.Cursor.DeptIndex+1 < len(t.Chain) {
		t.Cursor.DeptIndex++
		t.Cursor.ApproverIndex = 0
		return false
	}
	return true // 链尾
}

// ResetChain 整体重置：所有审批人回 pending、cursor 归零（reset_all effect 的核心，§16.4.3）。
// 不清留痕历史（ActionLog 在别处，本方法只动当前链路状态）。
func (t *DraftingTask) ResetChain() {
	for di := range t.Chain {
		for ai := range t.Chain[di].Approvers {
			t.Chain[di].Approvers[ai].Status = ApproverPending
			t.Chain[di].Approvers[ai].Reason = ""
			t.Chain[di].Approvers[ai].ActedAt = ""
		}
	}
	t.Cursor = ApprovalCursor{DeptIndex: 0, ApproverIndex: 0}
}

// --- taskid 编码：Task-{当天序号}-{yyyyMMddHHmmss} ---

// EncodeTaskID 生成 taskid。dayIndex 为当天序号（调用方在事务内取 COUNT(当天)+1，防并发重号）。
func EncodeTaskID(dayIndex int, now time.Time) string {
	return fmt.Sprintf("Task-%d-%s", dayIndex, now.Format("20060102150405"))
}

// --- DraftingTaskStore ---

// DraftingTaskStore 拟办件持久化。
type DraftingTaskStore interface {
	Create(ctx context.Context, task *DraftingTask) error
	Get(ctx context.Context, taskID string) (*DraftingTask, error)
	Update(ctx context.Context, task *DraftingTask) error
	// CountByDay 返回某日期(yyyyMMdd)已建 Task 数，用于当天序号。
	CountByDay(ctx context.Context, day string) (int, error)
}

// MemDraftingTaskStore 内存实现（M1 开发用）。
type MemDraftingTaskStore struct {
	mu    sync.RWMutex
	tasks map[string]*DraftingTask
}

func NewMemDraftingTaskStore() *MemDraftingTaskStore {
	return &MemDraftingTaskStore{tasks: make(map[string]*DraftingTask)}
}

func (s *MemDraftingTaskStore) Create(_ context.Context, task *DraftingTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[task.TaskID]; ok {
		return fmt.Errorf("drafting task %q already exists", task.TaskID)
	}
	s.tasks[task.TaskID] = task
	return nil
}

func (s *MemDraftingTaskStore) Get(_ context.Context, taskID string) (*DraftingTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tasks[taskID], nil
}

func (s *MemDraftingTaskStore) List(_ context.Context) ([]*DraftingTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]*DraftingTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		items = append(items, task)
	}
	return items, nil
}

func (s *MemDraftingTaskStore) Update(_ context.Context, task *DraftingTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[task.TaskID]; !ok {
		return fmt.Errorf("drafting task %q not found", task.TaskID)
	}
	s.tasks[task.TaskID] = task
	return nil
}

func (s *MemDraftingTaskStore) CountByDay(_ context.Context, day string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, t := range s.tasks {
		if len(t.CreatedAt) >= 10 && dayKey(t.CreatedAt) == day {
			n++
		}
	}
	return n, nil
}

// dayKey 从 RFC3339 时间串取 yyyyMMdd。
func dayKey(rfc3339 string) string {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return ""
	}
	return t.Format("20060102")
}
