package error

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectNotFoundError(t *testing.T) {
	tests := []struct {
		desc     string
		err      error
		expected string
	}{
		{
			desc:     "Testing project not found error",
			err:      NewProjectNotFoundError(fmt.Errorf("project not found")),
			expected: "project not found",
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()
			t.Log(test.desc)
			assert.Equal(t, test.expected, test.err.Error())
			// Cause-based matching: a typed error wrapping a plain
			// failure must not match the sentinel...
			assert.False(t, errors.Is(test.err, ErrProjectNotFound))
			assert.False(t, errors.Is(fmt.Errorf("wrapped: %w", test.err), ErrProjectNotFound))
			// ...while a typed error wrapping the sentinel does.
			assert.True(t, errors.Is(NewProjectNotFoundError(ErrProjectNotFound), ErrProjectNotFound))
			assert.True(t, errors.Is(NewProjectNotFoundError(fmt.Errorf("wrapped: %w", ErrProjectNotFound)), ErrProjectNotFound))
			assert.True(t, errors.Is(fmt.Errorf("wrapped: %w", ErrProjectNotFound), ErrProjectNotFound))
			assert.True(t, errors.Is(fmt.Errorf("wrapped: %w", NewProjectNotFoundError(ErrProjectNotFound)), ErrProjectNotFound))
		})
	}
}
