package transport

import (
	"errors"
	"net/http"
	"strings"

	"dintal.io/harvest/aip/dshcompiler"
)

func (s *server) handleDSHCompileTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !factoryPermissionOK(w, r, "factory:read") {
		return
	}
	ns, ok := groupNamespace(w, r)
	if !ok {
		return
	}

	var req dshcompiler.TaskCompileInput
	if err := groupJSON(r, &req); err != nil {
		http.Error(w, "invalid DSH task compile JSON", http.StatusBadRequest)
		return
	}

	domain := strings.TrimSpace(req.OntologyDomain)
	ontoVer := strings.TrimSpace(req.OntologyVersion)
	knownActions := map[string]bool{}

	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		m := s.deps.Snapshot.CurrentModel()
		if domain == "" && m.Domain != "" {
			domain = m.Domain
		}
		if ontoVer == "" && m.Version != "" {
			ontoVer = m.Version
		}
		for _, act := range m.Actions {
			knownActions[act.ID] = true
		}
	}
	if domain == "" {
		domain = s.deps.ModelDomain
	}
	if ontoVer == "" {
		ontoVer = s.deps.ModelVersion
	}
	req.OntologyDomain = domain
	req.OntologyVersion = ontoVer

	cat := dshcompiler.CatalogSnapshot{
		EnforceKnown:   s.deps.Functions != nil || s.deps.Skills != nil || s.deps.LogicAssets != nil || len(knownActions) > 0,
		KnownFunctions: map[string]bool{},
		KnownRules:     map[string]bool{},
		KnownSkills:    map[string]string{},
		KnownActions:   knownActions,
	}

	if s.deps.Functions != nil {
		if fns, err := s.deps.Functions.List(r.Context(), ns); err == nil {
			for _, fn := range fns {
				cat.KnownFunctions[fn.Spec.ID] = true
				if fn.Spec.Version != "" {
					cat.KnownFunctions[fn.Spec.ID+"@"+fn.Spec.Version] = true
				}
			}
		}
	}
	if s.deps.LogicAssets != nil {
		if drafts, err := s.deps.LogicAssets.ListDrafts(r.Context(), ns); err == nil {
			for _, d := range drafts {
				cat.KnownRules[d.ID] = true
				if act, actErr := s.deps.LogicAssets.GetActive(r.Context(), ns, d.ID); actErr == nil && act != nil && act.Version != "" {
					cat.KnownRules[d.ID+"@"+act.Version] = true
				}
			}
		}
	}
	if s.deps.Skills != nil {
		if sks, err := s.deps.Skills.List(r.Context(), ns); err == nil {
			for _, sk := range sks {
				cat.KnownSkills[sk.ID] = sk.FunctionPin.FunctionID
				if sk.Version != "" {
					cat.KnownSkills[sk.ID+"@"+sk.Version] = sk.FunctionPin.FunctionID
				}
			}
		}
	}
	req.Catalog = cat

	bundle, err := dshcompiler.CompileTaskBundle(req)
	if err != nil {
		status := http.StatusUnprocessableEntity
		if !errors.Is(err, dshcompiler.ErrInvalidContract) &&
			!errors.Is(err, dshcompiler.ErrFloatingModelRejected) &&
			!errors.Is(err, dshcompiler.ErrUnresolvedContractURI) &&
			!errors.Is(err, dshcompiler.ErrForbiddenRuntimeTool) {
			status = http.StatusInternalServerError
		}
		writeJSONStatus(w, status, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, bundle)
}
