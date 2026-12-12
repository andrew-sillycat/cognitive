package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/schema"
)

// headerBranchOrgID 仅在本地 trusted_header 模式（无 OIDC Principal）下标识支行机构；
// OIDC 生产模式下严格以验签 Principal.OrgID 为唯一支行来源，忽略一切 Header 与 Query 参数。
const headerBranchOrgID = "X-Branch-Org-Id"

func (s *server) handleOperational(w http.ResponseWriter, r *http.Request) {
	if s.deps.Operational == nil {
		writeJSONStatus(w, http.StatusServiceUnavailable, map[string]string{"error": "operational coordinator not configured"})
		return
	}
	// B1: 统一将已认证的支行机构 ID 绑定进 Context，覆盖全部读写改子路由，绝不信任 URL query 参数。
	r = r.WithContext(operational.WithCallerBranch(r.Context(), resolveAuthenticatedBranchOrg(r)))

	sub := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/operational/"), "/")
	parts := strings.Split(sub, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational endpoint"})
		return
	}

	switch parts[0] {
	case "cases":
		s.handleOperationalCases(w, r, parts[1:])
	case "artifacts":
		s.handleOperationalArtifacts(w, r, parts[1:])
	case "issues":
		s.handleOperationalIssues(w, r, parts[1:])
	case "proposals":
		s.handleOperationalProposals(w, r, parts[1:])
	case "telemetry":
		if len(parts) == 2 && parts[1] == "waiver-rate" && r.Method == http.MethodGet {
			s.handleOperationalWaiverTelemetry(w, r)
			return
		}
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational telemetry endpoint"})
	default:
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational resource"})
	}
}

func (s *server) handleOperationalCases(w http.ResponseWriter, r *http.Request, tail []string) {
	if len(tail) == 0 {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req operational.DDCase
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		req.TenantID = resolveAuthenticatedTenant(r, req.TenantID)
		callerID := resolveAuthenticatedActorID(r, req.OwnerActorID)
		req.OwnerActorID = callerID
		if strings.TrimSpace(req.ReviewerActorID) != "" {
			req.ReviewerAssignedBy = callerID
		}
		res, err := s.deps.Operational.CreateCase(r.Context(), &req)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusCreated, res)
		return
	}

	caseID := tail[0]
	if len(tail) == 1 {
		if r.Method != http.MethodGet {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		tenantID := resolveAuthenticatedTenant(r, r.URL.Query().Get("tenant_id"))
		branchID := resolveAuthenticatedBranchOrg(r)
		res, err := s.deps.Operational.GetCaseForBranch(r.Context(), tenantID, branchID, caseID)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusOK, res)
		return
	}

	if len(tail) == 2 && r.Method == http.MethodPost {
		switch tail[1] {
		case "reviewer":
			// M1: OIDC 生产模式下仅允许具备主管/风控管理角色的主体指派审核人。
			if principal, verified := authn.PrincipalFromContext(r.Context()); verified {
				if !principal.HasRole("ROLE_DD_MANAGER") &&
					!principal.HasRole("ROLE_RISK_MANAGER") &&
					!principal.HasRole("ROLE_ADMIN") &&
					!principal.HasRole("ROLE_COGNITIVE_ADMIN") {
					writeJSONStatus(w, http.StatusForbidden, map[string]string{"error": "reviewer assignment requires manager role"})
					return
				}
			}
			var body struct {
				TenantID        string `json:"tenant_id"`
				AssignerActorID string `json:"assigner_actor_id"`
				ReviewerActorID string `json:"reviewer_actor_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
				return
			}
			tenantID := resolveAuthenticatedTenant(r, body.TenantID)
			assignerID := resolveAuthenticatedActorID(r, body.AssignerActorID)
			res, err := s.deps.Operational.AssignReviewer(r.Context(), tenantID, caseID, assignerID, body.ReviewerActorID)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		case "status":
			var body struct {
				TenantID string `json:"tenant_id"`
				Status   string `json:"status"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
				return
			}
			tenantID := resolveAuthenticatedTenant(r, body.TenantID)
			res, err := s.deps.Operational.AdvanceCaseStatus(r.Context(), tenantID, caseID, body.Status)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		case "seal":
			var body struct {
				TenantID       string `json:"tenant_id"`
				SealingActorID string `json:"sealing_actor_id"`
			}
			if err := decodeOptionalJSONBody(r, &body); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
				return
			}
			tenantID := resolveAuthenticatedTenant(r, body.TenantID)
			actorID := resolveAuthenticatedActorID(r, body.SealingActorID)
			res, err := s.deps.Operational.SealCase(r.Context(), tenantID, caseID, actorID)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		}
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational case action"})
}

