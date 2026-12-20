package local

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRecordSet(t *testing.T) {
	rs := NewRecordSet()
	assert.NotNil(t, rs)
	assert.NotNil(t, rs.Items)
	assert.False(t, rs.CreatedAt.IsZero())
	assert.False(t, rs.UpdatedAt.IsZero())
	// Storing into a fresh record-set must not panic on a nil map.
	record, err := CreateRecord(json.RawMessage(`{"key":"value"}`))
	assert.NoError(t, err)
	assert.NoError(t, rs.StoreRecord("v1.0.0", record))
	assert.Contains(t, rs.Items, "v1.0.0")
}

func TestRecordSet_StoreRecord(t *testing.T) {

	tests := []struct {
		desc   string
		id     string
		record *Record
		err    error
	}{
		{
			desc:   "Testing storing a record in the record set with valid data",
			id:     "id",
			record: &Record{Hash: "e43abcf3375244839c012f9633f95862d232a95b00d5bc7348b3098b9fed7f32", Data: json.RawMessage(`{"key": "value"}`)},
			err:    nil,
		},
		{
			desc:   "Testing error when storing a nil record",
			id:     "id",
			record: nil,
			err:    fmt.Errorf("%s", ErrRecordToStoreNotProvided),
		},
		{
			desc:   "Testing error when storing a record with invalid data",
			id:     "id",
			record: &Record{Hash: "hash", Data: nil},
			err:    fmt.Errorf("%s: %w", ErrStoringRecordToRecordSet, fmt.Errorf("%s", ErrRecordDataIsEmpty)),
		},
		{
			desc:   "Testing error when storing a record with an invalid hash",
			id:     "id",
			record: &Record{Hash: "hash", Data: json.RawMessage(`{"key": "value"}`)},
			err:    fmt.Errorf("%s: %w", ErrStoringRecordToRecordSet, fmt.Errorf("%s", ErrVerifyingRecordInvalidHash)),
		},
		{
			desc:   "Testing error when storing a record without a version",
			id:     "",
			record: &Record{Hash: "e43abcf3375244839c012f9633f95862d232a95b00d5bc7348b3098b9fed7f32", Data: json.RawMessage(`{"key": "value"}`)},
			err:    fmt.Errorf("%s", ErrRecordSetVersionNotProvided),
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			rs := &RecordSet{Items: make(map[string]*Record)}
			err := rs.StoreRecord(test.id, test.record)

			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
			}

		})
	}
}

func TestDeleteRecord(t *testing.T) {

	tests := []struct {
		desc      string
		id        string
		recordset *RecordSet
		expected  *RecordSet
		err       error
	}{
		{
			desc: "Testing deleting a record from the record set with valid data",
			id:   "id",
			recordset: &RecordSet{
				Items: map[string]*Record{
					"id": {Hash: "hash", Data: json.RawMessage(`{"key": "value"}`)},
				},
			},
			expected: &RecordSet{
				Hash:  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				Items: make(map[string]*Record),
			},
			err: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			err := test.recordset.DeleteRecord(test.id)

			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
				assert.Equal(t, test.expected.Items, test.recordset.Items)
				assert.Equal(t, test.expected.Hash, test.recordset.Hash)
			}
		})
	}
}

func TestRecordSet_ComputeHash(t *testing.T) {

	tests := []struct {
		desc      string
		recordset *RecordSet
		expected  string
		err       error
	}{
		{
			desc:      "Testing computing the hash of an empty record set",
			recordset: &RecordSet{Items: make(map[string]*Record)},
			expected:  "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			err:       nil,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			hash, err := test.recordset.ComputeHash()

			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
				assert.Equal(t, test.expected, hash)
			}
		})
	}
}

func TestRecordSet_VerifyHash(t *testing.T) {

	tests := []struct {
		desc      string
		recordset *RecordSet
		expected  bool
		err       error
	}{
		{
			desc: "Testing verifying a record set with valid data",
			recordset: &RecordSet{
				Hash: "56e1a5b2c35cec65adec6b1f6654c606f3a5aaf1a87133b8d0647c61f61733ca",
				Items: map[string]*Record{
					"id": {Hash: "e43abcf3375244839c012f9633f95862d232a95b00d5bc7348b3098b9fed7f32", Data: json.RawMessage(`{"key": "value"}`)},
				},
			},
			expected: true,
			err:      nil,
		},
		{
			desc: "Testing error when verifying a record set with invalid hash",
			recordset: &RecordSet{
				Hash: "invalid",
				Items: map[string]*Record{
					"id": {Hash: "e43abcf3375244839c012f9633f95862d232a95b00d5bc7348b3098b9fed7f32", Data: json.RawMessage(`{"key": "value"}`)},
				},
			},
			expected: false,
			err:      fmt.Errorf("expected hash: 56e1a5b2c35cec65adec6b1f6654c606f3a5aaf1a87133b8d0647c61f61733ca"),
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			result, err := test.recordset.verifyHash()

			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
				assert.Equal(t, test.expected, result)
			}
		})
	}

	// 	rs := &RecordSet{Items: make(map[string]*Record)}
	// 	data := json.RawMessage(`{"key": "value"}`)
	// 	rec, err := CreateRecord(data)
	// 	assert.NoError(t, err)
	// 	_ = rs.StoreRecord("id1", rec)
	// 	// Should verify true
	// 	ok, err := rs.Verify()
	// 	assert.NoError(t, err)
	// 	assert.True(t, ok)
	// 	// Tamper with hash
	// 	rs.Hash = "invalid"
	// 	ok, err = rs.Verify()
	// 	assert.Error(t, err)
	// 	assert.False(t, ok)
	// 	assert.Contains(t, err.Error(), "expected hash")
}
