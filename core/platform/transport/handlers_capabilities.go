package transport

import (
	"net/http"
	"sort"
)

type capabilityProviderItem struct {
	Ref              string `json:"ref"`
	State            string `json:"state"`
	RuntimeAvailable bool   `json:"runtime_available"`
	SampleAvailable  bool   `json:"sample_available"`
	Note             string `json:"note,omitempty"`
}

// handleCapabilityProviders 暴露当前环境已装配的任务模型与算子能力(doc-providers、
// 逻辑工具等)。状态来自运行时事实,不是静态卡片:未装配的算子显示 unavailable。
func (s *server) handleCapabilityProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	items := []capabilityProviderItem{}
	if s.deps.Ingest != nil {
		availabilities := s.deps.Ingest.PipelineOperatorAvailabilities()
		items = make([]capabilityProviderItem, 0, len(availabilities))
		for ref, availability := range availabilities {
			items = append(items, capabilityProviderItem{
				Ref:              ref,
				State:            availability.State,
				RuntimeAvailable: availability.RuntimeAvailable,
				SampleAvailable:  availability.SampleAvailable,
				Note:             availability.Note,
			})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Ref < items[j].Ref })
	writeJSON(w, map[string]any{"providers": items})
}
