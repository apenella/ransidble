package project

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/test/openapi"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestHandle_DeleteProjectVersionHandler(t *testing.T) {
	openAPIValidator, err := openapi.PrepareOpenAPIValidator("../../../../api/openapi.yaml")
	if err != nil {
		t.Errorf("Error initializing OpenAPI validator: %s", err)
		t.FailNow()
		return
	}

	tests := []struct {
		desc               string
		handler            *DeleteProjectVersionHandler
		path               string
		arrangeContextFunc func(r *http.Request, w http.ResponseWriter) echo.Context
		arrangeTestFunc    func(t *testing.T, h *DeleteProjectVersionHandler)
		assertTestFunc     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when service not initialized and is returning an StatusInternalServerError",
			handler: NewDeleteProjectVersionHandler(
				nil,
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				return echo.New().NewContext(r, w)
			},
			path: "/projects/test-id/versions/v1.0.0",
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  ErrDeleteProjectServiceNotInitialized,
					Status: http.StatusInternalServerError,
				}

				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when project id not provided and is returning an StatusBadRequest",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				return echo.New().NewContext(r, w)
			},
			path:            "/projects/test-id/versions/v1.0.0",
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  domainerror.NewProjectIDNotProvidedError(fmt.Errorf("project id not provided")).Error(),
					Status: http.StatusBadRequest,
				}

				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when project version not provided and is returning an StatusBadRequest",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("test-id", "")
				return c
			},
			path:            "/projects/test-id/versions/v1.0.0",
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  domainerror.ErrProjectVersionNotProvided.Error(),
					Status: http.StatusBadRequest,
				}

				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when project version not found and is returning an StatusInternalServerError",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			path: "/projects/test-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("test-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {
				h.service.(*service.MockDeleteProjectService).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					fmt.Errorf("project version not found"),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrDeletingProjectVersion, "project version not found"),
					Status: http.StatusInternalServerError,
				}

				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when project version is not found and is returning an StatusNotFound",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			path: "/projects/test-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("test-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {
				h.service.(*service.MockDeleteProjectService).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					fmt.Errorf("wrapped: %w", domainerror.NewProjectNotFoundError(fmt.Errorf("project version not found"))),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with an error when project version is not provided and is returning an StatusBadRequest",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			path: "/projects/test-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("test-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {
				h.service.(*service.MockDeleteProjectService).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					fmt.Errorf("wrapped: %w", domainerror.NewProjectVersionNotProvidedError(domainerror.ErrProjectVersionNotProvided)),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing DeleteProjectVersionHandler.Handle responding with no content when project version is deleted successfully and is returning an StatusNoContent",
			handler: NewDeleteProjectVersionHandler(
				service.NewMockDeleteProjectService(),
				logger.NewFakeLogger(),
			),
			path: "/projects/test-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("test-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(t *testing.T, h *DeleteProjectVersionHandler) {
				h.service.(*service.MockDeleteProjectService).On(
					"DeleteVersion",
					"test-id",
					"v1.0.0",
				).Return(
					nil,
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNoContent, rec.Code)
			},
		},
	}

	for _, test := range tests {
		rec := httptest.NewRecorder()
		// This is a default request. Depending on the test case the request will be overrided with more specific values
		req := httptest.NewRequest(http.MethodDelete, test.path, nil)
		context := test.arrangeContextFunc(req, rec)

		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			// Arrange
			if test.arrangeTestFunc != nil {
				test.arrangeTestFunc(t, test.handler)
			}

			// Act
			err := test.handler.Handle(context)
			assert.NoError(t, err)

			// Assert
			test.assertTestFunc(t, rec)
		})

		t.Run(fmt.Sprintf("OpenAPI %s", test.desc), func(t *testing.T) {
			err := openAPIValidator.ValidateResponse(rec.Body.Bytes(), req, rec.Code, rec.Header())
			assert.NoError(t, err)
		})
	}

}
