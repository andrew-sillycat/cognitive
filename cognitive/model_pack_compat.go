package cognitive

import (
	"database/sql"

	"dintal.io/harvest/foundry/snapshot"
)

// Model-pack import, verification, switching and diffing belong to Foundry's
// published snapshot boundary. Keep aliases while transport and FDE services
// finish moving off the transitional cognitive package.
type ModelPackService = snapshot.ModelPackService
type PackStats = snapshot.PackStats
type ActivePackResponse = snapshot.ActivePackResponse
type PackListItem = snapshot.PackListItem
type PackListResponse = snapshot.PackListResponse
type ImportRequest = snapshot.ImportRequest
type ImportResponse = snapshot.ImportResponse
type SwitchRequest = snapshot.SwitchRequest
type SwitchResponse = snapshot.SwitchResponse
type VerifyItem = snapshot.VerifyItem
type VerifyResponse = snapshot.VerifyResponse
type DiffResponse = snapshot.DiffResponse
type DiffSummary = snapshot.DiffSummary
type DiffEntry = snapshot.DiffEntry
type CacheInvalidateRequest = snapshot.CacheInvalidateRequest
type CacheInvalidateResponse = snapshot.CacheInvalidateResponse

func NewModelPackService(db *sql.DB, snap *LiveSnapshot, repoRoot string) *ModelPackService {
	return snapshot.NewModelPackService(db, snap, repoRoot)
}
