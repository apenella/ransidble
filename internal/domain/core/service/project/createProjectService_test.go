package project

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/stretchr/testify/assert"
)

func TestCreateProjectService_Create(t *testing.T) {

	fileReader := io.NopCloser(strings.NewReader("content for testing"))

	tests := []struct {
		arrangeFunc          func(*testing.T, *CreateProjectService)
		assertFunc           func(*testing.T, *CreateProjectService) bool
		desc                 string
		err                  error
		format               string
		projectContentReader io.Reader
		projectID            string
		projectVersion       string
		service              *CreateProjectService
		storage              string
	}{
		{
			desc:                 "Testing create a project on the CreateProjectService providing a specific version",
			format:               "targz",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			projectContentReader: fileReader,
			err:                  nil,
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"v1.0.0",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"v1.0.0",
					&entity.Project{
						Name:      "project-id",
						Version:   "v1.0.0",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-v1.0.0.tar.gz",
					},
				).Return(nil)

				projectSourceCodeStorer.On(
					"Store",
					&entity.Project{
						Name:      "project-id",
						Version:   "v1.0.0",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-v1.0.0.tar.gz",
					},
					fileReader,
				).Return(nil)
			},
			assertFunc: func(t *testing.T, service *CreateProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t)
			},
		},
		{
			desc:                 "Testing create a project on the CreateProjectService with explicit latest version",
			format:               "targz",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "latest",
			projectContentReader: fileReader,
			err:                  nil,
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"latest",
					&entity.Project{
						Name:      "project-id",
						Version:   "latest",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-latest.tar.gz",
					},
				).Return(nil)

				projectSourceCodeStorer.On(
					"Store",
					&entity.Project{
						Name:      "project-id",
						Version:   "latest",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-latest.tar.gz",
					},
					fileReader,
				).Return(nil)
			},
			assertFunc: func(t *testing.T, service *CreateProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t)
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the project version is not provided",
			format:               "targz",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "",
			projectContentReader: fileReader,
			err: domainerror.NewProjectVersionNotProvidedError(
				domainerror.ErrProjectVersionNotProvided,
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			// No repository/storage expectations: the missing version must
			// be rejected before any repository or storage access.
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing create a plain project on the CreateProjectService with explicit latest version",
			format:               "plain",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "latest",
			projectContentReader: fileReader,
			err:                  nil,
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"latest",
					&entity.Project{
						Name:      "project-id",
						Version:   "latest",
						Format:    "plain",
						Storage:   "local",
						Reference: "project-id-latest",
					},
				).Return(nil)

				projectSourceCodeStorer.On(
					"Store",
					&entity.Project{
						Name:      "project-id",
						Version:   "latest",
						Format:    "plain",
						Storage:   "local",
						Reference: "project-id-latest",
					},
					fileReader,
				).Return(nil)
			},
			assertFunc: func(t *testing.T, service *CreateProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t)
			},
		},
		{
			desc:                 "Testing create a project on the CreateProjectService when a different version already exists",
			format:               "targz",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "v2.0.0",
			projectContentReader: fileReader,
			err:                  nil,
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				// Only the requested version is queried: it is not found
				// (another version may exist), so creation proceeds.
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"v2.0.0",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"v2.0.0",
					&entity.Project{
						Name:      "project-id",
						Version:   "v2.0.0",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-v2.0.0.tar.gz",
					},
				).Return(nil)

				projectSourceCodeStorer.On(
					"Store",
					&entity.Project{
						Name:      "project-id",
						Version:   "v2.0.0",
						Format:    "targz",
						Storage:   "local",
						Reference: "project-id-v2.0.0.tar.gz",
					},
					fileReader,
				).Return(nil)
			},
			assertFunc: func(t *testing.T, service *CreateProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t)
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the format is not provided",
			format:               "",
			storage:              "local",
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			projectContentReader: fileReader,
			err:                  fmt.Errorf(ErrProjectFormatNotProvided),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the storage is not provided",
			format:               "plain",
			storage:              "",
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			projectContentReader: fileReader,
			err:                  fmt.Errorf(ErrProjectStorageNotProvided),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the file is not provided",
			format:               "plain",
			storage:              "local",
			projectContentReader: nil,
			projectID:            "project",
			projectVersion:       "v1.0.0",
			err:                  fmt.Errorf(ErrProjectContentReaderNotProvided),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the file name is not provided",
			format:               "plain",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "",
			projectVersion:       "v1.0.0",
			err: domainerror.NewProjectIDNotProvidedError(
				fmt.Errorf(ErrProjectIDNotProvided),
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the storage handler is not initialized",
			format:               "plain",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			err:                  fmt.Errorf(ErrStorageHandlerNotInitialized),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				nil,
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when project repository is not initialized",
			format:               "plain",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			err:                  fmt.Errorf(ErrProjectRepositoryNotInitialized),
			service: NewCreateProjectService(
				nil,
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when format is not supported",
			format:               "non-supported-format",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			err: fmt.Errorf(
				"%s: %s",
				ErrProjectFormatNotSupported,
				"invalid format: non-supported-format",
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when project already exists",
			format:               "plain",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "latest",
			err: domainerror.NewProjectAlreadyExistsError(
				fmt.Errorf(ErrProjectAlreadyExists),
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				// Same version (effective "latest") already exists: no
				// storage factory or storer expectation is set, so any
				// attempt to store would fail the mock.
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(&entity.Project{
					Name:      "project-id",
					Version:   "latest",
					Format:    "plain",
					Storage:   "local",
					Reference: "project-id-latest",
				}, nil)
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when finding the project version fails",
			format:               "targz",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			err:                  fmt.Errorf("%s: %w", ErrFindingProject, fmt.Errorf("repository unavailable")),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				// Creation must abort before SafeStore/store: no storage
				// factory or storer expectation is set.
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"v1.0.0",
				).Return(nil, fmt.Errorf("repository unavailable"))
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when storage in not supported",
			format:               "plain",
			storage:              "non-supported-storage",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "v1.0.0",
			err: fmt.Errorf(
				"%s: %s",
				ErrProjectStorageNotSupported, "invalid storage type: non-supported-storage",
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when the project version contains a path traversal",
			format:               "targz",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "../../../tmp/evil",
			err: fmt.Errorf(
				"%s: %s",
				ErrProjectVersionNotSupported, "invalid project version: ../../../tmp/evil",
			),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			// No repository/storage expectations: validation must reject
			// the version before any mock is touched.
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when storage handler is not found",
			format:               "plain",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "latest",
			err:                  fmt.Errorf(ErrStorageHandlerNotFound),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(nil)
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when storing a project to the repository fails",
			format:               "targz",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "latest",
			err:                  fmt.Errorf("%s: %s", ErrStoringProject, "storing project fails"),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"latest",
					&entity.Project{
						Format:    "targz",
						Name:      "project-id",
						Reference: "project-id-latest.tar.gz",
						Storage:   "local",
						Version:   "latest",
					},
				).Return(fmt.Errorf("storing project fails"))
			},
		},
		{
			desc:                 "Testing an error creating a project on the CreateProjectService service when storing a project to the persistent storage fails",
			format:               "targz",
			storage:              "local",
			projectContentReader: fileReader,
			projectID:            "project-id",
			projectVersion:       "latest",
			err:                  fmt.Errorf("%s: %s", ErrStoringProject, "storing project fails"),
			service: NewCreateProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, service *CreateProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"project-id",
					"latest",
				).Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(projectSourceCodeStorer)
				service.repository.(*repository.MockProjectRepository).On(
					"SafeStore",
					"project-id",
					"latest",
					&entity.Project{
						Format:    "targz",
						Name:      "project-id",
						Reference: "project-id-latest.tar.gz",
						Storage:   "local",
						Version:   "latest",
					},
				).Return(nil)

				projectSourceCodeStorer.On(
					"Store",
					&entity.Project{
						Format:    "targz",
						Name:      "project-id",
						Reference: "project-id-latest.tar.gz",
						Storage:   "local",
						Version:   "latest",
					},
					fileReader,
				).Return(fmt.Errorf("storing project fails"))
				service.repository.(*repository.MockProjectRepository).On(
					"DeleteVersion",
					"project-id",
					"latest",
				).Return(nil)
				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Format:    "targz",
						Name:      "project-id",
						Reference: "project-id-latest.tar.gz",
						Storage:   "local",
						Version:   "latest",
					},
				).Return(nil)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()
			t.Log(test.desc)

			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.service)
			}

			err := test.service.Create(test.format, test.storage, test.projectID, test.projectVersion, test.projectContentReader)
			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "unexpected error received")
				assert.Nil(t, test.err, "no error received when an error was expected")

				if test.assertFunc != nil {
					assert.True(t, test.assertFunc(t, test.service))
				}
			}
		})
	}
}

