// Package errors contains small cross-domain error contracts.
package errors

import "fmt"

// ValidationError is returned when a request fails a domain input contract.
// Transport adapters can map it to a client-facing 400 response without
// importing a business service package.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation: %s — %s", e.Field, e.Message)
}
