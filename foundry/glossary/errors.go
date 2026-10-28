package glossary

import platformerrors "dintal.io/harvest/platform/errors"

// ValidationError is retained in the glossary package for callers that keep
// their validation handling close to the glossary boundary.
type ValidationError = platformerrors.ValidationError
