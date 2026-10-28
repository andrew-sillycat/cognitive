package transport

import (
	"net/http"

	factory "dintal.io/harvest/fde/factory"
)

// handleFactoryRepository exposes non-secret repository wiring for the
// settings and release views. Tokens and other credentials never leave the
// server process.
func (s *server) handleFactoryRepository(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.deps.FactoryRepository == nil {
		writeJSON(w, factory.FactoryRepositoryStatus{Provider: "gitea", Configured: false})
		return
	}
	writeJSON(w, s.deps.FactoryRepository.Status())
}
