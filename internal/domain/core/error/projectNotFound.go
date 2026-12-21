package error

import "errors"

// ErrProjectNotFound is the sentinel error matched (with errors.Is) when a
// project, or a specific version of a project, is not found in a repository.
var ErrProjectNotFound = errors.New("project not found")

// ProjectNotFoundError is an error type for project not found
type ProjectNotFoundError struct {
	Err error
}

// NewProjectNotFoundError creates a new ProjectNotFoundError
func NewProjectNotFoundError(err error) *ProjectNotFoundError {
	return &ProjectNotFoundError{Err: err}
}

// Error returns the error message
func (e *ProjectNotFoundError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error. Matching ErrProjectNotFound with
// errors.Is is cause-based: it is true only when the wrapped chain
// actually contains the sentinel, not for every ProjectNotFoundError.
func (e *ProjectNotFoundError) Unwrap() error {
	return e.Err
}
