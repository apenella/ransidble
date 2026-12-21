package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectParametersValidate(t *testing.T) {
	type fields struct {
		Format  string
		Storage string
		Version string
	}
	test := []struct {
		desc            string
		fields          fields
		wantErr         bool
		wantErrContains string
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
		{
			desc: "Validating a ProjectParameters with a version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "v1.0.0",
			},
			wantErr: false,
		},
		{
			desc: "Validating a ProjectParameters with latest version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "latest",
			},
			wantErr: false,
		},
		{
			desc: "Validating a ProjectParameters with empty version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "",
			},
			wantErr: false,
		},
		{
			desc: "Validating a ProjectParameters with a path traversal version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "../../../tmp/evil",
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
		{
			desc: "Validating a ProjectParameters with a version containing a path traversal segment",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "v1/../x",
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
		{
			desc: "Validating a ProjectParameters with an absolute version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "/abs",
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
		{
			desc: "Validating a ProjectParameters with a version containing a backslash",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: `a\b`,
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
		{
			desc: "Validating a ProjectParameters with a hidden version",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: ".hidden",
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
		{
			desc: "Validating a ProjectParameters with a version containing a space",
			fields: fields{
				Format:  "targz",
				Storage: "local",
				Version: "v 1",
			},
			wantErr:         true,
			wantErrContains: "invalid project version",
		},
	}
	for _, tc := range test {
		t.Run(tc.desc, func(t *testing.T) {
			// Arrange
			p := &ProjectParameters{
				Format:  tc.fields.Format,
				Storage: tc.fields.Storage,
				Version: tc.fields.Version,
			}

			// Act
			err := p.Validate()

			// Assert
			if tc.wantErr {
				assert.Error(t, err)
				if tc.wantErrContains != "" && err != nil {
					assert.Contains(t, err.Error(), tc.wantErrContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
