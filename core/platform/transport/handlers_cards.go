package transport

import "net/http"

// 卡片底座 — 场景卡片流（T-020/AI 工作台 PRD）。
// S4 探索诊断只读卡片流；S1/S3/S2 待对应场景推进时追加路由。

// GET /api/cognitive/cards/explore
// 返回 S4 探索诊断场景的卡片流（诊断/缺口/统计/溯源/追踪），全只读。
func (s *server) handleExploreCards(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.Cards == nil {
		http.Error(w, "card service not configured", http.StatusServiceUnavailable)
		return
	}
	resp, err := s.deps.Cards.ExploreCards(r.Context())
	writeCognitiveResponse(w, resp, err)
}
