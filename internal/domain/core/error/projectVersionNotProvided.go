package error

import "errors"

// ErrProjectVersionNotProvided is the sentinel error matched (with
// errors.Is) when a project version is not provided.
var ErrProjectVersionNotProvided = errors.New("project version not provided")

// ProjectVersionNotProvidedError is an error type for project version not provided
type ProjectVersionNotProvidedError struct {
	Err error
}

// NewProjectVersionNotProvidedError creates a new ProjectVersionNotProvidedError
func NewProjectVersionNotProvidedError(err error) *ProjectVersionNotProvidedError {
	return &ProjectVersionNotProvidedError{Err: err}
}

// Error returns the error message
func (e *ProjectVersionNotProvidedError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error. Matching ErrProjectVersionNotProvided
// with errors.Is is cause-based: it is true only when the wrapped chain
// actually contains the sentinel, not for every ProjectVersionNotProvidedError.
func (e *ProjectVersionNotProvidedError) Unwrap() error {
	return e.Err
}
