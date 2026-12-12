package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/ontology/operational"
)

// --- /api/objects 通用 CRUD Gateway ---

// POST /api/objects              — 创建实例
// GET  /api/objects/{id}         — 获取单个实例（TODO：接 OAG）
// PUT  /api/objects/{id}         — 更新实例
func (s *server) handleObjectGatewayRoot(w http.ResponseWriter, r *http.Request) {
	if s.deps.ObjectGateway == nil {
		http.Error(w, `{"error":"object gateway not configured"}`, http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodPost:
		s.handleCreateObject(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (s *server) handleObjectGateway(w http.ResponseWriter, r *http.Request) {
	if s.deps.ObjectGateway == nil {
		http.Error(w, `{"error":"object gateway not configured"}`, http.StatusServiceUnavailable)
		return
	}
	// /api/objects/{id}
	id := strings.TrimPrefix(r.URL.Path, "/api/objects/")
	if id == "" {
		http.Error(w, `{"error":"id required"}`, http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		s.handleUpdateObject(w, r, id)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// POST /api/relations            — 创建关系
func (s *server) handleRelationGateway(w http.ResponseWriter, r *http.Request) {
	if s.deps.ObjectGateway == nil {
		http.Error(w, `{"error":"object gateway not configured"}`, http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodPost:
		s.handleCreateRelation(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (s *server) handleCreateObject(w http.ResponseWriter, r *http.Request) {
	var req foundrygateway.ObjectWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
		return
	}
	resp, err := s.deps.ObjectGateway.CreateObject(r.Context(), req)
	if err != nil {
		writeJSONStatus(w, gatewayErrorHTTPStatus(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSONStatus(w, http.StatusCreated, resp)
}

func (s *server) handleUpdateObject(w http.ResponseWriter, r *http.Request, id string) {
	var req foundrygateway.ObjectWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
		return
	}
	req.ID = id
	resp, err := s.deps.ObjectGateway.UpdateObject(r.Context(), req)
	if err != nil {
		writeJSONStatus(w, gatewayErrorHTTPStatus(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSONStatus(w, http.StatusOK, resp)
}

func (s *server) handleCreateRelation(w http.ResponseWriter, r *http.Request) {
	var req foundrygateway.RelationWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
		return
	}
	resp, err := s.deps.ObjectGateway.CreateRelation(r.Context(), req)
	if err != nil {
		writeJSONStatus(w, gatewayErrorHTTPStatus(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSONStatus(w, http.StatusCreated, resp)
}

func gatewayErrorHTTPStatus(err error) int {
	if errors.Is(err, operational.ErrProposalStateConflict) {
		return http.StatusConflict
	}
	if errors.Is(err, operational.ErrProposalWriteGateRequired) ||
		errors.Is(err, operational.ErrOperationalObjectInDomainGate) {
		return http.StatusForbidden
	}
	return http.StatusUnprocessableEntity
}

func writeJSONStatus(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
