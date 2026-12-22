package project

import (
	"errors"
	"fmt"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/stretchr/testify/assert"
)

func TestGetProject(t *testing.T) {

	tests := []struct {
		desc        string
		id          string
		err         error
		expected    []*entity.Project
		service     *GetProjectService
		arrangeFunc func(*testing.T, *GetProjectService)
	}{
		{
			desc: "Testing getting all versions of a project on the GetProjectService",
			id:   "project-id",
			err:  errors.New(""),
			expected: []*entity.Project{
				{
					Name:      "project-id",
					Reference: "project-id-v1.0.0.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "v1.0.0",
				},
				{
					Name:      "project-id",
					Reference: "project-id-latest.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "latest",
				},
			},
			service: NewGetProjectService(
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				// GetProject is a FindV2 passthrough: every version of the
				// project is returned as-is (the driver sorts them).
				service.repository.(*repository.MockProjectRepository).On("FindV2", "project-id").Return([]*entity.Project{
					{
						Name:      "project-id",
						Reference: "project-id-v1.0.0.tar.gz",
						Format:    "targz",
						Storage:   "local",
						Version:   "v1.0.0",
					},
					{
						Name:      "project-id",
						Reference: "project-id-latest.tar.gz",
						Format:    "targz",
						Storage:   "local",
						Version:   "latest",
					},
				}, nil)
			},
		},
		{
			desc:     "Testing error getting a project on the GetProjectService having a nil project repository",
			id:       "project-id",
			err:      fmt.Errorf(ErrProjectRepositoryNotInitialized),
			expected: nil,
			service: NewGetProjectService(
				nil,
				logger.NewFakeLogger(),
			),
			arrangeFunc: nil,
		},
		{
			desc: "Testing error getting a project on the GetProjectService having an empty project id",
			id:   "",
			err: domainerror.NewProjectNotProvidedError(
				fmt.Errorf(ErrProjectIDNotProvided),
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error getting a project on the GetProjectService when the project is not found in the repository",
			id:   "project-id",
			err: domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound)),
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindV2", "project-id").Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
			},
		},
		{
			desc:     "Testing error getting a project on the GetProjectService having an error on find project into the repository",
			id:       "project-id",
			err:      fmt.Errorf("%s: %w", ErrFindingProject, errors.New("error finding project")),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindV2", "project-id").Return(nil, errors.New("error finding project"))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.service)
			}

			// Act
			projects, err := test.service.GetProject(test.id)

			// Assert
			if err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Equal(t, test.expected, projects)
			}
		})
	}
}

func TestGetProjectVersion(t *testing.T) {

	tests := []struct {
		desc        string
		id          string
		version     string
		err         error
		expected    *entity.Project
		service     *GetProjectService
		arrangeFunc func(*testing.T, *GetProjectService)
	}{
		{
			desc:    "Testing getting a project version on the GetProjectService",
			id:      "project-id",
			version: "v1.0.0",
			err:     errors.New(""),
			expected: &entity.Project{
				Name:      "project-id",
				Reference: "project-id-v1.0.0.tar.gz",
				Format:    "targz",
				Storage:   "local",
				Version:   "v1.0.0",
			},
			service: NewGetProjectService(
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id-v1.0.0.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "v1.0.0",
				}, nil)
			},
		},
		{
			desc:     "Testing error getting a project version on the GetProjectService having a nil project repository",
			id:       "project-id",
			version:  "v1.0.0",
			err:      fmt.Errorf(ErrProjectRepositoryNotInitialized),
			expected: nil,
			service: NewGetProjectService(
				nil,
				logger.NewFakeLogger(),
			),
			arrangeFunc: nil,
		},
		{
			desc:    "Testing error getting a project version on the GetProjectService having an empty project id",
			id:      "",
			version: "v1.0.0",
			err: domainerror.NewProjectNotProvidedError(
				fmt.Errorf(ErrProjectIDNotProvided),
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: nil,
		},
		{
			desc:    "Testing error getting a project version on the GetProjectService having an empty project version",
			id:      "project-id",
			version: "",
			err: domainerror.NewProjectVersionNotProvidedError(
				domainerror.ErrProjectVersionNotProvided,
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: nil,
		},
		{
			desc:    "Testing error getting a project version on the GetProjectService when the version is not found in the repository",
			id:      "project-id",
			version: "v9.9.9",
			err: domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound)),
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v9.9.9").Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
			},
		},
		{
			desc:     "Testing error getting a project version on the GetProjectService having an error on find project into the repository",
			id:       "project-id",
			version:  "v1.0.0",
			err:      fmt.Errorf("%s: %w", ErrFindingProject, errors.New("error finding project")),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(nil, errors.New("error finding project"))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.service)
			}

			// Act
			project, err := test.service.GetProjectVersion(test.id, test.version)

			// Assert
			if err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Equal(t, test.expected, project)
			}
		})
	}
}

func TestGetProjectsList(t *testing.T) {

	tests := []struct {
		desc        string
		err         error
		expected    []*entity.Project
		service     *GetProjectService
		arrangeFunc func(*testing.T, *GetProjectService)
	}{
		{
			desc: "Testing getting a project list on the GetProjectService",
			err:  errors.New(""),
			expected: []*entity.Project{
				{
					Name:      "project-2",
					Reference: "project-2-v2.0.0.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "v2.0.0",
				},
				{
					Name:      "project-1",
					Reference: "project-1-v1.0.0.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "v1.0.0",
				},
				{
					Name:      "project-1",
					Reference: "project-1-latest.tar.gz",
					Format:    "targz",
					Storage:   "local",
					Version:   "latest",
				},
			},
			service: NewGetProjectService(
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				// GetProjectsList is a FindAll passthrough: every version
				// of every project is returned flattened, as-is (the
				// driver sorts them by name and version).
				service.repository.(*repository.MockProjectRepository).On("FindAll").Return([]*entity.Project{
					{
						Name:      "project-2",
						Reference: "project-2-v2.0.0.tar.gz",
						Format:    "targz",
						Storage:   "local",
						Version:   "v2.0.0",
					},
					{
						Name:      "project-1",
						Reference: "project-1-v1.0.0.tar.gz",
						Format:    "targz",
						Storage:   "local",
						Version:   "v1.0.0",
					},
					{
						Name:      "project-1",
						Reference: "project-1-latest.tar.gz",
						Format:    "targz",
						Storage:   "local",
						Version:   "latest",
					},
				}, nil)
			},
		},
		{
			desc:     "Testing error getting a project list on the GetProjectService having a nil project repository",
			err:      fmt.Errorf(ErrProjectRepositoryNotInitialized),
			expected: nil,
			service: NewGetProjectService(
				nil,
				logger.NewFakeLogger(),
			),
			arrangeFunc: nil,
		},
		{
			desc: "Testing error getting a project list on the GetProjectService having an error on find project into the repository",
			err: domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %s", ErrFindingProject, errors.New("error finding project")),
			),
			expected: nil,
			service: &GetProjectService{
				repository: repository.NewMockProjectRepository(),
				logger:     logger.NewFakeLogger(),
			},
			arrangeFunc: func(t *testing.T, service *GetProjectService) {
				service.repository.(*repository.MockProjectRepository).On("FindAll").Return(nil, errors.New("error finding project"))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()
			t.Log(test.desc)

			// Arrange
			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.service)
			}

			// Act
			projects, err := test.service.GetProjectsList()

			// Assert
			if err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Equal(t, test.expected, projects)
			}
		})
	}

}
