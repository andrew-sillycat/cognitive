package pipeline

import (
	"context"
	"fmt"
)

// Chain 是一条受约束的成图算子链：线性左→右，Join 唯一汇合，只 Load 碰身份。
// 形状约束在 Validate 里写死校验——不是可配置项。
type Chain struct {
	ops []Operator
}

// NewChain 构造链并校验形状。形状非法直接返回错误（拒绝跑非法拓扑）。
func NewChain(ops ...Operator) (*Chain, error) {
	c := &Chain{ops: ops}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// validate 强制「本体成图」的形状约束。违反即拒——守住「不是 Airflow/kettle」。
func (c *Chain) validate() error {
	if len(c.ops) == 0 {
		return fmt.Errorf("pipeline: empty chain")
	}
	// 约束 1：起点必须是 Extract。
	if c.ops[0].Kind() != KindExtract {
		return fmt.Errorf("pipeline: chain must start with Extract, got %s", c.ops[0].Kind())
	}
	// 约束 2：终点必须是 Load（唯一碰身份的算子）。
	last := c.ops[len(c.ops)-1]
	if last.Kind() != KindLoad {
		return fmt.Errorf("pipeline: chain must end with Load, got %s", last.Kind())
	}
	// 约束 3：只 Load 碰身份；中途任何算子碰身份非法。
	for _, op := range c.ops[:len(c.ops)-1] {
		if op.Kind().touchesIdentity() {
			return fmt.Errorf("pipeline: only Load may touch identity, %s violates", op.Name())
		}
	}
	// 约束 4：Join 最多一个（唯一汇合点）。
	joinCount := 0
	for _, op := range c.ops {
		if op.Kind() == KindJoin {
			joinCount++
		}
	}
	if joinCount > 1 {
		return fmt.Errorf("pipeline: Join must be the single confluence, found %d", joinCount)
	}
	// 约束 5：Filter/Dedup（P2）只能落在 Join 与 Map 之间。
	if err := c.validateInsertSlot(); err != nil {
		return err
	}
	return nil
}

// validateInsertSlot 校验 Filter/Dedup 只在 Join↔Map 之间。
func (c *Chain) validateInsertSlot() error {
	joinIdx, mapIdx := -1, -1
	for i, op := range c.ops {
		switch op.Kind() {
		case KindJoin:
			joinIdx = i
		case KindMap:
			mapIdx = i
		}
	}
	for i, op := range c.ops {
		if op.Kind() != KindFilter && op.Kind() != KindDedup {
			continue
		}
		// 必须在 Join 之后、Map 之前。
		if joinIdx < 0 || mapIdx < 0 || i <= joinIdx || i >= mapIdx {
			return fmt.Errorf("pipeline: %s (%s) must sit between Join and Map", op.Name(), op.Kind())
		}
	}
	return nil
}

// Kinds 返回链上算子类别序列（调试 / 展示用）。
func (c *Chain) Kinds() []OpKind {
	ks := make([]OpKind, len(c.ops))
	for i, op := range c.ops {
		ks[i] = op.Kind()
	}
	return ks
}

// Run 线性左→右执行：每个算子吃上游输出、吐给下游。
// 上游输出作为下游输入，单一数据流，无分支无回环。
func (c *Chain) Run(ctx context.Context, seed []RowSet) ([]RowSet, error) {
	cur := seed
	for _, op := range c.ops {
		out, err := op.Process(ctx, cur)
		if err != nil {
			return nil, fmt.Errorf("pipeline: operator %s failed: %w", op.Name(), err)
		}
		cur = out
	}
	return cur, nil
}
