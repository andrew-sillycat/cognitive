package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/opstatus"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// headerBranchOrgID 仅在本地 trusted_header 模式（无 OIDC Principal）下标识支行机构；
// OIDC 生产模式下严格以验签 Principal.OrgID 为唯一支行来源，忽略一切 Header 与 Query 参数。
const headerBranchOrgID = "X-Branch-Org-Id"

func (s *server) handleOperational(w http.ResponseWriter, r *http.Request) {
	// B1: 统一将已认证的支行机构 ID 绑定进 Context，覆盖全部读写改子路由，绝不信任 URL query 参数。
	r = r.WithContext(operational.WithCallerBranch(r.Context(), resolveAuthenticatedBranchOrg(r)))

	sub := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/operational/"), "/")
	parts := strings.Split(sub, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational endpoint"})
		return
	}

	if parts[0] == "overview" {
		if len(parts) != 1 {
			writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational endpoint"})
			return
		}
		if r.Method != http.MethodGet {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		s.handleOperationalOverview(w, r)
		return
	}

	if s.deps.Operational == nil {
		writeJSONStatus(w, http.StatusServiceUnavailable, map[string]string{"error": "operational coordinator not configured"})
		return
	}

	switch parts[0] {
	case "cases":
		s.handleOperationalCases(w, r, parts[1:])
	case "artifacts":
		s.handleOperationalArtifacts(w, r, parts[1:])
	case "issues":
		s.handleOperationalIssues(w, r, parts[1:])
	case "terminations":
		if r.Method != http.MethodPost || len(parts) != 1 {
			writeJSONStatus(w, 404, map[string]string{"error": "unknown termination operation"})
			return
		}
		s.submitTermination(w, r)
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
	if len(tail) == 2 && tail[1] == "process-log" {
		s.handleProcessLog(w, r, tail[0])
		return
	}
	if r.Method == http.MethodPost && (len(tail) == 0 || len(tail) == 2 && slices.Contains([]string{"reviewer", "status", "seal"}, tail[1])) {
		r = s.caseWriteRequest(w, r, tail)
		if r == nil {
			return
		}
	}
	if len(tail) == 0 {
		if r.Method == http.MethodGet {
			tenantID := resolveAuthenticatedTenant(r, r.URL.Query().Get("tenant_id"))
			branchID := resolveAuthenticatedBranchOrg(r)
			cases, err := s.deps.Operational.ListCasesForBranch(r.Context(), tenantID, branchID)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			if cases == nil {
				cases = []*operational.DDCase{}
			}
			writeJSONStatus(w, http.StatusOK, map[string]any{"cases": cases, "total": len(cases)})
			return
		}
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
		principal, _ := authn.PrincipalFromContext(r.Context())
		if !principal.AllowsAction("operational:case:create", "DDCase", strings.TrimSpace(req.ID)) && strings.TrimSpace(req.ID) != "" {
			writeOperationalError(w, operational.ErrCaseForbidden)
			return
		}
		callerID := resolveAuthenticatedActorID(r, req.OwnerActorID)
		req.OwnerActorID = callerID
		req.ReviewerAssignedBy = ""
		if strings.TrimSpace(req.ReviewerActorID) != "" {
			req.ReviewerAssignedBy = callerID
		}
		res, err := s.deps.Operational.CreateCase(r.Context(), &req)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeCase(w, http.StatusCreated, res)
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
		writeCase(w, http.StatusOK, res)
		return
	}

	if len(tail) == 2 && tail[1] == "dossier" {
		if r.Method != http.MethodGet {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		tenantID := resolveAuthenticatedTenant(r, r.URL.Query().Get("tenant_id"))
		branchID := resolveAuthenticatedBranchOrg(r)
		dossier, err := s.deps.Operational.GetCaseDossier(r.Context(), tenantID, branchID, caseID)
		if err != nil {
			writeOperationalError(w, err)
			return
		}
		writeJSONStatus(w, http.StatusOK, dossier)
		return
	}

	if len(tail) == 2 && tail[1] == "sealed-report" {
		if r.Method != http.MethodGet {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		s.handleSealedCaseReport(w, r, caseID)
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
			writeCase(w, http.StatusOK, res)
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
			writeCase(w, http.StatusOK, res)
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
			if tenantID != "" && tenantID == s.deps.PilotTenant {
				if _, ok := authn.PrincipalFromContext(r.Context()); !ok || !hasFactoryPermission(r, "factory:read") {
					writeJSONStatus(w, 403, map[string]string{"error": "authenticated reviewer required"})
					return
				}
			}
			actorID := resolveAuthenticatedActorID(r, body.SealingActorID)
			res, err := s.deps.Operational.SealCase(r.Context(), tenantID, caseID, actorID)
			if err != nil {
				writeOperationalError(w, err)
				return
			}
			writeCase(w, http.StatusOK, res)
			return
		}
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational case action"})
}

func writeCase(w http.ResponseWriter, status int, c *operational.DDCase) {
	w.Header().Set("ETag", `"`+strconv.FormatInt(c.InstanceRev, 10)+`"`)
	if c.Replayed {
		w.Header().Set("X-Idempotent-Replayed", "true")
	}
	writeJSONStatus(w, status, c)
}

func authenticatedCaseRequest(r *http.Request) (operational.CaseRequest, bool) {
	p, ok := authn.PrincipalFromContext(r.Context())
	req := operational.CaseRequest{
		ActorID: strings.TrimSpace(p.Subject), Branch: strings.TrimSpace(p.OrgID),
		Manager:   p.HasRole("ROLE_DD_MANAGER") || p.HasRole("ROLE_RISK_MANAGER"),
		CanReturn: slices.Contains(p.Permissions, "operational:case:return"),
	}
	return req, ok && req.ActorID != "" && req.Branch != "" && strings.TrimSpace(p.TenantID) != "" && !p.HasRole("ROLE_AGENT") && !p.HasRole("ROLE_PIPELINE_WORKER") && !p.HasRole("ROLE_SYSTEM_PIPELINE")
}

func (s *server) caseWriteRequest(w http.ResponseWriter, r *http.Request, tail []string) *http.Request {
	req, ok := authenticatedCaseRequest(r)
	if !ok {
		writeOperationalError(w, operational.ErrCaseForbidden)
		return nil
	}
	op := "create"
	if len(tail) > 0 {
		op = tail[1]
		p, _ := authn.PrincipalFromContext(r.Context())
		if !p.AllowsAction("operational:case:"+op, "DDCase", tail[0]) {
			writeOperationalError(w, operational.ErrCaseForbidden)
			return nil
		}
	}
	if op == "reviewer" {
		return r
	}
	var missing []string
	keys := r.Header.Values("Idempotency-Key")
	if (len(keys) == 0 || len(keys) == 1 && keys[0] == "") && !s.deps.EnforceCasePreconditions {
		missing = append(missing, "Idempotency-Key")
	} else if len(keys) != 1 || len(keys[0]) == 0 || len(keys[0]) > 128 || strings.IndexFunc(keys[0], func(ch rune) bool { return ch < 33 || ch > 126 || ch == ',' }) >= 0 {
		writeJSONStatus(w, 400, map[string]string{"error": "expected one valid Idempotency-Key"})
		return nil
	} else {
		req.Key = keys[0]
	}
	if op != "create" {
		req.RequireRevision = s.deps.EnforceCasePreconditions
		match := r.Header.Values("If-Match")
		if len(match) == 0 {
			missing = append(missing, "If-Match")
		} else {
			value := match[0]
			rev, err := strconv.ParseInt(strings.Trim(value, `"`), 10, 64)
			if len(match) != 1 || err != nil || rev < 1 || value != `"`+strconv.FormatInt(rev, 10)+`"` {
				writeJSONStatus(w, 400, map[string]string{"error": `expected a single quoted positive revision in If-Match`})
				return nil
			}
			req.ExpectedRev = rev
		}
	}
	if len(missing) > 0 && !s.deps.EnforceCasePreconditions {
		w.Header().Set("X-Case-Missing-Preconditions", strings.Join(missing, ","))
		log.Printf("case request compatibility: operation=%s missing=%v", op, missing)
	}
	return r.WithContext(operational.WithCaseRequest(r.Context(), req))
}

func (s *server) handleProcessLog(w http.ResponseWriter, r *http.Request, caseID string) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	req, ok := authenticatedCaseRequest(r)
	p, _ := authn.PrincipalFromContext(r.Context())
	if !ok || !slices.Contains(p.Permissions, "operational:history:read") || !p.AllowsAction("operational:history:read", "DDCase", caseID) {
		writeOperationalError(w, operational.ErrCaseForbidden)
		return
	}
	query := r.URL.Query()
	for k, values := range query {
		if len(values) != 1 || !slices.Contains([]string{"dimension", "limit", "cursor"}, k) || k == "dimension" && values[0] != "status" {
			writeJSONStatus(w, 400, map[string]string{"error": "invalid history query"})
			return
		}
	}
	limit := 20
	if query.Has("limit") {
		n, err := strconv.Atoi(query.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			writeJSONStatus(w, 400, map[string]string{"error": "limit must be between 1 and 100"})
			return
		}
		limit = n
	}
	result, err := s.deps.Operational.ProcessLog(operational.WithCaseRequest(r.Context(), req), strings.TrimSpace(p.TenantID), caseID, limit, query.Get("cursor"))
	if err != nil {
		writeOperationalError(w, err)
		return
	}
	writeJSONStatus(w, http.StatusOK, result)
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
	if len(tail) == 2 && tail[1] == "verify" && r.Method == http.MethodPost {
		principal, ok := authn.PrincipalFromContext(r.Context())
		if !ok || !humanCaseActor(principal) || principal.OrgID == "" || principal.TenantID == "" || !hasFactoryPermission(r, "factory:read") {
			writeJSONStatus(w, 403, map[string]string{"error": "authenticated reviewer required"})
			return
		}
		var body struct {
			CaseID      string `json:"case_id"`
			ContentHash string `json:"content_hash"`
		}
		if !decodeStrictJSON(w, r, &body) {
			return
		}
		if err := s.deps.Operational.VerifyArtifact(r.Context(), principal.TenantID, body.CaseID, tail[0], body.ContentHash, principal.Subject); err != nil {
			writeOperationalError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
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

func (s *server) handleOperationalOverview(w http.ResponseWriter, r *http.Request) {
	var model *schema.OntologyModel
	if s.deps.Snapshot != nil {
		model = s.deps.Snapshot.CurrentModel()
	}
	if model == nil {
		writeJSONStatus(w, http.StatusServiceUnavailable, map[string]string{"error": "ontology model snapshot unavailable"})
		return
	}
	opSpec, opActive := model.EffectiveOperationalSpec()
	riskTier := ""
	if model.Governance != nil {
		riskTier = model.Governance.RiskTier
	}

	type entitySummary struct {
		Name             string   `json:"name"`
		Alias            string   `json:"alias"`
		ObjectKind       string   `json:"object_kind"`
		IdentityFields   []string `json:"identity_fields"`
		ConflictStrategy string   `json:"conflict_strategy"`
		PropertyNames    []string `json:"property_names"`
		HumanOnlyProps   []string `json:"human_only_props"`
	}
	entityNames := make([]string, 0, len(model.EntityTypes))
	for name := range model.EntityTypes {
		entityNames = append(entityNames, name)
	}
	sort.Strings(entityNames)
	entities := make([]entitySummary, 0, len(entityNames))
	for _, name := range entityNames {
		et := model.EntityTypes[name]
		pnames := make([]string, 0, len(et.Properties))
		humanOnly := make([]string, 0)
		for pk := range et.Properties {
			pnames = append(pnames, pk)
			if model.IsHumanOnlyProperty(name, pk) {
				humanOnly = append(humanOnly, pk)
			}
		}
		sort.Strings(pnames)
		sort.Strings(humanOnly)
		entities = append(entities, entitySummary{
			Name:             name,
			Alias:            firstNonEmptyOp(et.Alias, name),
			ObjectKind:       firstNonEmptyOp(et.ObjectKind, schema.ObjectKindEntity),
			IdentityFields:   et.IdentityFields,
			ConflictStrategy: et.ConflictStrategy,
			PropertyNames:    pnames,
			HumanOnlyProps:   humanOnly,
		})
	}

	type relationSummary struct {
		Type          string   `json:"type"`
		Alias         string   `json:"alias"`
		LinkKind      string   `json:"link_kind"`
		SourceEntity  string   `json:"source_entity,omitempty"`
		SourceTypes   []string `json:"source_types,omitempty"`
		TargetEntity  string   `json:"target_entity,omitempty"`
		TargetTypes   []string `json:"target_types,omitempty"`
		IdentityProps []string `json:"identity_props,omitempty"`
		HumanOnly     bool     `json:"human_only"`
	}
	relations := make([]relationSummary, 0, len(model.Relations))
	for _, rel := range model.Relations {
		relations = append(relations, relationSummary{
			Type:          rel.Type,
			Alias:         firstNonEmptyOp(rel.Alias, rel.Type),
			LinkKind:      firstNonEmptyOp(rel.LinkKind, schema.LinkKindDomainFact),
			SourceEntity:  rel.SourceEntity,
			SourceTypes:   rel.SourceTypes,
			TargetEntity:  rel.TargetEntity,
			TargetTypes:   rel.TargetTypes,
			IdentityProps: rel.IdentityProps,
			HumanOnly:     model.IsHumanOnlyRelation(rel.Type),
		})
	}

	type structSummary struct {
		Name       string   `json:"name"`
		Alias      string   `json:"alias"`
		Builtin    bool     `json:"builtin"`
		FieldNames []string `json:"field_names"`
	}
	structSummaries := make([]structSummary, 0)
	builtins := schema.BuiltinStructTypes()
	builtinNames := make([]string, 0, len(builtins))
	for name := range builtins {
		builtinNames = append(builtinNames, name)
	}
	sort.Strings(builtinNames)
	for _, name := range builtinNames {
		st := builtins[name]
		fnames := make([]string, 0, len(st.Fields))
		for fk := range st.Fields {
			fnames = append(fnames, fk)
		}
		sort.Strings(fnames)
		structSummaries = append(structSummaries, structSummary{Name: name, Alias: st.Alias, Builtin: true, FieldNames: fnames})
	}
	customStructNames := make([]string, 0, len(model.StructTypes))
	for name := range model.StructTypes {
		customStructNames = append(customStructNames, name)
	}
	sort.Strings(customStructNames)
	for _, name := range customStructNames {
		st := model.StructTypes[name]
		fnames := make([]string, 0, len(st.Fields))
		for fk := range st.Fields {
			fnames = append(fnames, fk)
		}
		sort.Strings(fnames)
		structSummaries = append(structSummaries, structSummary{Name: name, Alias: st.Alias, Builtin: false, FieldNames: fnames})
	}

	type interfaceSummary struct {
		Name             string   `json:"name"`
		Alias            string   `json:"alias"`
		SharedProperties []string `json:"shared_properties"`
		Implementations  []string `json:"implementations"`
	}
	ifaceSummaries := make([]interfaceSummary, 0, len(model.Interfaces))
	for _, iface := range model.Interfaces {
		spNames := make([]string, 0, len(iface.SharedProperties))
		for _, sp := range iface.SharedProperties {
			spNames = append(spNames, sp.Name)
		}
		implNames := make([]string, 0, len(iface.Implementations))
		for _, impl := range iface.Implementations {
			implNames = append(implNames, impl.EntityType)
		}
		ifaceSummaries = append(ifaceSummaries, interfaceSummary{
			Name:             iface.Name,
			Alias:            firstNonEmptyOp(iface.Alias, iface.Name),
			SharedProperties: spNames,
			Implementations:  implNames,
		})
	}

	_, authVerified := authn.PrincipalFromContext(r.Context())
	writeJSONStatus(w, http.StatusOK, map[string]any{
		"domain":                       model.Domain,
		"version":                      model.Version,
		"risk_tier":                    riskTier,
		"requires_proposal_write_gate": model.RequiresProposalWriteGate(),
		"operational_spec_active":      opActive,
		"operational_spec":             opSpec,
		"oidc_verified":                authVerified,
		"caller_user_id":               resolveAuthenticatedActorID(r, ""),
		"caller_tenant_id":             resolveAuthenticatedTenant(r, ""),
		"caller_branch_org_id":         resolveAuthenticatedBranchOrg(r),
		"reserved_operational_types": []string{
			schema.OperationalTypeDDCase,
			schema.OperationalTypeDocumentArtifact,
			schema.OperationalTypeIssueAlert,
			schema.OperationalTypeChangeProposal,
		},
		"struct_types":     structSummaries,
		"interfaces":       ifaceSummaries,
		"material_catalog": model.MaterialCatalog,
		"slot_profiles":    model.SlotProfiles,
		"entity_types":     entities,
		"relations":        relations,
	})
}

func (s *server) handleOperationalProposals(w http.ResponseWriter, r *http.Request, tail []string) {
	if len(tail) == 0 && r.Method == http.MethodPost {
		var req operational.ChangeProposal
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
			return
		}
		req.TenantID = resolveAuthenticatedTenant(r, req.TenantID)
		// Unstructured patches have no action, rule runs or signed preflight.
		if req.TenantID != "" && req.TenantID == s.deps.PilotTenant {
			writeJSONStatus(w, 403, map[string]string{"error": "试点租户的变更请从案卷场景预检并提交"})
			return
		}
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
		if tail[1] == "accept" && s.deps.PilotTenant != "" && resolveAuthenticatedTenant(r, "") == s.deps.PilotTenant {
			s.acceptPilotAction(w, r, proposalID)
			return
		}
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
			if tenantID != "" && tenantID == s.deps.PilotTenant {
				writeJSONStatus(w, 403, map[string]string{"error": "请使用指定复核人的身份提交"})
				return
			}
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
			if err = s.syncJourneyDecision(r.Context(), tenantID, proposalID); err != nil {
				writeJSONStatus(w, 202, map[string]any{"proposal": res, "status": "rejection_pending_sync"})
				return
			}
			writeJSONStatus(w, http.StatusOK, res)
			return
		}
	}
	writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "unknown operational proposal action"})
}

func humanCaseActor(p authn.Principal) bool {
	return p.Subject != "" && !p.HasRole("ROLE_AGENT") && !p.HasRole("ROLE_SYSTEM_PIPELINE") && !p.HasRole("ROLE_PIPELINE_WORKER")
}

func (s *server) submitTermination(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := authn.PrincipalFromContext(r.Context())
	scope := sceneview.Scope{Tenant: p.TenantID, Org: p.OrgID, User: p.Subject}
	if !ok || !humanCaseActor(p) || s.deps.PilotTenant == "" || p.TenantID != s.deps.PilotTenant || p.OrgID == "" || !hasFactoryPermission(r, "factory:read") || !canExecuteScene(r, scope) {
		writeOperationalError(w, operational.ErrProposalWriteGateRequired)
		return
	}
	if s.deps.SceneViews == nil || s.deps.ActionArtifacts == nil {
		writeJSONStatus(w, 503, map[string]string{"error": "行动复核服务未就绪"})
		return
	}
	var in sceneview.TerminationRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		writeJSONStatus(w, 400, map[string]string{"error": "解除参数无效"})
		return
	}
	if !p.AllowsAction(in.Action, in.Type, in.ID) {
		writeOperationalError(w, operational.ErrProposalWriteGateRequired)
		return
	}
	id, err := s.deps.SceneViews.SubmitTermination(r.Context(), s.deps.Operational, scope, in)
	if err != nil {
		writeOperationalError(w, err)
		return
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]string{"proposal_id": id, "status": "PENDING_APPROVAL"})
}

