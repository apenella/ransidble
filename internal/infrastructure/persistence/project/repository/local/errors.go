package local

// RecordSetNotFoundError is an error type that represents the case when a record set is not found in the local database.
type RecordSetNotFoundError struct {
	Err error
}

// NewRecordSetNotFoundError creates a new RecordSetNotFoundError
func NewRecordSetNotFoundError(err error) *RecordSetNotFoundError {
	return &RecordSetNotFoundError{Err: err}
}

// Error returns the error message
func (e *RecordSetNotFoundError) Error() string {
	return e.Err.Error()
}
