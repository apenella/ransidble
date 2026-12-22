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
	"github.com/stretchr/testify/mock"
)

func TestDeleteProjectService_Delete(t *testing.T) {

	tests := []struct {
		desc        string
		service     *DeleteProjectService
		projectID   string
		arrangeFunc func(*testing.T, *DeleteProjectService)
		assertFunc  func(*testing.T, *DeleteProjectService) bool
		err         error
	}{
		{
			desc:      "Testing an error deleting a project on the DeleteProjectService service when the project repository is not initialized",
			service:   NewDeleteProjectService(nil, nil, logger.NewFakeLogger()),
			projectID: "test-id",
			err:       fmt.Errorf(ErrProjectRepositoryNotInitialized),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when the project storage is not provided",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				nil,
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			err:       fmt.Errorf(ErrProjectStorageNotProvided),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when the project id is not provided",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "",
			err: domainerror.NewProjectNotProvidedError(
				fmt.Errorf(ErrProjectIDNotProvided),
			),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when the project is not found",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					nil,
					fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound),
				)
			},
			err: domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound)),
			),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when finding the project versions fails",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					nil,
					errors.New("repository unavailable"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrFindingProject, errors.New("repository unavailable")),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when the project storage storer is not found",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					[]*entity.Project{
						{
							Name:    "test-id",
							Storage: "local",
							Version: "v1.0.0",
						},
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					nil,
				)
			},
			err: fmt.Errorf(ErrStorageHandlerNotFound),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when there is an error deleting the project from the repository",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					[]*entity.Project{
						{
							Name:    "test-id",
							Storage: "local",
							Version: "v1.0.0",
						},
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					repository.NewMockProjectSourceCodeStorer(),
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"Delete",
					"test-id",
				).Return(
					fmt.Errorf("error deleting project"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrDeletingProject, fmt.Errorf("error deleting project")),
		},
		{
			desc: "Testing an error deleting a project on the DeleteProjectService service when there is an error deleting the project source code from the storage",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					[]*entity.Project{
						{
							Name:    "test-id",
							Storage: "local",
							Version: "v1.0.0",
						},
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					projectSourceCodeStorer,
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"Delete",
					"test-id",
				).Return(
					nil,
				)

				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Name:    "test-id",
						Storage: "local",
						Version: "v1.0.0",
					},
				).Return(
					fmt.Errorf("error deleting project source code"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrDeletingProject, fmt.Errorf("error deleting project source code")),
		},
		{
			desc: "Testing successfully deleting a project on the DeleteProjectService service",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindV2",
					"test-id",
				).Return(
					[]*entity.Project{
						{
							Name:      "test-id",
							Storage:   "local",
							Version:   "latest",
							Format:    "targz",
							Reference: "test-id-latest.tar.gz",
						},
						{
							Name:      "test-id",
							Storage:   "local",
							Version:   "v1.0.0",
							Format:    "targz",
							Reference: "test-id-v1.0.0.tar.gz",
						},
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					projectSourceCodeStorer,
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"Delete",
					"test-id",
				).Return(
					nil,
				)

				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Name:      "test-id",
						Storage:   "local",
						Version:   "latest",
						Format:    "targz",
						Reference: "test-id-latest.tar.gz",
					},
				).Return(
					nil,
				)

				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Name:      "test-id",
						Storage:   "local",
						Version:   "v1.0.0",
						Format:    "targz",
						Reference: "test-id-v1.0.0.tar.gz",
					},
				).Return(
					nil,
				)
			},
			assertFunc: func(t *testing.T, service *DeleteProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t) &&
					service.storage.(*repository.MockProjectSourceCodeStorageFactory).AssertExpectations(t)
			},
			err: nil,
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
			err := test.service.Delete(test.projectID)

			// Assert
			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "expected no error, got %v", err)
				assert.Nil(t, test.err, "no error received, but expected %v", test.err)

				if test.assertFunc != nil {
					assert.True(t, test.assertFunc(t, test.service), "assertion function returned false")
				}
			}
		})
	}
}