func (s *server) acceptPilotAction(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("Cache-Control", "no-store")
	principal, ok := authn.PrincipalFromContext(r.Context())
	if !ok || !humanCaseActor(principal) || principal.TenantID != s.deps.PilotTenant || principal.OrgID == "" || !hasFactoryPermission(r, "factory:read") || !(slices.Contains(principal.Permissions, "scene:execute") || slices.Contains(principal.Permissions, "actions:execute")) {
		writeJSONStatus(w, 403, map[string]string{"error": "当前身份无权复核行动"})
		return
	}
	if s.deps.SceneViews == nil || s.deps.ActionArtifacts == nil || s.deps.LogicRuntime == nil {
		writeJSONStatus(w, 503, map[string]string{"error": "行动复核服务未就绪"})
		return
	}
	var body struct {
		CommandID string `json:"command_id"`
		Key       string `json:"idempotency_key"`
		Note      string `json:"note"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
			writeJSONStatus(w, 400, map[string]string{"error": "复核仅接受命令标识和意见"})
			return
		}
	}
	command := body.CommandID
	for _, v := range append(r.Header.Values("Idempotency-Key"), body.Key) {
		if v == "" {
			continue
		}
		if command != "" && v != command {
			writeJSONStatus(w, 400, map[string]string{"error": "命令标识不一致"})
			return
		}
		command = v
	}
	if command == "" {
		writeJSONStatus(w, 400, map[string]string{"error": "缺少命令标识"})
		return
	}
	cmd := operational.ActionCommand{Authorize: principal.AllowsAction, Tenant: principal.TenantID, Org: principal.OrgID, Actor: principal.Subject, ProposalID: id, CommandID: command, Note: body.Note}
	reconcile, err := s.checkJourneyApproval(r.Context(), principal, &cmd)
	if err != nil {
		journeyError(w, err)
		return
	}
	res, err := s.deps.SceneViews.AcceptAction(r.Context(), s.deps.Operational, cmd, s.deps.ActionArtifacts, func(reader *logicassets.Reader) sceneview.CheckEvaluator { return sceneEvaluator{s, reader} })
	switch {
	case err == nil:
		if reconcile != nil {
			if syncErr := reconcile(); syncErr != nil {
				writeJSONStatus(w, 202, map[string]any{"receipt": res, "status": "completion_pending_sync"})
				return
			}
		}
		writeJSONStatus(w, 200, res)
	case errors.Is(err, operational.ErrCaseChanged), errors.Is(err, sceneview.ErrDrift), errors.Is(err, sceneview.ErrNotFound), errors.Is(err, sceneview.ErrConflict):
		writeJSONStatus(w, 409, map[string]string{"error": sceneview.ErrDrift.Error()})
	case errors.Is(err, sceneview.ErrInvalid):
		writeJSONStatus(w, 422, map[string]string{"error": "核定参数或发布定义无效"})
	default:
		writeOperationalError(w, err)
	}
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
	status := opstatus.Code(err)
	if status == http.StatusInternalServerError {
		log.Printf("operational handler internal error: %v", err)
		writeJSONStatus(w, status, map[string]string{"error": "internal operational service error"})
		return
	}
	writeJSONStatus(w, status, map[string]string{"error": err.Error()})
}

func firstNonEmptyOp(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
