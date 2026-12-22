package error

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectVersionNotProvidedError(t *testing.T) {
	tests := []struct {
		desc     string
		err      error
		expected string
	}{
		{
			desc:     "Testing project version not provided error",
			err:      NewProjectVersionNotProvidedError(fmt.Errorf("project version not provided")),
			expected: "project version not provided",
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()
			t.Log(test.desc)

			// Arrange
			var typedErr *ProjectVersionNotProvidedError

			// Act
			// Assert
			assert.Equal(t, test.expected, test.err.Error())
			assert.True(t, errors.As(test.err, &typedErr))
			assert.NotNil(t, typedErr)
			// Cause-based matching: a typed error wrapping a plain
			// failure must not match the sentinel...
			assert.False(t, errors.Is(test.err, ErrProjectVersionNotProvided))
			assert.False(t, errors.Is(fmt.Errorf("wrapped: %w", test.err), ErrProjectVersionNotProvided))
			// ...while a typed error wrapping the sentinel does.
			assert.True(t, errors.Is(NewProjectVersionNotProvidedError(ErrProjectVersionNotProvided), ErrProjectVersionNotProvided))
			assert.True(t, errors.Is(NewProjectVersionNotProvidedError(fmt.Errorf("wrapped: %w", ErrProjectVersionNotProvided)), ErrProjectVersionNotProvided))
			assert.True(t, errors.Is(fmt.Errorf("wrapped: %w", ErrProjectVersionNotProvided), ErrProjectVersionNotProvided))
			assert.True(t, errors.Is(fmt.Errorf("wrapped: %w", NewProjectVersionNotProvidedError(ErrProjectVersionNotProvided)), ErrProjectVersionNotProvided))

			var sentinelTypedErr *ProjectVersionNotProvidedError
			assert.True(t, errors.As(fmt.Errorf("wrapped: %w", NewProjectVersionNotProvidedError(ErrProjectVersionNotProvided)), &sentinelTypedErr))
			assert.NotNil(t, sentinelTypedErr)
		})
	}
}
