package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectParametersValidate(t *testing.T) {
	type fields struct {
		Format  string
		Storage string
	}
	test := []struct {
		desc    string
		fields  fields
		wantErr bool
	}{
		{
			desc: "Validating a ProjectParameters",
			fields: fields{
				Format:  "targz",
				Storage: "local",
			},
			wantErr: false,
		},
		{
			desc: "Validating a ProjectParameters without version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
			},
			wantErr: false,
		},
		{
			desc: "Validating a ProjectParameters with empty format",
			fields: fields{
				Storage: "local",
			},
			wantErr: true,
		},
		{
			desc: "Validating a ProjectParameters with empty storage",
			fields: fields{
				Format: "targz",
			},
			wantErr: true,
		},
		{
			desc: "Validating a ProjectParameters with invalid format",
			fields: fields{
				Format:  "invalid",
				Storage: "local",
			},
			wantErr: true,
		},
		{
			desc: "Validating a ProjectParameters with invalid storage",
			fields: fields{
				Format:  "targz",
				Storage: "invalid",
			},
			wantErr: true,
		},
	}
	for _, tc := range test {
		t.Run(tc.desc, func(t *testing.T) {
			// Arrange
			p := &ProjectParameters{
				Format:  tc.fields.Format,
				Storage: tc.fields.Storage,
			}

			// Act
			err := p.Validate()

			// Assert
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
