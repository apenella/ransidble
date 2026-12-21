package request

import (
	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/go-playground/validator/v10"
)

// ProjectParameters represents a request describing a project
type ProjectParameters struct {
	// Format represents the project format
	Format string `json:"format" validate:"required,oneof=targz plain"`
	// Name represents the project name
	// Name string `json:"name" validate:"required"`
	// // Source represents the project source
	// Reference string `json:"reference" validate:"required"`
	// Storage represents the project type
	Storage string `json:"storage" validate:"required,oneof=local"`
	// Version represents the project version. This is an optional field, if not provided, the FallbackVersion will be used.
	Version string `json:"version,omitempty"`
}

// Validate validates the request
func (p *ProjectParameters) Validate() error {
	var err error

	validate := validator.New()
	err = validate.Struct(p)
	if err != nil {
		return err
	}

	// Version is optional: an empty version is valid here and falls back
	// to entity.FallbackVersion downstream. Only a non-empty version is
	// validated, as it becomes part of the storage Reference path segment.
	if p.Version != "" {
		err = entity.ValidateProjectVersion(p.Version)
		if err != nil {
			return err
		}
	}

	return nil
}
