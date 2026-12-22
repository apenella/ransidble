package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/test/openapi"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestHandle_GetProjectVersionHandler(t *testing.T) {

	openAPIValidator, err := openapi.PrepareOpenAPIValidator("../../../../api/openapi.yaml")
	if err != nil {
		t.Errorf("Error initializing OpenAPI validator: %s", err)
		t.FailNow()
		return
	}

	tests := []struct {
		desc               string
		handler            *GetProjectVersionHandler
		arrangeContextFunc func(r *http.Request, w http.ResponseWriter) echo.Context
		arrangeTestFunc    func(h *GetProjectVersionHandler)
		assertTestFunc     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when service not initialized and is returning an StatusInternalServerError",
			handler: NewGetProjectVersionHandler(
				nil,
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				return echo.New().NewContext(r, w)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  ErrGetProjectServiceNotInitialized,
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when project id not provided and is returning an StatusBadRequest",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				return echo.New().NewContext(r, w)
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  error.NewProjectIDNotProvidedError(fmt.Errorf("project id not provided")).Error(),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when project version not provided and is returning an StatusBadRequest",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  error.ErrProjectVersionNotProvided.Error(),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when project version not found and is returning an StatusNotFound",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {
				h.service.(*service.MockGetProjectService).On("GetProjectVersion", "1", "v1.0.0").Return(
					&entity.Project{},
					error.NewProjectNotFoundError(errors.New("testing project version not found error")),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Errorf("%s: %s", ErrGettingProjectVersion, "testing project version not found error").Error(),
					Status: http.StatusNotFound,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusNotFound, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when receiving a project not provided error and is returning an StatusBadRequest",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {
				h.service.(*service.MockGetProjectService).On("GetProjectVersion", "1", "v1.0.0").Return(
					&entity.Project{},
					error.NewProjectNotProvidedError(errors.New("testing project not provided error")),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Errorf("%s: %s", ErrGettingProjectVersion, "testing project not provided error").Error(),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when receiving a project version not provided error and is returning an StatusBadRequest",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {
				h.service.(*service.MockGetProjectService).On("GetProjectVersion", "1", "v1.0.0").Return(
					&entity.Project{},
					error.NewProjectVersionNotProvidedError(error.ErrProjectVersionNotProvided),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Errorf("%s: %s", ErrGettingProjectVersion, "project version not provided").Error(),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle responding with an error when gets a project version unknown error and is returning an StatusInternalServerError",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {
				h.service.(*service.MockGetProjectService).On("GetProjectVersion", "1", "v1.0.0").Return(
					&entity.Project{},
					errors.New("testing project version unknown error"),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Errorf("%s: %s", ErrGettingProjectVersion, "testing project version unknown error").Error(),
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing GetProjectVersionHandler.Handle request success and is returning an StatusOK",
			handler: NewGetProjectVersionHandler(
				service.NewMockGetProjectService(),
				logger.NewFakeLogger(),
			),
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *GetProjectVersionHandler) {
				h.service.(*service.MockGetProjectService).On("GetProjectVersion", "1", "v1.0.0").Return(
					&entity.Project{
						Format:    "targz",
						Name:      "1",
						Reference: "1-v1.0.0.tar.gz",
						Storage:   "local",
						Version:   "v1.0.0",
					},
					nil,
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectResponse
				expectedBody := &response.ProjectResponse{
					Format:    "targz",
					Name:      "1",
					Reference: "1-v1.0.0.tar.gz",
					Storage:   "local",
					Version:   "v1.0.0",
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusOK, rec.Code)
			},
		},
	}

	for _, test := range tests {
		var req *http.Request
		rec := httptest.NewRecorder()

		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			// Arrange
			req = httptest.NewRequest(http.MethodGet, "/projects/1/versions/v1.0.0", nil)
			context := test.arrangeContextFunc(req, rec)

			if test.arrangeTestFunc != nil {
				test.arrangeTestFunc(test.handler)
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
