package project

import (
	"errors"
	"fmt"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/domain/ports/service"
)

// GetProjectService is a service to get a project
type GetProjectService struct {
	repository repository.ProjectRepository
	logger     repository.Logger
}

// Ensure GetProjectService implements the GetProjectServicer interface
var _ service.GetProjectServicer = (*GetProjectService)(nil)

// NewGetProjectService creates a new GetProjectService
func NewGetProjectService(repository repository.ProjectRepository, logger repository.Logger) *GetProjectService {
	return &GetProjectService{
		repository: repository,
		logger:     logger,
	}
}

// GetProject returns all versions of a project by its id. A project is
// represented by its per-version snapshots (entity.Project: Name is the
// project id and Format/Reference/Version are per-version), so this is a
// passthrough of the repository's FindV2, which returns every version
// sorted lexicographically ascending.
func (p *GetProjectService) GetProject(id string) ([]*entity.Project, error) {

	var projects []*entity.Project
	var err error

	if p.repository == nil {
		p.logger.Error(ErrProjectRepositoryNotInitialized, map[string]interface{}{
			"component":  "GetProjectService.GetProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": id,
		})
		return nil, fmt.Errorf(ErrProjectRepositoryNotInitialized)
	}

	if id == "" {
		p.logger.Error(ErrProjectIDNotProvided, map[string]interface{}{
			"component": "GetProjectService.GetProject",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return nil, domainerror.NewProjectNotProvidedError(
			fmt.Errorf(ErrProjectIDNotProvided),
		)
	}

	projects, err = p.repository.FindV2(id)
	if err != nil {
		p.logger.Error("%s: %s", ErrFindingProject, err.Error(), map[string]interface{}{
			"component":  "GetProjectService.GetProject",
			"package":    "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id": id,
		})
		if errors.Is(err, domainerror.ErrProjectNotFound) {
			return nil, domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, err),
			)
		}
		return nil, fmt.Errorf("%s: %w", ErrFindingProject, err)
	}

	return projects, nil
}

// GetProjectVersion returns a specific version of a project by its id and version
func (p *GetProjectService) GetProjectVersion(id, version string) (*entity.Project, error) {

	var project *entity.Project
	var err error

	if p.repository == nil {
		p.logger.Error(ErrProjectRepositoryNotInitialized, map[string]interface{}{
			"component":       "GetProjectService.GetProjectVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      id,
			"project_version": version,
		})
		return nil, fmt.Errorf(ErrProjectRepositoryNotInitialized)
	}

	if id == "" {
		p.logger.Error(ErrProjectIDNotProvided, map[string]interface{}{
			"component": "GetProjectService.GetProjectVersion",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return nil, domainerror.NewProjectNotProvidedError(
			fmt.Errorf(ErrProjectIDNotProvided),
		)
	}

	if version == "" {
		p.logger.Error(domainerror.ErrProjectVersionNotProvided.Error(), map[string]interface{}{
			"component": "GetProjectService.GetProjectVersion",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return nil, domainerror.NewProjectVersionNotProvidedError(
			domainerror.ErrProjectVersionNotProvided,
		)
	}

	project, err = p.repository.FindVersion(id, version)
	if err != nil {
		p.logger.Error("%s: %s", ErrFindingProject, err.Error(), map[string]interface{}{
			"component":       "GetProjectService.GetProjectVersion",
			"package":         "github.com/apenella/ransidble/internal/domain/core/service/project",
			"project_id":      id,
			"project_version": version,
		})
		if errors.Is(err, domainerror.ErrProjectNotFound) {
			return nil, domainerror.NewProjectNotFoundError(
				fmt.Errorf("%s: %w", ErrFindingProject, err),
			)
		}
		return nil, fmt.Errorf("%s: %w", ErrFindingProject, err)
	}

	return project, nil
}

// GetProjectsList returns every version of every project, flattened
// (a passthrough of the repository's FindAll, which returns them sorted
// by name and version). There is no grouping by project: a project is
// represented by its per-version snapshots.
func (p *GetProjectService) GetProjectsList() ([]*entity.Project, error) {

	var projects []*entity.Project
	var err error

	if p.repository == nil {
		p.logger.Error(ErrProjectRepositoryNotInitialized, map[string]interface{}{
			"component": "GetProjectService.GetProjectsList",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return nil, fmt.Errorf(ErrProjectRepositoryNotInitialized)
	}

	projects, err = p.repository.FindAll()
	if err != nil {
		p.logger.Error("%s: %s", ErrFindingProject, err.Error(), map[string]interface{}{
			"component": "GetProjectService.GetProjectsList",
			"package":   "github.com/apenella/ransidble/internal/domain/core/service/project",
		})
		return nil, domainerror.NewProjectNotFoundError(
			fmt.Errorf("%s: %s", ErrFindingProject, err.Error()),
		)
	}

	return projects, nil
}