// TestDeleteProjectService_DeleteDeletesEveryVersionStorageFile asserts
// that deleting a project deletes the storage file of every version.
func TestDeleteProjectService_DeleteDeletesEveryVersionStorageFile(t *testing.T) {
	// Arrange
	repo := repository.NewMockProjectRepository()
	storageFactory := repository.NewMockProjectSourceCodeStorageFactory()
	storer := repository.NewMockProjectSourceCodeStorer()
	service := NewDeleteProjectService(repo, storageFactory, logger.NewFakeLogger())

	latestProject := &entity.Project{
		Name:      "test-id",
		Storage:   "local",
		Version:   "latest",
		Format:    "targz",
		Reference: "test-id-latest.tar.gz",
	}
	v1Project := &entity.Project{
		Name:      "test-id",
		Storage:   "local",
		Version:   "v1.0.0",
		Format:    "targz",
		Reference: "test-id-v1.0.0.tar.gz",
	}

	repo.On("FindV2", "test-id").Return([]*entity.Project{latestProject, v1Project}, nil)
	storageFactory.On("Get", "local").Return(storer)
	repo.On("Delete", "test-id").Return(nil)
	storer.On("Delete", latestProject).Return(nil)
	storer.On("Delete", v1Project).Return(nil)

	// Act
	err := service.Delete("test-id")

	// Assert
	assert.NoError(t, err)
	repo.AssertExpectations(t)
	storageFactory.AssertExpectations(t)
	storer.AssertExpectations(t)
	storer.AssertNumberOfCalls(t, "Delete", 2)
	storer.AssertCalled(t, "Delete", latestProject)
	storer.AssertCalled(t, "Delete", v1Project)
}

// TestDeleteProjectService_DeleteAttemptsAllVersionsOnStorageError asserts
// that every version's storage deletion is attempted even when an earlier
// one fails, and that the first error is returned.
func TestDeleteProjectService_DeleteAttemptsAllVersionsOnStorageError(t *testing.T) {
	// Arrange
	repo := repository.NewMockProjectRepository()
	storageFactory := repository.NewMockProjectSourceCodeStorageFactory()
	storer := repository.NewMockProjectSourceCodeStorer()
	service := NewDeleteProjectService(repo, storageFactory, logger.NewFakeLogger())

	latestProject := &entity.Project{
		Name:      "test-id",
		Storage:   "local",
		Version:   "latest",
		Format:    "targz",
		Reference: "test-id-latest.tar.gz",
	}
	v1Project := &entity.Project{
		Name:      "test-id",
		Storage:   "local",
		Version:   "v1.0.0",
		Format:    "targz",
		Reference: "test-id-v1.0.0.tar.gz",
	}

	repo.On("FindV2", "test-id").Return([]*entity.Project{latestProject, v1Project}, nil)
	storageFactory.On("Get", "local").Return(storer)
	repo.On("Delete", "test-id").Return(nil)
	storer.On("Delete", latestProject).Return(fmt.Errorf("error deleting latest source code"))
	storer.On("Delete", v1Project).Return(nil)

	// Act
	err := service.Delete("test-id")

	// Assert
	assert.Equal(t, fmt.Errorf("%s: %w", ErrDeletingProject, fmt.Errorf("error deleting latest source code")), err)
	storer.AssertExpectations(t)
	storer.AssertNumberOfCalls(t, "Delete", 2)
	storer.AssertCalled(t, "Delete", v1Project)
}

