package cognitive

import (
	"context"
	"fmt"

	"dintal.io/ontology/projection"
)

// MetaModelService 元模型自省服务 — 暴露本体结构定义供 UI 和 Agent 查询。
//
// 集成模式：
//   - Claw Setup 时调用 ListMetaModels + GetTopology → 自动配置 Workspace 各层
//   - Agent 运行时调用 GetMetaModelDetail → 理解"本体的结构是什么"
//   - UI 呈现"元模型浏览器"页面 → 展示完整结构和引用图
type MetaModelService struct {
	snapshot SnapshotProvider
}

func NewMetaModelService(snapshot SnapshotProvider) *MetaModelService {
	return &MetaModelService{snapshot: snapshot}
}

// ListMetaModels 返回所有元模型的概览列表
func (s *MetaModelService) ListMetaModels(_ context.Context) ([]projection.MetaModelSummary, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	p := projection.NewProjector(model)
	return p.ListMetaModels(), nil
}

// GetMetaModelDetail 返回单个元模型的详情视图
func (s *MetaModelService) GetMetaModelDetail(_ context.Context, name string) (*projection.MetaModelDetailView, error) {
	if name == "" {
		return nil, fmt.Errorf("cognitive: meta_model name is required")
	}
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	p := projection.NewProjector(model)
	detail := p.GetMetaModelDetail(name)
	if detail == nil {
		return nil, fmt.Errorf("cognitive: meta_model %q not found", name)
	}
	return detail, nil
}

// GetMetaModelTopology 返回完整的元模型引用拓扑图
func (s *MetaModelService) GetMetaModelTopology(_ context.Context) (*projection.MetaModelTopology, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	p := projection.NewProjector(model)
	return p.GetMetaModelTopology(), nil
}
