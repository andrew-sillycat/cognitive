package cognitive

import (
	"context"

	"dintal.io/ontology/schema"
)

// RoutingPlanner 审批链路规划器 —— 把来文文本算成审批链路（部门→人）。
//
// 声明式架构下，路由"怎么算"是可替换的策略：服务只依赖接口，不关心是写死的 demo
// 还是跑职责匹配规则的真路由。换 planner 不改 DraftingService（纲领 §0.1）。
type RoutingPlanner interface {
	// Plan 拿来文文本 + 关联 run，算出审批链路。
	// run 提供 run_id 供路由留痕（RuleTrace）挂靠，实现可选用。
	Plan(ctx context.Context, run *schema.CapabilityRun, text string) ([]ApprovalDept, error)
}

// StubRoutingPlanner M1 的写死路由：一个部门两个串行审批人，纯 demo。
// 不依赖任何本体规则/数据，永远返回固定链路。标记为 demo，不伪装真实路由。
type StubRoutingPlanner struct{}

func NewStubRoutingPlanner() *StubRoutingPlanner { return &StubRoutingPlanner{} }

func (p *StubRoutingPlanner) Plan(_ context.Context, _ *schema.CapabilityRun, _ string) ([]ApprovalDept, error) {
	return []ApprovalDept{
		{
			DeptID: "dept_office", DeptName: "办公室（demo）", Order: 0,
			Approvers: []ApprovalPerson{
				{PersonID: "person_a", Name: "审批人甲", Order: 0, Status: ApproverPending},
				{PersonID: "person_b", Name: "审批人乙", Order: 1, Status: ApproverPending},
			},
		},
	}, nil
}

// LogicRoutingPlanner 真路由：跑 LogicEngine 的职责匹配规则，把命中的部门串成链路。
//
// 诚实边界（M2 数据现实）：
//   - 部门路由是真的 —— 由 LogicEngine 跑职责关键词匹配规则得出，留痕 RuleTrace 可反查。
//   - 审批人(persons)无真实数据来源 —— 当前本体未含 person 解析层，故每部门审批人留空
//     （Approvers 为空切片），绝不硬编假人（红线：不伪造数据）。
//     待 structured-data 的 person 数据接入本体后，由 personResolver 补全。
type LogicRoutingPlanner struct {
	engine *LogicEngine
}

func NewLogicRoutingPlanner(engine *LogicEngine) *LogicRoutingPlanner {
	return &LogicRoutingPlanner{engine: engine}
}

func (p *LogicRoutingPlanner) Plan(ctx context.Context, run *schema.CapabilityRun, text string) ([]ApprovalDept, error) {
	res, err := p.engine.Execute(ctx, run, LogicExecuteInput{
		Input: text,
		Facts: map[string]string{"Task.content": text},
	})
	if err != nil {
		return nil, err
	}

	// 从命中规则的写目标里抽出路由到的部门。
	// 路由类规则写 RoutingPlan.departments，其命中即一个部门入链。
	depts := []ApprovalDept{}
	seen := map[string]bool{}
	order := 0
	for _, tr := range res.Traces {
		if tr.Status != RuleTraceMatched || tr.OverriddenBy != "" {
			continue
		}
		deptName := routedDepartment(tr)
		if deptName == "" || seen[deptName] {
			continue
		}
		seen[deptName] = true
		depts = append(depts, ApprovalDept{
			DeptID:    "dept:" + deptName,
			DeptName:  deptName,
			Order:     order,
			Approvers: []ApprovalPerson{}, // persons 无真实来源，留空不伪造
		})
		order++
	}
	return depts, nil
}

// routedDepartment 从规则留痕里取它路由到的部门名。
// M2：取 written_values 里 RoutingPlan.departments 的值；取不到回退规则名。
func routedDepartment(tr RuleTrace) string {
	if tr.WrittenValues != nil {
		if v := tr.WrittenValues["RoutingPlan.departments"]; v != "" {
			return v
		}
	}
	return tr.RuleName
}
