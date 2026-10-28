package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dintal.io/harvest/foundry/governance"
)

// handleProjectionMetadataGovernance 处理元数据治理视图投影：
//
//	GET  .../metadata-governance                                    对象列表（可选 ?src=）
//	GET  .../metadata-governance/entities/{id}                      字段详情
//	POST .../metadata-governance/entities/{id}/recommend-biz        字段中文名 AI 推荐
//	POST .../metadata-governance/entities/{id}/discover-metrics     指标发现（治理路径 stub；真实发现在熔炉坊）
//	POST .../metadata-governance/entities/{id}/metrics/{mid}/confirm 指标确认
//	POST .../metadata-governance/entities/{id}/metrics/{mid}/reject  指标驳回
//	GET  .../metadata-governance/overview/classify-report           总览日报
//	POST .../metadata-governance/overview/classification-runs       生成持久化分类运行
//	POST .../metadata-governance/overview/decisions                 确认/驳回分类卡片
//	POST .../metadata-governance/overview/fix                       问答修正回流
//	GET  .../metadata-governance/domains                            域/分类列表（复用 Vocabulary.ListDomains）
//
// 只读聚合投影 read model。字段级 alias/synonyms 写入口在 entity-workbench overlay 层。
func (s *server) handleProjectionMetadataGovernance(w http.ResponseWriter, r *http.Request) {
	if s.deps.Governance == nil {
		http.Error(w, "governance projection service not configured", http.StatusNotImplemented)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/cognitive/projections/metadata-governance")
	rest = strings.Trim(rest, "/")

	switch r.Method {
	case http.MethodPost:
		s.handleGovernancePost(w, r, rest)
	case http.MethodGet:
		s.handleGovernanceGet(w, r, rest)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) handleGovernancePost(w http.ResponseWriter, r *http.Request, rest string) {
	if rest == "overview/classification-runs" {
		var req governance.GovernanceClassificationRunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil && err != io.EOF {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Governance.RunClassification(r.Context(), req)
		writeEWResponse(w, result, err)
		return
	}

	if rest == "overview/decisions" {
		var req governance.GovernanceClassificationDecisionRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if req.Actor == "" {
			req.Actor = UserID(r.Context())
		}
		result, err := s.deps.Governance.DecideClassification(r.Context(), req)
		writeEWResponse(w, result, err)
		return
	}

	// overview/fix
	if rest == "overview/fix" {
		var req governance.GovernanceFixRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}
		result, err := s.deps.Governance.SubmitFix(r.Context(), req)
		writeEWResponse(w, result, err)
		return
	}

	// entities/{id}/...
	if strings.HasPrefix(rest, "entities/") {
		parts := strings.Split(strings.TrimPrefix(rest, "entities/"), "/")
		// parts[0]=id
		id := parts[0]
		if id == "" {
			http.Error(w, "entity_id is required", http.StatusBadRequest)
			return
		}
		switch {
		case len(parts) == 2 && parts[1] == "recommend-biz":
			var req governance.RecommendBizRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			req.EntityID = id
			result, err := s.deps.Governance.RecommendBiz(r.Context(), req)
			writeEWResponse(w, result, err)
			return
		case len(parts) == 2 && parts[1] == "discover-metrics":
			result, err := s.deps.Governance.DiscoverMetrics(r.Context(), id)
			writeEWResponse(w, result, err)
			return
		case len(parts) == 4 && parts[1] == "metrics" && (parts[3] == "confirm" || parts[3] == "reject"):
			decision := "confirm"
			if parts[3] == "reject" {
				decision = "reject"
			}
			result, err := s.deps.Governance.DecideMetric(r.Context(), id, parts[2], decision)
			writeEWResponse(w, result, err)
			return
		}
	}
	http.NotFound(w, r)
}

func (s *server) handleGovernanceGet(w http.ResponseWriter, r *http.Request, rest string) {
	switch {
	case rest == "":
		result, err := s.deps.Governance.ListObjects(r.Context(), r.URL.Query().Get("src"))
		writeEWResponse(w, result, err)
	case rest == "overview/classify-report":
		result, err := s.deps.Governance.ClassifyReport(r.Context())
		writeEWResponse(w, result, err)
	case rest == "domains":
		if s.deps.Vocabulary == nil {
			http.Error(w, "vocabulary service not configured", http.StatusNotImplemented)
			return
		}
		result, err := s.deps.Vocabulary.ListDomains(r.Context())
		writeEWResponse(w, result, err)
	case strings.HasPrefix(rest, "entities/"):
		entityID := strings.Trim(strings.TrimPrefix(rest, "entities/"), "/")
		if entityID == "" || strings.Contains(entityID, "/") {
			http.NotFound(w, r)
			return
		}
		result, err := s.deps.Governance.GetFieldDetail(r.Context(), entityID)
		writeEWResponse(w, result, err)
	default:
		http.NotFound(w, r)
	}
}
