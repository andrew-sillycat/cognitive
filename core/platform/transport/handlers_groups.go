package transport

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/harvest/platform/authn"
)

// Namespace uses verified identity, never a tenant/organization supplied in JSON
// or URL. Scope is an organization-local partition, not an authorization grant.
func groupNamespace(w http.ResponseWriter, r *http.Request) (string, bool) {
	ns, problem, status := resolveGroupNamespace(r)
	if problem != "" {
		http.Error(w, problem, status)
		return "", false
	}
	return ns, true
}

func resolveGroupNamespace(r *http.Request) (string, string, int) {
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "enterprise"
	}
	ref := r.URL.Query().Get("workspace_id")
	switch scope {
	case "enterprise":
		if ref != "" {
			return "", "enterprise scope cannot use workspace_id", 400
		}
	case "project", "domain":
		if strings.TrimSpace(ref) == "" || len(ref) > 192 {
			return "", "workspace_id required for project/domain scope", 400
		}
	default:
		return "", "invalid scope", 400
	}
	if _, verified := authn.PrincipalFromContext(r.Context()); verified && (TenantID(r.Context()) == "" || OrgID(r.Context()) == "") {
		return "", "verified organization required", 403
	}
	value, _ := json.Marshal([]string{TenantID(r.Context()), OrgID(r.Context()), scope, ref})
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:]), "", 200
}
func groupActor(r *http.Request) groups.Actor {
	id := UserID(r.Context())
	if id == "" {
		id = "local-developer"
	}
	p, ok := authn.PrincipalFromContext(r.Context())
	return groups.Actor{ID: id, Admin: ok && (p.HasRole("ROLE_ADMIN") || p.HasRole("ROLE_COGNITIVE_ADMIN"))}
}
func groupJSON(r *http.Request, value any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var tail any
	if err := decoder.Decode(&tail); err != io.EOF {
		return errors.New("only one JSON object is allowed")
	}
	return nil
}
func groupError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "group operation failed"
	switch {
	case errors.Is(err, groups.ErrInvalid), errors.Is(err, valuetypes.ErrInvalid):
		status = 400
		message = err.Error()
	case errors.Is(err, groups.ErrForbidden):
		status = 403
		message = err.Error()
	case errors.Is(err, groups.ErrNotFound), errors.Is(err, sql.ErrNoRows):
		status = 404
		message = "definition or group not found"
	case errors.Is(err, groups.ErrConflict), errors.Is(err, valuetypes.ErrConflict):
		status = 409
		message = "name/version already exists or revision changed; reload before saving"
	}
	writeJSONStatus(w, status, map[string]string{"message": message})
}
func (s *server) handleGroups(w http.ResponseWriter, r *http.Request) {
	if s.deps.Groups == nil {
		http.Error(w, "Groups repository unavailable", 503)
		return
	}
	permission := "factory:read"
	if r.Method != http.MethodGet {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/cognitive/groups")
	id = strings.TrimPrefix(id, "/")
	if strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if id == "membership" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var request struct {
			Asset   groups.AssetRef           `json:"asset"`
			Changes []groups.MembershipChange `json:"changes"`
		}
		if err := groupJSON(r, &request); err != nil {
			http.Error(w, "invalid membership JSON", 400)
			return
		}
		// Removing obsolete references is allowed; new membership must resolve.
		for _, change := range request.Changes {
			if change.Selected {
				if err := s.validateGroupMember(r, ns, request.Asset); err != nil {
					groupError(w, err)
					return
				}
				break
			}
		}
		if err := s.deps.Groups.SetMembership(r.Context(), ns, groupActor(r), request.Asset, request.Changes); err != nil {
			groupError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if id != "" {
			g, err := s.deps.Groups.Get(r.Context(), ns, id)
			if err != nil {
				groupError(w, err)
				return
			}
			writeJSON(w, g)
			return
		}
		list, err := s.deps.Groups.List(r.Context(), ns)
		if err != nil {
			groupError(w, err)
			return
		}
		writeJSON(w, map[string]any{"items": list})
	case http.MethodPost, http.MethodPatch:
		if (r.Method == http.MethodPost && id != "") || (r.Method == http.MethodPatch && id == "") {
			http.Error(w, "invalid group route", 400)
			return
		}
		var change groups.Change
		if err := groupJSON(r, &change); err != nil {
			http.Error(w, "invalid group JSON: "+err.Error(), 400)
			return
		}
		if change.Members != nil {
			old := map[groups.AssetRef]bool{}
			if id != "" {
				g, err := s.deps.Groups.Get(r.Context(), ns, id)
				if err != nil {
					groupError(w, err)
					return
				}
				for _, ref := range g.Members {
					old[ref] = true
				}
			}
			for _, ref := range *change.Members {
				if !ref.Valid() {
					groupError(w, groups.ErrInvalid)
					return
				}
				if !old[ref] {
					if err := s.validateGroupMember(r, ns, ref); err != nil {
						groupError(w, err)
						return
					}
				}
			}
		}
		var g *groups.Group
		var err error
		if id == "" {
			g, err = s.deps.Groups.Create(r.Context(), ns, groupActor(r), change)
		} else {
			g, err = s.deps.Groups.Update(r.Context(), ns, id, groupActor(r), change)
		}
		if err != nil {
			groupError(w, err)
			return
		}
		writeJSON(w, g)
	case http.MethodDelete:
		if id == "" {
			http.Error(w, "group id required", 400)
			return
		}
		revision, _ := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
		if err := s.deps.Groups.Delete(r.Context(), ns, id, groupActor(r), revision); err != nil {
			groupError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, POST, PATCH, DELETE")
		http.Error(w, "method not allowed", 405)
	}
}
func (s *server) validateGroupMember(r *http.Request, ns string, ref groups.AssetRef) error {
	switch ref.Kind {
	case "function":
		if s.deps.Functions != nil {
			if _, err := s.deps.Functions.Get(r.Context(), ns, ref.ID, ref.Version); err == nil {
				return nil
			}
		}
	case "terminology":
		if s.deps.SourceGlossary != nil && ref.Version == "" {
			if _, err := s.deps.SourceGlossary.GetTerm(r.Context(), ref.ID); err == nil {
				return nil
			}
		}
	case "value_type":
		if s.deps.ValueTypes != nil {
			if _, err := s.deps.ValueTypes.Get(r.Context(), ns, ref.ID, ref.Version); err == nil {
				return nil
			}
		}
	default:
		if s.deps.Snapshot != nil {
			m := s.deps.Snapshot.CurrentModel()
			if m != nil && (ref.Version == "" || ref.Version == m.Version) {
				switch ref.Kind {
				case "object_type":
					if _, ok := m.EntityTypes[ref.ID]; ok {
						return nil
					}
				case "link_type":
					for _, v := range m.Relations {
						if v.Type == ref.ID {
							return nil
						}
					}
				case "logic":
					for _, v := range m.Logic {
						if v.ID == ref.ID {
							return nil
						}
					}
				case "action_type":
					for _, v := range m.Actions {
						if v.ID == ref.ID {
							return nil
						}
					}
				}
			}
		}
	}
	return fmt.Errorf("%w: asset reference cannot be resolved in this scope", groups.ErrInvalid)
}
func (s *server) filterGroupRefs(w http.ResponseWriter, r *http.Request) ([]groups.Group, []string, bool) {
	selection := strings.TrimSpace(r.URL.Query().Get("group"))
	if selection == "" {
		return nil, nil, true
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return nil, nil, false
	}
	if s.deps.Groups == nil {
		http.Error(w, "Groups repository unavailable", 503)
		return nil, nil, false
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return nil, nil, false
	}
	list, err := s.deps.Groups.List(r.Context(), ns)
	if err != nil {
		groupError(w, err)
		return nil, nil, false
	}
	return list, strings.Split(selection, ","), true
}
func (s *server) handleValueTypes(w http.ResponseWriter, r *http.Request) {
	if s.deps.ValueTypes == nil {
		http.Error(w, "Value Types repository unavailable", 503)
		return
	}
	permission := "factory:read"
	if r.Method != http.MethodGet {
		permission = "factory:write"
	}
	if !factoryPermissionOK(w, r, permission) {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		list, err := s.deps.ValueTypes.List(r.Context(), ns)
		if err != nil {
			groupError(w, err)
			return
		}
		gs, selected, ok := s.filterGroupRefs(w, r)
		if !ok {
			return
		}
		out := []valuetypes.ValueType{}
		for _, v := range list {
			if groups.Matches(gs, selected, groups.AssetRef{Kind: "value_type", ID: v.ID, Version: v.Version}) {
				out = append(out, v)
			}
		}
		writeJSON(w, map[string]any{"items": out, "total": len(out)})
	case http.MethodPost:
		var value valuetypes.ValueType
		if err := groupJSON(r, &value); err != nil {
			http.Error(w, "invalid Value Type JSON", 400)
			return
		}
		if value.TermID != "" {
			if err := s.validateGroupMember(r, ns, groups.AssetRef{Kind: "terminology", ID: value.TermID}); err != nil {
				groupError(w, err)
				return
			}
		}
		v, err := s.deps.ValueTypes.Create(r.Context(), ns, value)
		if err != nil {
			groupError(w, err)
			return
		}
		writeJSON(w, v)
	default:
		http.Error(w, "method not allowed", 405)
	}
}
