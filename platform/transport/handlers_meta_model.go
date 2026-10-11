package transport

import (
	"net/http"
	"strings"
)

// GET /api/cognitive/meta-models
// 返回所有元模型的概览列表 — Claw Setup 时调用以配置 Workspace 各层。
//
// 集成模式：
//   - Claw 启动/重配置时 GET /api/cognitive/meta-models → 获取元模型清单
//   - 根据返回的元模型结构，自动注册工具、配置知识层、生成任务模板
//   - Agent 运行时也可查询以理解本体结构
func (s *server) handleMetaModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.MetaModel == nil {
		http.Error(w, "meta-model service not configured", http.StatusServiceUnavailable)
		return
	}
	summaries, err := s.deps.MetaModel.ListMetaModels(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"meta_models":   summaries,
		"total":         len(summaries),
		"model_version": s.deps.ModelVersion,
	})
}

// GET /api/cognitive/meta-models/{name}
// 返回单个元模型的详情视图 — 字段定义、引用拓扑、实例统计。
//
// 这是"元模型浏览器"的二级页面数据源。
func (s *server) handleMetaModelDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.MetaModel == nil {
		http.Error(w, "meta-model service not configured", http.StatusServiceUnavailable)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/api/cognitive/meta-models/")
	if name == "" || name == "topology" {
		// /api/cognitive/meta-models/topology 走 handleMetaModelTopology
		http.Error(w, "meta_model name is required", http.StatusBadRequest)
		return
	}
	detail, err := s.deps.MetaModel.GetMetaModelDetail(r.Context(), name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, detail)
}

// GET /api/cognitive/meta-models-topology
// 返回完整的元模型引用拓扑图 — 供前端绘制元模型关系图。
//
// 集成模式：
//   - Claw Setup 调用此接口了解元模型间依赖关系
//   - UI 用 nodes + edges 绘制元模型结构图
func (s *server) handleMetaModelTopology(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.MetaModel == nil {
		http.Error(w, "meta-model service not configured", http.StatusServiceUnavailable)
		return
	}
	topology, err := s.deps.MetaModel.GetMetaModelTopology(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, topology)
}
