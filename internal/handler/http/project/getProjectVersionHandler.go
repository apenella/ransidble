package project

import (
	"errors"
	"fmt"
	"net/http"

	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/mapper"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/labstack/echo/v4"
)

// GetProjectVersionHandler struct to handle requests to get a specific version of a project
type GetProjectVersionHandler struct {
	service service.GetProjectServicer
	logger  repository.Logger
}

// NewGetProjectVersionHandler creates a new GetProjectVersionHandler
func NewGetProjectVersionHandler(s service.GetProjectServicer, logger repository.Logger) *GetProjectVersionHandler {
	return &GetProjectVersionHandler{
		service: s,
		logger:  logger,
	}
}

// Handle method to get a specific version of a project
func (h *GetProjectVersionHandler) Handle(c echo.Context) error {

	var errorMsg string
	var errorResponse *response.ProjectErrorResponse
	var httpStatus int
	var projectNotFoundErr *domainerror.ProjectNotFoundError
	var projectNotProvidedErr *domainerror.ProjectNotProvidedError
	var projectVersionNotProvidedErr *domainerror.ProjectVersionNotProvidedError
	var projectErrorResponseStatus int

	if h.service == nil {
		errorResponse = &response.ProjectErrorResponse{
			Error:  ErrGetProjectServiceNotInitialized,
			Status: http.StatusInternalServerError,
		}

		h.logger.Error(ErrGetProjectServiceNotInitialized, map[string]interface{}{
			"component": "GetProjectVersionHandler.Handle",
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
			"component": "GetProjectVersionHandler.Handle",
			"package":   "github.com/apenella/ransidble/internal/handler/http/project",
		})
		return c.JSON(http.StatusBadRequest, errorResponse)
	}

	version := c.Param("version")
	if version == "" {
		errorMsg = domainerror.ErrProjectVersionNotProvided.Error()
		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: http.StatusBadRequest,
		}
		h.logger.Error(errorMsg, map[string]interface{}{
			"component": "GetProjectVersionHandler.Handle",
			"package":   "github.com/apenella/ransidble/internal/handler/http/project",
		})
		return c.JSON(http.StatusBadRequest, errorResponse)
	}

	h.logger.Debug(
		fmt.Sprintf("getting project %s version %s\n", id, version),
		map[string]interface{}{
			"component":       "GetProjectVersionHandler.Handle",
			"package":         "github.com/apenella/ransidble/internal/handler/http/project",
			"project_id":      id,
			"project_version": version,
		})

	project, err := h.service.GetProjectVersion(id, version)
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

		if errors.As(err, &projectVersionNotProvidedErr) {
			httpStatus = http.StatusBadRequest
			projectErrorResponseStatus = http.StatusBadRequest
		}

		errorMsg = fmt.Sprintf("%s: %s", ErrGettingProjectVersion, err.Error())

		errorResponse = &response.ProjectErrorResponse{
			Error:  errorMsg,
			Status: projectErrorResponseStatus,
		}

		h.logger.Error(errorMsg, map[string]interface{}{
			"component":       "GetProjectVersionHandler.Handle",
			"package":         "github.com/apenella/ransidble/internal/handler/http/project",
			"project_id":      id,
			"project_version": version,
		})
		return c.JSON(httpStatus, errorResponse)
	}

	projectMapper := mapper.NewProjectMapper()
	projectResponse := projectMapper.ToProjectResponse(project)

	return c.JSON(http.StatusOK, projectResponse)
}