func (s *server) handleOperationalArtifacts(w http.ResponseWriter, r *http.Request, tail []string) {
	if len(tail) == 0 && r.Method == http.MethodPost {
		var req operational.DocumentArtifact
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		req.TenantID = resolveAuthenticatedTenant(r, req.TenantID)
		res, err := s.deps.Operational.RegisterArtifact(r.Context(), &req)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusCreated, res)
		return
	}
	if len(tail) == 2 && tail[1] == "authorize-reuse" && r.Method == http.MethodPost {
		var body struct {
			TenantID     string `json:"tenant_id"`
			TargetCaseID string `json:"target_case_id"`
			AuthorizedBy string `json:"authorized_by"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		tenantID := resolveAuthenticatedTenant(r, body.TenantID)
		actorID := resolveAuthenticatedActorID(r, body.AuthorizedBy)
		res, err := s.deps.Operational.AuthorizeCrossCaseReuse(r.Context(), tenantID, tail[0], body.TargetCaseID, actorID)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusOK, res)
		return
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational artifact action"})
}

func (s *server) handleOperationalIssues(w http.ResponseWriter, r *http.Request, tail []string) {
	if len(tail) == 0 && r.Method == http.MethodPost {
		var req operational.IssueAlert
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		req.TenantID = resolveAuthenticatedTenant(r, req.TenantID)
		res, err := s.deps.Operational.OpenIssue(r.Context(), &req)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusCreated, res)
		return
	}
	if len(tail) == 2 && r.Method == http.MethodPost {
		issueID := tail[0]
		switch tail[1] {
		case "resolve":
			var body struct {
				TenantID   string                            `json:"tenant_id"`
				ActorKind  string                            `json:"actor_kind"`
				ActorID    string                            `json:"actor_id"`
				Mitigation *operational.ThreeLayerMitigation `json:"mitigation"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
				return
			}
			tenantID := resolveAuthenticatedTenant(r, body.TenantID)
			actorKind, actorID := resolveAuthenticatedActor(r, body.ActorKind, body.ActorID)
			res, err := s.deps.Operational.ResolveIssue(r.Context(), tenantID, issueID, actorKind, actorID, body.Mitigation)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		case "waive":
			var body struct {
				TenantID  string `json:"tenant_id"`
				ActorKind string `json:"actor_kind"`
				ActorID   string `json:"actor_id"`
				ActorRole string `json:"actor_role"`
				Reason    string `json:"reason"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
				return
			}
			if principal, verified := authn.PrincipalFromContext(r.Context()); verified {
				if strings.TrimSpace(body.ActorRole) == "" || !principal.HasRole(strings.TrimSpace(body.ActorRole)) {
					writeJSONStatus(w, http.StatusForbidden, map[string]string{"error": "authenticated principal does not hold claimed waiver role"})
					return
				}
			}
			tenantID := resolveAuthenticatedTenant(r, body.TenantID)
			actorKind, actorID := resolveAuthenticatedActor(r, firstNonEmptyOp(body.ActorKind, schema.ActorKindHuman), body.ActorID)
			res, err := s.deps.Operational.WaiveIssue(r.Context(), tenantID, issueID, actorKind, actorID, body.ActorRole, body.Reason)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		}
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational issue action"})
}

func (s *server) handleOperationalWaiverTelemetry(w http.ResponseWriter, r *http.Request) {
	tenantID := resolveAuthenticatedTenant(r, r.URL.Query().Get("tenant_id"))
	ruleID := strings.TrimSpace(r.URL.Query().Get("rule_id"))
	res, err := s.deps.Operational.EvaluateRuleWaiverTelemetry(r.Context(), tenantID, ruleID)
	if err != nil {
		writeOperationalError(w, err)
		return
	}
	writeJSONStatus(w, http.StatusOK, res)
}

func (s *server) handleOperationalProposals(w http.ResponseWriter, r *http.Request, tail []string) {
	if len(tail) == 0 && r.Method == http.MethodPost {
		var req operational.ChangeProposal
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		req.TenantID = resolveAuthenticatedTenant(r, req.TenantID)
		req.ProposedByKind, req.ProposedByID = resolveAuthenticatedActor(r, req.ProposedByKind, req.ProposedByID)
		res, err := s.deps.Operational.SubmitProposal(r.Context(), &req)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusCreated, res)
		return
	}

	if len(tail) == 2 && r.Method == http.MethodPost {
		proposalID := tail[0]
		var body struct {
			TenantID          string `json:"tenant_id"`
			AdjudicatedByKind string `json:"adjudicated_by_kind"`
			AdjudicatedByID   string `json:"adjudicated_by_id"`
			Note              string `json:"note"`
		}
		if err := decodeOptionalJSONBody(r, &body); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		tenantID := resolveAuthenticatedTenant(r, body.TenantID)
		actorKind, actorID := resolveAuthenticatedActor(r, firstNonEmptyOp(body.AdjudicatedByKind, schema.ActorKindHuman), body.AdjudicatedByID)

		switch tail[1] {
		case "accept":
			res, err := s.deps.Operational.AcceptAndApplyProposal(r.Context(), tenantID, proposalID, actorKind, actorID, body.Note)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		case "reject":
			res, err := s.deps.Operational.RejectProposal(r.Context(), tenantID, proposalID, actorKind, actorID, body.Note)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		}
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational proposal action"})
}

func decodeOptionalJSONBody(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	err := json.NewDecoder(r.Body).Decode(dst)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// resolveAuthenticatedBranchOrg 严格从已认证上下文提取调用方支行机构 ID，绝不读取任何 URL 查询参数或 JSON 请求体（B1）。
func resolveAuthenticatedBranchOrg(r *http.Request) string {
	if principal, verified := authn.PrincipalFromContext(r.Context()); verified {
		return strings.TrimSpace(principal.OrgID)
	}
	if branch := strings.TrimSpace(r.Header.Get(headerBranchOrgID)); branch != "" {
		return branch
	}
	return strings.TrimSpace(OrgID(r.Context()))
}

func resolveAuthenticatedTenant(r *http.Request, fallback string) string {
	if principal, verified := authn.PrincipalFromContext(r.Context()); verified && strings.TrimSpace(principal.TenantID) != "" {
		return strings.TrimSpace(principal.TenantID)
	}
	if ctxTenant := strings.TrimSpace(TenantID(r.Context())); ctxTenant != "" {
		return ctxTenant
	}
	return strings.TrimSpace(fallback)
}

func resolveAuthenticatedActorID(r *http.Request, fallback string) string {
	if principal, verified := authn.PrincipalFromContext(r.Context()); verified && strings.TrimSpace(principal.Subject) != "" {
		return strings.TrimSpace(principal.Subject)
	}
	if ctxUser := strings.TrimSpace(UserID(r.Context())); ctxUser != "" {
		return ctxUser
	}
	return strings.TrimSpace(fallback)
}

func resolveAuthenticatedActor(r *http.Request, fallbackKind, fallbackID string) (string, string) {
	if principal, verified := authn.PrincipalFromContext(r.Context()); verified {
		id := strings.TrimSpace(principal.Subject)
		kind := schema.ActorKindHuman
		switch strings.TrimSpace(fallbackKind) {
		case schema.ActorKindPipeline:
			if principal.HasRole("ROLE_PIPELINE_WORKER") || principal.HasRole("ROLE_SYSTEM_PIPELINE") {
				kind = schema.ActorKindPipeline
			}
		case schema.ActorKindAgent:
			if principal.HasRole("ROLE_AGENT") {
				kind = schema.ActorKindAgent
			}
		}
		return kind, id
	}
	id := resolveAuthenticatedActorID(r, fallbackID)
	kind := firstNonEmptyOp(strings.TrimSpace(fallbackKind), schema.ActorKindHuman)
	return kind, id
}

func writeOperationalError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, operational.ErrCaseNotFound):
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, operational.ErrAlreadyExists),
		errors.Is(err, operational.ErrProposalStateConflict),
		errors.Is(err, operational.ErrCaseSealed),
		errors.Is(err, operational.ErrCaseSealBlocked):
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, operational.ErrSoDViolation),
		errors.Is(err, operational.ErrCrossBranchAccessDenied),
		errors.Is(err, operational.ErrHumanAdjudicationRequired),
		errors.Is(err, operational.ErrWaiverUnauthorized),
		errors.Is(err, operational.ErrProposalWriteGateRequired),
		errors.Is(err, operational.ErrOperationalObjectInDomainGate):
		writeJSONStatus(w, http.StatusForbidden, map[string]string{"error": err.Error()})
	case errors.Is(err, operational.ErrValidation),
		errors.Is(err, operational.ErrFiveAnchorsRequired),
		errors.Is(err, operational.ErrArtifactInvalidOrUnauthorized),
		errors.Is(err, operational.ErrMaterialCatalogViolation),
		errors.Is(err, operational.ErrThreeLayerMitigationRequired):
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	default:
		// Minor 6: 非预期底层存储/SQL 错误返回 500 并隐藏数据库内部错误详情。
		log.Printf("operational handler internal error: %v", err)
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": "internal operational service error"})
	}
}

func firstNonEmptyOp(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
