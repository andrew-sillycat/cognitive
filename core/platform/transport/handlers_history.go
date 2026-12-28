package transport

import (
	"errors"
	"net/http"
	"slices"
	"strconv"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
)

func (s *server) handleObjectHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", 405)
		return
	}
	deny := func() { writeJSONStatus(w, 403, map[string]string{"error": "history access denied"}) }
	bad := func() { writeJSONStatus(w, 400, map[string]string{"error": "invalid history query"}) }
	params := r.URL.Query()
	for name, v := range params {
		if len(v) != 1 || !slices.Contains([]string{"limit", "cursor", "expand"}, name) {
			bad()
			return
		}
	}
	limit := 20
	if params.Has("limit") {
		n, err := strconv.Atoi(params.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			bad()
			return
		}
		limit = n
	}
	p, ok := authn.PrincipalFromContext(r.Context())
	if !ok || p.Subject == "" || p.TenantID == "" || p.OrgID == "" || !slices.Contains(p.Permissions, "factory:read") || len(p.ObjectScopes) == 0 {
		deny()
		return
	}
	live, ok := s.deps.Snapshot.(*snapshot.Live)
	if !ok || s.deps.ObjectGateway == nil || s.deps.History == nil {
		deny()
		return
	}
	model := live.CurrentModel()
	plan := live.LogPlan(model)
	if plan == nil {
		deny()
		return
	}
	id := r.PathValue("object")
	e, err := s.deps.ObjectGateway.Reader().GetEntity(r.Context(), id)
	if err != nil || e == nil || e.TenantID != p.TenantID || e.LifecycleState != "active" {
		deny()
		return
	}
	q := logobject.Query{Tenant: p.TenantID, Actor: p.OrgID + "\x00" + p.Subject, Namespace: "domain", ScopeID: "root", Type: e.EntityType, ID: id, LogType: r.PathValue("log"), Limit: limit, Cursor: params.Get("cursor"), Expand: params.Get("expand")}
	h, err := s.deps.History.ReadHistory(r.Context(), plan, q, func(res logobject.Resource) logobject.Access {
		policy := "ontology:history:" + res.Policy
		return logobject.Access{
			Scope:    res.Tenant == p.TenantID && res.Namespace == "domain" && res.ScopeID == "root",
			Instance: res.Type == e.EntityType && res.ID == id && p.AllowsAction(policy, res.Type, res.ID),
			Property: slices.Contains(p.Permissions, "ontology:property:"+res.Type+"."+res.Property),
			Policy:   slices.Contains(p.Permissions, policy),
		}
	})
	if errors.Is(err, logobject.ErrQuery) {
		bad()
		return
	}
	if errors.Is(err, logobject.ErrDenied) || live.CurrentModel() != model {
		deny()
		return
	}
	if err != nil {
		writeJSONStatus(w, 500, map[string]string{"error": "history unavailable"})
		return
	}
	writeJSONStatus(w, 200, h)
}
