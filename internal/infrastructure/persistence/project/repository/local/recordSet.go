package local

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

// RecordSet is a bundle that contains multiple records. It is thought to contain the definition of multiple versions for the same project
type RecordSet struct {
	// Hash is the hash of the record data.
	Hash string `json:"hash"`
	// CreatedAt is the time when the record was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the time when the record was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Items is a list of data records.
	Items map[string]*Record `json:"records"`
}

// ErrRecordSetVersionNotProvided is returned when storing a record without a version.
const ErrRecordSetVersionNotProvided = "project version is not provided"

// Const
const (
	// ErrRecordToStoreNotProvided
	ErrRecordToStoreNotProvided = "record to store is not provided"
	// ErrStoringRecordToRecordSet
	ErrStoringRecordToRecordSet = "record can not be stored in the record-set"
	// ErrComputingRecordSetHash
	ErrComputingRecordSetHash = "it is not possible to compute record-set hash"
	// ErrVerifingRecordSet
	ErrVerifingRecordSet = "it is not possible to verify the record-set"
)

// NewRecordSet cretes a new record set
func NewRecordSet() *RecordSet {
	var currentTime time.Time

	currentTime = time.Now()

	return &RecordSet{
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Items:     make(map[string]*Record),
	}
}

// StoreRecord stores a record in the RecordSet under the given version (id).
// Exported for testing.
func (rs *RecordSet) StoreRecord(id string, record *Record) error {
	var err error
	var hash string
	var verified bool

	if id == "" {
		return fmt.Errorf("%s", ErrRecordSetVersionNotProvided)
	}

	if record == nil {
		return fmt.Errorf("%s", ErrRecordToStoreNotProvided)
	}

	verified, err = record.Verify()
	if err != nil {
		return fmt.Errorf("%s: %w", ErrStoringRecordToRecordSet, err)
	}
	if !verified {
		return fmt.Errorf("%s: %w", ErrStoringRecordToRecordSet, fmt.Errorf("%s", ErrVerifyingRecordInvalidHash))
	}

	if rs.Items == nil {
		rs.Items = make(map[string]*Record)
	}
	if rs.CreatedAt.IsZero() {
		rs.CreatedAt = time.Now()
	}

	rs.Items[id] = record
	rs.UpdatedAt = time.Now()

	hash, err = rs.ComputeHash()
	if err != nil {
		return fmt.Errorf("%s: %w", ErrComputingRecordSetHash, err)
	}

	rs.Hash = hash

	return nil
}

// DeleteRecord deletes a record from the RecordSet. Exported for testing.
func (rs *RecordSet) DeleteRecord(id string) error {
	var err error
	var hash string

	delete(rs.Items, id)
	rs.UpdatedAt = time.Now()

	hash, err = rs.ComputeHash()
	if err != nil {
		return fmt.Errorf("%s: %w", ErrComputingRecordSetHash, err)
	}
	rs.Hash = hash

	return nil
}

// ComputeHash generates a list of ordered items in the hash, and then generate a hash of all items keys and values Key1Value1Key2Value2... finally return the hash in string format
func (rs *RecordSet) ComputeHash() (string, error) {
	ids := make([]string, 0, len(rs.Items))
	for id := range rs.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	h := sha256.New()

	for _, id := range ids {
		rec := rs.Items[id]

		// hash the key
		h.Write([]byte(id))

		// hash record fields
		h.Write([]byte(rec.Hash))
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// Verify return whether the record-set is verified
func (rs *RecordSet) Verify() (bool, error) {

	hashVerification, err := rs.verifyHash()
	if err != nil {
		return false, fmt.Errorf("%s: %w", ErrVerifingRecordSet, err)
	}

	return hashVerification, nil
}

// verifyHash returns whether the hash for the record-set matches to the expected one
func (rs *RecordSet) verifyHash() (bool, error) {

	hash, err := rs.ComputeHash()
	if err != nil {
		return false, fmt.Errorf("%s: %w", ErrComputingRecordSetHash, err)
	}

	if hash != rs.Hash {
		return false, fmt.Errorf("expected hash: %s", hash)
	}

	return true, nil
}
