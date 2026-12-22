package project

import (
	"errors"
	"fmt"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/domain/ports/service"
)

// DeleteProjectService is a service that handles the deletion of projects
type DeleteProjectService struct {
	repository repository.ProjectRepository
	storage    repository.SourceCodeStorageFactory
	logger     repository.Logger
}

// Ensure DeleteProjectService implements the DeleteProjectServicer interface
var _ service.DeleteProjectServicer = (*DeleteProjectService)(nil)

// NewDeleteProjectService creates a new instance of DeleteProjectService
func NewDeleteProjectService(repository repository.ProjectRepository, storage repository.SourceCodeStorageFactory, logger repository.Logger) *DeleteProjectService {
	return &DeleteProjectService{
		repository: repository,
		storage:    storage,
		logger:     logger,
	}
}

// Delete deletes a project by its id, including every version of the
// project, from both the repository and the storage
func (s *DeleteProjectService) Delete(projectID string) error {

	var projects []*entity.Project
	var err error
	var firstErr error

	if s.repository == nil {
		s.logger.Error(ErrProjectRepositoryNotInitialized, map[string]interface{}{
			"component":  "DeleteProjectService.DeleteProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": projectID,
		})
		return fmt.Errorf(ErrProjectRepositoryNotInitialized)
	}

	if s.storage == nil {
		s.logger.Error(ErrProjectStorageNotProvided, map[string]interface{}{
			"component":  "DeleteProjectService.DeleteProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": projectID,
		})
		return fmt.Errorf(ErrProjectStorageNotProvided)
	}

	if projectID == "" {
		s.logger.Error(ErrProjectIDNotProvided, map[string]interface{}{
			"component": "DeleteProjectService.DeleteProject",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return domainerror.NewProjectNotProvidedError(
			fmt.Errorf(ErrProjectIDNotProvided),
		)
	}

	projects, err = s.repository.FindV2(projectID)
	if err != nil {
		s.logger.Error("%s: %s", ErrFindingProject, err.Error(), map[string]interface{}{
			"component":  "DeleteProjectService.DeleteProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": projectID,
		})
		if errors.Is(err, domainerror.ErrProjectNotFound) {
			return domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, err),
			)
		}
		return fmt.Errorf("%s: %w", ErrFindingProject, err)
	}

	if len(projects) == 0 {
		s.logger.Error("%s: %s", ErrFindingProject, domainerror.ErrProjectNotFound.Error(), map[string]interface{}{
			"component":  "DeleteProjectService.DeleteProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": projectID,
		})
		return domainerror.NewProjectNotFoundError(
			fmt.Errorf("%s: %w", ErrFindingProject, domainerror.ErrProjectNotFound),
		)
	}

	// Verify a storage handler is available for every version before
	// deleting the repository record-set.
	for _, project := range projects {
		if project == nil {
			continue
		}
		if s.storage.Get(project.Storage) == nil {
			s.logger.Error(ErrStorageHandlerNotFound, map[string]interface{}{
				"component":       "DeleteProjectService.DeleteProject",
				"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
				"project_id":      projectID,
				"project_version": project.Version,
				"storage":         project.Storage,
			})
			return fmt.Errorf(ErrStorageHandlerNotFound)
		}
	}

	err = s.repository.Delete(projectID)
	if err != nil {
		s.logger.Error("%s: %s", ErrDeletingProject, err.Error(), map[string]interface{}{
			"component":  "DeleteProjectService.DeleteProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": projectID,
		})
		return fmt.Errorf("%s: %w", ErrDeletingProject, err)
	}

	// Delete every version's storage file. All deletions are attempted
	// even if one fails; the first error encountered is returned.
	for _, project := range projects {
		var storer repository.SourceCodeStorer

		if project == nil {
			continue
		}

		storer = s.storage.Get(project.Storage)
		err = storer.Delete(project)
		if err != nil {
			s.logger.Error("%s: %s", ErrDeletingProject, err.Error(), map[string]interface{}{
				"component":       "DeleteProjectService.DeleteProject",
				"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
				"project_id":      projectID,
				"project_version": project.Version,
				"storage":         project.Storage,
			})
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	if firstErr != nil {
		return fmt.Errorf("%s: %w", ErrDeletingProject, firstErr)
	}

	return nil
}

// DeleteVersion deletes a specific version of a project by its id and
// version, from both the repository and the storage
func (s *DeleteProjectService) DeleteVersion(projectID string, version string) error {

	var project *entity.Project
	var err error
	var storer repository.SourceCodeStorer

	if s.repository == nil {
		s.logger.Error(ErrProjectRepositoryNotInitialized, map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
		})
		return fmt.Errorf(ErrProjectRepositoryNotInitialized)
	}

	if s.storage == nil {
		s.logger.Error(ErrProjectStorageNotProvided, map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
		})
		return fmt.Errorf(ErrProjectStorageNotProvided)
	}

	if projectID == "" {
		s.logger.Error(ErrProjectIDNotProvided, map[string]interface{}{
			"component": "DeleteProjectService.DeleteVersion",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return domainerror.NewProjectNotProvidedError(
			fmt.Errorf(ErrProjectIDNotProvided),
		)
	}

	if version == "" {
		s.logger.Error(domainerror.ErrProjectVersionNotProvided.Error(), map[string]interface{}{
			"component": "DeleteProjectService.DeleteVersion",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return domainerror.NewProjectVersionNotProvidedError(
			domainerror.ErrProjectVersionNotProvided,
		)
	}

	project, err = s.repository.FindVersion(projectID, version)
	if err != nil {
		s.logger.Error("%s: %s", ErrFindingProject, err.Error(), map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
		})
		if errors.Is(err, domainerror.ErrProjectNotFound) {
			return domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, err),
			)
		}
		return fmt.Errorf("%s: %w", ErrFindingProject, err)
	}

	storer = s.storage.Get(project.Storage)
	if storer == nil {
		s.logger.Error(ErrStorageHandlerNotFound, map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
			"storage":         project.Storage,
		})
		return fmt.Errorf(ErrStorageHandlerNotFound)
	}

	err = s.repository.DeleteVersion(projectID, version)
	if err != nil {
		s.logger.Error("%s: %s", ErrDeletingProject, err.Error(), map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
		})
		if errors.Is(err, domainerror.ErrProjectNotFound) {
			return domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrDeletingProject, err),
			)
		}
		return fmt.Errorf("%s: %w", ErrDeletingProject, err)
	}

	err = storer.Delete(project)
	if err != nil {
		s.logger.Error("%s: %s", ErrDeletingProject, err.Error(), map[string]interface{}{
			"component":       "DeleteProjectService.DeleteVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      projectID,
			"project_version": version,
			"storage":         project.Storage,
		})
		return fmt.Errorf("%s: %w", ErrDeletingProject, err)
	}

	return nil
}