// TestCreateProjectService_StoreFailureCompensation ensures that when the
// source-store fails after SafeStore claimed the version record, the
// claimed record and any partial source are compensated (best-effort)
// while the original ErrStoringProject error is preserved byte-identical.
func TestCreateProjectService_StoreFailureCompensation(t *testing.T) {
	project := &entity.Project{
		Format:    "targz",
		Name:      "project-id",
		Reference: "project-id-latest.tar.gz",
		Storage:   "local",
		Version:   "latest",
	}

	tests := []struct {
		desc            string
		deleteVersionErr error
		storerDeleteErr  error
	}{
		{
			desc:             "Testing compensation succeeds after a source-store failure",
			deleteVersionErr: nil,
			storerDeleteErr:  nil,
		},
		{
			desc:             "Testing compensation preserves the original error when DeleteVersion fails and Delete is still attempted",
			deleteVersionErr: fmt.Errorf("delete version fails"),
			storerDeleteErr:  nil,
		},
		{
			desc:             "Testing compensation preserves the original error when the source Delete fails",
			deleteVersionErr: nil,
			storerDeleteErr:  fmt.Errorf("delete source fails"),
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			// Arrange
			repo := repository.NewMockProjectRepository()
			storer := repository.NewMockProjectSourceCodeStorer()
			storageFactory := repository.NewMockProjectSourceCodeStorageFactory()
			fileReader := io.NopCloser(strings.NewReader("content for testing"))
			service := NewCreateProjectService(repo, storageFactory, logger.NewFakeLogger())

			repo.On("FindVersion", "project-id", "latest").Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
			storageFactory.On("Get", "local").Return(storer)
			repo.On("SafeStore", "project-id", "latest", project).Return(nil)
			storer.On("Store", project, fileReader).Return(fmt.Errorf("storing project fails"))
			repo.On("DeleteVersion", "project-id", "latest").Return(test.deleteVersionErr)
			storer.On("Delete", project).Return(test.storerDeleteErr)

			// Act
			err := service.Create("targz", "local", "project-id", "latest", fileReader)

			// Assert
			assert.Equal(t, fmt.Errorf("%s: %s", ErrStoringProject, "storing project fails"), err)
			repo.AssertExpectations(t)
			storer.AssertExpectations(t)
			storageFactory.AssertExpectations(t)
		})
	}
}
