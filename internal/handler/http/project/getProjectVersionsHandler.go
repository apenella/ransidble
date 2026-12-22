package project

import (
	"errors"
	"fmt"
	"net/http"
	"sort"

	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/labstack/echo/v4"
)

// GetProjectVersionsHandler struct to handle requests to get the versions of a project
type GetProjectVersionsHandler struct {
	service service.GetProjectServicer
	logger  repository.Logger
}

// NewGetProjectVersionsHandler creates a new GetProjectVersionsHandler
func NewGetProjectVersionsHandler(s service.GetProjectServicer, logger repository.Logger) *GetProjectVersionsHandler {
	return &GetProjectVersionsHandler{
		service: s,
		logger:  logger,
	}
}

// Handle method to get the versions of a project. Versions are returned
// sorted lexicographically ascending.
func (h *GetProjectVersionsHandler) Handle(c echo.Context) error {

	var errorMsg string
	var errorResponse *response.ProjectErrorResponse
	var httpStatus int
	var projectNotFoundErr *domainerror.ProjectNotFoundError
	var projectNotProvidedErr *domainerror.ProjectNotProvidedError
	var projectErrorResponseStatus int
	var versions []string

	if h.service == nil {
		errorResponse = &response.ProjectErrorResponse{
			Error:  ErrGetProjectServiceNotInitialized,
			Status: http.StatusInternalServerError,
		}

		h.logger.Error(ErrGetProjectServiceNotInitialized, map[string]interface{}{
			"component": "GetProjectVersionsHandler.Handle",
			"package":   "github.com/apenella/ransidble/internal/handler/http/project",
		})
		return c.JSON(http.StatusInternalServerError, errorResponse)
	}

	id := c.Param("id")
	if id == "" {
		errorMsg = domainerror.NewProjectIDNotProvidedError(fmt.Errorf("project id not provided")).Error()
		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: http.StatusBadRequest,
		}
		h.logger.Error(errorMsg, map[string]interface{}{
			"component": "GetProjectVersionsHandler.Handle",
			"package":   "github.com/apenella/ransidble/internal/handler/http/project",
		})
		return c.JSON(http.StatusBadRequest, errorResponse)
	}

	h.logger.Debug(
		fmt.Sprintf("getting project versions %s\n", id),
		map[string]interface{}{
			"component":  "GetProjectVersionsHandler.Handle",
			"package":    "github.com/apenella/ransidble/internal/handler/http/project",
			"project_id": id,
		})

	projects, err := h.service.GetProject(id)
	if err != nil {
		httpStatus = http.StatusInternalServerError
		projectErrorResponseStatus = http.StatusInternalServerError

		if errors.As(err, &projectNotFoundErr) {
			httpStatus = http.StatusNotFound
			projectErrorResponseStatus = http.StatusNotFound
		}

		if errors.As(err, &projectNotProvidedErr) {
			httpStatus = http.StatusBadRequest
			projectErrorResponseStatus = http.StatusBadRequest
		}

		errorMsg = fmt.Sprintf("%s: %s", ErrGettingProjectVersions, err.Error())

		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: projectErrorResponseStatus,
		}

		h.logger.Error(errorMsg, map[string]interface{}{
			"component":  "GetProjectVersionsHandler.Handle",
			"package":    "github.com/apenella/ransidble/internal/handler/http/project",
			"project_id": id,
		})
		return c.JSON(httpStatus, errorResponse)
	}

	versions = make([]string, 0, len(projects))
	for _, project := range projects {
		if project == nil {
			continue
		}
		versions = append(versions, project.Version)
	}
	// GetProject returns versions sorted lexicographically via the
	// repository driver; sorting here guarantees the documented ordering
	// regardless of the service implementation.
	sort.Strings(versions)

	return c.JSON(http.StatusOK, versions)
}