func TestDeleteProjectService_DeleteVersion(t *testing.T) {

	tests := []struct {
		desc        string
		service     *DeleteProjectService
		projectID   string
		version     string
		arrangeFunc func(*testing.T, *DeleteProjectService)
		assertFunc  func(*testing.T, *DeleteProjectService) bool
		err         error
	}{
		{
			desc:      "Testing an error deleting a project version on the DeleteProjectService service when the project repository is not initialized",
			service:   NewDeleteProjectService(nil, nil, logger.NewFakeLogger()),
			projectID: "test-id",
			version:   "v1.0.0",
			err:       fmt.Errorf(ErrProjectRepositoryNotInitialized),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when the project storage is not provided",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				nil,
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			err:       fmt.Errorf(ErrProjectStorageNotProvided),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when the project id is not provided",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "",
			version:   "v1.0.0",
			err: domainerror.NewProjectNotProvidedError(
				fmt.Errorf(ErrProjectIDNotProvided),
			),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when the project version is not provided",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "",
			err: domainerror.NewProjectVersionNotProvidedError(
				domainerror.ErrProjectVersionNotProvided,
			),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when the project version is not found",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					nil,
					fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound),
				)
			},
			err: domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound)),
			),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when finding the project version fails",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					nil,
					errors.New("repository unavailable"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrFindingProject, errors.New("repository unavailable")),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when the project storage storer is not found",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					&entity.Project{
						Name:    "test-id",
						Storage: "local",
						Version: "v1.0.0",
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					nil,
				)
			},
			err: fmt.Errorf(ErrStorageHandlerNotFound),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when there is an error deleting the project version from the repository",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					&entity.Project{
						Name:    "test-id",
						Storage: "local",
						Version: "v1.0.0",
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					repository.NewMockProjectSourceCodeStorer(),
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					fmt.Errorf("error deleting project version"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrDeletingProject, fmt.Errorf("error deleting project version")),
		},
		{
			desc: "Testing an error deleting a project version on the DeleteProjectService service when there is an error deleting the project version source code from the storage",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					&entity.Project{
						Name:    "test-id",
						Storage: "local",
						Version: "v1.0.0",
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					projectSourceCodeStorer,
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					nil,
				)

				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Name:    "test-id",
						Storage: "local",
						Version: "v1.0.0",
					},
				).Return(
					fmt.Errorf("error deleting project version source code"),
				)
			},
			err: fmt.Errorf("%s: %w", ErrDeletingProject, fmt.Errorf("error deleting project version source code")),
		},
		{
			desc: "Testing successfully deleting a project version on the DeleteProjectService service",
			service: NewDeleteProjectService(
				repository.NewMockProjectRepository(),
				repository.NewMockProjectSourceCodeStorageFactory(),
				logger.NewFakeLogger(),
			),
			projectID: "test-id",
			version:   "v1.0.0",
			arrangeFunc: func(t *testing.T, service *DeleteProjectService) {
				projectSourceCodeStorer := repository.NewMockProjectSourceCodeStorer()

				service.repository.(*repository.MockProjectRepository).On(
					"FindVersion",
					"test-id",
					"v1.0.0",
				).Return(
					&entity.Project{
						Name:      "test-id",
						Storage:   "local",
						Version:   "v1.0.0",
						Format:    "targz",
						Reference: "test-id-v1.0.0.tar.gz",
					},
					nil,
				)

				service.storage.(*repository.MockProjectSourceCodeStorageFactory).On(
					"Get",
					"local",
				).Return(
					projectSourceCodeStorer,
					nil,
				)

				service.repository.(*repository.MockProjectRepository).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					nil,
				)

				projectSourceCodeStorer.On(
					"Delete",
					&entity.Project{
						Name:      "test-id",
						Storage:   "local",
						Version:   "v1.0.0",
						Format:    "targz",
						Reference: "test-id-v1.0.0.tar.gz",
					},
				).Return(
					nil,
				)
			},
			assertFunc: func(t *testing.T, service *DeleteProjectService) bool {
				return service.repository.(*repository.MockProjectRepository).AssertExpectations(t) &&
					service.storage.(*repository.MockProjectSourceCodeStorageFactory).AssertExpectations(t)
			},
			err: nil,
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
			err := test.service.DeleteVersion(test.projectID, test.version)

			// Assert
			if err != nil && test.err != nil {
				assert.Equal(t, test.err, err)
			} else {
				assert.Nil(t, err, "expected no error, got %v", err)
				assert.Nil(t, test.err, "no error received, but expected %v", test.err)

				if test.assertFunc != nil {
					assert.True(t, test.assertFunc(t, test.service), "assertion function returned false")
				}
			}
		})
	}
}

// TestDeleteProjectService_DeleteVersionDeletesStorageFile asserts that
// deleting a version also deletes its storage file.
func TestDeleteProjectService_DeleteVersionDeletesStorageFile(t *testing.T) {
	// Arrange
	repo := repository.NewMockProjectRepository()
	storageFactory := repository.NewMockProjectSourceCodeStorageFactory()
	storer := repository.NewMockProjectSourceCodeStorer()
	service := NewDeleteProjectService(repo, storageFactory, logger.NewFakeLogger())

	project := &entity.Project{
		Name:      "test-id",
		Storage:   "local",
		Version:   "v1.0.0",
		Format:    "targz",
		Reference: "test-id-v1.0.0.tar.gz",
	}

	repo.On("FindVersion", "test-id", "v1.0.0").Return(project, nil)
	storageFactory.On("Get", "local").Return(storer)
	repo.On("DeleteVersion", "test-id", "v1.0.0").Return(nil)
	storer.On("Delete", project).Return(nil)

	// Act
	err := service.DeleteVersion("test-id", "v1.0.0")

	// Assert
	assert.NoError(t, err)
	repo.AssertExpectations(t)
	storageFactory.AssertExpectations(t)
	storer.AssertExpectations(t)
	storer.AssertCalled(t, "Delete", mock.Anything)
}
