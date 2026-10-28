package registry

// Belief 单条信念 — 某个来源对某个属性值的断言
type Belief struct {
	Value      any
	Confidence float64
	SourceID   string
	ObservedAt string
}

// BeliefSet 信念集合 — 一个属性的多源叠加态
type BeliefSet struct {
	Beliefs   []Belief
	Collapsed any     // 当前最佳估计（最高置信度的值）
	Entropy   float64 // 分歧度：beliefs 之间的不一致程度（0=完全一致，1=完全矛盾）
}

// NewBeliefSet 从单一值创建（向后兼容）
func NewBeliefSet(value any, sourceID string, confidence float64) *BeliefSet {
	b := Belief{Value: value, Confidence: confidence, SourceID: sourceID}
	return &BeliefSet{Beliefs: []Belief{b}, Collapsed: value, Entropy: 0}
}

// AddBelief 加入新信念，重新计算坍缩值和分歧度
func (bs *BeliefSet) AddBelief(b Belief) {
	bs.Beliefs = append(bs.Beliefs, b)
	bs.recalculate()
}

func (bs *BeliefSet) recalculate() {
	if len(bs.Beliefs) == 0 {
		return
	}
	best := bs.Beliefs[0]
	for _, b := range bs.Beliefs[1:] {
		if b.Confidence > best.Confidence {
			best = b
		}
	}
	bs.Collapsed = best.Value
	bs.Entropy = bs.computeEntropy()
}

func (bs *BeliefSet) computeEntropy() float64 {
	if len(bs.Beliefs) <= 1 {
		return 0
	}
	distinct := make(map[any]bool)
	for _, b := range bs.Beliefs {
		distinct[b.Value] = true
	}
	if len(distinct) == 1 {
		return 0
	}
	return float64(len(distinct)-1) / float64(len(bs.Beliefs))
}
