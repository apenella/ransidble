package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/request"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/test/openapi"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandle_CreateProjectHandler(t *testing.T) {

	openAPIValidator, err := openapi.PrepareOpenAPIValidator("../../../../api/openapi.yaml")
	if err != nil {
		t.Errorf("Error initializing OpenAPI validator: %s", err)
		t.FailNow()
		return
	}

	tests := []struct {
		desc               string
		handler            *CreateProjectHandler
		method             string
		path               string
		arrangeContextFunc func(r *http.Request, w http.ResponseWriter) echo.Context
		arrangeTestFunc    func(h *CreateProjectHandler)
		assertTestFunc     func(t *testing.T, rec *httptest.ResponseRecorder)
		assertServiceFunc  func(t *testing.T, h *CreateProjectHandler)
	}{
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when service is not initialized and is returning a StatusInternalServerError",
			handler: NewCreateProjectHandler(
				nil,
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  ErrCreateProjectServiceNotInitialized,
					Status: http.StatusInternalServerError,
				}

				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when project metadata is not provided and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error in this test case if forced by sending an empty body
				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", nil)

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {

				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  ErrProjectMetadataFieldNotProvided,
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when unmarshaling project metadata form fails and is returning a StatusInternalServerError",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error in this test case if forced by sending a wrong JSON
				var bodyBuffer bytes.Buffer

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, "{")

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {

				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrReadingFormProjectMetadataField, "unexpected end of JSON input"),
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when project metadata is set with an invalid format and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The erorr in test case is forced by setting an invalid format in the request

				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  "invalid-format",
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestMetadata, "Key: 'ProjectParameters.Format' Error:Field validation for 'Format' failed on the 'oneof' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when project metadata is set with an invalid storage and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The erorr in test case is forced by setting an invalid storage in the request

				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: "invalid-storage",
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestMetadata, "Key: 'ProjectParameters.Storage' Error:Field validation for 'Storage' failed on the 'oneof' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when project metadata is set with an invalid version and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/.hidden",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error in this test case is forced by setting an invalid version in the URI.
				// Validation runs before the file is read and before the service is called.
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/.hidden", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", ".hidden")

				return c
			},
			// No expectations are arranged on the service mock: Create must not be called.
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestMetadata, "invalid project version: .hidden"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
			assertServiceFunc: func(t *testing.T, h *CreateProjectHandler) {
				mockService := h.service.(*service.MockCreateProjectService)
				mockService.AssertExpectations(t)
				mockService.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when it was not possible achieve the project file form the form and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrReadingFormProjectFileField, "http: no such file"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when it was not possible to create the project and is returning a StatusInternalServerError",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				part, err := multiparWriter.CreateFormFile(RequestFormProjectFileFieldeName, "project.tar.gz")
				if err != nil {
					t.Fatal(err)
				}
				projectContentFile := strings.NewReader("project-content")
				_, err = io.Copy(part, projectContentFile)
				if err != nil {
					t.Fatal(err)
				}

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {
				h.service.(*service.MockCreateProjectService).On(
					"Create",
					entity.ProjectFormatTarGz,
					entity.ProjectTypeLocal,
					"project-id",
					"v1.0.0",
					mock.Anything,
				).Return(fmt.Errorf("error opening project file"))
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrCreatingProject, "error opening project file"),
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when the project already exists and is returning a StatusConflict",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				part, err := multiparWriter.CreateFormFile(RequestFormProjectFileFieldeName, "project.tar.gz")
				if err != nil {
					t.Fatal(err)
				}
				projectContentFile := strings.NewReader("project-content")
				_, err = io.Copy(part, projectContentFile)
				if err != nil {
					t.Fatal(err)
				}

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {
				h.service.(*service.MockCreateProjectService).On(
					"Create",
					entity.ProjectFormatTarGz,
					entity.ProjectTypeLocal,
					"project-id",
					"v1.0.0",
					mock.Anything,
				).Return(
					domainerror.NewProjectAlreadyExistsError(
						fmt.Errorf("project already exists"),
					),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.ProjectErrorResponse
				expectedBody := &response.ProjectErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrCreatingProject, "project already exists"),
					Status: http.StatusConflict,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusConflict, rec.Code)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle responding with an error when project version is not provided and is returning a StatusBadRequest",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multipartWriter := multipart.NewWriter(&bodyBuffer)
				defer multipartWriter.Close()

				multipartWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				part, err := multipartWriter.CreateFormFile(RequestFormProjectFileFieldeName, "project.tar.gz")
				if err != nil {
					t.Fatal(err)
				}
				projectContentFile := strings.NewReader("project-content")
				_, err = io.Copy(part, projectContentFile)
				if err != nil {
					t.Fatal(err)
				}

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/v1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multipartWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "")
				return c
			},
			// No expectations are arranged on the service mock: Create must not be called.
			arrangeTestFunc: func(h *CreateProjectHandler) {},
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
			assertServiceFunc: func(t *testing.T, h *CreateProjectHandler) {
				mockService := h.service.(*service.MockCreateProjectService)
				mockService.AssertExpectations(t)
				mockService.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			},
		},
		{
			desc: "Testing CreateProjectHandler.Handle request with version success and it is returning a StatusCreated",
			handler: NewCreateProjectHandler(
				service.NewMockCreateProjectService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/projects/project-id/versions/1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				var bodyBuffer bytes.Buffer

				requestParameters := &request.ProjectParameters{
					Format:  entity.ProjectFormatTarGz,
					Storage: entity.ProjectTypeLocal,
				}

				requestParametersJSON, err := json.Marshal(requestParameters)
				if err != nil {
					t.Fatal(err)
				}

				multiparWriter := multipart.NewWriter(&bodyBuffer)
				defer multiparWriter.Close()

				multiparWriter.WriteField(RequestFormProjectMetadataFieldName, string(requestParametersJSON))

				part, err := multiparWriter.CreateFormFile(RequestFormProjectFileFieldeName, "project.tar.gz")
				if err != nil {
					t.Fatal(err)
				}
				projectContentFile := strings.NewReader("project-content")
				_, err = io.Copy(part, projectContentFile)
				if err != nil {
					t.Fatal(err)
				}

				r = httptest.NewRequest(http.MethodPost, "/projects/project-id/versions/1.0.0", &bodyBuffer)
				r.Header.Set(echo.HeaderContentType, multiparWriter.FormDataContentType())

				c := echo.New().NewContext(r, w)
				c.SetParamNames("id", "version")
				c.SetParamValues("project-id", "1.0.0")
				return c
			},
			arrangeTestFunc: func(h *CreateProjectHandler) {
				h.service.(*service.MockCreateProjectService).On(
					"Create",
					entity.ProjectFormatTarGz,
					entity.ProjectTypeLocal,
					"project-id",
					"1.0.0",
					mock.Anything,
				).Return(nil)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, rec.Code)
				assert.Equal(t, rec.Header().Get("Location"), "/projects/project-id/versions/1.0.0")
			},
		},
	}

	for _, test := range tests {
		rec := httptest.NewRecorder()
		// This is a default request. Depending on the test case the request will be overrided with more specific values
		req := httptest.NewRequest(test.method, test.path, nil)
		context := test.arrangeContextFunc(req, rec)

		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			if test.arrangeTestFunc != nil {
				test.arrangeTestFunc(test.handler)
			}

			err := test.handler.Handle(context)
			assert.NoError(t, err)
			test.assertTestFunc(t, rec)

			if test.assertServiceFunc != nil {
				test.assertServiceFunc(t, test.handler)
			}
		})

		t.Run(fmt.Sprintf("OpenAPI %s", test.desc), func(t *testing.T) {
			err := openAPIValidator.ValidateResponse(rec.Body.Bytes(), req, rec.Code, rec.Header())
			assert.NoError(t, err)
		})
	}
}
