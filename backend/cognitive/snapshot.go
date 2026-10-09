package cognitive

import (
	"sync/atomic"

	"dintal.io/ontology/schema"
)

// 引擎标识常量 —— 当前认知中心引擎自身的本体版本与元模型纪元。
// 用于判定 model_pack manifest 的 requires 是否与当前引擎兼容（红线 4：兼容性由后端做）。
// 对齐 model_packs/futian-oa-drafting-v0.2/manifest.yaml 的 requires 声明。
const (
	EngineOntologyVersion = "0.2.0"
	EngineMetamodelEpoch  = "cognitive-center-v0.2"
)

// LiveSnapshot 是可热换的 SnapshotProvider：内部持 atomic.Pointer，
// SetModel 原子替换即全局生效 —— 这就是"切换时原子失效缓存并重读"（红线 2）。
//
// 换包流程：SwitchActive 在核对清单全 pass 后调用 SetModel(candidate)，
// 全域依赖 SnapshotProvider.CurrentModel() 的认知服务（skeleton/instance/...）
// 下一次请求即读到新模型；旧模型指针仍在内存（DB 里旧包数据天然保留可切回）。
//
// 对比 StaticSnapshot（裸指针，构造后不可变）：生产 cognitive-server 用 LiveSnapshot，
// StaticSnapshot 保留给 demo/单测。
type LiveSnapshot struct {
	p atomic.Pointer[schema.OntologyModel]
}

// NewLiveSnapshot 构造一个初始指向 m 的可热换快照。
func NewLiveSnapshot(m *schema.OntologyModel) *LiveSnapshot {
	s := &LiveSnapshot{}
	s.p.Store(m)
	return s
}

// CurrentModel 返回当前激活的本体模型（按需动态读，换包后立即可见）。
func (s *LiveSnapshot) CurrentModel() *schema.OntologyModel {
	return s.p.Load()
}

// SetModel 原子替换激活模型 —— 切换 active 包的提交动作。
// 调用方须保证只在核对清单全 pass 后调用（见 ModelPackService.SwitchActive）。
func (s *LiveSnapshot) SetModel(m *schema.OntologyModel) {
	s.p.Store(m)
}
