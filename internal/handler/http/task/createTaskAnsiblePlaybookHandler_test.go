package task

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/core/model/request"
	"github.com/apenella/ransidble/internal/domain/core/model/response"
	"github.com/apenella/ransidble/internal/domain/ports/service"
	serverhttp "github.com/apenella/ransidble/internal/handler/http"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/test/openapi"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandle_CreateTaskAnsiblePlaybookHandler(t *testing.T) {

	openAPIValidator, err := openapi.PrepareOpenAPIValidator("../../../../api/openapi.yaml")
	if err != nil {
		t.Errorf("Error initializing OpenAPI validator: %s", err)
		t.FailNow()
		return
	}

	tests := []struct {
		desc               string
		handler            *CreateTaskAnsiblePlaybookHandler
		method             string
		path               string
		arrangeContextFunc func(r *http.Request, w http.ResponseWriter) echo.Context
		arrangeTestFunc    func(h *CreateTaskAnsiblePlaybookHandler)
		assertTestFunc     func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when project id not provided and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				return echo.New().NewContext(r, w)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  ErrProjectIDNotProvided,
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when parameters binding fails and is returning a StatusInternalServerError",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error for this test case is that the request payload is not provided with the proper MIME type so the binding will fail

				requestParameters := &request.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook.yml"},
					Inventory: "inventory.yml",
				}

				body, _ := json.Marshal(requestParameters)
				// The overrided request provides a proper JSON payload but the MIME type is not provided so the binding will fail
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))

				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrBindingRequestPayload, "code=415, message=Unsupported Media Type"),
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when request payload validation fails and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error for this test case is forced when the request payload is not provided with the proper values

				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					// This is a weak test because it depend on the error message returned by the validation
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "Key: 'AnsiblePlaybookParameters.Playbooks' Error:Field validation for 'Playbooks' failed on the 'required' tag\nKey: 'AnsiblePlaybookParameters.Inventory' Error:Field validation for 'Inventory' failed on the 'required' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when receiving and error from the GenerateID method and is returning a StatusInternalServerError",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error for this test case is forced when the GenerateID method returns an error

				requestParameters := &request.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook.yml"},
					Inventory: "inventory.yml",
				}

				body, _ := json.Marshal(requestParameters)
				// The overrided request provides a proper JSON payload. The MIME type is also provided
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("")
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  ErrInvalidTaskID,
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when receiving a ProjectNotFoundError error from the Run method and is returning a StatusNotFound",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error for this test case is forced when the Run method returns a ProjectNotFoundError error

				requestParameters := &request.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook.yml"},
					Inventory: "inventory.yml",
				}

				body, _ := json.Marshal(requestParameters)
				// The overrided request provides a proper JSON payload. The MIME type is also provided
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("testing_task_id")
				h.service.(*service.MockAnsiblePlaybookService).On(
					"Run",
					mock.Anything,
					mock.Anything,
				).Return(
					error.NewProjectNotFoundError(errors.New("testing project not found")),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrRunningAnsiblePlaybook, "testing project not found"),
					Status: http.StatusNotFound,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusNotFound, rec.Code)
			},
		},
		// Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when receiving a ProjectNotProvidedError error from the Run method and is returning a StatusBadRequest
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when receiving a ProjectNotProvidedError error from the Run method and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// The error for this test case is forced when the Run method returns a ProjectNotProvidedError error

				requestParameters := &request.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook.yml"},
					Inventory: "inventory.yml",
				}

				body, _ := json.Marshal(requestParameters)
				// The overrided request provides a proper JSON payload. The MIME type is also provided
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("testing_task_id")
				h.service.(*service.MockAnsiblePlaybookService).On("Run", mock.Anything, mock.Anything).Return(
					error.NewProjectNotProvidedError(errors.New("testing project not provided")),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrRunningAnsiblePlaybook, "testing project not provided"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle succeeded request and is returning a StatusAccepted",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {

				requestParameters := &request.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook.yml"},
					Inventory: "inventory.yml",
				}

				body, _ := json.Marshal(requestParameters)
				// The overrided request provides a proper JSON payload. The MIME type is also provided
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")

				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("testing_task_id")
				h.service.(*service.MockAnsiblePlaybookService).On("Run", mock.Anything, mock.MatchedBy(func(task *entity.Task) bool {
					return task.ProjectID == "1" && task.ProjectVersion == "v1.0.0"
				})).Return(nil)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {

				assert.Equal(t, 0, rec.Body.Len())
				assert.Equal(t, http.StatusAccepted, rec.Code)
				assert.Equal(t, fmt.Sprintf("%s/%s", serverhttp.TaskBasePath, "testing_task_id"), rec.Header().Get("Location"))
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle succeeding without a project version (unversioned route) and is returning a StatusAccepted",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "")
				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("testing_task_id")
				h.service.(*service.MockAnsiblePlaybookService).On("Run", mock.Anything, mock.MatchedBy(func(task *entity.Task) bool {
					return task.ProjectID == "1" && task.ProjectVersion == ""
				})).Return(nil)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, 0, rec.Body.Len())
				assert.Equal(t, http.StatusAccepted, rec.Code)
				assert.Equal(t, fmt.Sprintf("%s/%s", serverhttp.TaskBasePath, "testing_task_id"), rec.Header().Get("Location"))
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle without a project version responding with a ProjectNotFoundError and is returning a StatusNotFound",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "")
				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {
				h.service.(*service.MockAnsiblePlaybookService).On("GenerateID").Return("testing_task_id")
				h.service.(*service.MockAnsiblePlaybookService).On("Run", mock.Anything, mock.Anything).Return(
					error.NewProjectNotFoundError(errors.New("testing project not found")),
				)
			},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrRunningAnsiblePlaybook, "testing project not found"),
					Status: http.StatusNotFound,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusNotFound, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle without a project version responding with an error when request payload validation fails and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "Key: 'AnsiblePlaybookParameters.Playbooks' Error:Field validation for 'Playbooks' failed on the 'required' tag\nKey: 'AnsiblePlaybookParameters.Inventory' Error:Field validation for 'Inventory' failed on the 'required' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle without a project version responding with an error when parameters binding fails and is returning a StatusInternalServerError",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				// No MIME type is provided so the binding will fail
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "")
				return c
			},
			arrangeTestFunc: func(h *CreateTaskAnsiblePlaybookHandler) {},
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrBindingRequestPayload, "code=415, message=Unsupported Media Type"),
					Status: http.StatusInternalServerError,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusInternalServerError, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when project version ..evil is invalid and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/..evil",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "..evil")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "invalid project version: ..evil"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when project version -bad is invalid and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/-bad",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "-bad")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "invalid project version: -bad"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle invalid version beats bind failure returning StatusBadRequest not StatusInternalServerError",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/..evil",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "..evil")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "invalid project version: ..evil"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when playbooks missing and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "Key: 'AnsiblePlaybookParameters.Playbooks' Error:Field validation for 'Playbooks' failed on the 'required' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when inventory missing and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/v1.0.0",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"]}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "v1.0.0")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "Key: 'AnsiblePlaybookParameters.Inventory' Error:Field validation for 'Inventory' failed on the 'required' tag"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
			},
		},
		{
			desc: "Testing CreateTaskAnsiblePlaybookHandler.Handle responding with an error when project version a..b is invalid and is returning a StatusBadRequest",
			handler: NewCreateTaskAnsiblePlaybookHandler(
				service.NewMockAnsiblePlaybookService(),
				logger.NewFakeLogger(),
			),
			method: http.MethodPost,
			path:   "/tasks/ansible-playbook/1/versions/a..b",
			arrangeContextFunc: func(r *http.Request, w http.ResponseWriter) echo.Context {
				r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"playbooks":["playbook.yml"],"inventory":"inventory.yml"}`))
				r.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				c := echo.New().NewContext(r, w)
				c.SetParamNames("project_id", "version")
				c.SetParamValues("1", "a..b")
				return c
			},
			// No mock Run/GenerateID expectations: a panic would prove the task was wrongly accepted
			assertTestFunc: func(t *testing.T, rec *httptest.ResponseRecorder) {
				var body *response.TaskErrorResponse
				expectedBody := &response.TaskErrorResponse{
					Error:  fmt.Sprintf("%s: %s", ErrInvalidRequestPayload, "invalid project version: a..b"),
					Status: http.StatusBadRequest,
				}
				err := json.Unmarshal(rec.Body.Bytes(), &body)
				assert.NoError(t, err)
				assert.Equal(t, expectedBody, body)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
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
		})

		t.Run(fmt.Sprintf("OpenAPI %s", test.desc), func(t *testing.T) {
			err := openAPIValidator.ValidateResponse(rec.Body.Bytes(), req, rec.Code, rec.Header())
			assert.NoError(t, err)
		})
	}
}
