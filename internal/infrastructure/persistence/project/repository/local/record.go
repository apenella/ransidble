package local

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/apenella/ransidble/internal/domain/core/entity"
)

const (
	// ErrGeneratingDataHash is the error message when generating a hash for the record fails.
	ErrGeneratingDataHash = "error generating hash for data"
	// ErrCreatingRecord is the error message when creating a record fails.
	ErrCreatingRecord = "error creating record"
	// ErrGeneratingRecordReferenceInvalidID = "error generating record reference: invalid ID"
	ErrGeneratingRecordReferenceInvalidID = "error generating record reference: invalid ID"
	// ErrGeneratingRecordReferenceInvalidVersion = "error generating record reference: invalid version"
	ErrGeneratingRecordReferenceInvalidVersion = "error generating record reference: invalid version"
	// ErrRecordDataIsEmpty is the error message when the record data is empty.
	ErrRecordDataIsEmpty = "record data is empty"
	// ErrRcordHashIsEmpty is the error message when the record hash is empty.
	ErrRcordHashIsEmpty = "record hash is empty"
	// ErrRecordFailToVerify is the error message when the record fails to verify.
	ErrRecordFailToVerify = "record failed to verify"

	// DefaultRecordVersion is the default version for a record.
	DefaultRecordVersion = "latest"
)

// Record is a struct that represents a record in the local database.
type Record struct {
	// Hash is the hash of the record data.
	Hash string `json:"hash"`
	// CreatedAt is the time when the record was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the time when the record was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Data is the data of the record.
	Data json.RawMessage `json:"data"`
}

// CreateRecord creates a new instance of Record. The data is stored in
// its canonical compact form, and the hash is computed over that form,
// so the record hash does not depend on JSON whitespace/formatting.
func CreateRecord(data json.RawMessage) (*Record, error) {
	var err error
	var hash string
	var compacted []byte
	var currentTime time.Time

	compacted, err = compactJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ErrCreatingRecord, err)
	}

	hash = fmt.Sprintf("%x", sha256.Sum256(compacted))
	currentTime = time.Now()

	record := &Record{
		Hash:      hash,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Data:      json.RawMessage(compacted),
	}

	return record, nil
}

// Verify verifies the record data integrity. Returns true if the record is valid, false otherwise.
// The hash is verified over the canonical compact form of the data (see
// CreateRecord), so whitespace differences do not affect verification.
func (r *Record) Verify() (bool, error) {
	var err error
	var compacted []byte
	var hash [32]byte

	if r.Data == nil {
		return false, fmt.Errorf("%s", ErrRecordDataIsEmpty)
	}

	if r.Hash == "" {
		return false, fmt.Errorf("%s", ErrRcordHashIsEmpty)
	}

	compacted, err = compactJSON(r.Data)
	if err != nil {
		return false, fmt.Errorf("%s: %w", ErrGeneratingDataHash, err)
	}

	hash = sha256.Sum256(compacted)

	if r.Hash != fmt.Sprintf("%x", hash) {
		return false, nil
	}

	return true, nil
}

func (r *Record) Project() (*entity.Project, error) {
	var project *entity.Project

	err := json.Unmarshal(r.Data, &project)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ErrExtractingProjectFromRecord, err)
	}

	return project, nil
}

// compactJSON returns the canonical compact form of a JSON document.
func compactJSON(data json.RawMessage) ([]byte, error) {
	var buf bytes.Buffer
	var err error

	err = json.Compact(&buf, data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ErrGeneratingDataHash, err)
	}

	return buf.Bytes(), nil
}

// computeHashFromJSON generates a hash for the record over the canonical
// compact form of the data.
func computeHashFromJSON(data json.RawMessage) (string, error) {
	var jsonData []byte
	var err error

	jsonData, err = compactJSON(data)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(jsonData)
	return fmt.Sprintf("%x", hash), nil
}

// // generateRecordReference generates an homogeneous reference for the record.
// func generateRecordReference(id string) (string, error) {
// 	if id == "" {
// 		return "", fmt.Errorf("%s. %w", ErrGeneratingRecordReferenceInvalidID, fmt.Errorf("id is empty"))
// 	}

// 	hash := sha256.Sum256([]byte(id))

// 	return fmt.Sprintf("%x", hash), nil
// }
