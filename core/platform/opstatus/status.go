// Package opstatus maps domain decisions to the same status for HTTP and evaluations.
package opstatus

import (
	"errors"
	"net/http"

	"dintal.io/harvest/foundry/sceneview"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
)

func Code(err error) int {
	switch {
	case errors.Is(err, operational.ErrCaseRevisionRequired):
		return http.StatusPreconditionRequired
	case errors.Is(err, operational.ErrCaseRevision):
		return http.StatusPreconditionFailed
	case errors.Is(err, operational.ErrCaseNotFound):
		return http.StatusNotFound
	case errors.Is(err, sceneview.ErrDrift), errors.Is(err, sceneview.ErrNotFound), errors.Is(err, sceneview.ErrConflict),
		errors.Is(err, operational.ErrCaseChanged), errors.Is(err, operational.ErrAlreadyExists), errors.Is(err, operational.ErrCaseCommandConflict),
		errors.Is(err, operational.ErrProposalStateConflict),
		errors.Is(err, operational.ErrCaseSealed),
		errors.Is(err, operational.ErrCaseNotSealed),
		errors.Is(err, operational.ErrCaseSealBlocked):
		return http.StatusConflict
	case errors.Is(err, operational.ErrSoDViolation), errors.Is(err, operational.ErrCaseForbidden),
		errors.Is(err, operational.ErrCrossBranchAccessDenied),
		errors.Is(err, operational.ErrHumanAdjudicationRequired),
		errors.Is(err, operational.ErrWaiverUnauthorized),
		errors.Is(err, operational.ErrProposalWriteGateRequired),
		errors.Is(err, operational.ErrOperationalObjectInDomainGate):
		return http.StatusForbidden
	case errors.Is(err, sceneview.ErrInvalid), errors.Is(err, operational.ErrValidation),
		errors.Is(err, operational.ErrFiveAnchorsRequired),
		errors.Is(err, operational.ErrArtifactInvalidOrUnauthorized),
		errors.Is(err, operational.ErrMaterialCatalogViolation),
		errors.Is(err, operational.ErrThreeLayerMitigationRequired),
		errors.Is(err, operational.ErrSealedDigestTampered):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
