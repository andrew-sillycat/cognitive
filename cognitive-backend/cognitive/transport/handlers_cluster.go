package transport

import (
	"encoding/json"
	"io"
	"net/http"

	"dintal.io/harvest/cognitive/cluster"
)

// handleClusterSpec 返回聚类/分类算法说明。GET /api/cognitive/cluster/spec?kind=db|file
// 总览页弹窗与行动坊编排引用此端点,替代前端硬编码。kind 缺省 db。
func (s *server) handleClusterSpec(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	kind := firstQuery(r, "kind", "db")
	spec, ok := cluster.SpecByKind(kind)
	if !ok {
		http.Error(w, "unknown kind: "+kind+" (want db|file)", http.StatusBadRequest)
		return
	}
	writeJSON(w, spec)
}

// handleClusterByEmbedding 语义聚类。POST /api/cognitive/cluster/by-embedding
// body: {items:[{id,text,vec}],threshold} → {groups:[{members,center,label}]}
func (s *server) handleClusterByEmbedding(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Items     []cluster.ClusterItem `json:"items"`
		Threshold float64               `json:"threshold"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Threshold == 0 {
		req.Threshold = 0.85 // 与 FileClusterSpec 默认对齐
	}
	groups, err := cluster.ByEmbedding(req.Items, req.Threshold)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"groups": groups})
}

// handleClusterByRule 规则分类。POST /api/cognitive/cluster/by-rule
// body: {items:[{id,text}],rules:[{category,keywords,weight}]} → {results:[{item_id,category,score,evidence}]}
func (s *server) handleClusterByRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Items []cluster.ClassifyItem `json:"items"`
		Rules []cluster.ClassifyRule `json:"rules"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	results := cluster.ByRule(req.Items, req.Rules)
	writeJSON(w, map[string]any{"results": results})
}
