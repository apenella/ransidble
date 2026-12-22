package project

import (
	"errors"
	"fmt"
	"net/http"

	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/labstack/echo/v4"
)

// DeleteProjectVersionHandler is the HTTP handler for deleting a specific version of a project.
type DeleteProjectVersionHandler struct {
	service service.DeleteProjectServicer
	logger  repository.Logger
}

// NewDeleteProjectVersionHandler creates a new instance of DeleteProjectVersionHandler.
func NewDeleteProjectVersionHandler(service service.DeleteProjectServicer, logger repository.Logger) *DeleteProjectVersionHandler {
	return &DeleteProjectVersionHandler{
		service: service,
		logger:  logger,
	}
}

// Handle handles the HTTP request for deleting a specific version of a project.
func (h *DeleteProjectVersionHandler) Handle(c echo.Context) error {
	var err error
	var errorMsg string
	var errorResponse *response.ProjectErrorResponse
	var projectErrorResponseStatus int
	var projectID string
	var projectNotFoundErr *domainerror.ProjectNotFoundError
	var projectVersionNotProvidedErr *domainerror.ProjectVersionNotProvidedError
	var version string

	if h.service == nil {
		errorResponse = &response.ProjectErrorResponse{
			Error:  ErrDeleteProjectServiceNotInitialized,
			Status: http.StatusInternalServerError,
		}
		h.logger.Error(
			ErrDeleteProjectServiceNotInitialized,
			map[string]interface{}{
				"component": "DeleteProjectVersionHandler.Handle",
				"package":   "github.com/apenella/ransidble/internal/handler/http/project",
			})
		return c.JSON(http.StatusInternalServerError, errorResponse)
	}

	projectID = c.Param("id")

	if len(projectID) == 0 {
		errorMsg = domainerror.NewProjectIDNotProvidedError(fmt.Errorf("project id not provided")).Error()
		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: http.StatusBadRequest,
		}
		h.logger.Error(
			errorMsg,
			map[string]interface{}{
				"component": "DeleteProjectVersionHandler.Handle",
				"package":   "github.com/apenella/ransidble/internal/handler/http/project",
			})
		return c.JSON(http.StatusBadRequest, errorResponse)
	}

	version = c.Param("version")

	if len(version) == 0 {
		errorMsg = domainerror.ErrProjectVersionNotProvided.Error()
		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: http.StatusBadRequest,
		}
		h.logger.Error(
			errorMsg,
			map[string]interface{}{
				"component":  "DeleteProjectVersionHandler.Handle",
				"package":    "github.com/apenella/ransidble/internal/handler/http/project",
				"project_id": projectID,
			})
		return c.JSON(http.StatusBadRequest, errorResponse)
	}

	err = h.service.DeleteVersion(projectID, version)
	if err != nil {
		projectErrorResponseStatus = http.StatusInternalServerError
		if errors.As(err, &projectNotFoundErr) {
			projectErrorResponseStatus = http.StatusNotFound
		}
		if errors.As(err, &projectVersionNotProvidedErr) {
			projectErrorResponseStatus = http.StatusBadRequest
		}
		errorMsg = fmt.Sprintf("%s: %s", ErrDeletingProjectVersion, err.Error())
		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: projectErrorResponseStatus,
		}
		h.logger.Error(
			errorMsg,
			map[string]interface{}{
				"component":       "DeleteProjectVersionHandler.Handle",
				"package":         "github.com/apenella/ransidble/internal/handler/http/project",
				"project_id":      projectID,
				"project_version": version,
			})
		return c.JSON(projectErrorResponseStatus, errorResponse)
	}

	return c.NoContent(http.StatusNoContent)
}
